package block

import "testing"

func TestUnsupportedTransactionVersionRejected(t *testing.T) {
	tx := &Transaction{
		Version: 2,
		Outputs: []*TxOutput{{Value: 1, ScriptPubKey: []byte{1}}},
	}
	tx.Hash = tx.CalculateHash()
	err := tx.IsValid()
	if err == nil {
		t.Fatal("version 2 was accepted")
	}
	tx.Version = SupportedTransactionVersion
	tx.Hash = tx.CalculateHash()
	if err := tx.IsValid(); err != nil {
		t.Fatal(err)
	}
}
