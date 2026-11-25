package consensus

import (
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
)

// powEncodingMax is the largest difficulty the header target can represent.
// Target = 2^(256-difficulty), and the comparison is exclusive: hash < target.
const powEncodingMax = uint64(256)

// BlockWork is the expected number of hashes required to find a block.
// The target is 2^(256-difficulty) and a hash is valid only when it is strictly below that target,
// so the work is 2^difficulty. Difficulty outside 1..256 contributes no work.
func BlockWork(difficulty uint64) *big.Int {
	if difficulty == 0 || difficulty > powEncodingMax {
		return big.NewInt(0)
	}
	return new(big.Int).Lsh(big.NewInt(1), uint(difficulty))
}

// ExpectedDifficulty is the difficulty required for the block that extends parent.
// It walks parent links when they are stored, and falls back to the canonical height
// index only when the parent hash was not recorded.
// Validate rejects configurations that cannot represent a target or cannot
// change integer difficulty. Factor values below 2 clamp the work ratio to
// (1/2, 2), and trunc(log2) of that interval is always 0.
func (cfg *ConsensusConfig) Validate() error {
	if cfg == nil {
		return fmt.Errorf("consensus config is nil")
	}
	if cfg.TargetBlockTime <= 0 {
		return fmt.Errorf("target block time must be positive")
	}
	if cfg.DifficultyAdjustmentInterval == 0 {
		return fmt.Errorf("difficulty adjustment interval is zero")
	}
	if cfg.MinDifficulty == 0 || cfg.MinDifficulty > powEncodingMax {
		return fmt.Errorf("minimum difficulty %d is outside 1..256", cfg.MinDifficulty)
	}
	if cfg.MaxDifficulty < cfg.MinDifficulty || cfg.MaxDifficulty > powEncodingMax {
		return fmt.Errorf("maximum difficulty %d is not a representable exponent in %d..256", cfg.MaxDifficulty, cfg.MinDifficulty)
	}
	if math.IsNaN(cfg.DifficultyAdjustmentFactor) || math.IsInf(cfg.DifficultyAdjustmentFactor, 0) || cfg.DifficultyAdjustmentFactor < 2 {
		return fmt.Errorf("difficulty adjustment factor %v cannot change an integer exponent", cfg.DifficultyAdjustmentFactor)
	}
	num, den := factorRational(cfg.DifficultyAdjustmentFactor)
	if den <= 0 || num < den*2 {
		return fmt.Errorf("difficulty adjustment factor quantizes below a twofold work change")
	}
	return nil
}

func (c *Consensus) ExpectedDifficulty(parent *block.Block) (uint64, error) {
	if c == nil || c.config == nil {
		return 0, fmt.Errorf("consensus is not configured")
	}
	if err := c.config.Validate(); err != nil {
		return 0, err
	}
	if parent == nil || parent.Header == nil {
		return 0, fmt.Errorf("parent block is required")
	}
	if c.config.DifficultyAdjustmentInterval == 0 {
		return 0, fmt.Errorf("difficulty adjustment interval is zero")
	}
	if c.config.TargetBlockTime <= 0 {
		return 0, fmt.Errorf("target block time must be positive")
	}
	nextHeight := parent.Header.Height + 1
	if !retargetHeight(nextHeight, c.config.DifficultyAdjustmentInterval) {
		return parent.Header.Difficulty, nil
	}

	gaps := c.config.DifficultyAdjustmentInterval - 1
	if c.config.DifficultyAdjustmentInterval == 1 {
		gaps = 1
	}
	if gaps > 0 && c.config.TargetBlockTime > time.Duration(math.MaxInt64)/time.Duration(gaps) {
		return 0, fmt.Errorf("retarget window overflows")
	}
	anchor := parent
	for i := uint64(0); i < gaps; i++ {
		prev, err := c.previousBlock(anchor)
		if err != nil {
			return 0, err
		}
		anchor = prev
	}
	// Header hashes commit Unix seconds, so the retarget uses that same clock.
	actualSec := parent.Header.Timestamp.Unix() - anchor.Header.Timestamp.Unix()
	if actualSec < 1 {
		actualSec = 1
	}
	expected := time.Duration(gaps) * c.config.TargetBlockTime
	actual := time.Duration(actualSec) * time.Second
	return RetargetDifficulty(parent.Header.Difficulty, actual, expected, c.config.MinDifficulty, c.powMaxDifficulty(), c.config.DifficultyAdjustmentFactor)
}

func retargetHeight(height, interval uint64) bool {
	if height == 0 || interval == 0 {
		return false
	}
	if interval == 1 {
		return height >= 2
	}
	return height >= interval && height%interval == 0
}

func (c *Consensus) powMaxDifficulty() uint64 {
	max := c.config.MaxDifficulty
	if max == 0 || max > powEncodingMax {
		return powEncodingMax
	}
	return max
}

func (c *Consensus) previousBlock(b *block.Block) (*block.Block, error) {
	if b == nil || b.Header == nil || b.Header.Height == 0 {
		return nil, fmt.Errorf("ancestor missing before genesis")
	}
	if c.chain == nil {
		return nil, fmt.Errorf("chain is not available")
	}
	if len(b.Header.PrevBlockHash) > 0 {
		if prev := c.chain.GetBlock(b.Header.PrevBlockHash); prev != nil {
			return prev, nil
		}
	}
	byHeight := c.chain.GetBlockByHeight(b.Header.Height - 1)
	if byHeight == nil {
		return nil, fmt.Errorf("ancestor missing at height %d", b.Header.Height-1)
	}
	if len(b.Header.PrevBlockHash) == 0 || allZero(b.Header.PrevBlockHash) || bytesEqual(byHeight.CalculateHash(), b.Header.PrevBlockHash) {
		return byHeight, nil
	}
	return nil, fmt.Errorf("ancestor missing for block at height %d", b.Header.Height)
}

func allZero(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

// RetargetDifficulty computes the next difficulty with integer arithmetic.
// Difficulty D means expected work 2^D. The ideal next work is
// oldWork * expected / actual, after clamping that ratio to factor.
// The encoded result keeps only complete doublings:
// newD = oldD + trunc(log2(expected/actual)), with truncation toward zero.
// A ratio in (1/2, 2) therefore leaves D unchanged. Floor would not: every
// ratio in [1/2, 1) has floor(log2) = -1, so any slowdown would halve work
// while a matching speedup would do nothing. A factor of 1.1 cannot move D.
// The factor's float value is converted to a rational once, at this boundary.
func RetargetDifficulty(old uint64, actual, expected time.Duration, minDifficulty, maxDifficulty uint64, factor float64) (uint64, error) {
	if expected <= 0 {
		return 0, fmt.Errorf("expected time must be positive")
	}
	if actual <= 0 {
		actual = time.Nanosecond
	}
	if minDifficulty == 0 {
		minDifficulty = 1
	}
	if maxDifficulty < minDifficulty {
		return 0, fmt.Errorf("difficulty bounds are invalid")
	}
	if old < minDifficulty {
		old = minDifficulty
	}
	if old > maxDifficulty {
		old = maxDifficulty
	}

	num, den := factorRational(factor)
	expectedNs := big.NewInt(int64(expected))
	actualNs := big.NewInt(int64(actual))
	minActual := new(big.Int).Mul(expectedNs, big.NewInt(den))
	minActual.Div(minActual, big.NewInt(num))
	if minActual.Sign() < 1 {
		minActual = big.NewInt(1)
	}
	maxActual := new(big.Int).Mul(expectedNs, big.NewInt(num))
	maxActual.Div(maxActual, big.NewInt(den))
	if maxActual.Cmp(minActual) < 0 {
		maxActual = new(big.Int).Set(minActual)
	}
	clamped := new(big.Int).Set(actualNs)
	if clamped.Cmp(minActual) < 0 {
		clamped = minActual
	}
	if clamped.Cmp(maxActual) > 0 {
		clamped = maxActual
	}

	// trunc(log2(expected/clampedActual)) toward zero. Positive when blocks were fast.
	shift := truncLog2Ratio(expectedNs, clamped)
	value := int64(old) + int64(shift)
	if value < int64(minDifficulty) {
		value = int64(minDifficulty)
	}
	if value > int64(maxDifficulty) {
		value = int64(maxDifficulty)
	}
	return uint64(value), nil
}

// truncLog2Ratio returns trunc(log2(numer/denom)) toward zero.
// Both arguments must be positive. A ratio in [1/2, 2) returns 0 on the
// slow side of 1 and 0 until the fast side reaches 2.
func truncLog2Ratio(numer, denom *big.Int) int {
	if numer.Sign() <= 0 || denom.Sign() <= 0 {
		return 0
	}
	if numer.Cmp(denom) >= 0 {
		quote := new(big.Int).Quo(numer, denom)
		if quote.Sign() <= 0 {
			return 0
		}
		return quote.BitLen() - 1
	}
	quote := new(big.Int).Quo(denom, numer)
	if quote.Sign() <= 0 {
		return 0
	}
	return -(quote.BitLen() - 1)
}

func factorRational(factor float64) (num, den int64) {
	den = 1_000_000
	if factor < 1 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return den, den
	}
	scaled := math.Round(factor * float64(den))
	if scaled < float64(den) {
		scaled = float64(den)
	}
	if scaled > float64(math.MaxInt64) {
		scaled = float64(math.MaxInt64)
	}
	return int64(scaled), den
}

func (c *Consensus) tipBlock() *block.Block {
	if c == nil || c.chain == nil {
		return nil
	}
	return c.chain.GetBlockByHeight(c.chain.GetHeight())
}
