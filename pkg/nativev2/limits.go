package nativev2

import "errors"

// Consensus verification budgets. They are integer counts, not elapsed time.
// Mempool fee rate and relay preference are not these limits.
const (
	// MaxMLDSAPerTx is below the count that MaxTxBytes can structurally hold.
	// A hybrid witness counts as one ML-DSA-65 verification.
	MaxMLDSAPerTx = 4
	// MaxClassicalPerTx matches the codec input cap.
	MaxClassicalPerTx = 64
	// MaxMLDSAPerBlock bounds a block that is otherwise under the byte cap.
	MaxMLDSAPerBlock     = 8
	MaxClassicalPerBlock = 256
	MaxDataPerTx         = 8
	MaxWitnessBytesPerTx = 60000
)

var ErrBudget = errors.New("nativev2: verification budget")

// Ops is a structural verification count. It does not verify a signature.
type Ops struct {
	Classical    int
	MLDSA        int
	Data         int
	WitnessBytes int
}
