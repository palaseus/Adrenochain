package mempool

import (
	"fmt"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/utxo"
)

const maxAdmissionAncestors = 16
const maxAdmissionAncestorBytes = 96 << 10

// admissionState replays only producers needed by tx. The authoritative
// UTXO set is never credited with a pending output.
func (mp *Mempool) admissionState(tx *block.Transaction) (*utxo.UTXOSet, map[string]bool, error) {
	canonical := mp.utxoSet
	order, visited, err := pendingAncestors(tx, canonical, mp.pendingProducer)
	if err != nil {
		return nil, nil, err
	}
	if len(order) == 0 {
		return canonical, nil, nil
	}
	// The snapshot is taken once for a dependent admission. Previously
	// accepted ancestors are checked again against that same snapshot.
	staged, err := canonical.AdmissionView(append(order, tx))
	if err != nil {
		return nil, nil, err
	}
	for _, parent := range order {
		if err := staged.ValidateTransaction(parent); err != nil {
			return nil, nil, fmt.Errorf("pending ancestor invalid: %w", err)
		}
		if err := staged.ApplyBlock(&block.Block{Header: &block.Header{}, Transactions: []*block.Transaction{parent}}); err != nil {
			return nil, nil, fmt.Errorf("pending ancestor cannot be staged: %w", err)
		}
	}
	return staged, visited, nil
}

// pendingAncestors applies the resident package bounds against canonical
// inputs and a caller's index of already accepted pending producers.
func pendingAncestors(tx *block.Transaction, canonical *utxo.UTXOSet, producer func([]byte) *TransactionEntry) ([]*block.Transaction, map[string]bool, error) {
	visited := make(map[string]bool)
	active := make(map[string]bool)
	var order []*block.Transaction
	var size uint64
	var visit func(*block.TxInput) error
	visit = func(input *block.TxInput) error {
		if canonical.GetUTXO(input.PrevTxHash, input.PrevTxIndex) != nil {
			return nil
		}
		entry := producer(input.PrevTxHash)
		if entry == nil || int(input.PrevTxIndex) >= len(entry.Transaction.Outputs) {
			return fmt.Errorf("missing output")
		}
		output := entry.Transaction.Outputs[input.PrevTxIndex]
		if output == nil || (canonical.NativeV2() && block.IsNativeV2DataScript(output.ScriptPubKey)) {
			return fmt.Errorf("missing output")
		}
		id := string(entry.Transaction.Hash)
		if visited[id] {
			return nil
		}
		if active[id] {
			return fmt.Errorf("cyclic mempool dependency")
		}
		if len(active)+len(visited) >= maxAdmissionAncestors || entry.Size > maxAdmissionAncestorBytes-size {
			return fmt.Errorf("mempool ancestor limit exceeded")
		}
		active[id] = true
		size += entry.Size
		for _, parent := range entry.Transaction.Inputs {
			if err := visit(parent); err != nil {
				return err
			}
		}
		delete(active, id)
		visited[id] = true
		order = append(order, entry.Transaction)
		return nil
	}
	for _, input := range tx.Inputs {
		if err := visit(input); err != nil {
			return nil, nil, err
		}
	}
	return order, visited, nil
}
