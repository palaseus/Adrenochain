package mempool

import (
	"fmt"
	"math/bits"
	"sort"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/utxo"
)

// strictlyBetterFee reports feeA/sizeA > feeB/sizeB without integer division.
// Equal rates are not better. Products are compared at full 128-bit width.
func strictlyBetterFee(feeA, sizeA, feeB, sizeB uint64) bool {
	if sizeA == 0 || sizeB == 0 {
		return false
	}
	leftHi, leftLo := bits.Mul64(feeA, sizeB)
	rightHi, rightLo := bits.Mul64(feeB, sizeA)
	return leftHi > rightHi || (leftHi == rightHi && leftLo > rightLo)
}

// policyFee is the value moved to the miner: inputs minus outputs.
// Test fixtures have no UTXO set, so they keep the declared fee.
// A production call that cannot price every input returns an error
// instead of trusting the declared fee.
func (mp *Mempool) policyFee(state *utxo.UTXOSet, tx *block.Transaction) (uint64, error) {
	if tx == nil {
		return 0, fmt.Errorf("transaction is nil")
	}
	if mp.testMode {
		return tx.Fee, nil
	}
	var inputSum uint64
	for i, input := range tx.Inputs {
		if input == nil {
			return 0, fmt.Errorf("input %d is nil", i)
		}
		value, ok := mp.inputValue(state, input)
		if !ok {
			return 0, fmt.Errorf("input %d value is unknown", i)
		}
		if value > ^uint64(0)-inputSum {
			return 0, fmt.Errorf("input value overflow")
		}
		inputSum += value
	}
	var outputSum uint64
	for i, output := range tx.Outputs {
		if output == nil {
			return 0, fmt.Errorf("output %d is nil", i)
		}
		if output.Value > ^uint64(0)-outputSum {
			return 0, fmt.Errorf("output value overflow")
		}
		outputSum += output.Value
	}
	if outputSum > inputSum {
		return 0, fmt.Errorf("outputs exceed inputs")
	}
	return inputSum - outputSum, nil
}

func (mp *Mempool) inputValue(state *utxo.UTXOSet, input *block.TxInput) (uint64, bool) {
	if state != nil {
		if found := state.GetUTXO(input.PrevTxHash, input.PrevTxIndex); found != nil {
			return found.Value, true
		}
	}
	if entry := mp.pendingProducer(input.PrevTxHash); entry != nil {
		parent := entry.Transaction
		if int(input.PrevTxIndex) < len(parent.Outputs) && parent.Outputs[input.PrevTxIndex] != nil {
			return parent.Outputs[input.PrevTxIndex].Value, true
		}
	}
	return 0, false
}

// pendingProducer resolves an outpoint in the active profile. The caller
// holds the pool lock. Native V2 outpoints never resolve by envelope hash.
func (mp *Mempool) pendingProducer(prev []byte) *TransactionEntry {
	if mp.utxoSet != nil && mp.utxoSet.NativeV2() {
		return mp.byIntent[string(prev)]
	}
	return mp.transactions[string(prev)]
}

func (mp *Mempool) indexProducer(entry *TransactionEntry) {
	if entry.intentKey != "" {
		mp.byIntent[entry.intentKey] = entry
	}
}

// indexEntry publishes the resident and the derived indexes under the pool lock.
func (mp *Mempool) indexEntry(hash string, entry *TransactionEntry) {
	mp.transactions[hash] = entry
	mp.indexProducer(entry)
	for _, input := range entry.Transaction.Inputs {
		if input != nil {
			mp.spentByResidents[pendingOutpoint{string(input.PrevTxHash), input.PrevTxIndex}]++
		}
	}
}

func (mp *Mempool) unindexEntry(hash string, entry *TransactionEntry) {
	delete(mp.transactions, hash)
	for _, input := range entry.Transaction.Inputs {
		if input == nil {
			continue
		}
		key := pendingOutpoint{string(input.PrevTxHash), input.PrevTxIndex}
		if mp.spentByResidents[key] <= 1 {
			delete(mp.spentByResidents, key)
		} else {
			mp.spentByResidents[key]--
		}
	}
	if entry.intentKey != "" && mp.byIntent[entry.intentKey] == entry {
		delete(mp.byIntent, entry.intentKey)
	}
}

func (mp *Mempool) intentKey(tx *block.Transaction) (string, bool) {
	if mp == nil || mp.utxoSet == nil || !mp.utxoSet.NativeV2() || tx == nil {
		return "", false
	}
	network := mp.utxoSet.NetworkID()
	if len(network) != 32 {
		return "", false
	}
	id, err := nativev2.IntentOf(network, tx)
	if err != nil {
		return "", false
	}
	return string(id[:]), true
}

func (mp *Mempool) feeRateOf(fee, size uint64) uint64 {
	if size == 0 {
		return 0
	}
	return fee / size
}

// evictForAdmission removes the worst residents only when the incoming
// transaction is strictly better and the freed bytes cover need.
// Equal fee is retained. A shortfall leaves the pool unchanged.
func (mp *Mempool) evictForAdmission(incomingFee, incomingSize, need uint64, protected map[string]bool) bool {
	drop, enough := mp.capacityPlan(need, func(entry *TransactionEntry) bool {
		return !protected[string(entry.Transaction.Hash)] && strictlyBetterFee(incomingFee, incomingSize, entry.Fee, entry.Size)
	})
	if !enough {
		return false
	}
	for _, entry := range drop {
		mp.removeEntry(entry, "capacity_evicted", "replaced by a strictly higher exact fee rate")
	}
	return true
}

// capacityPlan selects leaves before their parents so no retained transaction
// loses a pending producer. It does not mutate the resident pool.
func (mp *Mempool) capacityPlan(need uint64, eligible func(*TransactionEntry) bool) ([]*TransactionEntry, bool) {
	if need == 0 {
		return nil, true
	}
	// Even ignoring dependencies, ineligible bytes cannot fund admission.
	// Avoid building a graph and sorting for a provable shortfall.
	shortfall := need
	for _, entry := range mp.transactions {
		if entry != nil && entry.Transaction != nil && eligible(entry) {
			if entry.Size >= shortfall {
				shortfall = 0
				break
			}
			shortfall -= entry.Size
		}
	}
	if shortfall != 0 {
		return nil, false
	}
	entries := make([]*TransactionEntry, 0, len(mp.transactions))
	for _, entry := range mp.transactions {
		if entry != nil && entry.Transaction != nil {
			entries = append(entries, entry)
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if strictlyBetterFee(b.Fee, b.Size, a.Fee, a.Size) {
			return true
		}
		if strictlyBetterFee(a.Fee, a.Size, b.Fee, b.Size) {
			return false
		}
		return string(a.Transaction.Hash) < string(b.Transaction.Hash)
	})
	dependents := make(map[string]int)
	parents := make(map[string][]string)
	for _, entry := range entries {
		child := string(entry.Transaction.Hash)
		for _, input := range entry.Transaction.Inputs {
			if input != nil {
				if parent := mp.pendingProducer(input.PrevTxHash); parent != nil {
					id := string(parent.Transaction.Hash)
					parents[child] = append(parents[child], id)
					dependents[id]++
				}
			}
		}
	}
	var drop []*TransactionEntry
	removed := make(map[string]bool)
	for {
		progress := false
		for _, entry := range entries {
			id := string(entry.Transaction.Hash)
			if removed[id] || dependents[id] != 0 || !eligible(entry) {
				continue
			}
			drop = append(drop, entry)
			if entry.Size >= need {
				return drop, true
			}
			need -= entry.Size
			removed[id] = true
			for _, parent := range parents[id] {
				dependents[parent]--
			}
			progress = true
			// Removing a child can make an earlier, lower-rate parent eligible.
			// Reconsider priorities before choosing another leaf.
			break
		}
		if !progress {
			return nil, false
		}
	}
}

func (mp *Mempool) evictDownToCap() {
	if mp.currentSize <= mp.maxSize {
		return
	}
	drop, enough := mp.capacityPlan(mp.currentSize-mp.maxSize, func(*TransactionEntry) bool { return true })
	if !enough {
		// Recovery must stay bounded even if pending dependency state is inconsistent.
		ids := make([]string, 0, len(mp.transactions))
		for id := range mp.transactions {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			mp.removeEntry(mp.transactions[id], "capacity_evicted", "inconsistent recovery dependency state")
		}
		return
	}
	for _, entry := range drop {
		mp.removeEntry(entry, "capacity_evicted", "recovery exceeded the mempool cap")
	}
}

func (mp *Mempool) removeEntry(entry *TransactionEntry, state, reason string) {
	if entry == nil || entry.Transaction == nil {
		return
	}
	mp.unindexEntry(string(entry.Transaction.Hash), entry)
	if mp.currentSize >= entry.Size {
		mp.currentSize -= entry.Size
	} else {
		mp.currentSize = 0
	}
	mp.byFee.Remove(entry)
	mp.byTime.Remove(entry)
	mp.event(entry.Transaction, state, reason)
}
