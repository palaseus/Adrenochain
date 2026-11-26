package security

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetAlgorithmInfo(t *testing.T) {
	// Test lattice-based algorithm
	info := GetAlgorithmInfo(AlgorithmLatticeBased)
	assert.NotNil(t, info)
	assert.Equal(t, "Lattice-Based (CRYSTALS-Kyber)", info.Name)
	assert.Equal(t, 0, info.SecurityLevel)
	assert.Equal(t, 1184, info.KeySize)
	assert.Equal(t, 2400, info.SignatureSize)
	assert.False(t, info.IsPostQuantum)
	assert.False(t, info.Recommended)

	// Test hash-based algorithm
	info = GetAlgorithmInfo(AlgorithmHashBased)
	assert.NotNil(t, info)
	assert.Equal(t, "Hash-Based (SPHINCS+)", info.Name)
	assert.Equal(t, 0, info.SecurityLevel)
	assert.Equal(t, 64, info.KeySize)
	assert.Equal(t, 8080, info.SignatureSize)
	assert.False(t, info.IsPostQuantum)
	assert.False(t, info.Recommended)

	// Test code-based algorithm
	info = GetAlgorithmInfo(AlgorithmCodeBased)
	assert.NotNil(t, info)
	assert.Equal(t, "Code-Based (Classic McEliece)", info.Name)
	assert.Equal(t, 0, info.SecurityLevel)
	assert.Equal(t, 1357824, info.KeySize)
	assert.Equal(t, 240, info.SignatureSize)
	assert.False(t, info.IsPostQuantum)
	assert.False(t, info.Recommended)

	// Test multivariate algorithm
	info = GetAlgorithmInfo(AlgorithmMultivariate)
	assert.NotNil(t, info)
	assert.Equal(t, "Multivariate (Rainbow)", info.Name)
	assert.Equal(t, 0, info.SecurityLevel)
	assert.Equal(t, 103648, info.KeySize)
	assert.Equal(t, 66, info.SignatureSize)
	assert.False(t, info.IsPostQuantum)
	assert.False(t, info.Recommended)

	// Test isogeny-based algorithm
	info = GetAlgorithmInfo(AlgorithmIsogenyBased)
	assert.NotNil(t, info)
	assert.Equal(t, "Isogeny-Based (SIKE)", info.Name)
	assert.Equal(t, 0, info.SecurityLevel)
	assert.Equal(t, 751, info.KeySize)
	assert.Equal(t, 751, info.SignatureSize)
	assert.False(t, info.IsPostQuantum)
	assert.False(t, info.Recommended)
}

func TestNewQuantumResistantCrypto(t *testing.T) {
	// Test lattice-based crypto
	crypto := NewQuantumResistantCrypto(AlgorithmLatticeBased)
	assert.NotNil(t, crypto)
	assert.Equal(t, AlgorithmLatticeBased, crypto.algorithm)
	assert.NotNil(t, crypto.info)

	// Test hash-based crypto
	crypto = NewQuantumResistantCrypto(AlgorithmHashBased)
	assert.NotNil(t, crypto)
	assert.Equal(t, AlgorithmHashBased, crypto.algorithm)
	assert.NotNil(t, crypto.info)
}

func TestGenerateKeyPair(t *testing.T) {
	for _, alg := range []QuantumResistantAlgorithm{AlgorithmLatticeBased, AlgorithmHashBased, AlgorithmCodeBased, AlgorithmMultivariate, AlgorithmIsogenyBased} {
		_, err := NewQuantumResistantCrypto(alg).GenerateKeyPair()
		assert.ErrorIs(t, err, ErrPlaceholder)
	}
}

func TestSignAndVerify(t *testing.T) {
	crypto := NewQuantumResistantCrypto(AlgorithmLatticeBased)
	_, err := crypto.Sign([]byte{1}, []byte("message"))
	assert.ErrorIs(t, err, ErrPlaceholder)
	ok, err := crypto.Verify(&QuantumResistantSignature{}, []byte("message"))
	assert.ErrorIs(t, err, ErrPlaceholder)
	assert.False(t, ok)
}

func TestOtherPublicOperationsRefuse(t *testing.T) {
	for _, alg := range []QuantumResistantAlgorithm{AlgorithmHashBased, AlgorithmCodeBased, AlgorithmMultivariate, AlgorithmIsogenyBased} {
		crypto := NewQuantumResistantCrypto(alg)
		_, err := crypto.Sign(nil, []byte{1})
		assert.ErrorIs(t, err, ErrPlaceholder)
		ok, err := crypto.Verify(nil, []byte{1})
		assert.ErrorIs(t, err, ErrPlaceholder)
		assert.False(t, ok)
	}
}

func TestGetRecommendedAlgorithms(t *testing.T) {
	recommended := GetRecommendedAlgorithms()
	assert.NotNil(t, recommended)
	assert.Empty(t, recommended)
}

func TestGetAlgorithmSecurityLevel(t *testing.T) {
	// Test security levels
	assert.Equal(t, 0, GetAlgorithmSecurityLevel(AlgorithmLatticeBased))
	assert.Equal(t, 0, GetAlgorithmSecurityLevel(AlgorithmHashBased))
	assert.Equal(t, 0, GetAlgorithmSecurityLevel(AlgorithmCodeBased))
	assert.Equal(t, 0, GetAlgorithmSecurityLevel(AlgorithmMultivariate))
	assert.Equal(t, 0, GetAlgorithmSecurityLevel(AlgorithmIsogenyBased))
}

func TestIsPostQuantum(t *testing.T) {
	assert.False(t, IsPostQuantum(AlgorithmLatticeBased))
	assert.False(t, IsPostQuantum(AlgorithmHashBased))
	assert.False(t, IsPostQuantum(AlgorithmCodeBased))
	assert.False(t, IsPostQuantum(AlgorithmMultivariate))
	assert.False(t, IsPostQuantum(AlgorithmIsogenyBased))
}

func TestInvalidAlgorithm(t *testing.T) {
	// Test invalid algorithm
	invalidAlgorithm := QuantumResistantAlgorithm(999)
	info := GetAlgorithmInfo(invalidAlgorithm)
	assert.Equal(t, "Unknown", info.Name)
	assert.Equal(t, 0, info.SecurityLevel)
	assert.Equal(t, 0, info.KeySize)
	assert.Equal(t, 0, info.SignatureSize)
	assert.False(t, info.IsPostQuantum)
	assert.False(t, info.Recommended)
}

func TestKeyPairProperties(t *testing.T) {
	_, err := NewQuantumResistantCrypto(AlgorithmLatticeBased).GenerateKeyPair()
	assert.ErrorIs(t, err, ErrPlaceholder)
}

func BenchmarkGenerateKeyPair(b *testing.B) {
	b.Skip("placeholder is not a cryptosystem")
	crypto := NewQuantumResistantCrypto(AlgorithmLatticeBased)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := crypto.GenerateKeyPair()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSign(b *testing.B) {
	b.Skip("placeholder is not a cryptosystem")
	crypto := NewQuantumResistantCrypto(AlgorithmLatticeBased)
	keyPair, err := crypto.GenerateKeyPair()
	if err != nil {
		b.Fatal(err)
	}

	message := []byte("Benchmark message")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := crypto.Sign(keyPair.PrivateKey, message)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerify(b *testing.B) {
	b.Skip("placeholder is not a cryptosystem")
	crypto := NewQuantumResistantCrypto(AlgorithmLatticeBased)
	keyPair, err := crypto.GenerateKeyPair()
	if err != nil {
		b.Fatal(err)
	}

	message := []byte("Benchmark message")
	signature, err := crypto.Sign(keyPair.PrivateKey, message)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := crypto.Verify(signature, message)
		if err != nil {
			b.Fatal(err)
		}
	}
}
