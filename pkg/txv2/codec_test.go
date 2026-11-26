package txv2

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"os"
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
)

func TestFrozenV1Unchanged(t *testing.T) {
	tx := &block.Transaction{
		Version:  1,
		LockTime: 9,
		Fee:      0,
		Inputs: []*block.TxInput{{
			PrevTxHash:  bytes.Repeat([]byte{0x11}, 32),
			PrevTxIndex: 1,
			ScriptSig:   []byte{0xaa},
			Sequence:    2,
		}},
		Outputs: []*block.TxOutput{{
			Value:        7,
			ScriptPubKey: []byte{0xdd},
		}},
	}
	sum := sha256.Sum256(tx.CanonicalBytes())
	const frozen = "ffe4370463deb3e74311331cb618727332f9822757bb2abf0c7f2d2dd14dd072"
	if hex.EncodeToString(sum[:]) != frozen {
		t.Fatalf("V1 identifier changed: %x", sum)
	}
	if _, err := Parse(tx.CanonicalBytes()); err == nil {
		t.Fatal("V1 canonical bytes were accepted as V2")
	}
}

func TestSampleRoundTrip(t *testing.T) {
	tx := sampleTx()
	raw, err := Marshal(tx)
	if err != nil {
		t.Fatal(err)
	}
	if raw[25] != 0 || raw[26] != 0 || raw[27] != 0 || raw[28] != 2 {
		t.Fatalf("version bytes %x", raw[25:29])
	}
	want, err := os.ReadFile("testdata/sample.hex")
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(raw) != string(bytes.TrimSpace(want)) {
		t.Fatalf("encoding disagrees with the frozen python vector")
	}
	back, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Marshal(back)
	if err != nil || !bytes.Equal(again, raw) {
		t.Fatalf("round trip %v", err)
	}
	id, err := ID(tx)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if id != sum {
		t.Fatal("identifier is not the encoding hash")
	}
	mut := append([]byte(nil), raw...)
	mut[len(mut)-1] ^= 1
	mutTx, err := Parse(mut)
	if err != nil {
		t.Fatal(err)
	}
	mutID, err := ID(mutTx)
	if err != nil || mutID == id {
		t.Fatal("mutated data output kept the identifier")
	}
	if _, err := Sighash(tx, 0, bytes.Repeat([]byte{0x22}, 32)); !errors.Is(err, ErrAuth) {
		t.Fatalf("wrong network: %v", err)
	}
	dig, err := Sighash(tx, 0, tx.Network[:])
	if err != nil {
		t.Fatal(err)
	}
	mutDig, err := Sighash(mutTx, 0, mutTx.Network[:])
	if err != nil || mutDig == dig {
		t.Fatal("sighash ignored the mutated output")
	}
	if err := Conservation([]uint64{2000}, tx); err != nil {
		t.Fatal(err)
	}
	if err := Conservation([]uint64{2000}, feeTx(tx, 1001)); !errors.Is(err, ErrMoney) {
		t.Fatalf("low fee: %v", err)
	}
	if err := CheckSpend(OutMLDSA, WitLegacy); !errors.Is(err, ErrAuth) {
		t.Fatalf("downgrade: %v", err)
	}
	if err := CheckSpend(OutHybrid, WitMLDSA); !errors.Is(err, ErrAuth) {
		t.Fatalf("hybrid fallback: %v", err)
	}
	if err := CheckSpend(OutData, WitLegacy); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("data spend: %v", err)
	}
	if err := CheckSpend(OutProof, WitProof); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("proof spend: %v", err)
	}
	res, err := Account(raw, tx)
	if err != nil || res.Bytes != len(raw) || res.SigOps != 1 || res.DataBytes != DigestLen {
		t.Fatalf("resources %+v %v", res, err)
	}
	draft := DraftNetworkID()
	const devnet = "018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4"
	if hex.EncodeToString(draft[:]) == devnet {
		t.Fatal("draft network id equals the frozen devnet digest")
	}
}

func TestRejects(t *testing.T) {
	raw, err := Marshal(sampleTx())
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		edit func([]byte) []byte
		want error
	}{
		{"unknown version", func(b []byte) []byte {
			binary.BigEndian.PutUint32(b[25:29], 1)
			return b
		}, ErrUnsupported},
		{"input count", func(b []byte) []byte {
			binary.BigEndian.PutUint32(b[77:81], MaxInputs+1)
			return b
		}, ErrMalformed},
		{"trailing", func(b []byte) []byte { return append(b, 0) }, ErrMalformed},
		{"proof output", func(b []byte) []byte {
			binary.BigEndian.PutUint16(b[len(b)-42:len(b)-40], OutProof)
			return b
		}, ErrUnsupported},
		{"nonzero data", func(b []byte) []byte {
			binary.BigEndian.PutUint64(b[len(b)-40:len(b)-32], 1)
			return b
		}, ErrMoney},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf := append([]byte(nil), raw...)
			_, err := Parse(tc.edit(buf))
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v", err)
			}
		})
	}
	over := sampleTx()
	over.Outputs = []Output{
		{Type: OutLegacy, Value: math.MaxUint64, Body: bytes.Repeat([]byte{0x44}, 20)},
		{Type: OutLegacy, Value: math.MaxUint64, Body: bytes.Repeat([]byte{0x44}, 20)},
	}
	if _, err := Marshal(over); !errors.Is(err, ErrMoney) {
		t.Fatalf("overflow: %v", err)
	}
	dust := sampleTx()
	dust.Outputs[0].Value = Dust - 1
	if _, err := Marshal(dust); !errors.Is(err, ErrMoney) {
		t.Fatalf("dust: %v", err)
	}
	dup := sampleTx()
	dup.Inputs = append(dup.Inputs, dup.Inputs[0])
	if _, err := Marshal(dup); !errors.Is(err, ErrMalformed) {
		t.Fatalf("duplicate: %v", err)
	}
	empty := sampleTx()
	empty.Inputs = nil
	if _, err := Marshal(empty); !errors.Is(err, ErrMalformed) {
		t.Fatalf("no inputs: %v", err)
	}
	if _, err := Parse(nil); !errors.Is(err, ErrMalformed) {
		t.Fatalf("empty: %v", err)
	}
	huge := bytes.Repeat([]byte{0}, MaxTxBytes+1)
	if _, err := Parse(huge); !errors.Is(err, ErrMalformed) {
		t.Fatalf("oversize buffer: %v", err)
	}
	stripped := append([]byte(nil), hybridBody()...)
	// Signature count is the u16 after the two public keys.
	// Force that count to 1. The following bytes then fail the second signature.
	off := 4 + 2 + 2 + (2 + 2 + SecpPubLen) + (2 + 2 + MLDSAPubLen)
	binary.BigEndian.PutUint16(stripped[off:off+2], 1)
	tx := sampleTx()
	tx.Inputs[0].Witness = Witness{Type: WitHybrid, Body: stripped}
	if _, err := Marshal(tx); !errors.Is(err, ErrAuth) {
		t.Fatalf("stripped hybrid: %v", err)
	}
	swapped := hybridBody()
	binary.BigEndian.PutUint16(swapped[8:10], AlgMLDSA65)
	tx.Inputs[0].Witness = Witness{Type: WitHybrid, Body: swapped}
	if _, err := Marshal(tx); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("algorithm substitution: %v", err)
	}
	if _, err := witnessBody(WitProof, []byte{1}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("proof witness: %v", err)
	}
}

func sampleTx() *Tx {
	var tx Tx
	for i := range tx.Network {
		tx.Network[i] = 0x11
	}
	tx.LockTime = 9
	tx.Fee = 100
	var prev [DigestLen]byte
	for i := range prev {
		prev[i] = 0x22
	}
	tx.Inputs = []Input{{
		Prev:     prev,
		Index:    1,
		Sequence: 2,
		Witness:  Witness{Type: WitLegacy, Body: bytes.Repeat([]byte{0x33}, LegacyWitLen)},
	}}
	tx.Outputs = []Output{
		{Type: OutLegacy, Value: 1000, Body: bytes.Repeat([]byte{0x44}, LegacyScriptLen)},
		{Type: OutData, Value: 0, Body: bytes.Repeat([]byte{0x55}, DigestLen)},
	}
	return &tx
}

func feeTx(tx *Tx, fee uint64) *Tx {
	cp := *tx
	cp.Fee = fee
	cp.Inputs = append([]Input(nil), tx.Inputs...)
	cp.Outputs = append([]Output(nil), tx.Outputs...)
	return &cp
}

func hybridBody() []byte {
	buf := make([]byte, 0, 6000)
	buf = binary.BigEndian.AppendUint32(buf, 1)
	buf = binary.BigEndian.AppendUint16(buf, SuiteHybrid)
	buf = binary.BigEndian.AppendUint16(buf, 2)
	buf = binary.BigEndian.AppendUint16(buf, AlgSecp256k1)
	buf = binary.BigEndian.AppendUint16(buf, SecpPubLen)
	buf = append(buf, bytes.Repeat([]byte{0x01}, SecpPubLen)...)
	buf = binary.BigEndian.AppendUint16(buf, AlgMLDSA65)
	buf = binary.BigEndian.AppendUint16(buf, MLDSAPubLen)
	buf = append(buf, bytes.Repeat([]byte{0x02}, MLDSAPubLen)...)
	buf = binary.BigEndian.AppendUint16(buf, 2)
	buf = binary.BigEndian.AppendUint16(buf, AlgSecp256k1)
	buf = binary.BigEndian.AppendUint16(buf, SecpSigLen)
	buf = append(buf, bytes.Repeat([]byte{0x03}, SecpSigLen)...)
	buf = binary.BigEndian.AppendUint16(buf, AlgMLDSA65)
	buf = binary.BigEndian.AppendUint16(buf, MLDSASigLen)
	buf = append(buf, bytes.Repeat([]byte{0x04}, MLDSASigLen)...)
	return buf
}
