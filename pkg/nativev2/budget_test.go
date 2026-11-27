package nativev2

import (
	"encoding/binary"
	"errors"
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/txv2"
)

func TestVerificationBudgetBoundaries(t *testing.T) {
	four := mlTx(t, MaxMLDSAPerTx)
	if err := BlockBudget([]*block.Transaction{four}); err != nil {
		t.Fatal(err)
	}
	five := mlTx(t, MaxMLDSAPerTx+1)
	if err := BlockBudget([]*block.Transaction{five}); !errors.Is(err, ErrBudget) {
		t.Fatalf("above per-tx budget: %v", err)
	}
	var network [32]byte
	network[0] = 1
	if err := ValidateSpend(network[:], five, nil); !errors.Is(err, ErrBudget) {
		t.Fatalf("spend above budget reached verification: %v", err)
	}
	blockOK := []*block.Transaction{mlTx(t, 4), mlTx(t, 4)}
	if err := BlockBudget(blockOK); err != nil {
		t.Fatal(err)
	}
	over := []*block.Transaction{mlTx(t, 4), mlTx(t, 4), mlTx(t, 1)}
	if err := BlockBudget(over); !errors.Is(err, ErrBudget) {
		t.Fatalf("above per-block budget: %v", err)
	}
}

func mlTx(t *testing.T, n int) *block.Transaction {
	t.Helper()
	script := structuralMLWitness(t)
	tx := &block.Transaction{Version: 1, Outputs: []*block.TxOutput{{Value: txv2.Dust, ScriptPubKey: bytesRepeat(t, 20)}}}
	for i := 0; i < n; i++ {
		prev := bytesRepeat(t, 32)
		prev[0] = byte(i + 1)
		tx.Inputs = append(tx.Inputs, &block.TxInput{PrevTxHash: prev, ScriptSig: append([]byte(nil), script...)})
	}
	lock, err := LockScript(txv2.OutLegacy, bytesRepeat(t, 20))
	if err != nil {
		t.Fatal(err)
	}
	tx.Outputs[0].ScriptPubKey = lock
	tx.Hash = tx.CalculateHash()
	return tx
}

func structuralMLWitness(t *testing.T) []byte {
	t.Helper()
	body := make([]byte, 0, 5300)
	body = appendU32(body, 1)
	body = appendU16(body, txv2.SuiteMLDSA)
	body = appendU16(body, 1)
	body = appendU16(body, txv2.AlgMLDSA65)
	body = appendU16(body, txv2.MLDSAPubLen)
	body = append(body, make([]byte, txv2.MLDSAPubLen)...)
	body = appendU16(body, 1)
	body = appendU16(body, txv2.AlgMLDSA65)
	body = appendU16(body, txv2.MLDSASigLen)
	body = append(body, make([]byte, txv2.MLDSASigLen)...)
	wit, err := txv2.WitnessScript(txv2.Witness{Type: txv2.WitMLDSA, Body: body})
	if err != nil {
		t.Fatal(err)
	}
	return wit
}

func bytesRepeat(t *testing.T, n int) []byte {
	t.Helper()
	out := make([]byte, n)
	for i := range out {
		out[i] = 0x44
	}
	return out
}

func appendU16(buf []byte, v uint16) []byte {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	return append(buf, b[:]...)
}

func appendU32(buf []byte, v uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return append(buf, b[:]...)
}

func TestVerificationBudgetFailedReservationLeavesHeadroom(t *testing.T) {
	var budget VerificationBudget
	for _, n := range []int{4, 3} {
		if err := budget.Add(mlTx(t, n)); err != nil {
			t.Fatal(err)
		}
	}
	if err := budget.Add(mlTx(t, 2)); !errors.Is(err, ErrBudget) {
		t.Fatalf("expected an aggregate budget error, got %v", err)
	}
	if err := budget.Add(mlTx(t, 1)); err != nil {
		t.Fatalf("failed reservation consumed remaining capacity: %v", err)
	}
	if err := budget.Add(mlTx(t, 1)); !errors.Is(err, ErrBudget) {
		t.Fatalf("expected exact exhaustion, got %v", err)
	}
}
