package mempool

import (
	"bytes"

	"github.com/palaseus/adrenochain/pkg/block"
)

// cloneTransaction isolates resident transactions from library callers and
// mining templates. Callers own their transactions for the duration of a call.
func cloneTransaction(tx *block.Transaction) *block.Transaction {
	copyTx := *tx
	copyTx.Hash = bytes.Clone(tx.Hash)
	if tx.Inputs != nil {
		copyTx.Inputs = make([]*block.TxInput, len(tx.Inputs))
		for i, input := range tx.Inputs {
			if input != nil {
				copyInput := *input
				copyInput.PrevTxHash = bytes.Clone(input.PrevTxHash)
				copyInput.ScriptSig = bytes.Clone(input.ScriptSig)
				copyTx.Inputs[i] = &copyInput
			}
		}
	}
	if tx.Outputs != nil {
		copyTx.Outputs = make([]*block.TxOutput, len(tx.Outputs))
		for i, output := range tx.Outputs {
			if output != nil {
				copyOutput := *output
				copyOutput.ScriptPubKey = bytes.Clone(output.ScriptPubKey)
				copyTx.Outputs[i] = &copyOutput
			}
		}
	}
	return &copyTx
}
