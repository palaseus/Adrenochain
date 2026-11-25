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

func TestAddBlockRejectsInvalidStateTransitions(t *testing.T) {
	node, alice, script, funded := fundedChain(t)
	parent := node.GetBestBlock()
	next := difficultyAfter(t, node, parent)
	const fee = uint64(1000)
	spend := signedSpend(t, cryptoKeys(t, node), alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)

	cases := []struct {
		name string
		bad  func() *block.Block
	}{
		{"invalid signature", func() *block.Block {
			broken := cloneTx(spend)
			broken.Inputs[0].ScriptSig[80] ^= 0x01
			broken.Hash = broken.CalculateHash()
			return blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, broken)
		}},
		{"wrong network", func() *block.Block {
			foreign := crypto_utils.NewCryptoTestUtils(t)
			foreign.SetNetworkID(bytes.Repeat([]byte{0xB2}, 32))
			wrong := signedSpend(t, foreign, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
			return blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, wrong)
		}},
		{"altered recipient", func() *block.Block {
			broken := cloneTx(spend)
			broken.Outputs[0].ScriptPubKey = bytes.Repeat([]byte{0x44}, 20)
			broken.Hash = broken.CalculateHash()
			return blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, broken)
		}},
		{"altered value", func() *block.Block {
			broken := cloneTx(spend)
			broken.Outputs[0].Value--
			broken.Hash = broken.CalculateHash()
			return blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, broken)
		}},
		{"declared fee above actual", func() *block.Block {
			keys := cryptoKeys(t, node)
			over := signedSpend(t, keys, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee+1)
			return blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, over)
		}},
		{"missing input", func() *block.Block {
			keys := cryptoKeys(t, node)
			missing := signedSpend(t, keys, alice, bytes.Repeat([]byte{0x11}, 32), script, consensus.DevNetInitialSubsidy-fee, fee)
			return blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, missing)
		}},
		{"duplicate spend", func() *block.Block {
			first := cloneTx(spend)
			second := signedSpend(t, cryptoKeys(t, node), alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee-1, fee)
			b := blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, first)
			b.Transactions = append(b.Transactions, second)
			b.Header.MerkleRoot = b.CalculateMerkleRoot()
			mineTestBlock(b, b.Header.Difficulty)
			return b
		}},
		{"excessive coinbase", func() *block.Block {
			return coinbaseBlockAt(parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+1, "too-much")
		}},
		{"non-canonical transaction id", func() *block.Block {
			broken := cloneTx(spend)
			broken.Hash[0] ^= 0x01
			return blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, broken)
		}},
		{"incorrect merkle", func() *block.Block {
			b := blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, spend)
			b.Header.MerkleRoot = bytes.Repeat([]byte{0x11}, 32)
			mineTestBlock(b, b.Header.Difficulty)
			return b
		}},
		{"incorrect proof of work", func() *block.Block {
			b := blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, spend)
			for i := 0; i < 64; i++ {
				b.Header.Nonce++
				if !node.GetConsensus().ValidateProofOfWork(b) {
					return b
				}
			}
			t.Fatal("did not find an invalid nonce")
			return nil
		}},
		{"incorrect difficulty", func() *block.Block {
			wrong := next + 1
			if wrong == next {
				wrong = 1
			}
			return blockWithSpend(t, parent, 2, wrong, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, spend)
		}},
		{"version zero", func() *block.Block {
			b := blockWithSpend(t, parent, 2, next, parent.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, spend)
			b.Header.Version = 0
			mineTestBlock(b, b.Header.Difficulty)
			return b
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tip := append([]byte(nil), node.GetTipHash()...)
			height := node.GetHeight()
			total := mustTotal(t, node)
			err := node.AddBlock(tc.bad())
			require.Error(t, err)
			require.Equal(t, tip, node.GetTipHash())
			require.Equal(t, height, node.GetHeight())
			require.Equal(t, total, mustTotal(t, node))
		})
	}
}

func TestDirectLiveMutationFailsClosed(t *testing.T) {
	node, _, _, _ := fundedChain(t)
	tip := mustTotal(t, node)
	over := coinbaseBlockAt(node.GetBestBlock(), node.GetHeight()+1, 1, node.GetBestBlock().Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+1, "direct")
	require.Error(t, node.UTXOSet.ProcessBlock(over))
	require.ErrorContains(t, node.UTXOSet.ApplyBlock(over), "sealed")
	require.Equal(t, tip, mustTotal(t, node))
	require.Equal(t, uint64(1), node.GetHeight())
}

func fundedChain(t *testing.T) (*Chain, *crypto_utils.TestKeyPair, []byte, *block.Block) {
	t.Helper()
	node := newTestChain(t, testConsensusConfig(), tempStore(t))
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(node.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)
	genesis := node.GetGenesisBlock()
	funded := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "fund", consensus.DevNetInitialSubsidy)
	funded.Transactions[0].Outputs[0].ScriptPubKey = append([]byte(nil), script...)
	funded.Transactions[0].Hash = funded.Transactions[0].CalculateHash()
	funded.Header.MerkleRoot = funded.CalculateMerkleRoot()
	mineTestBlock(funded, 1)
	require.NoError(t, node.AddBlock(funded))
	return node, alice, script, funded
}

func cryptoKeys(t *testing.T, node *Chain) *crypto_utils.CryptoTestUtils {
	t.Helper()
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(node.NetworkID())
	return keys
}

func cloneTx(tx *block.Transaction) *block.Transaction {
	raw := *tx
	raw.Inputs = []*block.TxInput{{
		PrevTxHash:  append([]byte(nil), tx.Inputs[0].PrevTxHash...),
		PrevTxIndex: tx.Inputs[0].PrevTxIndex,
		ScriptSig:   append([]byte(nil), tx.Inputs[0].ScriptSig...),
		Sequence:    tx.Inputs[0].Sequence,
	}}
	raw.Outputs = []*block.TxOutput{{
		Value:        tx.Outputs[0].Value,
		ScriptPubKey: append([]byte(nil), tx.Outputs[0].ScriptPubKey...),
	}}
	raw.Hash = append([]byte(nil), tx.Hash...)
	return &raw
}
