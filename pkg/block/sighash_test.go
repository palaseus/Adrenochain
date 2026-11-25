package block

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

// manualSighash is an independent encoding of sighash version 1.
// It does not call SigningDigest or the production append helpers.
func manualSighash(tx *Transaction, inputIndex int, networkID []byte) []byte {
	buf := make([]byte, 0)
	put64 := func(v uint64) {
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], v)
		buf = append(buf, b[:]...)
	}
	put32 := func(v uint32) {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], v)
		buf = append(buf, b[:]...)
	}
	putBytes := func(v []byte) {
		put64(uint64(len(v)))
		buf = append(buf, v...)
	}
	domain := []byte(SighashDomain)
	put64(uint64(len(domain)))
	buf = append(buf, domain...)
	put32(SighashFormatVersion)
	put32(SighashAll)
	putBytes(networkID)
	put32(tx.Version)
	put64(tx.LockTime)
	put64(tx.Fee)
	put32(uint32(inputIndex))
	put64(uint64(len(tx.Inputs)))
	for _, input := range tx.Inputs {
		if input == nil {
			buf = append(buf, 0)
			continue
		}
		buf = append(buf, 1)
		putBytes(input.PrevTxHash)
		put32(input.PrevTxIndex)
		put32(input.Sequence)
	}
	put64(uint64(len(tx.Outputs)))
	for _, output := range tx.Outputs {
		if output == nil {
			buf = append(buf, 0)
			continue
		}
		buf = append(buf, 1)
		put64(output.Value)
		putBytes(output.ScriptPubKey)
	}
	sum := sha256.Sum256(buf)
	return sum[:]
}

func TestSighashVectorMatchesIndependentEncoding(t *testing.T) {
	network := bytes.Repeat([]byte{0xA1}, NetworkIDSize)
	tx := &Transaction{
		Version:  1,
		LockTime: 9,
		Fee:      3,
		Inputs: []*TxInput{{
			PrevTxHash:  bytes.Repeat([]byte{0x11}, 32),
			PrevTxIndex: 1,
			ScriptSig:   []byte{0xee},
			Sequence:    2,
		}},
		Outputs: []*TxOutput{{Value: 7, ScriptPubKey: []byte{0xdd}}},
	}
	want := manualSighash(tx, 0, network)
	got, err := SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("implementation %x independent %x", got, want)
	}
	const frozen = "b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a"
	if hex.EncodeToString(want) != frozen {
		t.Fatalf("frozen vector %x", want)
	}
	otherNet := bytes.Repeat([]byte{0xA2}, NetworkIDSize)
	other, err := SigningDigest(tx, 0, otherNet)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(other, got) {
		t.Fatal("network identity is not in the sighash")
	}
	tx.Version = 2
	changed, err := SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed, got) {
		t.Fatal("version is not in the sighash")
	}
	tx.Version = 1
	tx.Fee = 4
	changed, err = SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed, got) {
		t.Fatal("declared fee is not in the sighash")
	}
	tx.Fee = 3
	tx.LockTime = 10
	changed, err = SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed, got) {
		t.Fatal("lock time is not in the sighash")
	}
	tx.LockTime = 9
	tx.Outputs[0].Value = 8
	changed, err = SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed, got) {
		t.Fatal("output amount is not in the sighash")
	}
	tx.Outputs[0].Value = 7
	tx.Outputs[0].ScriptPubKey = []byte{0xde}
	changed, err = SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed, got) {
		t.Fatal("output script is not in the sighash")
	}
	tx.Outputs[0].ScriptPubKey = []byte{0xdd}
	tx.Inputs[0].PrevTxHash = bytes.Repeat([]byte{0x12}, 32)
	changed, err = SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed, got) {
		t.Fatal("input reference is not in the sighash")
	}
	tx.Inputs[0].PrevTxHash = bytes.Repeat([]byte{0x11}, 32)
	tx.Inputs[0].ScriptSig = []byte{0xef}
	changed, err = SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(changed, got) {
		t.Fatal("scriptSig must not enter the sighash")
	}
	if _, err := SigningDigest(tx, 0, nil); err == nil {
		t.Fatal("missing network identity was accepted")
	}
	if _, err := SigningDigest(tx, 1, network); err == nil {
		t.Fatal("missing input index was accepted")
	}
}

func TestSighashInputOrderAndRoundTrip(t *testing.T) {
	network := bytes.Repeat([]byte{0xA1}, NetworkIDSize)
	first := &TxInput{PrevTxHash: bytes.Repeat([]byte{0x01}, 32), PrevTxIndex: 1, Sequence: 2}
	second := &TxInput{PrevTxHash: bytes.Repeat([]byte{0x02}, 32), PrevTxIndex: 3, Sequence: 4}
	tx := &Transaction{
		Version: 1,
		Inputs:  []*TxInput{first, second},
		Outputs: []*TxOutput{
			{Value: 5, ScriptPubKey: []byte{0x0a}},
			{Value: 6, ScriptPubKey: []byte{0x0b}},
		},
		Fee: 1,
	}
	a, err := SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	b, err := SigningDigest(tx, 1, network)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, b) {
		t.Fatal("input index did not change the sighash")
	}
	tx.Inputs = []*TxInput{second, first}
	swapped, err := SigningDigest(tx, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(swapped, a) {
		t.Fatal("input order did not change the sighash")
	}
	tx.Inputs = []*TxInput{first, second}
	// The identifier is not part of the sighash. Wire serialization still
	// requires it, and the commitment must survive that round trip.
	tx.Hash = tx.CalculateHash()
	raw, err := tx.Serialize()
	if err != nil {
		t.Fatal(err)
	}
	back := &Transaction{}
	if err := back.Deserialize(raw); err != nil {
		t.Fatal(err)
	}
	again, err := SigningDigest(back, 0, network)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, a) {
		t.Fatal("deserialization changed the sighash")
	}
	if !bytes.Equal(again, manualSighash(back, 0, network)) {
		t.Fatal("round trip diverged from the independent encoding")
	}
}

func TestSighashDeterministicAcrossProcesses(t *testing.T) {
	network := bytes.Repeat([]byte{0xA1}, NetworkIDSize)
	tx := &Transaction{
		Version:  1,
		LockTime: 9,
		Fee:      3,
		Inputs: []*TxInput{{
			PrevTxHash:  bytes.Repeat([]byte{0x11}, 32),
			PrevTxIndex: 1,
			ScriptSig:   []byte{0xee},
			Sequence:    2,
		}},
		Outputs: []*TxOutput{{Value: 7, ScriptPubKey: []byte{0xdd}}},
	}
	const frozen = "b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a"
	if os.Getenv("ADRENOCHAIN_SIGHASH_CHILD") == "1" {
		got, err := SigningDigest(tx, 0, network)
		if err != nil {
			fmt.Fprintf(os.Stderr, "child digest: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("SIGHASH %x\n", got)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run", "^TestSighashDeterministicAcrossProcesses$")
	cmd.Env = append(os.Environ(), "ADRENOCHAIN_SIGHASH_CHILD=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child process: %v\n%s", err, out)
	}
	if !bytes.Contains(out, []byte("SIGHASH "+frozen)) {
		t.Fatalf("child digest mismatch:\n%s", out)
	}
	want := manualSighash(tx, 0, network)
	if hex.EncodeToString(want) != frozen {
		t.Fatalf("parent independent encoding %x", want)
	}
}
