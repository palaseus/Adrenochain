package security

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetProofInfoDoesNotAdvertise(t *testing.T) {
	for _, pt := range []ProofType{
		ProofTypeSchnorr,
		ProofTypeBulletproofs,
		ProofTypeZkSNARK,
		ProofTypeZkSTARK,
		ProofTypeRingSignature,
	} {
		info := GetProofInfo(pt)
		assert.NotNil(t, info)
		assert.False(t, info.Recommended)
		assert.False(t, info.IsQuantumResistant)
		assert.Equal(t, 0, info.SecurityLevel)
		assert.Equal(t, 0, info.ProofSize)
		assert.Equal(t, int64(0), info.VerificationTime)
		assert.Equal(t, 0, GetProofSecurityLevel(pt))
		assert.False(t, IsQuantumResistantProof(pt))
	}
	// The old table claimed zk-STARK was post-quantum and recommended.
	legacy := legacyProofInfo(ProofTypeZkSTARK)
	assert.True(t, legacy.IsQuantumResistant)
	assert.True(t, legacy.Recommended)
	assert.Empty(t, GetRecommendedProofTypes())
}

func TestPublicProofAPIFailsClosed(t *testing.T) {
	statement := []byte("statement")
	witness := []byte("witness-material")
	for _, pt := range []ProofType{
		ProofTypeSchnorr,
		ProofTypeBulletproofs,
		ProofTypeZkSNARK,
		ProofTypeZkSTARK,
		ProofTypeRingSignature,
		ProofType(999),
	} {
		proof, err := NewZKProver(pt).GenerateProof(statement, witness)
		if proof != nil || !errors.Is(err, ErrPlaceholder) {
			t.Fatalf("type %d generate: proof=%v err=%v", pt, proof, err)
		}
		ok, err := NewZKVerifier(pt).VerifyProof(&ZKProof{Type: pt, Proof: []byte{1}}, statement)
		if ok || !errors.Is(err, ErrPlaceholder) {
			t.Fatalf("type %d verify: ok=%v err=%v", pt, ok, err)
		}
	}
}

func TestLegacyHashCheckIsNotVerification(t *testing.T) {
	statement := []byte("statement")
	witness := []byte("witness-material-at-least-sixteen")
	prover := NewZKProver(ProofTypeSchnorr)
	legacy, err := prover.generateSchnorrProof(statement, witness)
	if err != nil {
		t.Fatal(err)
	}
	// The retired check accepts a proof because its verification key is
	// SHA-256(statement || proof bytes). That is not a Schnorr proof.
	ok, err := NewZKVerifier(ProofTypeSchnorr).verifySchnorrProof(legacy, statement)
	if err != nil || !ok {
		t.Fatalf("historical predicate no longer documents the defect: %v", err)
	}
	ok, err = NewZKVerifier(ProofTypeSchnorr).VerifyProof(legacy, statement)
	if ok || !errors.Is(err, ErrPlaceholder) {
		t.Fatalf("public verifier accepted the legacy blob: ok=%v err=%v", ok, err)
	}
}

func TestInvalidProofTypeMetadata(t *testing.T) {
	info := GetProofInfo(ProofType(999))
	assert.Equal(t, "Unknown", info.Name)
	assert.False(t, info.Recommended)
}

func BenchmarkGenerateProof(b *testing.B) {
	b.Skip("placeholder proof system; not a measurement")
}

func BenchmarkVerifyProof(b *testing.B) {
	b.Skip("placeholder proof system; not a measurement")
}
