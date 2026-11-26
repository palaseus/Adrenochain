package txauth

import (
	"errors"

	"github.com/palaseus/adrenochain/pkg/txv2"
)

// ErrNoCoin means the referenced output is absent from this view.
var ErrNoCoin = errors.New("txauth: missing output")

// Outpoint identifies one output of a V2 transaction.
type Outpoint struct {
	Prev  [32]byte
	Index uint32
}

// Map is an in-memory UTXO view for the isolated validator.
// Data outputs are never inserted. Apply replaces the map only after every
// check has succeeded.
type Map struct {
	coins map[Outpoint]txv2.Output
}

// NewMap returns an empty view.
func NewMap() *Map {
	return &Map{coins: make(map[Outpoint]txv2.Output)}
}

// Credit inserts one spendable development output. Data and proof outputs
// are rejected, so a later spend cannot find them here.
func (m *Map) Credit(prev [32]byte, index uint32, out txv2.Output) error {
	if m == nil {
		return txv2.ErrMalformed
	}
	if m.coins == nil {
		m.coins = make(map[Outpoint]txv2.Output)
	}
	switch out.Type {
	case txv2.OutLegacy, txv2.OutMLDSA, txv2.OutHybrid:
	default:
		return txv2.ErrUnsupported
	}
	if _, err := txv2.OutputEncoding(&out); err != nil {
		return err
	}
	m.coins[Outpoint{Prev: prev, Index: index}] = cloneOut(out)
	return nil
}

// Get copies the output at an outpoint.
func (m *Map) Get(prev [32]byte, index uint32) (txv2.Output, bool) {
	if m == nil || m.coins == nil {
		return txv2.Output{}, false
	}
	out, ok := m.coins[Outpoint{Prev: prev, Index: index}]
	if !ok {
		return txv2.Output{}, false
	}
	return cloneOut(out), true
}

// Len is the number of spendable outputs.
func (m *Map) Len() int {
	if m == nil {
		return 0
	}
	return len(m.coins)
}

// Apply decodes, resolves, authorizes, and conserves one transaction.
// Failure leaves the map unchanged. Data outputs are not added. This is not
// native block acceptance and it does not issue new coins.
func (m *Map) Apply(tx *txv2.Tx) error {
	if m == nil || tx == nil || m.coins == nil {
		return txv2.ErrMalformed
	}
	raw, err := txv2.Marshal(tx)
	if err != nil {
		return err
	}
	if _, err := txv2.Account(raw, tx); err != nil {
		return err
	}
	prevs := make([]txv2.Output, len(tx.Inputs))
	values := make([]uint64, len(tx.Inputs))
	for i := range tx.Inputs {
		out, ok := m.Get(tx.Inputs[i].Prev, tx.Inputs[i].Index)
		if !ok {
			return ErrNoCoin
		}
		if err := txv2.CheckSpend(out.Type, tx.Inputs[i].Witness.Type); err != nil {
			return err
		}
		if _, err := txv2.OpenWitness(tx.Inputs[i].Witness); err != nil {
			return err
		}
		prevs[i] = out
		values[i] = out.Value
	}
	if err := txv2.Conservation(values, tx); err != nil {
		return err
	}
	for i := range tx.Inputs {
		if err := Authorize(tx, i, prevs[i]); err != nil {
			return err
		}
	}
	id, err := txv2.ID(tx)
	if err != nil {
		return err
	}
	next := make(map[Outpoint]txv2.Output, len(m.coins)+len(tx.Outputs))
	for k, v := range m.coins {
		next[k] = v
	}
	for i := range tx.Inputs {
		delete(next, Outpoint{Prev: tx.Inputs[i].Prev, Index: tx.Inputs[i].Index})
	}
	for i := range tx.Outputs {
		out := tx.Outputs[i]
		if out.Type == txv2.OutData {
			continue
		}
		if out.Type != txv2.OutLegacy && out.Type != txv2.OutMLDSA && out.Type != txv2.OutHybrid {
			return txv2.ErrUnsupported
		}
		next[Outpoint{Prev: id, Index: uint32(i)}] = cloneOut(out)
	}
	m.coins = next
	return nil
}

func cloneOut(out txv2.Output) txv2.Output {
	out.Body = append([]byte(nil), out.Body...)
	return out
}
