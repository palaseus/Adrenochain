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

// A miner may finish work after another branch has already won. Storing that
// valid side block is not a confirmation of its ordinary transactions.
func TestMinedSideBlockRetainsEligiblePendingTransaction(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 1000
	node, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(node.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)
	makeBlock := func(parent *block.Block, tag uint64, spend *block.Transaction) *block.Block {
		reward := uint64(1000000)
		if spend != nil {
			reward += spend.Fee
		}
		cb := &block.Transaction{Version: 1, LockTime: parent.Header.Height + 1, Outputs: []*block.TxOutput{{Value: reward, ScriptPubKey: script}}}
		cb.Hash = cb.CalculateHash()
		b := &block.Block{Header: &block.Header{Version: 1, Height: parent.Header.Height + 1, PrevBlockHash: parent.CalculateHash(), Timestamp: parent.Header.Timestamp.Add(time.Duration(tag) * time.Second), Difficulty: 1}, Transactions: []*block.Transaction{cb}}
		if spend != nil {
			b.Transactions = append(b.Transactions, spend)
		}
		b.Header.MerkleRoot = b.CalculateMerkleRoot()
		require.NoError(t, node.GetConsensus().MineBlock(b, nil))
		return b
	}
	common := makeBlock(node.GetBestBlock(), 1, nil)
	require.NoError(t, node.AddBlock(common))
	pool := mempool.NewMempool(mempool.DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	node.SetCanonicalObserver(pool)
	tx := keys.CreateSignedTransaction([]*block.TxInput{{PrevTxHash: common.Transactions[0].Hash, Sequence: 0xffffffff}}, []*block.TxOutput{{Value: 999000, ScriptPubKey: script}}, map[string]*crypto_utils.TestKeyPair{alice.Address: alice}, 1000)
	require.NoError(t, pool.AddTransaction(tx))
	stale := makeBlock(common, 99, tx)
	winner := makeBlock(common, 2, nil)
	require.NoError(t, node.AddBlock(winner))
	winner2 := makeBlock(winner, 3, nil)
	require.NoError(t, node.AddBlock(winner2))
	miner := NewMiner(node, pool, DefaultMinerConfig(), cfg)
	defer miner.Cleanup()
	require.NoError(t, miner.submitMinedBlock(stale))
	require.Equal(t, winner2.CalculateHash(), node.GetTipHash())
	require.NotNil(t, pool.GetTransaction(tx.Hash))

	// Reorganization recovery admits dependent transactions together. The
	// child's input is created by the parent within this candidate block.
	child := keys.CreateSignedTransaction([]*block.TxInput{{PrevTxHash: tx.Hash, Sequence: 0xffffffff}}, []*block.TxOutput{{Value: 998000, ScriptPubKey: script}}, map[string]*crypto_utils.TestKeyPair{alice.Address: alice}, 1000)
	require.NoError(t, pool.CanonicalCommitted(chain.CanonicalChange{Disconnected: []*block.Transaction{tx, child}}))
	require.NotNil(t, pool.GetTransaction(child.Hash))
	before, err := node.TotalValue()
	require.NoError(t, err)
	require.NoError(t, miner.mineNextBlock())
	require.Nil(t, pool.GetTransaction(tx.Hash))
	require.Nil(t, pool.GetTransaction(child.Hash))
	require.EqualValues(t, 998000, node.UTXOSet.GetUTXO(child.Hash, 0).Value)
	require.EqualValues(t, 1002000, node.GetBestBlock().Transactions[0].Outputs[0].Value)
	after, err := node.TotalValue()
	require.NoError(t, err)
	require.EqualValues(t, before+1000000, after)
}
