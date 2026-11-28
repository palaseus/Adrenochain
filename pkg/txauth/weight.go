package txauth

import "github.com/palaseus/adrenochain/pkg/txv2"

// Proposed verification weights are deterministic integers for a future
// block-weight discussion. They are not consensus rules, not relay policy,
// and not measurements of elapsed time.
//
// The assumption is that each supported verification is a fixed-size
// operation: one classical check, one ML-DSA-65 check, or both. ML-DSA-65
// is weighted 8 so a post-quantum check counts more than a classical check
// without claiming a cycle ratio. Byte weight is 1 per serialized byte.
// Hybrid weight is the sum of its two checks. No throughput number follows
// from these integers.
const (
	WeightPerByte   = 1
	WeightClassical = 1
	WeightMLDSA     = 8
)

// Weight returns the proposed integer cost of one transaction.
// Callers that already rejected malformed input should use this only after
// txv2.Marshal and txv2.Account have accepted the transaction. Apply does
// not enforce this weight.
func Weight(raw []byte, tx *txv2.Tx) (int, error) {
	res, err := txv2.Account(raw, tx)
	if err != nil {
		return 0, err
	}
	total := res.Bytes * WeightPerByte
	for i := range tx.Inputs {
		switch tx.Inputs[i].Witness.Type {
		case txv2.WitLegacy:
			total += WeightClassical
		case txv2.WitMLDSA:
			total += WeightMLDSA
		case txv2.WitHybrid:
			total += WeightClassical + WeightMLDSA
		default:
			return 0, txv2.ErrUnsupported
		}
	}
	return total, nil
}
