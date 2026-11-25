package sync

import (
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestChainAdapterRejectsExcessiveCoinbase(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 2
	cfg.TargetBlockTime = 10 * time.Second
	cfg.DifficultyAdjustmentFactor = 4
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	node, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	adapter := NewChainAdapter(node)
	parent := node.GetBestBlock()
	tx := &block.Transaction{
		Version: 1, LockTime: 1, Inputs: []*block.TxInput{},
		Outputs: []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy + 1, ScriptPubKey: []byte("sync-bad")}},
	}
	tx.Hash = tx.CalculateHash()
	bad := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: parent.CalculateHash(),
			Timestamp: parent.Header.Timestamp.Add(40 * time.Second), Difficulty: 1, Height: 1,
		},
		Transactions: []*block.Transaction{tx},
	}
	bad.Header.MerkleRoot = bad.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(bad, nil))
	tip := append([]byte(nil), node.GetTipHash()...)
	total, err := node.TotalValue()
	require.NoError(t, err)
	require.Error(t, adapter.AddBlock(bad))
	require.Equal(t, tip, node.GetTipHash())
	again, err := node.TotalValue()
	require.NoError(t, err)
	require.Equal(t, total, again)
	require.Error(t, adapter.AddBlock("not-a-block"))
}
