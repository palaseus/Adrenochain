package pqc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"testing"
)

func TestPublicAPIFailsClosed(t *testing.T) {
	if _, err := GenerateKEMKeyPair(); !errors.Is(err, ErrPlaceholder) {
		t.Fatalf("kem: %v", err)
	}
	if _, err := GenerateSigKeyPair(); !errors.Is(err, ErrPlaceholder) {
		t.Fatalf("sig: %v", err)
	}
	if _, _, err := (&KEMKeyPair{}).Encapsulate(); !errors.Is(err, ErrPlaceholder) {
		t.Fatalf("encapsulate: %v", err)
	}
	if HybridVerify(nil, nil, nil, nil) {
		t.Fatal("hybrid verify accepted a placeholder")
	}
	if KEMParams(KEMLattice) != nil || SigParameterConfig(SigHash) != nil {
		t.Fatal("parameter tables still advertise standardized sizes")
	}
}

func TestLegacySignatureIsAPublicKeyForge(t *testing.T) {
	sk, err := legacyGenerateSigKeyPairWithAlg(SigHash)
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte("post-quantum adrenochain")
	sig, err := sk.legacySign(msg)
	if err != nil {
		t.Fatal(err)
	}
	if !sk.legacyVerify(msg, sig.Classical, sig.PQ) {
		t.Fatal("legacy predicate rejected its own output")
	}
	digest := sha256.Sum256(msg)
	forged := wotsSign(digest[:], sk.PQ)
	classical := bytes.Repeat([]byte{0x11}, 64)
	if !sk.legacyVerify(msg, classical, forged) {
		t.Fatal("legacy predicate no longer documents possession of the public key as a forge")
	}
	if sk.Verify(msg, classical, forged) {
		t.Fatal("public verify accepted the forge")
	}
}

func TestLegacySharedKeyIgnoresASecret(t *testing.T) {
	kp, err := legacyGenerateKEMKeyPairWithAlg(KEMLattice)
	if err != nil {
		t.Fatal(err)
	}
	ct, shared, err := kp.legacyEncapsulate()
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := kp.legacyDecapsulate(ct)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(shared, recovered) {
		t.Fatal("legacy round trip changed")
	}
	// deriveSharedKey reads only values that encapsulation put on the wire
	// and the bytes stored as the public key. There is no secret.
	if !bytes.Equal(shared, deriveSharedKey(kp, ct.Classical, ct.PQ)) {
		t.Fatal("shared key is not a hash of public values")
	}
	out, err := kp.legacyHybridDecrypt(mustLegacyEncrypt(t, kp, []byte("confidential payload")))
	if err != nil || string(out) != "confidential payload" {
		t.Fatalf("legacy hybrid decrypt: %v %q", err, out)
	}
	if _, err := kp.HybridDecrypt(ct); !errors.Is(err, ErrPlaceholder) {
		t.Fatalf("public decrypt: %v", err)
	}
}

func mustLegacyEncrypt(t *testing.T, kp *KEMKeyPair, msg []byte) *KEMCiphertext {
	t.Helper()
	ct, err := kp.legacyHybridEncrypt(msg)
	if err != nil {
		t.Fatal(err)
	}
	return ct
}
