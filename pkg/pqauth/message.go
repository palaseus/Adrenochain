package pqauth

import (
	"crypto/sha256"
	"fmt"

	"github.com/palaseus/adrenochain/pkg/block"
)

// AuthDigest is the 32-byte message both algorithms sign.
// ScriptSig is omitted. The descriptor, suite, and network identifier are included.
// This is not ADRENOCHAIN_SIGHASH_V1.
func AuthDigest(tx *block.Transaction, index int, network, descriptor []byte) ([]byte, error) {
	if tx == nil {
		return nil, fmt.Errorf("%w: transaction", ErrMalformed)
	}
	if len(network) != block.NetworkIDSize {
		return nil, fmt.Errorf("%w: network", ErrMalformed)
	}
	if index < 0 || index >= len(tx.Inputs) {
		return nil, fmt.Errorf("%w: input index", ErrMalformed)
	}
	d, err := ParseDescriptor(descriptor)
	if err != nil {
		return nil, err
	}
	buf := appendDomain(nil, AuthDomain)
	buf = appendU32(buf, FormatVersion)
	// Suite is inside the descriptor and is repeated so the signed header
	// names the same suite the descriptor committed.
	buf = appendU16(buf, d.Suite)
	buf = appendLenBytes(buf, network)
	buf = appendLenBytes(buf, descriptor)
	buf = appendU32(buf, tx.Version)
	buf = appendU64(buf, tx.LockTime)
	buf = appendU64(buf, tx.Fee)
	buf = appendU32(buf, uint32(index))
	buf = appendU64(buf, uint64(len(tx.Inputs)))
	for _, input := range tx.Inputs {
		if input == nil {
			buf = append(buf, 0)
			continue
		}
		buf = append(buf, 1)
		buf = appendLenBytes(buf, input.PrevTxHash)
		buf = appendU32(buf, input.PrevTxIndex)
		buf = appendU32(buf, input.Sequence)
	}
	buf = appendU64(buf, uint64(len(tx.Outputs)))
	for _, output := range tx.Outputs {
		if output == nil {
			buf = append(buf, 0)
			continue
		}
		buf = append(buf, 1)
		buf = appendU64(buf, output.Value)
		buf = appendLenBytes(buf, output.ScriptPubKey)
	}
	sum := sha256.Sum256(buf)
	return sum[:], nil
}
