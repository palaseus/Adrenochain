package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/stretchr/testify/require"
)

func capacityBlock(nonce uint64) *block.Block {
	return &block.Block{Header: &block.Header{
		Version: 1, Height: nonce, Timestamp: time.Unix(1_700_000_000, 0),
		PrevBlockHash: make([]byte, 32), MerkleRoot: make([]byte, 32),
		Difficulty: 1, Nonce: nonce,
	}}
}

func TestDuplicateBlockDoesNotGrow(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStorage(&StorageConfig{DataDir: dir})
	require.NoError(t, err)
	b := capacityBlock(1)
	require.NoError(t, store.StoreBlock(b))
	before, err := store.BlockFileSizes()
	require.NoError(t, err)
	require.Len(t, before, 1)
	require.NoError(t, store.StoreBlock(b))
	after, err := store.BlockFileSizes()
	require.NoError(t, err)
	require.Equal(t, before, after)
}

func TestBudgetRejectsNewBodyAndKeepsOldFile(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStorage(&StorageConfig{DataDir: dir})
	require.NoError(t, err)
	first := capacityBlock(1)
	require.NoError(t, store.StoreBlock(first))
	sizes, err := store.BlockFileSizes()
	require.NoError(t, err)
	var used int64
	for _, n := range sizes {
		used += n
	}
	store.SetCapacity(used, 0)
	err = store.StoreBlock(capacityBlock(2))
	require.ErrorIs(t, err, ErrOperationalCapacity)
	again, err := store.BlockFileSizes()
	require.NoError(t, err)
	require.Equal(t, sizes, again)
	raw, err := os.ReadFile(filepath.Join(dir, first.HexHash()))
	require.NoError(t, err)
	require.NotEmpty(t, raw)
}

func TestMinFreeRejectsWithoutReplacing(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStorage(&StorageConfig{DataDir: dir, MinFreeBytes: 1 << 62})
	require.NoError(t, err)
	err = store.StoreBlock(capacityBlock(3))
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrOperationalCapacity))
	sizes, err := store.BlockFileSizes()
	require.NoError(t, err)
	require.Empty(t, sizes)
}
