package txv2

import "errors"

const (
	// Version is the only version this codec accepts.
	Version uint32 = 2

	Domain        = "ADRENOCHAIN_TX_V2"
	SighashDomain = "ADRENOCHAIN_SIGHASH_V2"
	NetworkLabel  = "native-v2-draft"

	SighashFormat uint32 = 2
	SighashAll    uint32 = 1

	// Output types. Proof is reserved and has no semantics.
	OutLegacy uint16 = 1
	OutData   uint16 = 2
	OutMLDSA  uint16 = 3
	OutHybrid uint16 = 4
	OutProof  uint16 = 5

	// Witness types. They are not interchangeable with output types of the
	// same number: CheckSpend is the only allowed pairing.
	WitLegacy uint16 = 1
	WitMLDSA  uint16 = 2
	WitHybrid uint16 = 3
	WitProof  uint16 = 4

	AlgSecp256k1 uint16 = 0x0001
	AlgMLDSA65   uint16 = 0x0101

	SuiteClassical uint16 = 1
	SuiteMLDSA     uint16 = 2
	SuiteHybrid    uint16 = 3

	// Sizes fixed by the V1 script and by FIPS 204 ML-DSA-65 as used in XVI.
	// This package does not verify an ML-DSA signature.
	LegacyScriptLen = 20
	LegacyWitLen    = 129
	DigestLen       = 32
	SecpPubLen      = 65
	SecpSigLen      = 64
	MLDSAPubLen     = 1952
	MLDSASigLen     = 3309

	MaxInputs  = 64
	MaxOutputs = 64
	MaxTxBytes = 65536

	// Dust is the existing native threshold, applied here only to spendable
	// V2 outputs. It is not a new monetary schedule.
	Dust uint64 = 546

	// MaxBlockBytes is the existing native default. It is not activated for V2.
	MaxBlockBytes = 1048576
)

var (
	ErrMalformed   = errors.New("txv2: malformed")
	ErrUnsupported = errors.New("txv2: unsupported")
	ErrMoney       = errors.New("txv2: monetary")
	ErrAuth        = errors.New("txv2: authorization")
)
