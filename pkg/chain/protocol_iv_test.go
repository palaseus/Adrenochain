package chain

import (
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestUnsupportedHeaderVersionFailsClosed(t *testing.T) {
	store := tempStore(t)
	node := newTestChain(t, testConsensusConfig(), store)
	genesis := node.GetGenesisBlock()
	bad := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "version-2")
	bad.Header.Version = 2
	bad.Header.MerkleRoot = bad.CalculateMerkleRoot()
	mineTestBlock(bad, 1)
	tip := append([]byte(nil), node.GetTipHash()...)
	digest := mustDigest(t, node)
	err := node.AddBlock(bad)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unsupported header version")
	require.Equal(t, tip, node.GetTipHash())
	require.Equal(t, digest, mustDigest(t, node))

	side := tempStore(t)
	sideNode := newTestChain(t, testConsensusConfig(), side)
	require.NoError(t, side.StoreBlock(bad))
	reloaded, err := NewChain(DefaultChainConfig(), testConsensusConfig(), side)
	require.NoError(t, err)
	require.Equal(t, sideNode.GetTipHash(), reloaded.GetTipHash())
	require.Equal(t, int64(0), reloaded.ChainWork(bad.CalculateHash()).Int64())
	kept, err := side.GetBlock(bad.CalculateHash())
	require.NoError(t, err)
	require.NotNil(t, kept)

	require.NoError(t, store.StoreBlock(bad))
	require.NoError(t, store.StoreChainState(&storage.ChainState{BestBlockHash: bad.CalculateHash(), Height: 1}))
	_, err = NewChain(DefaultChainConfig(), testConsensusConfig(), store)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unsupported header version")
	still, err := store.GetBlock(bad.CalculateHash())
	require.NoError(t, err)
	require.NotNil(t, still, "rejected startup replay must not delete the stored block")
}

func TestTimestampNanosDoNotChangeAcceptance(t *testing.T) {
	store := tempStore(t)
	node := newTestChain(t, testConsensusConfig(), store)
	genesis := node.GetGenesisBlock()
	base := time.Now().Unix()
	accepted := minedBlock(genesis, 1, 1, time.Unix(base+2*60*60, 800_000_000), "boundary")
	require.NoError(t, node.AddBlock(accepted))
	stored := node.GetBlock(accepted.CalculateHash())
	require.NotNil(t, stored)
	require.Zero(t, stored.Header.Timestamp.Nanosecond())
	require.Equal(t, accepted.Header.Timestamp.Unix(), stored.Header.Timestamp.Unix())

	tooFar := minedBlock(node.GetBlockByHeight(1), 2, 1, time.Unix(time.Now().Unix()+2*60*60+5, 0), "future")
	err := node.AddBlock(tooFar)
	require.Error(t, err)
	require.Contains(t, err.Error(), "too far in the future")
	require.Equal(t, uint64(1), node.GetHeight())
}

func TestCleanupMemoryDeletesNothing(t *testing.T) {
	store := tempStore(t)
	node := newTestChain(t, testConsensusConfig(), store)
	genesis := node.GetGenesisBlock()
	tip := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "keep-tip")
	require.NoError(t, node.AddBlock(tip))
	sibling := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(50*time.Second), "keep-side")
	require.NoError(t, node.AddBlock(sibling))
	require.Equal(t, tip.CalculateHash(), node.GetTipHash())
	before := node.ChainWork(sibling.CalculateHash()).Int64()
	require.NotZero(t, before)
	require.Error(t, node.CleanupMemory())
	require.Equal(t, before, node.ChainWork(sibling.CalculateHash()).Int64())
	require.NotNil(t, node.GetBlock(sibling.CalculateHash()))
	require.Equal(t, tip.CalculateHash(), node.GetTipHash())
}

func TestConfirmationDepthDoesNotBlockHeavierFork(t *testing.T) {
	store := tempStore(t)
	cfg := testConsensusConfig()
	cfg.FinalityDepth = 2
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	light := genesis
	when := genesis.Header.Timestamp
	for height := uint64(1); height <= 4; height++ {
		when = when.Add(40 * time.Second)
		light = minedBlock(light, height, 1, when, "buried")
		require.NoError(t, node.AddBlock(light))
	}
	require.True(t, node.consensus.IsBlockFinal(1))
	heavy1 := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "heavy-confirm-1")
	require.NoError(t, node.AddBlock(heavy1))
	heavy2 := minedBlock(heavy1, 2, 3, heavy1.Header.Timestamp.Add(time.Second), "heavy-confirm-2")
	require.NoError(t, node.AddBlock(heavy2))
	require.Equal(t, heavy2.CalculateHash(), node.GetTipHash())
	require.Equal(t, uint64(2), node.GetHeight())
	require.False(t, node.consensus.IsBlockFinal(1))
}

func TestNewChainIgnoresCrashEnvironment(t *testing.T) {
	t.Setenv("ADRENOCHAIN_CRASH_CHILD", "1")
	t.Setenv("ADRENOCHAIN_CRASH_AT", CommitBeforePublish)
	t.Setenv("ADRENOCHAIN_CRASH_DIR", t.TempDir())
	store := tempStore(t)
	node := newTestChain(t, testConsensusConfig(), store)
	require.Equal(t, uint64(0), node.GetHeight())
	genesis := node.GetGenesisBlock()
	next := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "env-ignored")
	require.NoError(t, node.AddBlock(next))
	require.Equal(t, uint64(1), node.GetHeight())
}

func TestParentNanosDoNotChangeRetarget(t *testing.T) {
	store := tempStore(t)
	node := newTestChain(t, testConsensusConfig(), store)
	genesis := node.GetGenesisBlock()
	parent := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "retarget-parent")
	require.NoError(t, node.AddBlock(parent))
	first := node.CalculateNextDifficulty()
	stored := node.GetBlock(parent.CalculateHash())
	stored.Header.Timestamp = stored.Header.Timestamp.Add(900 * time.Millisecond)
	require.Equal(t, first, node.CalculateNextDifficulty())
	require.Equal(t, parent.CalculateHash(), stored.CalculateHash())
}
