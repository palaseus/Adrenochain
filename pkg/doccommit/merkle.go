package doccommit

import (
	"bytes"
	"crypto/sha256"
	"fmt"
)

const (
	leafDomain = "ADRENOCHAIN_DOC_LEAF_V1"
	nodeDomain = "ADRENOCHAIN_DOC_NODE_V1"
	// MaxLeaves is the largest document set this verifier will build.
	MaxLeaves = 1024
	// MaxSteps is the longest accepted inclusion path.
	MaxSteps = 32
	// MaxTxLeaves bounds a transaction-inclusion path.
	// It is an application bound, not a consensus block-size rule.
	MaxTxLeaves = 1 << 20
)

// DocumentRoot commits an ordered set of document commitments.
// Order is significant. Any duplicate commitment is rejected, not only an
// adjacent one. An odd trailing commitment is promoted unchanged. It is not
// hashed with itself. An empty set is rejected.
func DocumentRoot(commitments [][]byte) ([32]byte, error) {
	level, err := documentLeaves(commitments)
	if err != nil {
		return [32]byte{}, err
	}
	for len(level) > 1 {
		level = foldDocument(level)
	}
	var out [32]byte
	copy(out[:], level[0])
	return out, nil
}

// DocumentProof returns the sibling hashes for commitments[index].
// A promoted odd leaf contributes no sibling.
func DocumentProof(commitments [][]byte, index int) ([][]byte, [32]byte, error) {
	level, err := documentLeaves(commitments)
	if err != nil {
		return nil, [32]byte{}, err
	}
	if index < 0 || index >= len(level) {
		return nil, [32]byte{}, fmt.Errorf("%w: leaf index", errProof)
	}
	var steps [][]byte
	idx := index
	for len(level) > 1 {
		if idx == len(level)-1 && len(level)%2 == 1 {
			idx = (len(level) - 1) / 2
			level = foldDocument(level)
			continue
		}
		var sibling []byte
		if idx%2 == 0 {
			sibling = level[idx+1]
		} else {
			sibling = level[idx-1]
		}
		steps = append(steps, append([]byte(nil), sibling...))
		idx = idx / 2
		level = foldDocument(level)
	}
	if len(steps) > MaxSteps {
		return nil, [32]byte{}, fmt.Errorf("%w: proof is too long", errProof)
	}
	var root [32]byte
	copy(root[:], level[0])
	return steps, root, nil
}

// VerifyDocumentProof checks one commitment against a document-set root.
// count is the original leaf count. Sibling position is implied by index.
func VerifyDocumentProof(commitment []byte, index, count int, steps [][]byte, root []byte) error {
	if len(commitment) != 32 || len(root) != 32 {
		return fmt.Errorf("%w: commitment length", errProof)
	}
	if count < 1 || count > MaxLeaves || index < 0 || index >= count {
		return fmt.Errorf("%w: leaf position", errProof)
	}
	if len(steps) > MaxSteps {
		return fmt.Errorf("%w: proof is too long", errProof)
	}
	for _, step := range steps {
		if len(step) != 32 {
			return fmt.Errorf("%w: sibling length", errProof)
		}
	}
	var c [32]byte
	copy(c[:], commitment)
	node := documentLeaf(c)
	var got [32]byte
	copy(got[:], node[:])
	used := 0
	width := count
	idx := index
	for width > 1 {
		if idx == width-1 && width%2 == 1 {
			idx = (width - 1) / 2
			width = (width + 1) / 2
			continue
		}
		if used >= len(steps) {
			return fmt.Errorf("%w: truncated document path", errProof)
		}
		sib := steps[used]
		used++
		if idx%2 == 0 {
			got = documentNode(got[:], sib)
		} else {
			got = documentNode(sib, got[:])
		}
		idx = idx / 2
		width = (width + 1) / 2
	}
	if used != len(steps) || idx != 0 || !bytes.Equal(got[:], root) {
		return fmt.Errorf("%w: document path", errProof)
	}
	return nil
}

func documentLeaves(commitments [][]byte) ([][]byte, error) {
	if len(commitments) == 0 {
		return nil, fmt.Errorf("%w: empty document set", errProof)
	}
	if len(commitments) > MaxLeaves {
		return nil, fmt.Errorf("%w: too many documents", errProof)
	}
	seen := make(map[[32]byte]struct{}, len(commitments))
	level := make([][]byte, len(commitments))
	for i, c := range commitments {
		if len(c) != 32 {
			return nil, fmt.Errorf("%w: commitment length", errProof)
		}
		var key [32]byte
		copy(key[:], c)
		if _, ok := seen[key]; ok {
			return nil, fmt.Errorf("%w: duplicate commitment", errProof)
		}
		seen[key] = struct{}{}
		leaf := documentLeaf(key)
		level[i] = append([]byte(nil), leaf[:]...)
	}
	return level, nil
}

func foldDocument(level [][]byte) [][]byte {
	next := make([][]byte, 0, (len(level)+1)/2)
	for i := 0; i < len(level); i += 2 {
		if i+1 == len(level) {
			next = append(next, level[i])
			break
		}
		n := documentNode(level[i], level[i+1])
		next = append(next, append([]byte(nil), n[:]...))
	}
	return next
}

func documentLeaf(c [32]byte) [32]byte {
	h := sha256.New()
	writeDomain(h, leafDomain)
	writeU32(h, Version)
	_, _ = h.Write(c[:])
	return sum(h)
}

func documentNode(left, right []byte) [32]byte {
	h := sha256.New()
	writeDomain(h, nodeDomain)
	_, _ = h.Write(left)
	_, _ = h.Write(right)
	return sum(h)
}

// TransactionRoot is the native transaction Merkle root.
// Leaves are 32-byte transaction identifiers, not stored hash fields and not
// document commitments. Internal nodes are SHA-256(left || right) with no
// domain string. An odd level duplicates its last element only after the
// level is checked for an identical adjacent pair. A level that already
// contains such a pair is rejected. The empty list hashes as SHA-256 of the
// empty string, matching block.MerkleRoot. Consensus still rejects an empty
// block before acceptance. This function does not accept or reject blocks.
func TransactionRoot(leaves [][]byte) ([]byte, error) {
	if len(leaves) == 0 {
		sum := sha256.Sum256(nil)
		return sum[:], nil
	}
	if len(leaves) > MaxTxLeaves {
		return nil, fmt.Errorf("%w: too many transactions", errProof)
	}
	level := make([][]byte, len(leaves))
	for i, leaf := range leaves {
		if len(leaf) != 32 {
			return nil, fmt.Errorf("%w: transaction identifier length", errProof)
		}
		level[i] = append([]byte(nil), leaf...)
	}
	for len(level) > 1 {
		for i := 0; i+1 < len(level); i += 2 {
			if bytes.Equal(level[i], level[i+1]) {
				return nil, fmt.Errorf("%w: ambiguous merkle pair", errProof)
			}
		}
		if len(level)%2 == 1 {
			level = append(level, append([]byte(nil), level[len(level)-1]...))
		}
		next := make([][]byte, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			h := sha256.New()
			_, _ = h.Write(level[i])
			_, _ = h.Write(level[i+1])
			sum := h.Sum(nil)
			next[i/2] = sum
		}
		level = next
	}
	return append([]byte(nil), level[0]...), nil
}

// TransactionProof builds a native transaction inclusion path.
// The sibling of a duplicated odd tail is implied and is not a proof step.
func TransactionProof(leaves [][]byte, index int) ([][]byte, []byte, error) {
	if len(leaves) == 0 || len(leaves) > MaxTxLeaves {
		return nil, nil, fmt.Errorf("%w: transaction set", errProof)
	}
	if index < 0 || index >= len(leaves) {
		return nil, nil, fmt.Errorf("%w: transaction index", errProof)
	}
	level := make([][]byte, len(leaves))
	for i, leaf := range leaves {
		if len(leaf) != 32 {
			return nil, nil, fmt.Errorf("%w: transaction identifier length", errProof)
		}
		level[i] = append([]byte(nil), leaf...)
	}
	var steps [][]byte
	idx := index
	for len(level) > 1 {
		for i := 0; i+1 < len(level); i += 2 {
			if bytes.Equal(level[i], level[i+1]) {
				return nil, nil, fmt.Errorf("%w: ambiguous merkle pair", errProof)
			}
		}
		n := len(level)
		if idx == n-1 && n%2 == 1 {
			idx = idx / 2
		} else {
			var sibling []byte
			if idx%2 == 0 {
				sibling = level[idx+1]
			} else {
				sibling = level[idx-1]
			}
			steps = append(steps, append([]byte(nil), sibling...))
			idx = idx / 2
		}
		if n%2 == 1 {
			level = append(level, append([]byte(nil), level[n-1]...))
		}
		next := make([][]byte, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			h := sha256.New()
			_, _ = h.Write(level[i])
			_, _ = h.Write(level[i+1])
			next[i/2] = h.Sum(nil)
		}
		level = next
	}
	if len(steps) > MaxSteps {
		return nil, nil, fmt.Errorf("%w: proof is too long", errProof)
	}
	return steps, append([]byte(nil), level[0]...), nil
}

// VerifyTransactionProof checks one 32-byte transaction identifier.
// A self-sibling created by odd-level padding is implied by width and index.
// An explicit extra copy of that sibling is rejected because the step count
// would not match. An explicit sibling equal to the node on a real pair is
// the ambiguous-pair case and is rejected.
func VerifyTransactionProof(leaf []byte, index, count int, steps [][]byte, root []byte) error {
	if len(leaf) != 32 || len(root) != 32 {
		return fmt.Errorf("%w: transaction identifier length", errProof)
	}
	if count < 1 || count > MaxTxLeaves || index < 0 || index >= count {
		return fmt.Errorf("%w: transaction index", errProof)
	}
	if len(steps) > MaxSteps {
		return fmt.Errorf("%w: proof is too long", errProof)
	}
	for _, step := range steps {
		if len(step) != 32 {
			return fmt.Errorf("%w: sibling length", errProof)
		}
	}
	node := append([]byte(nil), leaf...)
	used := 0
	width := count
	idx := index
	for width > 1 {
		if idx == width-1 && width%2 == 1 {
			h := sha256.New()
			_, _ = h.Write(node)
			_, _ = h.Write(node)
			node = h.Sum(nil)
			idx = idx / 2
			width = (width + 1) / 2
			continue
		}
		if used >= len(steps) {
			return fmt.Errorf("%w: truncated transaction path", errProof)
		}
		sib := steps[used]
		used++
		if bytes.Equal(node, sib) {
			return fmt.Errorf("%w: ambiguous merkle pair", errProof)
		}
		h := sha256.New()
		if idx%2 == 0 {
			_, _ = h.Write(node)
			_, _ = h.Write(sib)
		} else {
			_, _ = h.Write(sib)
			_, _ = h.Write(node)
		}
		node = h.Sum(nil)
		idx = idx / 2
		width = (width + 1) / 2
	}
	if used != len(steps) || idx != 0 || !bytes.Equal(node, root) {
		return fmt.Errorf("%w: transaction path", errProof)
	}
	return nil
}
