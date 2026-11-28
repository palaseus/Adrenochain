package pqauth

import (
	"crypto/rand"
	"fmt"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

// This file imports ML-DSA-65 only. circl's pre-standard Dilithium package
// is a different encoding and is not used.

// ExpandMLDSA expands a 32-byte seed into the FIPS 204 public and private encodings.
func ExpandMLDSA(seed []byte) (public, private []byte, err error) {
	if len(seed) != mldsa65.SeedSize {
		return nil, nil, fmt.Errorf("%w: seed length", ErrMalformed)
	}
	var s [mldsa65.SeedSize]byte
	copy(s[:], seed)
	pk, sk := mldsa65.NewKeyFromSeed(&s)
	return pk.Bytes(), sk.Bytes(), nil
}

// GenerateMLDSA draws a key from crypto/rand. The returned slices are the
// packed public and private keys. The library may also retain the seed
// inside the private-key object; this function does not wipe that memory.
func GenerateMLDSA() (public, private []byte, err error) {
	pk, sk, err := mldsa65.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return pk.Bytes(), sk.Bytes(), nil
}

// SignMLDSADeterministic signs with the all-zero FIPS 204 rnd value.
// Authorization uses SignMLDSAHedged. Deterministic signing exists so a
// known-answer vector can be compared byte for byte.
func SignMLDSADeterministic(private, message, context []byte) ([]byte, error) {
	return signMLDSA(private, message, context, false)
}

// SignMLDSAHedged signs with a fresh 32-byte rnd drawn inside circl.
func SignMLDSAHedged(private, message, context []byte) ([]byte, error) {
	return signMLDSA(private, message, context, true)
}

func signMLDSA(private, message, context []byte, hedged bool) ([]byte, error) {
	if len(private) != mldsa65.PrivateKeySize {
		return nil, fmt.Errorf("%w: private key length", ErrMalformed)
	}
	if len(context) > 255 {
		return nil, fmt.Errorf("%w: context", ErrMalformed)
	}
	var sk mldsa65.PrivateKey
	if err := sk.UnmarshalBinary(private); err != nil {
		return nil, fmt.Errorf("%w: private key", ErrMalformed)
	}
	sig := make([]byte, mldsa65.SignatureSize)
	if err := mldsa65.SignTo(&sk, message, context, hedged, sig); err != nil {
		return nil, err
	}
	return sig, nil
}

// VerifyMLDSA reports whether sig is a valid ML-DSA-65 signature.
// Wrong lengths, a bad context, or a failed check all return false.
// There is no second algorithm to try.
func VerifyMLDSA(public, message, context, sig []byte) bool {
	if len(public) != mldsa65.PublicKeySize || len(sig) != mldsa65.SignatureSize {
		return false
	}
	if len(context) > 255 {
		return false
	}
	var pk mldsa65.PublicKey
	if err := pk.UnmarshalBinary(public); err != nil {
		return false
	}
	return mldsa65.Verify(&pk, message, context, sig)
}

func mldsaPublicFromPrivate(private []byte) ([]byte, error) {
	if len(private) != mldsa65.PrivateKeySize {
		return nil, fmt.Errorf("%w: private key length", ErrMalformed)
	}
	var sk mldsa65.PrivateKey
	if err := sk.UnmarshalBinary(private); err != nil {
		return nil, fmt.Errorf("%w: private key", ErrMalformed)
	}
	pk, ok := sk.Public().(*mldsa65.PublicKey)
	if !ok || pk == nil {
		return nil, fmt.Errorf("%w: public key", ErrMalformed)
	}
	return pk.Bytes(), nil
}
