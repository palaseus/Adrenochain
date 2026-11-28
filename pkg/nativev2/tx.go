package nativev2

import (
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/txv2"
)

// Logical reads a native envelope as a V2 transaction.
// A coinbase has no inputs. Witness scripts are parsed and are not treated
// as signatures by this function.
func Logical(network []byte, tx *block.Transaction) (*txv2.Tx, error) {
	if tx == nil || len(network) != txv2.DigestLen {
		return nil, txv2.ErrMalformed
	}
	if tx.Version != block.SupportedTransactionVersion {
		return nil, txv2.ErrUnsupported
	}
	if len(tx.Inputs) > txv2.MaxInputs || len(tx.Outputs) == 0 || len(tx.Outputs) > txv2.MaxOutputs {
		return nil, txv2.ErrMalformed
	}
	out := &txv2.Tx{LockTime: tx.LockTime, Fee: tx.Fee}
	copy(out.Network[:], network)
	if len(tx.Inputs) > 0 {
		out.Inputs = make([]txv2.Input, len(tx.Inputs))
	}
	for i, in := range tx.Inputs {
		if in == nil || len(in.PrevTxHash) != txv2.DigestLen {
			return nil, txv2.ErrMalformed
		}
		wit, err := txv2.ParseWitnessScript(in.ScriptSig)
		if err != nil {
			return nil, err
		}
		copy(out.Inputs[i].Prev[:], in.PrevTxHash)
		out.Inputs[i].Index = in.PrevTxIndex
		out.Inputs[i].Sequence = in.Sequence
		out.Inputs[i].Witness = wit
	}
	out.Outputs = make([]txv2.Output, len(tx.Outputs))
	for i, output := range tx.Outputs {
		if output == nil {
			return nil, txv2.ErrMalformed
		}
		decoded, err := DecodeLock(output.ScriptPubKey, output.Value)
		if err != nil {
			return nil, err
		}
		out.Outputs[i] = decoded
	}
	return out, nil
}

// IntentOf is the outpoint identifier of a native transaction.
func IntentOf(network []byte, tx *block.Transaction) ([32]byte, error) {
	logical, err := Logical(network, tx)
	if err != nil {
		return [32]byte{}, err
	}
	return txv2.IntentID(logical)
}

// WitnessLeaf is the native merkle leaf. It covers the witness.
// It is not IntentOf and it is not txv2.ID.
func WitnessLeaf(tx *block.Transaction) []byte {
	if tx == nil {
		return nil
	}
	return tx.CalculateHash()
}
