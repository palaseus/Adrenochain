package pqauth

// Protocol identity for this candidate. It is not a native network version.
const ProtocolID = "pqauth-1"

const (
	// DescDomain separates an authorization descriptor from every other hash.
	DescDomain = "ADRENOCHAIN_AUTH_DESC_V1"
	// AuthDomain separates the authorization message from the native sighash.
	AuthDomain = "ADRENOCHAIN_AUTH_V1"
	// MLContext is the ML-DSA context string for authorization signatures.
	// A signature under any other context does not authorize a spend.
	MLContext = "adrenochain-auth-v1"
)

// FormatVersion is the only descriptor and witness version this candidate accepts.
const FormatVersion uint32 = 1

// Suites. The integer is part of the signed message.
const (
	SuiteClassical uint16 = 1
	SuiteMLDSA65   uint16 = 2
	SuiteHybridAND uint16 = 3
)

// Algorithm identifiers. Unlisted values are rejected.
// 0x0102, 0x0103, and 0x0201 are named so tests can show they are not accepted.
// Naming them does not implement them.
const (
	AlgSecp256k1 uint16 = 0x0001
	AlgMLDSA65   uint16 = 0x0101
	AlgMLDSA44   uint16 = 0x0102
	AlgMLDSA87   uint16 = 0x0103
	AlgMLKEM768  uint16 = 0x0201
)

// Fixed encoding sizes. ML-DSA-65 sizes are checked against the library in tests.
const (
	SecpPubSize = 65
	SecpSigSize = 64
	SecpSKSize  = 32

	MLDSA65PubSize = 1952
	MLDSA65SKSize  = 4032
	MLDSA65SigSize = 3309
)

// MaxDescriptorLen is the hybrid descriptor: version, suite, count, and both keys.
const MaxDescriptorLen = 4 + 2 + 2 + (2 + 2 + SecpPubSize) + (2 + 2 + MLDSA65PubSize)

// MaxSigBlockLen is two fixed signatures and their headers.
const MaxSigBlockLen = 2 + (2 + 2 + SecpSigSize) + (2 + 2 + MLDSA65SigSize)

// MaxWitnessLen is version, descriptor length, the descriptor, and the signature block.
const MaxWitnessLen = 4 + 4 + MaxDescriptorLen + MaxSigBlockLen
