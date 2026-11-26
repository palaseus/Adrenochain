package consensus

import (
	"math/big"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/stretchr/testify/require"
)

// The scenarios below advance difficulty by the expected interval at a fixed
// hashrate. They are not measurements from the miner.

func TestDifficultySimulationConstantAndStepChanges(t *testing.T) {
	target := 10 * time.Second
	require.Equal(t, []uint64{8, 8, 8, 8}, simulateEpochs(t, 8, 1, 1, target, 4, 4))
	// Doubling hashrate raises work by exactly 2 and then stays on time.
	require.Equal(t, []uint64{9, 9, 9}, simulateEpochs(t, 8, 2, 1, target, 4, 3))
	// Halving hashrate lowers work by exactly 2 and then stays on time.
	require.Equal(t, []uint64{7, 7, 7}, simulateEpochs(t, 8, 1, 2, target, 4, 3))
	// Tenfold increase encodes floor(log2(10)) = 3 steps. Work grows 8x.
	// The residual 10/8 is below the next power of two, so later epochs stay.
	require.Equal(t, []uint64{11, 11, 11}, simulateEpochs(t, 8, 10, 1, target, 16, 3))
	require.Equal(t, 0, BlockWork(11).Cmp(new(big.Int).Lsh(BlockWork(8), 3)))
	// Tenfold decrease steps trunc(log2(1/10)) = -3. Work falls 8x.
	// The chain is then slow by 10/8 and does not step again.
	require.Equal(t, []uint64{5, 5, 5}, simulateEpochs(t, 8, 1, 10, target, 16, 3))
	// Factor 4 admits only two steps in the first epoch. The residual is 10/4,
	// so the next epoch takes one more step and then stops at 8x work.
	require.Equal(t, []uint64{10, 11, 11}, simulateEpochs(t, 8, 10, 1, target, 4, 3))
}

func TestDifficultySimulationOscillationAndExtremes(t *testing.T) {
	target := 10 * time.Second
	// Absolute hashrate alternates between 2x and 1/2 of the D=8 equilibrium.
	// The swing is fourfold, so difficulty alternates by two steps.
	difficulty := uint64(8)
	var got []uint64
	for i := 0; i < 4; i++ {
		num, den := int64(2), int64(1)
		if i%2 == 1 {
			num, den = 1, 2
		}
		difficulty = stepAbsolute(t, difficulty, 8, num, den, target, 4)
		got = append(got, difficulty)
	}
	require.Equal(t, []uint64{9, 7, 9, 7}, got)

	extreme, err := RetargetDifficulty(8, time.Nanosecond, target, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(10), extreme)
	nonPositive, err := RetargetDifficulty(8, 0, target, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, extreme, nonPositive)
	slow, err := RetargetDifficulty(8, 365*24*time.Hour, target, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(6), slow)
}

func TestCustomProfileOneSecondBlocksClimbByTwo(t *testing.T) {
	// Interval 2, factor 4, target 10s. A one-second gap is clamped to a
	// fourfold speedup, and trunc(log2(4)) is +2. This is the custom profile
	// used by the transactional endurance run. It is not the devnet profile.
	config := DefaultConsensusConfig()
	config.DifficultyAdjustmentInterval = 2
	config.TargetBlockTime = 10 * time.Second
	config.DifficultyAdjustmentFactor = 4
	config.MinDifficulty = 1
	config.MaxDifficulty = 256
	difficulty := uint64(1)
	var jumps []uint64
	for step := 0; step < 4; step++ {
		next, err := RetargetDifficulty(difficulty, time.Second, 10*time.Second, config.MinDifficulty, config.MaxDifficulty, config.DifficultyAdjustmentFactor)
		require.NoError(t, err)
		require.Equal(t, difficulty+2, next)
		jumps = append(jumps, next)
		difficulty = next
	}
	require.Equal(t, []uint64{3, 5, 7, 9}, jumps)
	require.Equal(t, 0, BlockWork(9).Cmp(new(big.Int).Lsh(big.NewInt(1), 9)))
}

func TestDefaultProfileRetargetsOnItsOwnInterval(t *testing.T) {
	// Devnet is interval 2016, factor 2, and a 12s target. Height 2 is not an
	// adjustment boundary. A one-second window at a real boundary is clamped
	// to a twofold speedup, so the exponent moves by 1, not by 2.
	config := DefaultConsensusConfig()
	require.Equal(t, uint64(2016), config.DifficultyAdjustmentInterval)
	require.Equal(t, 2.0, config.DifficultyAdjustmentFactor)
	require.Equal(t, 12*time.Second, config.TargetBlockTime)
	require.False(t, retargetHeight(2, config.DifficultyAdjustmentInterval))
	require.True(t, retargetHeight(2016, config.DifficultyAdjustmentInterval))
	next, err := RetargetDifficulty(1, time.Second, config.TargetBlockTime, config.MinDifficulty, config.MaxDifficulty, config.DifficultyAdjustmentFactor)
	require.NoError(t, err)
	require.Equal(t, uint64(2), next)
	require.Equal(t, 0, BlockWork(2).Cmp(new(big.Int).Lsh(big.NewInt(1), 2)))
}

func TestSameUnixSecondCountsAsOneSecond(t *testing.T) {
	config := DefaultConsensusConfig()
	config.DifficultyAdjustmentInterval = 2
	config.TargetBlockTime = 10 * time.Second
	config.DifficultyAdjustmentFactor = 4
	config.MinDifficulty = 1
	config.MaxDifficulty = 256
	genesisHash := []byte("same-second-genesis")
	genesis := &block.Block{Header: &block.Header{
		Height: 0, Difficulty: 8, Timestamp: time.Unix(1_000, 0),
	}}
	child := &block.Block{Header: &block.Header{
		Height: 1, Difficulty: 8, Timestamp: time.Unix(1_000, 500_000_000),
		PrevBlockHash: genesisHash,
	}}
	engine := NewConsensus(config, &linkedChain{blocks: map[string]*block.Block{
		string(genesisHash): genesis,
	}})
	got, err := engine.ExpectedDifficulty(child)
	require.NoError(t, err)
	// The header clock is whole seconds, so a sub-second gap is one second.
	// expected/actual = 10, clamped by factor 4 to two difficulty steps.
	require.Equal(t, uint64(10), got)
	again, err := engine.ExpectedDifficulty(child)
	require.NoError(t, err)
	require.Equal(t, got, again)
}

func simulateEpochs(t *testing.T, start uint64, hashrateNum, hashrateDen int64, target time.Duration, factor float64, epochs int) []uint64 {
	t.Helper()
	difficulty := start
	out := make([]uint64, 0, epochs)
	for i := 0; i < epochs; i++ {
		difficulty = stepAbsolute(t, difficulty, start, hashrateNum, hashrateDen, target, factor)
		out = append(out, difficulty)
	}
	return out
}

// stepAbsolute retargets one epoch. hashrateNum/hashrateDen is the hashrate
// relative to the hashrate that produces target at start difficulty.
func stepAbsolute(t *testing.T, difficulty, start uint64, hashrateNum, hashrateDen int64, target time.Duration, factor float64) uint64 {
	t.Helper()
	// blockTime = target * 2^(difficulty-start) * den / num
	numer := new(big.Int).SetInt64(int64(target))
	denom := big.NewInt(1)
	if difficulty >= start {
		numer.Lsh(numer, uint(difficulty-start))
	} else {
		denom.Lsh(denom, uint(start-difficulty))
	}
	numer.Mul(numer, big.NewInt(hashrateDen))
	denom.Mul(denom, big.NewInt(hashrateNum))
	actualNs := new(big.Int).Quo(numer, denom)
	if actualNs.Sign() < 1 {
		actualNs = big.NewInt(1)
	}
	if !actualNs.IsInt64() {
		t.Fatalf("simulated interval %s does not fit a duration", actualNs)
	}
	next, err := RetargetDifficulty(difficulty, time.Duration(actualNs.Int64()), target, 1, 256, factor)
	require.NoError(t, err)
	return next
}
