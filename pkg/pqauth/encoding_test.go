package pqauth

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
)

func TestEncodingVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/encoding_vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Accept struct {
			Fields struct {
				Version int `json:"version"`
				Suite   int `json:"suite"`
				Keys    []struct {
					Alg    int    `json:"alg"`
					Public string `json:"public_hex"`
				} `json:"keys"`
			} `json:"fields"`
			Descriptor string `json:"descriptor_hex"`
			Commitment string `json:"commitment_hex"`
		} `json:"accept"`
		Message struct {
			Network    string `json:"network_hex"`
			Descriptor string `json:"descriptor_hex"`
			Tx         struct {
				Version int `json:"version"`
				Lock    int `json:"lock_time"`
				Fee     int `json:"fee"`
				Index   int `json:"input_index"`
				Inputs  []struct {
					Prev  string `json:"prev_hex"`
					Index int    `json:"index"`
					Seq   int    `json:"sequence"`
				} `json:"inputs"`
				Outputs []struct {
					Value  int    `json:"value"`
					Script string `json:"script_hex"`
				} `json:"outputs"`
			} `json:"tx"`
		} `json:"message"`
		Digest string `json:"digest_hex"`
		Reject []struct {
			Name       string `json:"name"`
			Descriptor string `json:"descriptor_hex"`
		} `json:"reject"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	keys := make([]Key, len(doc.Accept.Fields.Keys))
	for i, key := range doc.Accept.Fields.Keys {
		keys[i] = Key{Alg: uint16(key.Alg), Public: mustHex(t, key.Public)}
	}
	encoded, err := (Descriptor{Suite: uint16(doc.Accept.Fields.Suite), Keys: keys}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(encoded) != doc.Accept.Descriptor {
		t.Fatal("descriptor encoding diverged from the Python vector")
	}
	sum, err := Commitment(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(sum[:]) != doc.Accept.Commitment {
		t.Fatal("commitment diverged from the Python vector")
	}
	tx := &block.Transaction{
		Version:  uint32(doc.Message.Tx.Version),
		LockTime: uint64(doc.Message.Tx.Lock),
		Fee:      uint64(doc.Message.Tx.Fee),
	}
	for _, input := range doc.Message.Tx.Inputs {
		tx.Inputs = append(tx.Inputs, &block.TxInput{
			PrevTxHash:  mustHex(t, input.Prev),
			PrevTxIndex: uint32(input.Index),
			Sequence:    uint32(input.Seq),
			ScriptSig:   []byte{0x01, 0x02},
		})
	}
	for _, output := range doc.Message.Tx.Outputs {
		tx.Outputs = append(tx.Outputs, &block.TxOutput{
			Value:        uint64(output.Value),
			ScriptPubKey: mustHex(t, output.Script),
		})
	}
	digest, err := AuthDigest(tx, doc.Message.Tx.Index, mustHex(t, doc.Message.Network), mustHex(t, doc.Message.Descriptor))
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(digest) != doc.Digest {
		t.Fatal("authorization digest diverged from the Python vector")
	}
	// ScriptSig is not part of the digest. A different witness does not change it.
	tx.Inputs[0].ScriptSig = []byte{0xff}
	again, err := AuthDigest(tx, doc.Message.Tx.Index, mustHex(t, doc.Message.Network), mustHex(t, doc.Message.Descriptor))
	if err != nil || hex.EncodeToString(again) != doc.Digest {
		t.Fatal("scriptsig entered the authorization digest")
	}
	for _, item := range doc.Reject {
		if _, err := ParseDescriptor(mustHex(t, item.Descriptor)); err == nil {
			t.Fatalf("accepted reject case %s", item.Name)
		}
	}
}
