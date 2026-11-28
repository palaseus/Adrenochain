package pqauth

import (
	"bytes"
	"fmt"

	"github.com/palaseus/adrenochain/pkg/block"
)

// Secrets holds disposable signing keys. Unused slices stay nil.
// A hybrid spend requires both. The functions do not wipe these slices.
type Secrets struct {
	Secp256k1 []byte
	MLDSA65   []byte
}

// SignInput returns a witness for one input. It does not write the transaction.
// Both hybrid signatures are over AuthDigest, with the fixed ML-DSA context.
func SignInput(tx *block.Transaction, index int, network, descriptor []byte, secrets Secrets) ([]byte, error) {
	d, err := ParseDescriptor(descriptor)
	if err != nil {
		return nil, err
	}
	canon, err := d.Marshal()
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(canon, descriptor) {
		return nil, fmt.Errorf("%w: noncanonical descriptor", ErrMalformed)
	}
	if err := secretsMatch(d, secrets); err != nil {
		return nil, err
	}
	digest, err := AuthDigest(tx, index, network, descriptor)
	if err != nil {
		return nil, err
	}
	sigs := make([]Signature, len(d.Keys))
	for i, key := range d.Keys {
		sig, err := signOne(key.Alg, digest, secrets)
		if err != nil {
			return nil, err
		}
		sigs[i] = Signature{Alg: key.Alg, Sig: sig}
	}
	return MarshalWitness(Witness{Descriptor: descriptor, Sigs: sigs})
}

// VerifyInput checks one witness against the output commitment.
// A failed algorithm is a failed authorization. Another algorithm is not tried.
func VerifyInput(tx *block.Transaction, index int, network, witness, commitment []byte) error {
	if len(commitment) != shaLen {
		return fmt.Errorf("%w: commitment", ErrMalformed)
	}
	w, err := ParseWitness(witness)
	if err != nil {
		return err
	}
	got, err := Commitment(w.Descriptor)
	if err != nil {
		return err
	}
	if !bytes.Equal(got[:], commitment) {
		return fmt.Errorf("%w: commitment", ErrUnauthorized)
	}
	d, err := ParseDescriptor(w.Descriptor)
	if err != nil {
		return err
	}
	if len(w.Sigs) != len(d.Keys) {
		return fmt.Errorf("%w: signature count", ErrMalformed)
	}
	digest, err := AuthDigest(tx, index, network, w.Descriptor)
	if err != nil {
		return err
	}
	for i, key := range d.Keys {
		sig := w.Sigs[i]
		if sig.Alg != key.Alg {
			return fmt.Errorf("%w: algorithm", ErrMalformed)
		}
		if !verifyOne(key.Alg, key.Public, digest, sig.Sig) {
			return fmt.Errorf("%w", ErrUnauthorized)
		}
	}
	return nil
}

const shaLen = 32

func secretsMatch(d Descriptor, secrets Secrets) error {
	for _, key := range d.Keys {
		switch key.Alg {
		case AlgSecp256k1:
			pub, err := secpPub(secrets.Secp256k1)
			if err != nil {
				return err
			}
			if !bytes.Equal(pub, key.Public) {
				return fmt.Errorf("%w: classical key", ErrUnauthorized)
			}
		case AlgMLDSA65:
			pub, err := mldsaPublicFromPrivate(secrets.MLDSA65)
			if err != nil {
				return err
			}
			if !bytes.Equal(pub, key.Public) {
				return fmt.Errorf("%w: ml-dsa key", ErrUnauthorized)
			}
		default:
			return fmt.Errorf("%w", ErrUnsupported)
		}
	}
	return nil
}

func signOne(alg uint16, digest []byte, secrets Secrets) ([]byte, error) {
	switch alg {
	case AlgSecp256k1:
		return SignSecp256k1(secrets.Secp256k1, digest)
	case AlgMLDSA65:
		return SignMLDSAHedged(secrets.MLDSA65, digest, []byte(MLContext))
	default:
		return nil, fmt.Errorf("%w", ErrUnsupported)
	}
}

func verifyOne(alg uint16, public, digest, sig []byte) bool {
	switch alg {
	case AlgSecp256k1:
		return VerifySecp256k1(public, digest, sig)
	case AlgMLDSA65:
		return VerifyMLDSA(public, digest, []byte(MLContext), sig)
	default:
		return false
	}
}

// NativeScriptSigSize is the frozen native authorization width.
// A pqauth witness is never this size. The native verifier rejects any other width.
func NativeScriptSigSize() int { return 65 + 64 }

// WitnessFitsNative reports whether a witness could be a native ScriptSig.
func WitnessFitsNative(witness []byte) bool {
	return len(witness) == NativeScriptSigSize()
}
