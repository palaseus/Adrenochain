package miner

import (
	"encoding/hex"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestMinedBlockWithBadAuthorizationDoesNotMoveTheTip(t *testing.T) {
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
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(node.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)
	genesis := node.GetBestBlock()
	tx := &block.Transaction{
		Version: 1, LockTime: 1, Inputs: []*block.TxInput{},
		Outputs: []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: script}},
	}
	tx.Hash = tx.CalculateHash()
	funded := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: genesis.CalculateHash(),
			Timestamp: genesis.Header.Timestamp.Add(40 * time.Second), Difficulty: 1, Height: 1,
		},
		Transactions: []*block.Transaction{tx},
	}
	funded.Header.MerkleRoot = funded.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(funded, nil))
	require.NoError(t, node.AddBlock(funded))

	spend := keys.CreateSignedTransaction(
		[]*block.TxInput{{PrevTxHash: tx.Hash, PrevTxIndex: 0, Sequence: 0xffffffff}},
		[]*block.TxOutput{{Value: consensus.DevNetInitialSubsidy - 1000, ScriptPubKey: script}},
		map[string]*crypto_utils.TestKeyPair{alice.Address: alice},
		1000,
	)
	spend.Inputs[0].ScriptSig[80] ^= 0x01
	spend.Hash = spend.CalculateHash()
	pool := mempool.NewMempool(mempool.TestMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	require.NoError(t, pool.AddTransaction(spend))

	worker := NewMiner(node, pool, DefaultMinerConfig(), cfg)
	t.Cleanup(worker.Cleanup)
	tip := append([]byte(nil), node.GetTipHash()...)
	total, err := node.TotalValue()
	require.NoError(t, err)
	err = worker.mineNextBlock()
	require.Error(t, err)
	require.Equal(t, tip, node.GetTipHash())
	again, err := node.TotalValue()
	require.NoError(t, err)
	require.Equal(t, total, again)
	require.NotNil(t, pool.GetTransaction(spend.Hash))
}
