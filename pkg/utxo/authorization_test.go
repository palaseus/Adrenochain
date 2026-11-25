package utxo

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/stretchr/testify/require"
)

func TestMultiInputAuthorizationIsInputBound(t *testing.T) {
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(crypto_utils.TestNetworkID)
	alice := keys.GenerateTestKeyPair()
	script := mustScript(t, alice.Address)
	set := NewUTXOSet()
	require.NoError(t, set.BindNetwork(crypto_utils.TestNetworkID))
	prevA := bytes.Repeat([]byte{0x11}, 32)
	prevB := bytes.Repeat([]byte{0x22}, 32)
	prevC := bytes.Repeat([]byte{0x33}, 32)
	set.AddUTXO(NewUTXO(prevA, 0, 100_000, script, alice.Address, false, 1))
	set.AddUTXO(NewUTXO(prevB, 1, 100_000, script, alice.Address, false, 1))
	set.AddUTXO(NewUTXO(prevC, 0, 100_000, script, alice.Address, false, 1))

	tx := signedTwo(t, keys, alice, prevA, 0, prevB, 1, script)
	require.NoError(t, set.ValidateTransaction(tx))

	swapped := cloneTx(tx)
	swapped.Inputs[0].ScriptSig, swapped.Inputs[1].ScriptSig = append([]byte(nil), tx.Inputs[1].ScriptSig...), append([]byte(nil), tx.Inputs[0].ScriptSig...)
	swapped.Hash = swapped.CalculateHash()
	err := set.ValidateTransaction(swapped)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid signature")

	substituted := cloneTx(tx)
	substituted.Inputs[0].PrevTxHash = append([]byte(nil), prevC...)
	substituted.Hash = substituted.CalculateHash()
	err = set.ValidateTransaction(substituted)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid signature")

	recipient := cloneTx(tx)
	recipient.Outputs[0].ScriptPubKey = bytes.Repeat([]byte{0x44}, 20)
	recipient.Hash = recipient.CalculateHash()
	require.Error(t, set.ValidateTransaction(recipient))

	amount := cloneTx(tx)
	amount.Outputs[0].Value = 140_000
	amount.Hash = amount.CalculateHash()
	require.Error(t, set.ValidateTransaction(amount))

	fee := cloneTx(tx)
	fee.Fee = tx.Fee + 1
	fee.Hash = fee.CalculateHash()
	require.Error(t, set.ValidateTransaction(fee))

	locked := cloneTx(tx)
	locked.LockTime = 9
	locked.Hash = locked.CalculateHash()
	require.Error(t, set.ValidateTransaction(locked))

	version := cloneTx(tx)
	version.Version = 2
	version.Hash = version.CalculateHash()
	require.Error(t, set.ValidateTransaction(version))

	short := cloneTx(tx)
	short.Inputs[0].ScriptSig = []byte{0x01}
	short.Hash = short.CalculateHash()
	err = set.ValidateTransaction(short)
	require.Error(t, err)
	require.Contains(t, err.Error(), "scriptSig")

	missing := cloneTx(tx)
	missing.Inputs[0].ScriptSig = nil
	missing.Hash = missing.CalculateHash()
	require.Error(t, set.ValidateTransaction(missing))

	badKey := cloneTx(tx)
	badKey.Inputs[0].ScriptSig = bytes.Repeat([]byte{0x04}, 129)
	badKey.Hash = badKey.CalculateHash()
	err = set.ValidateTransaction(badKey)
	require.Error(t, err)
	require.Contains(t, err.Error(), "public key")

	other := NewUTXOSet()
	require.NoError(t, other.BindNetwork(bytes.Repeat([]byte{0xB2}, 32)))
	other.AddUTXO(NewUTXO(prevA, 0, 100_000, script, alice.Address, false, 1))
	other.AddUTXO(NewUTXO(prevB, 1, 100_000, script, alice.Address, false, 1))
	err = other.ValidateTransaction(tx)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid signature")
}

func signedTwo(t *testing.T, keys *crypto_utils.CryptoTestUtils, alice *crypto_utils.TestKeyPair, prevA []byte, indexA uint32, prevB []byte, indexB uint32, script []byte) *block.Transaction {
	t.Helper()
	return keys.CreateSignedTransaction(
		[]*block.TxInput{
			{PrevTxHash: append([]byte(nil), prevA...), PrevTxIndex: indexA, Sequence: 1},
			{PrevTxHash: append([]byte(nil), prevB...), PrevTxIndex: indexB, Sequence: 2},
		},
		[]*block.TxOutput{{Value: 150_000, ScriptPubKey: append([]byte(nil), script...)}},
		map[string]*crypto_utils.TestKeyPair{alice.Address: alice},
		1_000,
	)
}

func cloneTx(tx *block.Transaction) *block.Transaction {
	out := *tx
	out.Inputs = make([]*block.TxInput, len(tx.Inputs))
	for i, input := range tx.Inputs {
		copied := *input
		copied.PrevTxHash = append([]byte(nil), input.PrevTxHash...)
		copied.ScriptSig = append([]byte(nil), input.ScriptSig...)
		out.Inputs[i] = &copied
	}
	out.Outputs = make([]*block.TxOutput, len(tx.Outputs))
	for i, output := range tx.Outputs {
		copied := *output
		copied.ScriptPubKey = append([]byte(nil), output.ScriptPubKey...)
		out.Outputs[i] = &copied
	}
	out.Hash = append([]byte(nil), tx.Hash...)
	return &out
}

func mustScript(t *testing.T, address string) []byte {
	t.Helper()
	script, err := hex.DecodeString(address)
	require.NoError(t, err)
	require.Len(t, script, 20)
	return script
}
