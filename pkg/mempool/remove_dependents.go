package mempool

func producerKey(entry *TransactionEntry) string {
	if entry.intentKey != "" {
		return entry.intentKey
	}
	return string(entry.Transaction.Hash)
}

// removeUnavailableDescendants follows only dependencies affected by a
// removal. A child can still spend a removed producer's canonical output.
func (mp *Mempool) removeUnavailableDescendants(removedProducers map[string]bool) int {
	var removed int
	for len(removedProducers) != 0 {
		next := make(map[string]bool)
		for _, entry := range mp.transactions {
			for _, input := range entry.Transaction.Inputs {
				if input == nil || !removedProducers[string(input.PrevTxHash)] {
					continue
				}
				if mp.utxoSet != nil && mp.utxoSet.GetUTXO(input.PrevTxHash, input.PrevTxIndex) != nil {
					continue
				}
				next[producerKey(entry)] = true
				mp.removeEntry(entry, "rejected_following_contextual_revalidation", "pending producer removed and output unavailable")
				removed++
				break
			}
		}
		removedProducers = next
	}
	return removed
}
