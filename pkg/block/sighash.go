package block

import (
	"crypto/sha256"
	"fmt"
)

// Sighash version 1. The digest authorizes one input of one transaction on
// one network. It does not include ScriptSig or the transaction identifier.
// The identifier is computed after signatures are attached, so it commits to
// the signature bytes without the signature committing to the identifier.
const (
	SighashDomain        = "ADRENOCHAIN_SIGHASH_V1"
	SighashFormatVersion = uint32(1)
	// SighashAll is the only supported mode. Every signature authorizes the
	// full input list, the full output list, the lock time, and the declared fee.
	SighashAll    = uint32(1)
	NetworkIDSize = 32
)

// SigningDigest is the SHA-256 message passed to secp256k1.
// networkID is the 32-byte NetworkDigest of the chain. An empty or
// wrong-length identity is rejected. Callers must not substitute a local default.
//
// Encoding is big-endian. Variable-length fields carry an explicit length.
// Nil input or output elements use a presence byte of 0. ScriptSig is omitted.
// Declared fee is included, so changing it changes the authorization. The
// monetary cap still uses input value minus output value, not this field.
func SigningDigest(tx *Transaction, inputIndex int, networkID []byte) ([]byte, error) {
	if tx == nil {
		return nil, fmt.Errorf("transaction is nil")
	}
	if len(networkID) != NetworkIDSize {
		return nil, fmt.Errorf("network identity must be %d bytes", NetworkIDSize)
	}
	if inputIndex < 0 || inputIndex >= len(tx.Inputs) || inputIndex > int(^uint32(0)) {
		return nil, fmt.Errorf("input index %d out of range", inputIndex)
	}
	buf := appendDomain(nil, SighashDomain)
	buf = appendUint32(buf, SighashFormatVersion)
	buf = appendUint32(buf, SighashAll)
	buf = appendBytes(buf, networkID)
	buf = appendUint32(buf, tx.Version)
	buf = appendUint64(buf, tx.LockTime)
	buf = appendUint64(buf, tx.Fee)
	buf = appendUint32(buf, uint32(inputIndex))
	buf = appendUint64(buf, uint64(len(tx.Inputs)))
	for _, input := range tx.Inputs {
		if input == nil {
			buf = append(buf, 0)
			continue
		}
		buf = append(buf, 1)
		buf = appendBytes(buf, input.PrevTxHash)
		buf = appendUint32(buf, input.PrevTxIndex)
		buf = appendUint32(buf, input.Sequence)
	}
	buf = appendUint64(buf, uint64(len(tx.Outputs)))
	for _, output := range tx.Outputs {
		if output == nil {
			buf = append(buf, 0)
			continue
		}
		buf = append(buf, 1)
		buf = appendUint64(buf, output.Value)
		buf = appendBytes(buf, output.ScriptPubKey)
	}
	sum := sha256.Sum256(buf)
	out := make([]byte, sha256.Size)
	copy(out, sum[:])
	return out, nil
}
