package txv2

import (
	"bytes"
	"encoding/hex"
	"os"
	"testing"
)

func FuzzParse(f *testing.F) {
	raw, err := os.ReadFile("testdata/sample.hex")
	if err != nil {
		f.Fatal(err)
	}
	seed, err := hex.DecodeString(string(bytes.TrimSpace(raw)))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(seed)
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > MaxTxBytes {
			return
		}
		tx, err := Parse(data)
		if err != nil {
			return
		}
		again, err := Marshal(tx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Parse(again); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenWitness(tx.Inputs[0].Witness); err != nil {
			t.Fatal(err)
		}
	})
}
