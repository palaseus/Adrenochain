package block

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"time"
)

func TestCanonicalPreimageSeparatesAmbiguousFields(t *testing.T) {
	prev := bytes.Repeat([]byte{0x11}, 32)
	next := bytes.Repeat([]byte{0x22}, 32)
	script := []byte{0xaa, 0xbb}
	absorbed := append([]byte{}, script...)
	absorbed = binary.BigEndian.AppendUint32(absorbed, 0x0c0d0e0f)
	absorbed = append(absorbed, next...)
	absorbed = binary.BigEndian.AppendUint32(absorbed, 0x11121314)
	absorbed = append(absorbed, 0xcc)

	two := &Transaction{
		Version: 1,
		Inputs: []*TxInput{
			{PrevTxHash: prev, PrevTxIndex: 0x01020304, ScriptSig: script, Sequence: 0x0c0d0e0f},
			{PrevTxHash: next, PrevTxIndex: 0x11121314, ScriptSig: []byte{0xcc}, Sequence: 0x21222324},
		},
		Outputs:  []*TxOutput{{Value: 7, ScriptPubKey: []byte{0xdd}}},
		LockTime: 9,
		Fee:      0,
	}
	one := &Transaction{
		Version: 1,
		Inputs: []*TxInput{
			{PrevTxHash: prev, PrevTxIndex: 0x01020304, ScriptSig: absorbed, Sequence: 0x21222324},
		},
		Outputs:  []*TxOutput{{Value: 7, ScriptPubKey: []byte{0xdd}}},
		LockTime: 9,
		Fee:      0,
	}
	if !bytes.Equal(legacyTransactionPreimage(two), legacyTransactionPreimage(one)) {
		t.Fatal("fixture no longer collides under the legacy concatenation")
	}
	if bytes.Equal(two.CalculateHash(), one.CalculateHash()) {
		t.Fatal("canonical transaction hash still collides")
	}

	shortPrev := bytes.Repeat([]byte{0x01}, 31)
	headerA := &Header{
		Version: 1, PrevBlockHash: shortPrev, MerkleRoot: bytes.Repeat([]byte{0x02}, 32),
		Timestamp: time.Unix(1_000, 0), Difficulty: 3, Nonce: 4, Height: 5,
	}
	headerB := &Header{
		Version: 1, PrevBlockHash: append(append([]byte{}, shortPrev...), 0x02),
		MerkleRoot: bytes.Repeat([]byte{0x02}, 31), Timestamp: time.Unix(1_000, 0),
		Difficulty: 3, Nonce: 4, Height: 5,
	}
	if !bytes.Equal(legacyHeaderPreimage(headerA), legacyHeaderPreimage(headerB)) {
		t.Fatal("fixture no longer collides under the legacy header concatenation")
	}
	blockA := &Block{Header: headerA}
	blockB := &Block{Header: headerB}
	if bytes.Equal(blockA.CalculateHash(), blockB.CalculateHash()) {
		t.Fatal("canonical block hash still collides")
	}
}

func TestCanonicalTransactionVector(t *testing.T) {
	tx := &Transaction{
		Version:  1,
		LockTime: 9,
		Fee:      0,
		Inputs: []*TxInput{{
			PrevTxHash:  bytes.Repeat([]byte{0x11}, 32),
			PrevTxIndex: 1,
			ScriptSig:   []byte{0xaa},
			Sequence:    2,
		}},
		Outputs: []*TxOutput{{Value: 7, ScriptPubKey: []byte{0xdd}}},
	}
	sum := sha256.Sum256(tx.CanonicalBytes())
	tx.Hash = sum[:]
	if !bytes.Equal(tx.Hash, tx.CalculateHash()) {
		t.Fatal("hash does not commit the canonical preimage")
	}
	const want = "ffe4370463deb3e74311331cb618727332f9822757bb2abf0c7f2d2dd14dd072"
	if hex.EncodeToString(tx.Hash) != want {
		t.Fatalf("canonical vector %x", tx.Hash)
	}
	if len(tx.Hash) != 32 {
		t.Fatalf("hash length %d", len(tx.Hash))
	}
	// Nil and empty scripts are the same bytes. A nil input element is not.
	empty := &Transaction{Version: 1, Inputs: []*TxInput{{}}, Outputs: []*TxOutput{{}}}
	missing := &Transaction{Version: 1, Inputs: []*TxInput{nil}, Outputs: []*TxOutput{{}}}
	if bytes.Equal(empty.CalculateHash(), missing.CalculateHash()) {
		t.Fatal("nil input collapsed into an empty input")
	}
}

func legacyTransactionPreimage(tx *Transaction) []byte {
	data := make([]byte, 0)
	var buf [8]byte
	binary.BigEndian.PutUint32(buf[:4], tx.Version)
	data = append(data, buf[:4]...)
	for _, input := range tx.Inputs {
		if input == nil {
			continue
		}
		data = append(data, input.PrevTxHash...)
		binary.BigEndian.PutUint32(buf[:4], input.PrevTxIndex)
		data = append(data, buf[:4]...)
		data = append(data, input.ScriptSig...)
		binary.BigEndian.PutUint32(buf[:4], input.Sequence)
		data = append(data, buf[:4]...)
	}
	for _, output := range tx.Outputs {
		if output == nil {
			continue
		}
		binary.BigEndian.PutUint64(buf[:], output.Value)
		data = append(data, buf[:]...)
		data = append(data, output.ScriptPubKey...)
	}
	binary.BigEndian.PutUint64(buf[:], tx.LockTime)
	data = append(data, buf[:]...)
	binary.BigEndian.PutUint64(buf[:], tx.Fee)
	data = append(data, buf[:]...)
	return data
}

func legacyHeaderPreimage(h *Header) []byte {
	data := make([]byte, 0)
	var buf [8]byte
	binary.BigEndian.PutUint32(buf[:4], h.Version)
	data = append(data, buf[:4]...)
	data = append(data, h.PrevBlockHash...)
	data = append(data, h.MerkleRoot...)
	binary.BigEndian.PutUint64(buf[:], uint64(h.Timestamp.Unix()))
	data = append(data, buf[:]...)
	binary.BigEndian.PutUint64(buf[:], h.Difficulty)
	data = append(data, buf[:]...)
	binary.BigEndian.PutUint64(buf[:], h.Nonce)
	data = append(data, buf[:]...)
	binary.BigEndian.PutUint64(buf[:], h.Height)
	data = append(data, buf[:]...)
	return data
}
