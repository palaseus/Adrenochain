package txauth

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/palaseus/adrenochain/pkg/txv2"
)

const (
	// AuthDomain separates this authorization digest from the XVIII sighash.
	// ADRENOCHAIN_SIGHASH_V2 remains the frozen component vector and does not
	// bind the referenced output.
	AuthDomain = "ADRENOCHAIN_AUTH_V2"
	// AuthFormat is the version of this preimage. It is not a transaction version.
	AuthFormat uint32 = 1
)

// AuthDigest is the 32-byte message authorized by every signature on one input.
//
// The preimage binds the transaction version, network, input index, referenced
// outpoint, sequence, referenced value, referenced output type, referenced lock
// (the 20-byte classical program or the 32-byte descriptor commitment), locktime,
// declared fee, every input outpoint without witnesses, and every output.
// Witnesses are omitted, so the preimage does not contain the signature that
// authorizes it.
//
// Other inputs contribute their outpoints and sequences. Their amounts are read
// from the UTXO view at validation and are not chosen by this signature. The
// spent output's own amount is bound here so a stale value fails verification.
// Classical and ML-DSA signatures both cover this digest. ML-DSA also uses the
// fixed context adrenochain-auth-v1. That context is domain separation inside
// ML-DSA; it is not a second transaction message.
func AuthDigest(tx *txv2.Tx, index int, prev txv2.Output) ([32]byte, error) {
	var zero [32]byte
	if tx == nil || index < 0 || index >= len(tx.Inputs) {
		return zero, txv2.ErrMalformed
	}
	wit, err := requiredWitness(prev.Type)
	if err != nil {
		return zero, err
	}
	lock, err := lockBytes(prev)
	if err != nil {
		return zero, err
	}
	in := &tx.Inputs[index]
	buf := make([]byte, 0, 256)
	buf = appendU64(buf, uint64(len(AuthDomain)))
	buf = append(buf, AuthDomain...)
	buf = appendU32(buf, AuthFormat)
	buf = appendU32(buf, txv2.Version)
	buf = append(buf, tx.Network[:]...)
	buf = appendU32(buf, uint32(index))
	buf = appendU16(buf, wit)
	buf = appendU16(buf, prev.Type)
	buf = appendU64(buf, prev.Value)
	buf = appendU32(buf, uint32(len(lock)))
	buf = append(buf, lock...)
	buf = append(buf, in.Prev[:]...)
	buf = appendU32(buf, in.Index)
	buf = appendU32(buf, in.Sequence)
	buf = appendU64(buf, tx.LockTime)
	buf = appendU64(buf, tx.Fee)
	buf = appendU32(buf, uint32(len(tx.Inputs)))
	for i := range tx.Inputs {
		buf = append(buf, tx.Inputs[i].Prev[:]...)
		buf = appendU32(buf, tx.Inputs[i].Index)
		buf = appendU32(buf, tx.Inputs[i].Sequence)
	}
	buf = appendU32(buf, uint32(len(tx.Outputs)))
	for i := range tx.Outputs {
		enc, err := txv2.OutputEncoding(&tx.Outputs[i])
		if err != nil {
			return zero, err
		}
		buf = append(buf, enc...)
	}
	return sha256.Sum256(buf), nil
}

func requiredWitness(outputType uint16) (uint16, error) {
	switch outputType {
	case txv2.OutLegacy:
		return txv2.WitLegacy, nil
	case txv2.OutMLDSA:
		return txv2.WitMLDSA, nil
	case txv2.OutHybrid:
		return txv2.WitHybrid, nil
	default:
		return 0, txv2.ErrUnsupported
	}
}

func lockBytes(prev txv2.Output) ([]byte, error) {
	switch prev.Type {
	case txv2.OutLegacy:
		if len(prev.Body) != txv2.LegacyScriptLen {
			return nil, txv2.ErrMalformed
		}
	case txv2.OutMLDSA, txv2.OutHybrid:
		if len(prev.Body) != txv2.DigestLen {
			return nil, txv2.ErrMalformed
		}
	default:
		return nil, txv2.ErrUnsupported
	}
	return append([]byte(nil), prev.Body...), nil
}

func appendU16(buf []byte, v uint16) []byte {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	return append(buf, b[:]...)
}

func appendU32(buf []byte, v uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return append(buf, b[:]...)
}

func appendU64(buf []byte, v uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	return append(buf, b[:]...)
}
