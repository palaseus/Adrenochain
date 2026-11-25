package consensus

import (
	"math/big"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/stretchr/testify/require"
)

func TestBlockWorkMatchesExclusivePowerOfTwoTarget(t *testing.T) {
	require.Equal(t, 0, BlockWork(0).Sign())
	require.Equal(t, 0, BlockWork(257).Sign())
	require.Equal(t, int64(2), BlockWork(1).Int64())
	require.Equal(t, int64(16), BlockWork(4).Int64())
	// work = 2^256 / target, target = 2^(256-d), comparison is hash < target.
	target := new(big.Int).Lsh(big.NewInt(1), uint(256-4))
	space := new(big.Int).Lsh(big.NewInt(1), 256)
	require.Equal(t, 0, new(big.Int).Div(space, target).Cmp(BlockWork(4)))
}

func TestRetargetDirection(t *testing.T) {
	ten := 10 * time.Second
	// Twice as fast doubles work: D increases by 1, not by the old exponent product 16.
	got, err := RetargetDifficulty(8, ten, 20*time.Second, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(9), got)
	require.Equal(t, 0, new(big.Int).Lsh(big.NewInt(1), 9).Cmp(new(big.Int).Lsh(BlockWork(8), 1)))

	// Four times too slow divides work by 4: 8 + floor(log2(1/4)) = 6, not 2.
	got, err = RetargetDifficulty(8, 40*time.Second, ten, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(6), got)

	// On-time production is unchanged.
	got, err = RetargetDifficulty(8, ten, ten, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(8), got)
}

func TestRetargetFactorClampAndExponentStep(t *testing.T) {
	// A 10x speedup is clamped to 4x work, which is two difficulty steps: 8+2 = 10, not 32.
	got, err := RetargetDifficulty(8, time.Second, 10*time.Second, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(10), got)

	// Without the clamp, 10x is three steps because floor(log2(10)) = 3.
	got, err = RetargetDifficulty(8, time.Second, 10*time.Second, 1, 256, 16)
	require.NoError(t, err)
	require.Equal(t, uint64(11), got)

	// Factor 1.1 is below a twofold work change, so integer D cannot move.
	got, err = RetargetDifficulty(1, 5*time.Second, 10*time.Second, 1, 256, 1.1)
	require.NoError(t, err)
	require.Equal(t, uint64(1), got)
	got, err = RetargetDifficulty(10, 10*time.Second, 12*time.Second, 1, 256, 1.1)
	require.NoError(t, err)
	require.Equal(t, uint64(10), got)
	got, err = RetargetDifficulty(4, 40*time.Second, 10*time.Second, 1, 256, 1.1)
	require.NoError(t, err)
	require.Equal(t, uint64(4), got)
	// A slowdown that is less than twofold must not halve the work.
	got, err = RetargetDifficulty(8, 11*time.Second, 10*time.Second, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(8), got)

	// A slow window still cannot pass the minimum.
	got, err = RetargetDifficulty(1, 100*time.Second, 10*time.Second, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(1), got)

	// The clamp limits one epoch to two steps, so 250 does not jump to the cap.
	got, err = RetargetDifficulty(250, time.Second, time.Hour, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(252), got)
	got, err = RetargetDifficulty(255, time.Second, time.Hour, 1, 256, 4)
	require.NoError(t, err)
	require.Equal(t, uint64(256), got)
}

func TestDefaultRetargetCanChangeDifficulty(t *testing.T) {
	cfg := DefaultConsensusConfig()
	require.NoError(t, cfg.Validate())
	require.Equal(t, 2.0, cfg.DifficultyAdjustmentFactor)
	require.Equal(t, uint64(256), cfg.MaxDifficulty)

	up, err := RetargetDifficulty(4, cfg.TargetBlockTime/2, cfg.TargetBlockTime, cfg.MinDifficulty, cfg.MaxDifficulty, cfg.DifficultyAdjustmentFactor)
	require.NoError(t, err)
	require.Equal(t, uint64(5), up)
	require.Equal(t, 0, new(big.Int).Lsh(BlockWork(4), 1).Cmp(BlockWork(5)))

	down, err := RetargetDifficulty(4, cfg.TargetBlockTime*2, cfg.TargetBlockTime, cfg.MinDifficulty, cfg.MaxDifficulty, cfg.DifficultyAdjustmentFactor)
	require.NoError(t, err)
	require.Equal(t, uint64(3), down)
	require.Equal(t, 0, new(big.Int).Rsh(BlockWork(4), 1).Cmp(BlockWork(3)))

	// Tenfold hashpower is still one step when the factor is 2.
	ten, err := RetargetDifficulty(4, cfg.TargetBlockTime/10, cfg.TargetBlockTime, cfg.MinDifficulty, cfg.MaxDifficulty, cfg.DifficultyAdjustmentFactor)
	require.NoError(t, err)
	require.Equal(t, uint64(5), ten)

	inert := *cfg
	inert.DifficultyAdjustmentFactor = 1.1
	require.Error(t, inert.Validate())
	_, err = NetworkDigest(DevNetMonetaryPolicy(), &inert)
	require.Error(t, err)
	unbounded := *cfg
	unbounded.MaxDifficulty = 1073741824
	require.Error(t, unbounded.Validate())
}

func TestExpectedDifficultyUsesParentBranch(t *testing.T) {
	config := DefaultConsensusConfig()
	config.DifficultyAdjustmentInterval = 2
	config.TargetBlockTime = 10 * time.Second
	config.DifficultyAdjustmentFactor = 4
	config.MinDifficulty = 1
	config.MaxDifficulty = 256

	genesis := &block.Block{Header: &block.Header{
		Height:     0,
		Difficulty: 1,
		Timestamp:  time.Unix(1_000, 0),
	}}
	genesisHash := []byte("genesis-hash-for-parent-link")
	fast := &block.Block{Header: &block.Header{
		Height:        1,
		Difficulty:    1,
		Timestamp:     time.Unix(1_001, 0),
		PrevBlockHash: genesisHash,
	}}
	slow := &block.Block{Header: &block.Header{
		Height:        1,
		Difficulty:    1,
		Timestamp:     time.Unix(1_040, 0),
		PrevBlockHash: append([]byte(nil), genesisHash...),
	}}
	reader := &linkedChain{blocks: map[string]*block.Block{
		string(genesisHash): genesis,
	}}
	engine := NewConsensus(config, reader)

	fastNext, err := engine.ExpectedDifficulty(fast)
	require.NoError(t, err)
	slowNext, err := engine.ExpectedDifficulty(slow)
	require.NoError(t, err)
	require.Equal(t, uint64(3), fastNext)
	require.Equal(t, uint64(1), slowNext)
	// A second call is identical.
	again, err := engine.ExpectedDifficulty(fast)
	require.NoError(t, err)
	require.Equal(t, fastNext, again)
}

type linkedChain struct {
	blocks map[string]*block.Block
	height uint64
}

func (m *linkedChain) GetHeight() uint64 { return m.height }
func (m *linkedChain) GetBlock(hash []byte) *block.Block {
	if m.blocks == nil {
		return nil
	}
	return m.blocks[string(hash)]
}
func (m *linkedChain) GetBlockByHeight(uint64) *block.Block { return nil }
func (m *linkedChain) GetAccumulatedDifficulty(uint64) (*big.Int, error) {
	return big.NewInt(0), nil
}

func TestTargetComparisonIsExclusive(t *testing.T) {
	config := DefaultConsensusConfig()
	engine := NewConsensus(config, &MockChainReader{})
	target := engine.calculateTarget(1)
	require.Len(t, target, 32)
	require.Equal(t, byte(0x80), target[0])
	equal := append([]byte(nil), target...)
	require.False(t, engine.hashLessThan(equal, target))
	below := append([]byte(nil), target...)
	below[0] = 0x7f
	require.True(t, engine.hashLessThan(below, target))
	above := append([]byte(nil), target...)
	above[0] = 0x80
	above[31] = 0x01
	require.False(t, engine.hashLessThan(above, target))
}
