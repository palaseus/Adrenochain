package chain

import (
	"errors"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestSideBranchBudgetDoesNotMoveCanonicalTip(t *testing.T) {
	cfg := testConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 1000
	store := tempStore(t)
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	tip := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "canonical")
	require.NoError(t, node.AddBlock(tip))
	side := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(2*time.Second), "side-a")
	require.NoError(t, node.AddBlock(side))
	sizes, err := store.BlockFileSizes()
	require.NoError(t, err)
	var used int64
	for _, n := range sizes {
		used += n
	}
	store.SetCapacity(used, 0)
	tipBefore := append([]byte(nil), node.GetTipHash()...)
	extra := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(3*time.Second), "side-b")
	err = node.AddBlock(extra)
	require.Error(t, err)
	require.ErrorIs(t, err, storage.ErrOperationalCapacity)
	require.Equal(t, tipBefore, node.GetTipHash())
	kept, err := store.BlockFileSizes()
	require.NoError(t, err)
	_, still := kept[tip.HexHash()]
	require.True(t, still)
	_, sideKept := kept[side.HexHash()]
	require.True(t, sideKept)
	store.SetCapacity(0, 0)
	require.NoError(t, node.AddBlock(extra))
	require.Equal(t, tipBefore, node.GetTipHash())
}

func TestInvalidBlockDoesNotCreateAFile(t *testing.T) {
	cfg := testConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 1000
	store := tempStore(t)
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	bad := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "bad")
	// Difficulty 1 accepts about half of all hashes, so a nonce increment is not
	// a reliable rejection. A timestamp outside the local window fails closed
	// whether or not the altered header still meets the proof-of-work target.
	bad.Header.Timestamp = bad.Header.Timestamp.Add(3 * time.Hour)
	before, err := store.BlockFileSizes()
	require.NoError(t, err)
	err = node.AddBlock(bad)
	require.Error(t, err)
	require.False(t, errors.Is(err, storage.ErrOperationalCapacity))
	after, err := store.BlockFileSizes()
	require.NoError(t, err)
	require.Equal(t, before, after)
}
