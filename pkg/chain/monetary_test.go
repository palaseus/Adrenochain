package chain

import (
	"encoding/hex"
	"math"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/stretchr/testify/require"
)

func TestMonetaryPolicyRejectsMismatchedGenesisConfig(t *testing.T) {
	cfg := DefaultChainConfig()
	cfg.GenesisBlockReward = 9
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	_, err = NewChain(cfg, testConsensusConfig(), store)
	require.Error(t, err)
	require.Contains(t, err.Error(), "GenesisBlockReward")
}

func TestNetworkIdentityFollowsMonetaryPolicy(t *testing.T) {
	left := newTestChain(t, testConsensusConfig(), tempStore(t))
	right := newTestChain(t, testConsensusConfig(), tempStore(t))
	require.Equal(t, left.GetGenesisBlock().CalculateHash(), right.GetGenesisBlock().CalculateHash())
	identity, err := consensus.NetworkDigest(consensus.DevNetMonetaryPolicy(), testConsensusConfig())
	require.NoError(t, err)
	require.Equal(t, identity, left.GetGenesisBlock().Header.PrevBlockHash)

	other := consensus.DevNetMonetaryPolicy()
	other.Name = "adrenochain-devnet-monetary-other"
	other.InitialSubsidy = 7
	third := newPolicyChain(t, other)
	require.NotEqual(t, left.GetGenesisBlock().CalculateHash(), third.GetGenesisBlock().CalculateHash())
	otherID, err := consensus.NetworkDigest(other, testConsensusConfig())
	require.NoError(t, err)
	require.Equal(t, otherID, third.GetGenesisBlock().Header.PrevBlockHash)

	slower := testConsensusConfig()
	slower.TargetBlockTime = 30 * time.Second
	slowerID, err := consensus.NetworkDigest(consensus.DevNetMonetaryPolicy(), slower)
	require.NoError(t, err)
	require.NotEqual(t, identity, slowerID)
}

func TestCoinbaseRulesAndSupply(t *testing.T) {
	store := tempStore(t)
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	subsidy := consensus.DevNetInitialSubsidy

	over := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "over", subsidy+1)
	require.Error(t, chain.AddBlock(over))
	require.Equal(t, uint64(0), chain.GetHeight())

	same := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "same", subsidy)
	require.NoError(t, chain.AddBlock(same))
	again := minedValueBlock(same, 2, difficultyAfter(t, chain, same), same.Header.Timestamp.Add(time.Second), "same", subsidy)
	require.NoError(t, chain.AddBlock(again))
	require.NotEqual(t, same.Transactions[0].Hash, again.Transactions[0].Hash)
	require.NotNil(t, chain.UTXOSet.GetUTXO(same.Transactions[0].Hash, 0))
	require.NotNil(t, chain.UTXOSet.GetUTXO(again.Transactions[0].Hash, 0))

	want := consensus.DevNetGenesisAllocation + 2*subsidy
	total, err := chain.TotalValue()
	require.NoError(t, err)
	require.Equal(t, want, total)

	restart, err := NewChain(DefaultChainConfig(), testConsensusConfig(), store)
	require.NoError(t, err)
	restored, err := restart.TotalValue()
	require.NoError(t, err)
	require.Equal(t, want, restored)
	require.Equal(t, chain.GetTipHash(), restart.GetTipHash())

	require.Equal(t, want, issuedCoinbase(t, chain))

	badTime := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "lock", subsidy)
	badTime.Transactions[0].LockTime = 0
	badTime.Transactions[0].Hash = badTime.Transactions[0].CalculateHash()
	badTime.Header.MerkleRoot = badTime.CalculateMerkleRoot()
	mineTestBlock(badTime, 1)
	err = chain.AddBlock(badTime)
	require.Error(t, err)
	require.Contains(t, err.Error(), "coinbase lock time")

	multi := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "multi", subsidy)
	extra := &block.Transaction{
		Version: 1,
		Inputs:  []*block.TxInput{},
		Outputs: []*block.TxOutput{{Value: 1, ScriptPubKey: []byte("x")}},
	}
	extra.Hash = extra.CalculateHash()
	multi.Transactions = append(multi.Transactions, extra)
	multi.Header.MerkleRoot = multi.CalculateMerkleRoot()
	mineTestBlock(multi, 1)
	err = chain.AddBlock(multi)
	require.Error(t, err)
	require.Contains(t, err.Error(), "multiple coinbase")
	require.Equal(t, uint64(2), chain.GetHeight())
}

func TestForgedFeeDoesNotIncreaseCoinbase(t *testing.T) {
	chain := newTestChain(t, testConsensusConfig(), tempStore(t))
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(chain.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)
	genesis := chain.GetGenesisBlock()
	funded := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "", consensus.DevNetInitialSubsidy)
	funded.Transactions[0].Outputs[0].ScriptPubKey = script
	funded.Transactions[0].Hash = funded.Transactions[0].CalculateHash()
	funded.Header.MerkleRoot = funded.CalculateMerkleRoot()
	mineTestBlock(funded, 1)
	require.NoError(t, chain.AddBlock(funded))

	const actualFee = uint64(1000)
	spend := keys.CreateSignedTransaction(
		[]*block.TxInput{{
			PrevTxHash:  funded.Transactions[0].Hash,
			PrevTxIndex: 0,
			Sequence:    0xffffffff,
		}},
		[]*block.TxOutput{{
			Value:        consensus.DevNetInitialSubsidy - actualFee,
			ScriptPubKey: script,
		}},
		map[string]*crypto_utils.TestKeyPair{alice.Address: alice},
		actualFee,
	)
	spend.Hash = spend.CalculateHash()
	parent := chain.GetBestBlock()
	nextDiff := difficultyAfter(t, chain, parent)
	honest := coinbaseBlockAt(parent, 2, nextDiff, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+actualFee, "miner")
	honest.Transactions = append([]*block.Transaction{honest.Transactions[0]}, spend)
	honest.Header.MerkleRoot = honest.CalculateMerkleRoot()
	mineTestBlock(honest, honest.Header.Difficulty)
	require.NoError(t, chain.AddBlock(honest))
	total, err := chain.TotalValue()
	require.NoError(t, err)
	require.Equal(t, consensus.DevNetGenesisAllocation+2*consensus.DevNetInitialSubsidy, total)

	// The coinbase cap uses the input-output difference. A larger declared Fee
	// does not raise it, and the block is rejected before that field is consulted.
	overClaim := coinbaseBlockAt(parent, 2, nextDiff, parent.Header.Timestamp.Add(2*time.Second), consensus.DevNetInitialSubsidy+actualFee+1, "over-claim")
	overClaim.Transactions = append([]*block.Transaction{overClaim.Transactions[0]}, spend)
	overClaim.Header.MerkleRoot = overClaim.CalculateMerkleRoot()
	mineTestBlock(overClaim, overClaim.Header.Difficulty)
	err = chain.AddBlock(overClaim)
	require.Error(t, err)
	require.Contains(t, err.Error(), "exceed authorized subsidy")

	// Sign the inflated declaration so authorization matches the field.
	// The field is still not the fee: outputs leave only actualFee unspent.
	forged := keys.CreateSignedTransaction(
		[]*block.TxInput{{
			PrevTxHash:  funded.Transactions[0].Hash,
			PrevTxIndex: 0,
			Sequence:    0xffffffff,
		}},
		[]*block.TxOutput{{
			Value:        consensus.DevNetInitialSubsidy - actualFee,
			ScriptPubKey: script,
		}},
		map[string]*crypto_utils.TestKeyPair{alice.Address: alice},
		actualFee+50_000,
	)
	forged.Hash = forged.CalculateHash()
	capped := coinbaseBlockAt(parent, 2, nextDiff, parent.Header.Timestamp.Add(3*time.Second), consensus.DevNetInitialSubsidy+actualFee, "capped")
	capped.Transactions = append([]*block.Transaction{capped.Transactions[0]}, forged)
	capped.Header.MerkleRoot = capped.CalculateMerkleRoot()
	mineTestBlock(capped, capped.Header.Difficulty)
	err = chain.AddBlock(capped)
	require.Error(t, err)
	require.Contains(t, err.Error(), "actual fee")
	require.Equal(t, uint64(2), chain.GetHeight())
	require.Equal(t, total, mustTotal(t, chain))
}

func TestUnclaimedSubsidyIsNotCreated(t *testing.T) {
	chain := newTestChain(t, testConsensusConfig(), tempStore(t))
	genesis := chain.GetGenesisBlock()
	subsidy := consensus.DevNetInitialSubsidy
	under := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "under", subsidy-1)
	require.NoError(t, chain.AddBlock(under))
	issued := issuedCoinbase(t, chain)
	unspent := mustTotal(t, chain)
	require.Equal(t, consensus.DevNetGenesisAllocation+subsidy-1, issued)
	require.Equal(t, issued, unspent)
}

func TestGenesisAllocationMustBeExact(t *testing.T) {
	chain := newTestChain(t, testConsensusConfig(), tempStore(t))
	short := &block.Transaction{
		Version:  1,
		LockTime: 0,
		Inputs:   []*block.TxInput{},
		Outputs:  []*block.TxOutput{{Value: consensus.DevNetGenesisAllocation - 1, ScriptPubKey: []byte("genesis")}},
	}
	short.Hash = short.CalculateHash()
	bad := &block.Block{
		Header:       &block.Header{Version: 1, Height: 0, Difficulty: 1, Timestamp: time.Unix(1, 0)},
		Transactions: []*block.Transaction{short},
	}
	err := chain.checkEconomy(utxo.NewUTXOSet(), bad)
	require.Error(t, err)
	require.Contains(t, err.Error(), "genesis allocation")
}

func TestCoinbaseOutputAccumulationOverflow(t *testing.T) {
	chain := newTestChain(t, testConsensusConfig(), tempStore(t))
	genesis := chain.GetGenesisBlock()
	tx := &block.Transaction{
		Version:  1,
		LockTime: 1,
		Inputs:   []*block.TxInput{},
		Outputs: []*block.TxOutput{
			{Value: math.MaxUint64, ScriptPubKey: []byte("a")},
			{Value: 1, ScriptPubKey: []byte("b")},
		},
	}
	tx.Hash = tx.CalculateHash()
	b := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: genesis.CalculateHash(),
			Timestamp:     genesis.Header.Timestamp.Add(time.Second),
			Difficulty:    1,
			Height:        1,
		},
		Transactions: []*block.Transaction{tx},
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	mineTestBlock(b, 1)
	err := chain.AddBlock(b)
	require.Error(t, err)
	require.Contains(t, err.Error(), "coinbase output accumulation overflow")
	require.Equal(t, uint64(0), chain.GetHeight())
}

func TestFeeAccumulationOverflow(t *testing.T) {
	chain := newTestChain(t, testConsensusConfig(), tempStore(t))
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(chain.NetworkID())
	parent := chain.GetBestBlock()
	var spends []*block.Transaction
	half := uint64(math.MaxUint64 / 2)
	for i := 0; i < 3; i++ {
		holder := keys.GenerateTestKeyPair()
		script, err := hex.DecodeString(holder.Address)
		require.NoError(t, err)
		txHash := make([]byte, 32)
		txHash[0] = byte(i + 1)
		chain.UTXOSet.AddUTXOSafe(&utxo.UTXO{
			TxHash:       txHash,
			TxIndex:      0,
			Value:        math.MaxUint64,
			ScriptPubKey: script,
			Address:      holder.Address,
			Height:       1,
		})
		spends = append(spends, keys.CreateSignedTransaction(
			[]*block.TxInput{{PrevTxHash: txHash, PrevTxIndex: 0, Sequence: 0xffffffff}},
			[]*block.TxOutput{{Value: math.MaxUint64 - half, ScriptPubKey: script}},
			map[string]*crypto_utils.TestKeyPair{holder.Address: holder},
			half,
		))
		spends[len(spends)-1].Hash = spends[len(spends)-1].CalculateHash()
	}
	block := coinbaseBlock(parent, 1, consensus.DevNetInitialSubsidy, "overflow")
	block.Transactions = append(block.Transactions, spends...)
	block.Header.MerkleRoot = block.CalculateMerkleRoot()
	mineTestBlock(block, 1)
	err := chain.AddBlock(block)
	require.Error(t, err)
	require.Contains(t, err.Error(), "fee accumulation overflow")
}

func TestZeroSubsidyBlock(t *testing.T) {
	policy := consensus.DevNetMonetaryPolicy()
	policy.Name = "adrenochain-devnet-zero-subsidy"
	policy.InitialSubsidy = 1
	policy.HalvingInterval = 1
	chain := newPolicyChain(t, policy)
	genesis := chain.GetGenesisBlock()
	first := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "era0", 1)
	require.NoError(t, chain.AddBlock(first))
	nextDiff := difficultyAfter(t, chain, first)
	zero := minedValueBlock(first, 2, nextDiff, first.Header.Timestamp.Add(time.Second), "era1", 0)
	require.NoError(t, chain.AddBlock(zero))
	over := minedValueBlock(first, 2, nextDiff, first.Header.Timestamp.Add(2*time.Second), "era1-over", 1)
	require.Error(t, chain.AddBlock(over))
	require.Equal(t, uint64(2), chain.GetHeight())
}

func TestHeavyBranchCannotInflate(t *testing.T) {
	chain := newTestChain(t, testConsensusConfig(), tempStore(t))
	genesis := chain.GetGenesisBlock()
	subsidy := consensus.DevNetInitialSubsidy
	light := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "light", subsidy)
	require.NoError(t, chain.AddBlock(light))

	fast := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "fast", subsidy)
	require.NoError(t, chain.AddBlock(fast))
	require.Equal(t, light.CalculateHash(), chain.GetTipHash())

	nextDiff := difficultyAfter(t, chain, fast)
	require.Greater(t, nextDiff, uint64(1))
	heavy := minedValueBlock(fast, 2, nextDiff, fast.Header.Timestamp.Add(time.Second), "heavy", subsidy+1)
	err := chain.AddBlock(heavy)
	require.Error(t, err)
	require.Contains(t, err.Error(), "exceed authorized subsidy")
	require.Equal(t, light.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(0), scriptBalance(chain, "heavy"))
	require.Equal(t, subsidy, scriptBalance(chain, "light"))
	require.Equal(t, consensus.DevNetGenesisAllocation+subsidy, mustTotal(t, chain))
}

func difficultyAfter(t *testing.T, chain *Chain, parent *block.Block) uint64 {
	t.Helper()
	difficulty, err := chain.GetConsensus().ExpectedDifficulty(parent)
	require.NoError(t, err)
	return difficulty
}

func issuedCoinbase(t *testing.T, chain *Chain) uint64 {
	t.Helper()
	var total uint64
	for height := uint64(0); height <= chain.GetHeight(); height++ {
		current := chain.GetBlockByHeight(height)
		require.NotNil(t, current)
		require.NotEmpty(t, current.Transactions)
		paid, err := outputSum(current.Transactions[0])
		require.NoError(t, err)
		total, err = consensus.AddUint64(total, paid)
		require.NoError(t, err)
	}
	return total
}

func mustTotal(t *testing.T, chain *Chain) uint64 {
	t.Helper()
	total, err := chain.TotalValue()
	require.NoError(t, err)
	return total
}

func tempStore(t *testing.T) *storage.Storage {
	t.Helper()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	return store
}

func newPolicyChain(t *testing.T, policy consensus.MonetaryPolicy) *Chain {
	t.Helper()
	cfg := DefaultChainConfig()
	cfg.MonetaryPolicy = policy
	cfg.GenesisBlockReward = policy.GenesisAllocation
	chain, err := NewChain(cfg, testConsensusConfig(), tempStore(t))
	require.NoError(t, err)
	return chain
}

func minedValueBlock(parent *block.Block, height, difficulty uint64, when time.Time, script string, value uint64) *block.Block {
	if script == "" {
		script = "cb"
	}
	return coinbaseBlockAt(parent, height, difficulty, when, value, script)
}

func coinbaseBlock(parent *block.Block, height, value uint64, script string) *block.Block {
	return coinbaseBlockAt(parent, height, 1, parent.Header.Timestamp.Add(time.Second), value, script)
}

func coinbaseBlockAt(parent *block.Block, height, difficulty uint64, when time.Time, value uint64, script string) *block.Block {
	tx := &block.Transaction{
		Version:  1,
		LockTime: height,
		Inputs:   []*block.TxInput{},
		Outputs: []*block.TxOutput{{
			Value:        value,
			ScriptPubKey: []byte(script),
		}},
	}
	tx.Hash = tx.CalculateHash()
	b := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: parent.CalculateHash(),
			Timestamp:     when,
			Difficulty:    difficulty,
			Height:        height,
		},
		Transactions: []*block.Transaction{tx},
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	mineTestBlock(b, difficulty)
	return b
}
