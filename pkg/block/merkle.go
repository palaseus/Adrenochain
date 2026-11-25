package block

import (
	"crypto/sha256"
	"fmt"
)

// Merkle leaves are the canonical transaction identifiers from CalculateHash.
// A stored Transaction.Hash is not a leaf. Mining and validation therefore
// cannot diverge when that field is stale or attacker-supplied.
//
// An empty transaction list has no consensus meaning. Its root is SHA-256 of
// the empty string so a structurally empty block still has a 32-byte header
// field. Consensus rejects a block with no transactions before accepting it.
//
// Internal nodes are SHA-256(left || right), each child 32 bytes. An odd
// level duplicates its last element only after the level is checked. A level
// that already contains an identical pair is rejected. That is the duplicated
// terminal-leaf ambiguity: [A,B,C] and [A,B,C,C] would otherwise share a root.

// MerkleRoot returns the normative transaction commitment.
func MerkleRoot(txs []*Transaction) ([]byte, error) {
	if len(txs) == 0 {
		sum := sha256.Sum256(nil)
		return sum[:], nil
	}
	level := make([][]byte, len(txs))
	for i, tx := range txs {
		if tx == nil {
			return nil, fmt.Errorf("nil transaction at index %d", i)
		}
		level[i] = append([]byte(nil), tx.CalculateHash()...)
	}
	for len(level) > 1 {
		for i := 0; i+1 < len(level); i += 2 {
			if bytesEqual(level[i], level[i+1]) {
				return nil, fmt.Errorf("ambiguous merkle pair at position %d", i)
			}
		}
		if len(level)%2 == 1 {
			level = append(level, append([]byte(nil), level[len(level)-1]...))
		}
		next := make([][]byte, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			combined := make([]byte, 0, len(level[i])+len(level[i+1]))
			combined = append(combined, level[i]...)
			combined = append(combined, level[i+1]...)
			sum := sha256.Sum256(combined)
			next[i/2] = sum[:]
		}
		level = next
	}
	return level[0], nil
}
