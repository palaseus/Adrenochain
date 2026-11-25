package block

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// independentMerkle repeats the normative pairing in this test only.
// It does not call MerkleRoot.
func independentMerkle(leaves [][]byte) []byte {
	if len(leaves) == 0 {
		sum := sha256.Sum256(nil)
		return sum[:]
	}
	level := make([][]byte, len(leaves))
	for i, leaf := range leaves {
		level[i] = append([]byte(nil), leaf...)
	}
	for len(level) > 1 {
		if len(level)%2 == 1 {
			level = append(level, append([]byte(nil), level[len(level)-1]...))
		}
		next := make([][]byte, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			buf := append(append([]byte{}, level[i]...), level[i+1]...)
			sum := sha256.Sum256(buf)
			next[i/2] = sum[:]
		}
		level = next
	}
	return level[0]
}

func TestMerklePairVectorAndStaleHash(t *testing.T) {
	const empty = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	const pair = "5189c77d29fe5d546a045ec46986852785fea5c13ac7da9c115ff5fb6edf817c"
	gotEmpty, err := MerkleRoot(nil)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(gotEmpty) != empty {
		t.Fatalf("empty root %x", gotEmpty)
	}
	left := bytes.Repeat([]byte{0x11}, 32)
	right := bytes.Repeat([]byte{0x22}, 32)
	sum := sha256.Sum256(append(append([]byte{}, left...), right...))
	if hex.EncodeToString(sum[:]) != pair {
		t.Fatalf("pair vector %x", sum[:])
	}

	txA := &Transaction{Version: 1, LockTime: 1, Fee: 1, Outputs: []*TxOutput{{Value: 1, ScriptPubKey: []byte{0x01}}}}
	txB := &Transaction{Version: 1, LockTime: 2, Fee: 1, Outputs: []*TxOutput{{Value: 2, ScriptPubKey: []byte{0x02}}}}
	txC := &Transaction{Version: 1, LockTime: 3, Fee: 1, Outputs: []*TxOutput{{Value: 3, ScriptPubKey: []byte{0x03}}}}
	stale := bytes.Repeat([]byte{0xab}, 32)
	txA.Hash = append([]byte(nil), stale...)
	root, err := MerkleRoot([]*Transaction{txA})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(root, txA.CalculateHash()) || bytes.Equal(root, stale) {
		t.Fatal("single-transaction root followed the stored hash")
	}
	if !bytes.Equal((&Block{Transactions: []*Transaction{txA}}).CalculateMerkleRoot(), root) {
		t.Fatal("block root diverged from MerkleRoot")
	}

	leaves := [][]byte{txA.CalculateHash(), txB.CalculateHash(), txC.CalculateHash()}
	odd, err := MerkleRoot([]*Transaction{txA, txB, txC})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(odd, independentMerkle(leaves)) {
		t.Fatalf("odd root diverged")
	}
	even, err := MerkleRoot([]*Transaction{txA, txB})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(even, independentMerkle(leaves[:2])) {
		t.Fatal("even root diverged")
	}
	mutated := *txA
	mutated.Fee = 9
	changed, err := MerkleRoot([]*Transaction{&mutated})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed, root) {
		t.Fatal("mutated transaction kept the merkle root")
	}

	duplicate := *txC
	if _, err := MerkleRoot([]*Transaction{txA, txB, txC, &duplicate}); err == nil {
		t.Fatal("duplicate terminal transaction was accepted")
	}
	if _, err := MerkleRoot([]*Transaction{txA, txB, txC}); err != nil {
		t.Fatal(err)
	}
}
