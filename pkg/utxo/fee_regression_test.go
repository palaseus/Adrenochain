package utxo

import (
	"bytes"
	"math"
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/stretchr/testify/require"
)

func TestFeeRejectsInvalidStructureAndAmounts(t *testing.T) {
	cases := []struct {
		name               string
		inputs             []uint64
		duplicate, missing bool
		outputs            []uint64
		want               uint64
		failure            string
	}{
		{name: "duplicate", inputs: []uint64{10000}, duplicate: true, outputs: []uint64{9000}, failure: "duplicate input"},
		{name: "missing", inputs: []uint64{10000}, missing: true, outputs: []uint64{9000}, failure: "not found"},
		{name: "multiple valid", inputs: []uint64{10000, 20000}, outputs: []uint64{29000}, want: 1000},
		{name: "input overflow", inputs: []uint64{math.MaxUint64, 1}, outputs: []uint64{9000}, failure: "overflow"},
		{name: "output overflow", inputs: []uint64{math.MaxUint64}, outputs: []uint64{math.MaxUint64, 1}, failure: "overflow"},
		{name: "output exceeds input", inputs: []uint64{10000}, outputs: []uint64{10001}, failure: "exceeds"},
		{name: "no outputs", inputs: []uint64{10000}, failure: "no outputs"},
		{name: "valid", inputs: []uint64{10000}, outputs: []uint64{9000}, want: 1000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set := NewUTXOSet()
			tx := &block.Transaction{Version: 1}
			for i, value := range tc.inputs {
				hash := bytes.Repeat([]byte{byte(i + 1)}, 32)
				// Separate addresses keep balance accounting from obscuring input sum overflow.
				set.AddUTXO(NewUTXO(hash, 0, value, []byte{1}, string(rune(i+1)), false, 0))
				tx.Inputs = append(tx.Inputs, &block.TxInput{PrevTxHash: hash, ScriptSig: []byte{1}, Sequence: 1})
			}
			if tc.duplicate {
				tx.Inputs = append(tx.Inputs, tx.Inputs[0])
			}
			if tc.missing {
				tx.Inputs[0].PrevTxHash = bytes.Repeat([]byte{99}, 32)
			}
			for _, v := range tc.outputs {
				tx.Outputs = append(tx.Outputs, &block.TxOutput{Value: v, ScriptPubKey: []byte{1}})
			}
			fee, err := set.CalculateFee(tx)
			if tc.failure != "" {
				require.ErrorContains(t, err, tc.failure)
				require.Zero(t, fee)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.want, fee)
			}
		})
	}
}

func TestFeeAgreesWithContextualValidation(t *testing.T) {
	ctu := crypto_utils.NewCryptoTestUtils(t)
	alice := ctu.GenerateTestKeyPair()
	set := NewUTXOSet()
	require.NoError(t, set.BindNetwork(crypto_utils.TestNetworkID))
	funding := createTestUTXO("fee-agreement", 0, 10000, alice, false, 0)
	set.AddUTXO(funding)
	tx := ctu.CreateSignedTransaction([]*block.TxInput{{PrevTxHash: funding.TxHash, Sequence: 0xffffffff}}, []*block.TxOutput{{Value: 9000, ScriptPubKey: funding.ScriptPubKey}}, map[string]*crypto_utils.TestKeyPair{alice.Address: alice}, 1000)
	require.NoError(t, set.ValidateTransaction(tx))
	fee, err := set.CalculateFee(tx)
	require.NoError(t, err)
	require.EqualValues(t, 1000, fee)
	tx.Inputs = append(tx.Inputs, tx.Inputs[0])
	tx.Hash = tx.CalculateHash()
	require.ErrorContains(t, set.ValidateTransaction(tx), "duplicate input")
	_, err = set.CalculateFee(tx)
	require.ErrorContains(t, err, "duplicate input")
}
