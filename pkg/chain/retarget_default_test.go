package chain

import (
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/stretchr/testify/require"
)

func TestDefaultFactorMovesMinedChain(t *testing.T) {
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 4
	cfg.TargetBlockTime = 10 * time.Second
	store := tempStore(t)
	node := newTestChain(t, cfg, store)
	parent := node.GetBestBlock()
	when := parent.Header.Timestamp
	var difficulty uint64 = 1
	for height := uint64(1); height <= 8; height++ {
		when = when.Add(time.Second)
		var err error
		difficulty, err = node.GetConsensus().ExpectedDifficulty(parent)
		require.NoError(t, err)
		switch height {
		case 4:
			require.Equal(t, uint64(2), difficulty)
		case 8:
			require.Equal(t, uint64(3), difficulty)
		default:
			require.Equal(t, parent.Header.Difficulty, difficulty)
		}
		parent = minedBlock(parent, height, difficulty, when, "default-factor")
		require.NoError(t, node.AddBlock(parent))
	}
	restarted, err := NewChain(DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	next, err := restarted.GetConsensus().ExpectedDifficulty(restarted.GetBestBlock())
	require.NoError(t, err)
	require.Equal(t, difficulty, next)
	require.Equal(t, mustDigest(t, node), mustDigest(t, restarted))
}
