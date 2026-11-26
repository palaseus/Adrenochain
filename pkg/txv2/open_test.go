package txv2

import "testing"

func TestOpenLegacySampleDoesNotChangeEncoding(t *testing.T) {
	tx := sampleTx()
	raw, err := Marshal(tx)
	if err != nil {
		t.Fatal(err)
	}
	mat, err := OpenWitness(tx.Inputs[0].Witness)
	if err != nil {
		t.Fatal(err)
	}
	if mat.Type != WitLegacy || len(mat.Public) != SecpPubLen || len(mat.Signature) != SecpSigLen {
		t.Fatalf("material %+v", mat)
	}
	again, err := Marshal(tx)
	if err != nil || string(again) != string(raw) {
		t.Fatal("opening the witness changed the encoding")
	}
}
