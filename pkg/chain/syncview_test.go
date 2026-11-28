package chain

import (
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestCanonicalIndexFillsAndRepairs(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	node := newTestChain(t, testConsensusConfig(), store)
	genesis := node.GetGenesisBlock()
	tip := genesis
	when := genesis.Header.Timestamp
	for height := uint64(1); height <= 4; height++ {
		when = when.Add(40 * time.Second)
		tip = minedBlock(tip, height, 1, when, "idx")
		require.NoError(t, node.AddBlock(tip))
	}
	require.Equal(t, uint64(4), node.GetHeight())

	view, err := node.SyncView()
	require.NoError(t, err)
	require.Equal(t, node.NetworkID(), view.NetworkID)
	require.Equal(t, node.GetTipHash(), view.Tip)
	require.Equal(t, uint64(4), view.Height)
	require.Equal(t, 0, view.Work.Cmp(node.ChainWork(view.Tip)))

	for height := uint64(0); height <= 4; height++ {
		delete(node.blockByHeight, height)
	}
	node.blockByHeight[4] = tip
	got, ok := node.CanonicalHash(1)
	require.True(t, ok)
	require.Equal(t, node.GetBlockByHeight(1).CalculateHash(), got)
	require.NotNil(t, node.blockByHeight[2], "one tip walk caches the intermediate heights")
	require.NotNil(t, node.blockByHeight[3])

	real := node.GetBlockByHeight(2)
	poison := &block.Block{Header: &block.Header{Height: 2, PrevBlockHash: []byte("not-the-parent")}}
	node.blockByHeight[2] = poison
	_, _, _, recs, err := node.CanonicalRecordsAfter(genesis.CalculateHash(), 4, 1<<20)
	require.NoError(t, err)
	require.Len(t, recs, 4)
	require.Equal(t, real.CalculateHash(), recs[1].Hash)
	require.Equal(t, real.CalculateHash(), node.blockByHeight[2].CalculateHash())

	restarted, err := NewChain(node.config, testConsensusConfig(), store)
	require.NoError(t, err)
	again, ok := restarted.CanonicalHash(4)
	require.True(t, ok)
	require.Equal(t, node.GetTipHash(), again)
	sideHeight, canonical, present := restarted.SyncValidatedBlock(again)
	require.True(t, present)
	require.True(t, canonical)
	require.Equal(t, uint64(4), sideHeight)
}
