package pqauth

import (
	"crypto/ecdsa"
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/btcsuite/btcd/btcec/v2"
)

// SignSecp256k1 signs a 32-byte digest and returns a 64-byte low-S signature.
func SignSecp256k1(private, digest []byte) ([]byte, error) {
	priv, err := secpPriv(private)
	if err != nil {
		return nil, err
	}
	if len(digest) != 32 {
		return nil, fmt.Errorf("%w: digest", ErrMalformed)
	}
	r, s, err := ecdsa.Sign(rand.Reader, priv.ToECDSA(), digest)
	if err != nil {
		return nil, err
	}
	s = lowS(s)
	return concatRS(r, s), nil
}

// VerifySecp256k1 checks a 64-byte low-S signature over a 32-byte digest.
func VerifySecp256k1(public, digest, sig []byte) bool {
	if len(public) != SecpPubSize || len(digest) != 32 || len(sig) != SecpSigSize {
		return false
	}
	pub, err := btcec.ParsePubKey(public)
	if err != nil {
		return false
	}
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:])
	if r.Sign() <= 0 || s.Sign() <= 0 {
		return false
	}
	if s.Cmp(halfN()) > 0 {
		return false
	}
	return ecdsa.Verify(pub.ToECDSA(), digest, r, s)
}

func secpPub(private []byte) ([]byte, error) {
	priv, err := secpPriv(private)
	if err != nil {
		return nil, err
	}
	return priv.PubKey().SerializeUncompressed(), nil
}

func secpPriv(private []byte) (*btcec.PrivateKey, error) {
	if len(private) != SecpSKSize {
		return nil, fmt.Errorf("%w: private key length", ErrMalformed)
	}
	if new(big.Int).SetBytes(private).Sign() == 0 {
		return nil, fmt.Errorf("%w: private key", ErrMalformed)
	}
	priv, _ := btcec.PrivKeyFromBytes(private)
	return priv, nil
}

func halfN() *big.Int {
	return new(big.Int).Rsh(btcec.S256().N, 1)
}

func lowS(s *big.Int) *big.Int {
	if s.Cmp(halfN()) > 0 {
		return new(big.Int).Sub(btcec.S256().N, s)
	}
	return s
}

func concatRS(r, s *big.Int) []byte {
	out := make([]byte, SecpSigSize)
	rb := r.Bytes()
	sb := s.Bytes()
	copy(out[32-len(rb):32], rb)
	copy(out[64-len(sb):], sb)
	return out
}
