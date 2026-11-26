package txv2

import (
	"bytes"
	"encoding/hex"
	"os"
	"testing"
)

func TestIntentIDMatchesIndependentReference(t *testing.T) {
	raw, err := os.ReadFile("testdata/sample.hex")
	if err != nil {
		t.Fatal(err)
	}
	line, err := hex.DecodeString(string(bytes.TrimSpace(raw)))
	if err != nil {
		t.Fatal(err)
	}
	tx, err := Parse(line)
	if err != nil {
		t.Fatal(err)
	}
	id, err := ID(tx)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(id[:]) != "6fc31b624869c3870d3a214d2b1a76daf2d4e9dfb1abf39e68df9c678737286e" {
		t.Fatalf("txid changed %x", id)
	}
	wantText, err := os.ReadFile("testdata/intent_v2.hex")
	if err != nil {
		t.Fatal(err)
	}
	intent, err := IntentID(tx)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(intent[:]) != string(bytes.TrimSpace(wantText)) {
		t.Fatalf("intent %x", intent)
	}
	if intent == id {
		t.Fatal("intent identifier equals the witness-committing identifier")
	}
	other := *tx
	other.Inputs = append([]Input(nil), tx.Inputs...)
	other.Inputs[0].Witness.Body = append([]byte(nil), tx.Inputs[0].Witness.Body...)
	other.Inputs[0].Witness.Body[len(other.Inputs[0].Witness.Body)-1] ^= 1
	changed, err := ID(&other)
	if err != nil {
		t.Fatal(err)
	}
	stable, err := IntentID(&other)
	if err != nil {
		t.Fatal(err)
	}
	if changed == id {
		t.Fatal("witness change did not change the codec identifier")
	}
	if stable != intent {
		t.Fatal("witness change changed the intent identifier")
	}
}
