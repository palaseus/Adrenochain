package mempool

import (
	"bytes"
	"encoding/hex"
	"sync"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestConcurrentAdmissionAndReconcile(t *testing.T) {
	pool := NewMempool(TestMempoolConfig())
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(2)
		n := byte(i + 1)
		go func() {
			defer group.Done()
			_ = pool.CanonicalCommitted(chain.CanonicalChange{})
		}()
		go func(n byte) {
			defer group.Done()
			tx := &block.Transaction{
				Version: 1,
				Inputs:  []*block.TxInput{{PrevTxHash: bytes.Repeat([]byte{n}, 32), PrevTxIndex: 0}},
				Outputs: []*block.TxOutput{{Value: 1000, ScriptPubKey: bytes.Repeat([]byte{n}, 20)}},
				Fee:     10000,
			}
			tx.Hash = tx.CalculateHash()
			_ = pool.AddTransaction(tx)
		}(n)
	}
	group.Wait()
	require.NotNil(t, pool.TransactionHashes())
}

func TestMempoolReconcilesCanonicalChanges(t *testing.T) {
	node, keys, alice, script, funded := fundedNode(t)
	pool := NewMempool(DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	node.SetCanonicalObserver(pool)
	const fee = uint64(1000)
	parentTx := funded.Transactions[0]
	spend := signSpend(t, keys, alice, parentTx.Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	require.NoError(t, pool.AddTransaction(spend))
	require.Equal(t, 1, pool.GetTransactionCount())

	parent := node.GetBestBlock()
	next, err := node.GetConsensus().ExpectedDifficulty(parent)
	require.NoError(t, err)
	confirming := mineSpendBlock(t, node, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, spend)
	require.NoError(t, node.AddBlock(confirming))
	require.Equal(t, 0, pool.GetTransactionCount(), "confirmation removes the pending transaction")
	require.Nil(t, node.UTXOSet.GetUTXO(parentTx.Hash, 0))

	conflict := signSpend(t, keys, alice, confirming.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	// The confirming coinbase is not yet the spend we want to conflict. Fund a fresh output.
	freshParent := node.GetBestBlock()
	freshDiff, err := node.GetConsensus().ExpectedDifficulty(freshParent)
	require.NoError(t, err)
	fresh := mineCoinbase(t, node, freshParent, freshParent.Header.Height+1, freshDiff, freshParent.Header.Timestamp.Add(40*time.Second), script)
	require.NoError(t, node.AddBlock(fresh))
	keep := signSpend(t, keys, alice, fresh.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	rival := signSpend(t, keys, alice, fresh.Transactions[0].Hash, bytes.Repeat([]byte{0x55}, 20), consensus.DevNetInitialSubsidy-fee, fee)
	require.NoError(t, pool.AddTransaction(keep))
	require.Error(t, pool.AddTransaction(rival), "mempool must reject a conflicting admission")
	tip := node.GetBestBlock()
	diff, err := node.GetConsensus().ExpectedDifficulty(tip)
	require.NoError(t, err)
	won := mineSpendBlock(t, node, tip, tip.Header.Height+1, diff, tip.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, rival)
	require.NoError(t, node.AddBlock(won))
	require.Nil(t, pool.GetTransaction(keep.Hash), "canonical conflict leaves the mempool")
	require.Nil(t, pool.GetTransaction(rival.Hash))
	_ = conflict
}

func TestReorgRecoversEligibleSpendAndDropsConflict(t *testing.T) {
	node, keys, alice, script := newNode(t)
	genesis := node.GetGenesisBlock()
	common := mineCoinbase(t, node, genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), script)
	require.NoError(t, node.AddBlock(common))
	const fee = uint64(1000)
	lightSpend := signSpend(t, keys, alice, common.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	light := mineSpendBlock(t, node, common, 2, 1, common.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, lightSpend)
	require.NoError(t, node.AddBlock(light))

	pool := NewMempool(DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	node.SetCanonicalObserver(pool)

	heavy1 := mineCoinbase(t, node, genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), script)
	heavy1.Transactions[0].Fee = 1
	heavy1.Transactions[0].Hash = heavy1.Transactions[0].CalculateHash()
	heavy1.Header.MerkleRoot = heavy1.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(heavy1, nil))
	require.NoError(t, node.AddBlock(heavy1))
	require.Equal(t, light.CalculateHash(), node.GetTipHash())

	heavyDiff, err := node.GetConsensus().ExpectedDifficulty(heavy1)
	require.NoError(t, err)
	require.Equal(t, uint64(3), heavyDiff)
	heavy2 := mineCoinbase(t, node, heavy1, 2, heavyDiff, heavy1.Header.Timestamp.Add(time.Second), script)
	require.NoError(t, node.AddBlock(heavy2))
	require.Equal(t, heavy2.CalculateHash(), node.GetTipHash())
	require.Nil(t, pool.GetTransaction(lightSpend.Hash), "the light spend's input was replaced")
	require.Nil(t, pool.GetTransaction(heavy1.Transactions[0].Hash), "coinbase is not recovered")

	// A disconnected spend of the common output is eligible on the winning branch
	// only when that output still exists. Rebuild a chain where the winning
	// branch does not replace the funded output's identity.
	node, keys, alice, script = newNode(t)
	pool = NewMempool(DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	node.SetCanonicalObserver(pool)
	genesis = node.GetGenesisBlock()
	shared := mineCoinbase(t, node, genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), script)
	require.NoError(t, node.AddBlock(shared))
	eligible := signSpend(t, keys, alice, shared.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	light = mineSpendBlock(t, node, shared, 2, 1, shared.Header.Timestamp.Add(40*time.Second), consensus.DevNetInitialSubsidy, eligible)
	require.NoError(t, node.AddBlock(light))
	require.Nil(t, pool.GetTransaction(eligible.Hash))

	fast := mineCoinbase(t, node, shared, 2, 1, shared.Header.Timestamp.Add(time.Second), bytes.Repeat([]byte{0x77}, 20))
	require.NoError(t, node.AddBlock(fast))
	require.Equal(t, light.CalculateHash(), node.GetTipHash())
	winDiff, err := node.GetConsensus().ExpectedDifficulty(fast)
	require.NoError(t, err)
	winner := mineCoinbase(t, node, fast, 3, winDiff, fast.Header.Timestamp.Add(time.Second), bytes.Repeat([]byte{0x78}, 20))
	require.NoError(t, node.AddBlock(winner))
	require.Equal(t, winner.CalculateHash(), node.GetTipHash())
	require.NotNil(t, pool.GetTransaction(eligible.Hash), "eligible disconnected spend returns to the mempool")
	require.NotNil(t, node.UTXOSet.GetUTXO(shared.Transactions[0].Hash, 0))
}

func TestFailedReorgLeavesMempoolUntouched(t *testing.T) {
	node, keys, alice, script, funded := fundedNode(t)
	pool := NewMempool(DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	node.SetCanonicalObserver(pool)
	const fee = uint64(1000)
	spend := signSpend(t, keys, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	require.NoError(t, pool.AddTransaction(spend))
	node.SetCommitProbe(chain.CommitBeforeStore, func() error { return errStop })
	parent := node.GetBestBlock()
	next, err := node.GetConsensus().ExpectedDifficulty(parent)
	require.NoError(t, err)
	block := mineSpendBlock(t, node, parent, parent.Header.Height+1, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, spend)
	require.Error(t, node.AddBlock(block))
	require.NotNil(t, pool.GetTransaction(spend.Hash))
	require.Equal(t, funded.CalculateHash(), node.GetTipHash())
}

type stopError struct{}

func (stopError) Error() string { return "stop" }

var errStop = stopError{}

func newNode(t *testing.T) (*chain.Chain, *crypto_utils.CryptoTestUtils, *crypto_utils.TestKeyPair, []byte) {
	t.Helper()
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	cfg := testConsensus()
	node, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(node.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)
	return node, keys, alice, script
}

func fundedNode(t *testing.T) (*chain.Chain, *crypto_utils.CryptoTestUtils, *crypto_utils.TestKeyPair, []byte, *block.Block) {
	t.Helper()
	node, keys, alice, script := newNode(t)
	genesis := node.GetGenesisBlock()
	funded := mineCoinbase(t, node, genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), script)
	require.NoError(t, node.AddBlock(funded))
	return node, keys, alice, script, funded
}

func testConsensus() *consensus.ConsensusConfig {
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 2
	cfg.TargetBlockTime = 10 * time.Second
	cfg.DifficultyAdjustmentFactor = 4
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	return cfg
}

func signSpend(t *testing.T, keys *crypto_utils.CryptoTestUtils, alice *crypto_utils.TestKeyPair, prev, script []byte, value, fee uint64) *block.Transaction {
	t.Helper()
	tx := keys.CreateSignedTransaction(
		[]*block.TxInput{{PrevTxHash: append([]byte(nil), prev...), PrevTxIndex: 0, Sequence: 0xffffffff}},
		[]*block.TxOutput{{Value: value, ScriptPubKey: append([]byte(nil), script...)}},
		map[string]*crypto_utils.TestKeyPair{alice.Address: alice},
		fee,
	)
	tx.Hash = tx.CalculateHash()
	return tx
}

func mineCoinbase(t *testing.T, node *chain.Chain, parent *block.Block, height, difficulty uint64, when time.Time, script []byte) *block.Block {
	t.Helper()
	tx := &block.Transaction{
		Version: 1, LockTime: height, Inputs: []*block.TxInput{},
		Outputs: []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: script}},
	}
	tx.Hash = tx.CalculateHash()
	b := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: parent.CalculateHash(), Timestamp: when,
			Difficulty: difficulty, Height: height,
		},
		Transactions: []*block.Transaction{tx},
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(b, nil))
	return b
}

func mineSpendBlock(t *testing.T, node *chain.Chain, parent *block.Block, height, difficulty uint64, when time.Time, coinbase uint64, spend *block.Transaction) *block.Block {
	t.Helper()
	tx := &block.Transaction{
		Version: 1, LockTime: height, Inputs: []*block.TxInput{},
		Outputs: []*block.TxOutput{{Value: coinbase, ScriptPubKey: []byte("miner-pool")}},
	}
	tx.Hash = tx.CalculateHash()
	b := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: parent.CalculateHash(), Timestamp: when,
			Difficulty: difficulty, Height: height,
		},
		Transactions: []*block.Transaction{tx, spend},
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(b, nil))
	return b
}

func TestLifecycleRecordsContextualInvalidation(t *testing.T) {
	node, keys, alice, script, funded := fundedNode(t)
	pool := NewMempool(DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	var events []LifecycleEvent
	pool.SetLifecycleObserver(func(e LifecycleEvent) { events = append(events, e) })
	tx := signSpend(t, keys, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-1000, 1000)
	require.NoError(t, pool.AddTransaction(tx))
	require.Equal(t, "accepted", events[0].State)
	require.NotNil(t, node.UTXOSet.GetUTXO(funded.Transactions[0].Hash, 0))
	// A connected rival spends that input. Its original transaction receives a
	// specific invalidation observation, rather than simply disappearing.
	rival := signSpend(t, keys, alice, funded.Transactions[0].Hash, bytes.Repeat([]byte{0x57}, 20), consensus.DevNetInitialSubsidy-1000, 1000)
	require.NoError(t, pool.CanonicalCommitted(chain.CanonicalChange{Connected: []*block.Transaction{rival}}))
	require.Nil(t, pool.GetTransaction(tx.Hash))
	require.Equal(t, "invalidated_by_conflicting_spend", events[len(events)-1].State)
	for i, e := range events {
		require.Equal(t, uint64(i+1), e.Sequence)
		require.NotEmpty(t, e.Tx)
	}
}
