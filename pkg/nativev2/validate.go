package nativev2

import (
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/txauth"
	"github.com/palaseus/adrenochain/pkg/txv2"
)

// Coin is the referenced output a spend must authorize.
// The script is the stored lock, not a script supplied by the spender.
type Coin struct {
	Value  uint64
	Script []byte
}

// ValidateCoinbase checks a no-input transaction's typed locks.
// Values below the dust threshold are allowed. Genesis pays 5.
// Data outputs must be zero. They are not spendable outputs.
func ValidateCoinbase(network []byte, tx *block.Transaction) error {
	logical, err := Logical(network, tx)
	if err != nil {
		return err
	}
	if len(logical.Inputs) != 0 {
		return txv2.ErrMalformed
	}
	if _, err := txv2.IntentID(logical); err != nil {
		return err
	}
	return nil
}

// ValidateSpend checks structure, the verification budget, conservation,
// and authorization. Coins are keyed by the previous intent identifier.
// A missing coin, a bad witness, or a monetary failure returns before the
// caller may mutate state. This function does not mutate the coin view.
func ValidateSpend(network []byte, tx *block.Transaction, coins func(prev []byte, index uint32) (Coin, bool)) error {
	logical, err := Logical(network, tx)
	if err != nil {
		return err
	}
	if len(logical.Inputs) == 0 {
		return txv2.ErrMalformed
	}
	if _, err := txv2.IntentID(logical); err != nil {
		return err
	}
	ops, err := countTx(logical)
	if err != nil {
		return err
	}
	if err := txLimit(ops); err != nil {
		return err
	}
	values := make([]uint64, len(logical.Inputs))
	prevs := make([]txv2.Output, len(logical.Inputs))
	for i := range logical.Inputs {
		in := logical.Inputs[i]
		coin, ok := coins(in.Prev[:], in.Index)
		if !ok {
			return txauth.ErrNoCoin
		}
		prev, err := DecodeLock(coin.Script, coin.Value)
		if err != nil {
			return err
		}
		if prev.Type == txv2.OutData {
			return txv2.ErrUnsupported
		}
		if coin.Value < txv2.Dust {
			return txv2.ErrMoney
		}
		values[i] = coin.Value
		prevs[i] = prev
	}
	for i := range logical.Outputs {
		out := logical.Outputs[i]
		if out.Type == txv2.OutData {
			continue
		}
		if out.Value < txv2.Dust {
			return txv2.ErrMoney
		}
	}
	if err := txv2.Conservation(values, logical); err != nil {
		return err
	}
	for i := range logical.Inputs {
		if err := txauth.Authorize(logical, i, prevs[i]); err != nil {
			return err
		}
	}
	return nil
}

// BlockBudget rejects a block before any signature verification when the
// structural verification count exceeds the block cap.
func BlockBudget(txs []*block.Transaction) error {
	var budget VerificationBudget
	for _, tx := range txs {
		if err := budget.Add(tx); err != nil {
			return err
		}
	}
	return nil
}

// VerificationBudget accumulates the consensus verification cost of one block.
type VerificationBudget struct {
	classical int
	mldsa     int
}

// Add reserves a transaction's cost. Failure leaves the budget unchanged.
func (budget *VerificationBudget) Add(tx *block.Transaction) error {
	if tx == nil {
		return txv2.ErrMalformed
	}
	ops := Ops{}
	for _, in := range tx.Inputs {
		if in == nil || len(in.ScriptSig) < 2 {
			return txv2.ErrMalformed
		}
		wit, err := txv2.ParseWitnessScript(in.ScriptSig)
		if err != nil {
			return err
		}
		ops.WitnessBytes += len(in.ScriptSig)
		switch wit.Type {
		case txv2.WitLegacy:
			ops.Classical++
		case txv2.WitMLDSA:
			ops.MLDSA++
		case txv2.WitHybrid:
			ops.Classical++
			ops.MLDSA++
		default:
			return txv2.ErrUnsupported
		}
	}
	if err := txLimit(ops); err != nil {
		return err
	}
	if budget.classical+ops.Classical > MaxClassicalPerBlock || budget.mldsa+ops.MLDSA > MaxMLDSAPerBlock {
		return ErrBudget
	}
	budget.classical += ops.Classical
	budget.mldsa += ops.MLDSA
	return nil
}

func countTx(tx *txv2.Tx) (Ops, error) {
	var ops Ops
	var data int
	for i := range tx.Outputs {
		if tx.Outputs[i].Type == txv2.OutData {
			data++
		}
	}
	if data > MaxDataPerTx {
		return Ops{}, ErrBudget
	}
	ops.Data = data
	for i := range tx.Inputs {
		wit := tx.Inputs[i].Witness
		ops.WitnessBytes += len(wit.Body) + 2
		switch wit.Type {
		case txv2.WitLegacy:
			ops.Classical++
		case txv2.WitMLDSA:
			ops.MLDSA++
		case txv2.WitHybrid:
			ops.Classical++
			ops.MLDSA++
		default:
			return Ops{}, txv2.ErrUnsupported
		}
	}
	return ops, nil
}

func txLimit(ops Ops) error {
	if ops.Classical > MaxClassicalPerTx || ops.MLDSA > MaxMLDSAPerTx || ops.WitnessBytes > MaxWitnessBytesPerTx || ops.Data > MaxDataPerTx {
		return ErrBudget
	}
	return nil
}
