package mempool

import (
	"bytes"
	"container/heap"
	"fmt"
	"sort"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/utxo"
)

// CanonicalCommitted reconciles the mempool with a committed canonical change.
// It runs after the chain has released its mutation lock. Confirmed transactions
// and transactions that spend a newly spent outpoint are removed. Ordinary
// disconnected transactions are admitted only when they validate against the
// committed UTXO set, or against outputs created by an earlier transaction in
// this same recovery batch. Coinbase transactions are never admitted. A
// previously confirmed transaction is not exempt: it must pass the same checks.
// The replacement is installed in one step. A failure before that step leaves
// the previous mempool contents in place.
func (mp *Mempool) CanonicalCommitted(change chain.CanonicalChange) error {
	if mp == nil {
		return fmt.Errorf("mempool is nil")
	}
	mp.mu.Lock()
	defer mp.mu.Unlock()
	if mp.utxoSet == nil {
		return fmt.Errorf("mempool has no utxo set")
	}
	confirmed := make(map[string]struct{})
	spent := make(map[string]struct{})
	for _, tx := range change.Connected {
		if tx == nil || len(tx.Hash) == 0 {
			continue
		}
		confirmed[string(tx.Hash)] = struct{}{}
		mp.event(tx, "confirmed", "")
		for _, input := range tx.Inputs {
			if input == nil {
				continue
			}
			spent[outpointKey(input.PrevTxHash, input.PrevTxIndex)] = struct{}{}
		}
	}
	seen := make(map[string]struct{})
	candidates := make([]*block.Transaction, 0, len(mp.transactions)+len(change.Disconnected))
	for _, entry := range mp.transactions {
		if entry == nil || entry.Transaction == nil {
			continue
		}
		tx := entry.Transaction
		if _, ok := confirmed[string(tx.Hash)]; ok {
			continue
		}
		if spendsConfirmed(tx, spent) {
			mp.event(tx, "invalidated_by_conflicting_spend", "input consumed by connected canonical transaction")
			continue
		}
		if _, ok := seen[string(tx.Hash)]; ok {
			continue
		}
		seen[string(tx.Hash)] = struct{}{}
		candidates = append(candidates, tx)
	}
	for _, tx := range change.Disconnected {
		mp.event(tx, "displaced", "")
		if tx == nil || tx.IsCoinbase() || len(tx.Hash) == 0 {
			continue
		}
		if _, ok := confirmed[string(tx.Hash)]; ok {
			continue
		}
		if spendsConfirmed(tx, spent) {
			mp.event(tx, "invalidated_by_conflicting_spend", "input consumed by connected canonical transaction")
			continue
		}
		if _, ok := seen[string(tx.Hash)]; ok {
			continue
		}
		seen[string(tx.Hash)] = struct{}{}
		candidates = append(candidates, tx)
	}
	sort.Slice(candidates, func(i, j int) bool {
		return bytes.Compare(candidates[i].Hash, candidates[j].Hash) < 0
	})
	accepted, err := mp.selectEligible(candidates)
	if err != nil {
		return err
	}
	for i, tx := range accepted {
		if _, present := mp.transactions[string(tx.Hash)]; !present {
			accepted[i] = cloneTransaction(tx)
			mp.event(tx, "recovered", "")
		}
	}
	mp.install(accepted)
	return nil
}

func (mp *Mempool) selectEligible(candidates []*block.Transaction) ([]*block.Transaction, error) {
	if len(candidates) == 0 {
		return nil, nil
	}
	staged := mp.utxoSet.Clone()
	producers := make(map[string]*TransactionEntry)
	lookup := func(id []byte) *TransactionEntry { return producers[string(id)] }
	pending := append([]*block.Transaction(nil), candidates...)
	var accepted []*block.Transaction
	for len(pending) > 0 {
		next := make([]*block.Transaction, 0)
		progressed := false
		for _, tx := range pending {
			if !mp.admits(staged, tx) {
				next = append(next, tx)
				continue
			}
			if _, _, err := pendingAncestors(tx, mp.utxoSet, lookup); err != nil {
				mp.event(tx, "rejected_following_contextual_revalidation", err.Error())
				continue
			}
			producerID := string(tx.Hash)
			if intent, ok := mp.intentKey(tx); ok {
				producerID = intent
			}
			if producers[producerID] != nil {
				mp.event(tx, "rejected_following_contextual_revalidation", "pending output identity already recovered")
				continue
			}
			one := &block.Block{Header: &block.Header{Height: 0}, Transactions: []*block.Transaction{tx}}
			if err := staged.ApplyBlock(one); err != nil {
				next = append(next, tx)
				continue
			}
			producers[producerID] = &TransactionEntry{Transaction: tx, Size: mp.calculateTransactionSize(tx)}
			accepted = append(accepted, tx)
			progressed = true
		}
		if !progressed {
			for _, tx := range next {
				reason := "recovery policy or dependency rejection"
				if err := staged.ValidateTransaction(tx); err != nil {
					reason = err.Error()
				}
				mp.event(tx, "rejected_following_contextual_revalidation", reason)
			}
			break
		}
		pending = next
	}
	return accepted, nil
}

func (mp *Mempool) admits(state *utxo.UTXOSet, tx *block.Transaction) bool {
	if tx == nil || tx.IsCoinbase() || state == nil {
		return false
	}
	if err := tx.IsValid(); err != nil {
		return false
	}
	if !bytes.Equal(tx.Hash, tx.CalculateHash()) {
		return false
	}
	size := mp.calculateTransactionSize(tx)
	if size == 0 || size > mp.maxTxSize {
		return false
	}
	if !mp.testMode {
		if err := state.ValidateTransaction(tx); err != nil {
			return false
		}
	}
	fee, err := mp.policyFee(state, tx)
	if err != nil || mp.validateFeeRate(tx, fee, size) != nil {
		return false
	}
	return true
}

func (mp *Mempool) install(txs []*block.Transaction) {
	prior := mp.transactions
	mp.transactions = make(map[string]*TransactionEntry, len(txs))
	mp.byIntent = make(map[string]*TransactionEntry)
	mp.spentByResidents = make(map[pendingOutpoint]int)
	mp.byFee = &TransactionHeapMin{}
	mp.byTime = &TimeHeap{}
	mp.currentSize = 0
	heap.Init(mp.byFee)
	heap.Init(mp.byTime)
	// Index the complete, previously validated replacement before pricing it.
	// Recovery pricing may need a parent later in this slice.
	now := time.Now()
	for _, tx := range txs {
		intent, _ := mp.intentKey(tx)
		entry := &TransactionEntry{
			Transaction: tx,
			Size:        mp.calculateTransactionSize(tx),
			Timestamp:   now,
			intentKey:   intent,
		}
		if resident := prior[string(tx.Hash)]; resident != nil {
			entry.Timestamp = resident.Timestamp
		}
		mp.indexEntry(string(tx.Hash), entry)
	}
	for _, tx := range txs {
		entry := mp.transactions[string(tx.Hash)]
		fee, err := mp.policyFee(mp.utxoSet, tx)
		if err == nil {
			entry.Fee = fee
			entry.FeeRate = mp.feeRateOf(fee, entry.Size)
		}
		mp.currentSize += entry.Size
		heap.Push(mp.byFee, entry)
		heap.Push(mp.byTime, entry)
	}
	if mp.currentSize > mp.maxSize {
		mp.evictDownToCap()
	}
}

func spendsConfirmed(tx *block.Transaction, spent map[string]struct{}) bool {
	if tx == nil {
		return false
	}
	for _, input := range tx.Inputs {
		if input == nil {
			continue
		}
		if _, ok := spent[outpointKey(input.PrevTxHash, input.PrevTxIndex)]; ok {
			return true
		}
	}
	return false
}

func outpointKey(hash []byte, index uint32) string {
	return fmt.Sprintf("%x:%d", hash, index)
}
