package utxo

import (
	"bytes"
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/stretchr/testify/require"
)

func TestDuplicateInputInOneTransactionIsRejected(t *testing.T) {
	set := NewUTXOSet()
	prev := bytes.Repeat([]byte{0x11}, 32)
	tx := &block.Transaction{
		Version: 1,
		Inputs: []*block.TxInput{
			{PrevTxHash: prev, PrevTxIndex: 0, ScriptSig: []byte{1}, Sequence: 1},
			{PrevTxHash: append([]byte(nil), prev...), PrevTxIndex: 0, ScriptSig: []byte{2}, Sequence: 1},
		},
		Outputs: []*block.TxOutput{{Value: 1000, ScriptPubKey: []byte{9}}},
	}
	err := set.ValidateTransaction(tx)
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate input")
}
