package chain

import (
	"bytes"
	"encoding/hex"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/stretchr/testify/require"
)

func TestSignatureIsNetworkBoundAndReplayed(t *testing.T) {
	store := tempStore(t)
	node := newTestChain(t, testConsensusConfig(), store)
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(node.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)

	genesis := node.GetGenesisBlock()
	funded := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "", consensus.DevNetInitialSubsidy)
	funded.Transactions[0].Outputs[0].ScriptPubKey = script
	funded.Transactions[0].Hash = funded.Transactions[0].CalculateHash()
	funded.Header.MerkleRoot = funded.CalculateMerkleRoot()
	mineTestBlock(funded, 1)
	require.NoError(t, node.AddBlock(funded))

	const fee = uint64(1000)
	spend := signedSpend(t, keys, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	parent := node.GetBestBlock()
	next := difficultyAfter(t, node, parent)
	honest := blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, spend)
	require.NoError(t, node.AddBlock(honest))

	restarted, err := NewChain(DefaultChainConfig(), testConsensusConfig(), store)
	require.NoError(t, err)
	require.Equal(t, node.GetHeight(), restarted.GetHeight())
	require.Equal(t, node.GetTipHash(), restarted.GetTipHash())
	total, err := restarted.TotalValue()
	require.NoError(t, err)
	require.Equal(t, consensus.DevNetGenesisAllocation+2*consensus.DevNetInitialSubsidy, total)

	// Header and structure can pass while the signature is for another network.
	// AddBlock must still reject it. ValidateBlock is not full acceptance.
	foreign := crypto_utils.NewCryptoTestUtils(t)
	foreign.SetNetworkID(bytes.Repeat([]byte{0xB2}, 32))
	wrong := signedSpend(t, foreign, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	// The funding output is already spent on the canonical chain. Use a sibling of the spend block.
	sibling := blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(2*time.Second), consensus.DevNetInitialSubsidy+fee, wrong)
	require.NoError(t, node.GetConsensus().ValidateBlock(sibling, parent))
	err = node.AddBlock(sibling)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid signature")
	require.Equal(t, uint64(2), node.GetHeight())

	broken := signedSpend(t, keys, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	broken.Inputs[0].ScriptSig[80] ^= 0x01
	broken.Hash = broken.CalculateHash()
	mutated := blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(3*time.Second), consensus.DevNetInitialSubsidy+fee, broken)
	err = node.AddBlock(mutated)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid signature")
}

func TestSpendRevalidatedAfterReorg(t *testing.T) {
	store := tempStore(t)
	node := newTestChain(t, testConsensusConfig(), store)
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(node.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)

	genesis := node.GetGenesisBlock()
	funded := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "light-fund", consensus.DevNetInitialSubsidy)
	funded.Transactions[0].Outputs[0].ScriptPubKey = append([]byte(nil), script...)
	funded.Transactions[0].Hash = funded.Transactions[0].CalculateHash()
	funded.Header.MerkleRoot = funded.CalculateMerkleRoot()
	mineTestBlock(funded, 1)
	require.NoError(t, node.AddBlock(funded))

	const fee = uint64(1000)
	lightSpend := signedSpend(t, keys, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	lightDiff := difficultyAfter(t, node, funded)
	require.Equal(t, uint64(1), lightDiff)
	light := blockWithSpend(t, funded, 2, lightDiff, funded.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, lightSpend)
	require.NoError(t, node.AddBlock(light))
	require.Equal(t, uint64(2), node.GetHeight())
	lightTip := append([]byte(nil), node.GetTipHash()...)

	heavyFund := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "heavy-fund", consensus.DevNetInitialSubsidy)
	heavyFund.Transactions[0].Outputs[0].ScriptPubKey = append([]byte(nil), script...)
	// Same recipient and value as the light coinbase. A different declared fee
	// makes a different identifier, so the light outpoint is absent after the reorg.
	heavyFund.Transactions[0].Fee = 1
	heavyFund.Transactions[0].Hash = heavyFund.Transactions[0].CalculateHash()
	require.NotEqual(t, funded.Transactions[0].Hash, heavyFund.Transactions[0].Hash)
	heavyFund.Header.MerkleRoot = heavyFund.CalculateMerkleRoot()
	mineTestBlock(heavyFund, 1)
	require.NoError(t, node.AddBlock(heavyFund))
	require.Equal(t, lightTip, node.GetTipHash())

	heavyDiff := difficultyAfter(t, node, heavyFund)
	require.Equal(t, uint64(3), heavyDiff)
	heavy := minedValueBlock(heavyFund, 2, heavyDiff, heavyFund.Header.Timestamp.Add(time.Second), "heavy-2", consensus.DevNetInitialSubsidy)
	require.NoError(t, node.AddBlock(heavy))
	require.Equal(t, heavy.CalculateHash(), node.GetTipHash())
	require.Equal(t, int64(12), node.ChainWork(node.GetTipHash()).Int64())

	// The light spend was valid on the old canonical branch. The heavy branch
	// does not contain its input, so replaying it must fail closed.
	replayDiff := difficultyAfter(t, node, heavy)
	replay := blockWithSpend(t, heavy, 3, replayDiff, heavy.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, lightSpend)
	err = node.AddBlock(replay)
	require.Error(t, err)
	require.Contains(t, err.Error(), "UTXO not found")
	require.Equal(t, heavy.CalculateHash(), node.GetTipHash())

	fresh := signedSpend(t, keys, alice, heavyFund.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	broken := signedSpend(t, keys, alice, heavyFund.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	broken.Inputs[0].ScriptSig[80] ^= 0x01
	broken.Hash = broken.CalculateHash()
	rejected := blockWithSpend(t, heavy, 3, replayDiff, heavy.Header.Timestamp.Add(2*time.Second), consensus.DevNetInitialSubsidy+fee, broken)
	err = node.AddBlock(rejected)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid signature")
	require.Equal(t, heavy.CalculateHash(), node.GetTipHash())

	accepted := blockWithSpend(t, heavy, 3, replayDiff, heavy.Header.Timestamp.Add(3*time.Second), consensus.DevNetInitialSubsidy+fee, fresh)
	require.NoError(t, node.AddBlock(accepted))
	require.Equal(t, accepted.CalculateHash(), node.GetTipHash())
	require.Equal(t, consensus.DevNetInitialSubsidy-fee, node.UTXOSet.GetBalance(alice.Address))
	require.Equal(t, consensus.DevNetGenesisAllocation+3*consensus.DevNetInitialSubsidy, mustTotal(t, node))
}

func signedSpend(t *testing.T, keys *crypto_utils.CryptoTestUtils, alice *crypto_utils.TestKeyPair, prev []byte, script []byte, value, fee uint64) *block.Transaction {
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

func blockWithSpend(t *testing.T, parent *block.Block, height, difficulty uint64, when time.Time, coinbase uint64, spend *block.Transaction) *block.Block {
	t.Helper()
	b := coinbaseBlockAt(parent, height, difficulty, when, coinbase, "miner-auth")
	b.Transactions = append([]*block.Transaction{b.Transactions[0]}, spend)
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	mineTestBlock(b, b.Header.Difficulty)
	return b
}
