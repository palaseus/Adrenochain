package chain

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestCopiedDataDirRestoresCanonicalState(t *testing.T) {
	dir := t.TempDir()
	cfg := testConsensusConfig()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	node, err := NewChain(DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	parent := node.GetBestBlock()
	tx := &block.Transaction{
		Version:  1,
		LockTime: 1,
		Outputs:  []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: []byte("restore")}},
	}
	tx.Hash = tx.CalculateHash()
	next := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: parent.CalculateHash(),
			Timestamp:     parent.Header.Timestamp.Add(40 * time.Second),
			Difficulty:    1,
			Height:        1,
		},
		Transactions: []*block.Transaction{tx},
	}
	next.Header.MerkleRoot = next.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(next, nil))
	require.NoError(t, node.AddBlock(next))
	before, digest, err := node.DiagnosticView()
	require.NoError(t, err)
	require.Equal(t, uint64(1), before.Height)
	require.NoError(t, store.Close())

	restoredDir := t.TempDir()
	copyDataFiles(t, dir, restoredDir)
	restoredStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: restoredDir})
	require.NoError(t, err)
	t.Cleanup(func() { restoredStore.Close() })
	restored, err := NewChain(DefaultChainConfig(), cfg, restoredStore)
	require.NoError(t, err)
	after, again, err := restored.DiagnosticView()
	require.NoError(t, err)
	require.Equal(t, digest, again)
	require.Equal(t, before.Height, after.Height)
	require.Equal(t, before.Outstanding, after.Outstanding)
	require.Equal(t, before.CoinbasePaid, after.CoinbasePaid)
	require.Equal(t, before.NetworkID, after.NetworkID)
	require.Equal(t, before.Tip, after.Tip)
	total, err := restored.TotalValue()
	require.NoError(t, err)
	require.Equal(t, after.Outstanding, total)
}

func TestIncompatibleAndIncompleteBackupsDoNotRewriteHistory(t *testing.T) {
	dir := t.TempDir()
	cfg := testConsensusConfig()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	node, err := NewChain(DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	parent := node.GetBestBlock()
	tx := &block.Transaction{
		Version:  1,
		LockTime: 1,
		Outputs:  []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: []byte("keep")}},
	}
	tx.Hash = tx.CalculateHash()
	next := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: parent.CalculateHash(),
			Timestamp: parent.Header.Timestamp.Add(40 * time.Second), Difficulty: 1, Height: 1,
		},
		Transactions: []*block.Transaction{tx},
	}
	next.Header.MerkleRoot = next.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(next, nil))
	require.NoError(t, node.AddBlock(next))
	tipName := next.HexHash()
	require.NoError(t, store.Close())
	original := snapshotData(t, dir)

	wrongDir := t.TempDir()
	copyDataFiles(t, dir, wrongDir)
	wrongStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: wrongDir})
	require.NoError(t, err)
	_, err = NewChain(DefaultChainConfig(), consensus.DefaultConsensusConfig(), wrongStore)
	require.Error(t, err)
	require.Contains(t, err.Error(), "stored genesis does not commit")
	wrongStore.Close()
	require.Equal(t, snapshotData(t, wrongDir), snapshotData(t, dir))

	missingTip := t.TempDir()
	copyDataFiles(t, dir, missingTip)
	require.NoError(t, os.Remove(filepath.Join(missingTip, tipName)))
	beforeMissing := snapshotData(t, missingTip)
	missingStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: missingTip})
	require.NoError(t, err)
	_, err = NewChain(DefaultChainConfig(), cfg, missingStore)
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to restore block")
	missingStore.Close()
	require.Equal(t, beforeMissing, snapshotData(t, missingTip))

	noState := t.TempDir()
	copyDataFiles(t, dir, noState)
	require.NoError(t, os.Remove(filepath.Join(noState, "chainstate")))
	beforeNoState := snapshotData(t, noState)
	noStateStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: noState})
	require.NoError(t, err)
	_, err = NewChain(DefaultChainConfig(), cfg, noStateStore)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no chain tip")
	noStateStore.Close()
	require.Equal(t, beforeNoState, snapshotData(t, noState))
	_, statErr := os.Stat(filepath.Join(noState, "chainstate"))
	require.True(t, os.IsNotExist(statErr))

	corrupt := t.TempDir()
	copyDataFiles(t, dir, corrupt)
	require.NoError(t, os.WriteFile(filepath.Join(corrupt, "chainstate"), []byte("{"), 0o600))
	corruptStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: corrupt})
	require.NoError(t, err)
	_, err = NewChain(DefaultChainConfig(), cfg, corruptStore)
	require.Error(t, err)
	corruptStore.Close()
	body, err := os.ReadFile(filepath.Join(corrupt, "chainstate"))
	require.NoError(t, err)
	require.Equal(t, "{", string(body))
	require.NotEmpty(t, original[tipName])
}

func copyDataFiles(t *testing.T, src, dst string) {
	t.Helper()
	entries, err := os.ReadDir(src)
	require.NoError(t, err)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		body, err := os.ReadFile(filepath.Join(src, entry.Name()))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dst, entry.Name()), body, 0o600))
	}
}

func snapshotData(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	out := make(map[string][]byte, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		require.NoError(t, err)
		out[entry.Name()] = append([]byte(nil), body...)
	}
	return out
}

func TestConfiguredGenesisCommitment(t *testing.T) {
	cfg, cc := DefaultChainConfig(), testConsensusConfig()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	node, err := NewChain(cfg, cc, store)
	require.NoError(t, err)
	expected := node.expectedGenesisBlock()
	require.NoError(t, node.recheckStoredBlock(0, expected))
	reopened, err := NewChain(cfg, cc, store)
	require.NoError(t, err)
	require.Equal(t, expected.CalculateHash(), reopened.GetGenesisBlock().CalculateHash())

	cases := []struct {
		name   string
		change func(*block.Block)
	}{
		{"header", func(b *block.Block) { b.Header.Timestamp = b.Header.Timestamp.Add(time.Second) }},
		{"difficulty", func(b *block.Block) { b.Header.Difficulty++ }},
		{"allocation", func(b *block.Block) { b.Transactions[0].Outputs[0].Value++ }},
		{"recipient", func(b *block.Block) { b.Transactions[0].Outputs[0].ScriptPubKey = []byte("other-lock") }},
		{"transaction", func(b *block.Block) { b.Transactions[0].LockTime++ }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := node.expectedGenesisBlock()
			tc.change(b)
			b.Transactions[0].Hash = b.Transactions[0].CalculateHash()
			b.Header.MerkleRoot = b.CalculateMerkleRoot()
			require.Equal(t, node.NetworkID(), b.Header.PrevBlockHash)
			require.ErrorContains(t, node.recheckStoredBlock(0, b), "configured genesis")
		})
	}
}
