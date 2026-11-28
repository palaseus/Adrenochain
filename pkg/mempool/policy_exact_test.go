package mempool

import (
	"math/big"
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/utxo"
)

func FuzzStrictlyBetterFee(f *testing.F) {
	f.Add(uint64(2), uint64(2), uint64(1), uint64(1))
	f.Add(uint64(3), uint64(2), uint64(4), uint64(3))
	f.Add(^uint64(0), uint64(2), uint64(1), uint64(2))
	f.Fuzz(func(t *testing.T, feeA, sizeA, feeB, sizeB uint64) {
		if sizeA == 0 || sizeB == 0 {
			if strictlyBetterFee(feeA, sizeA, feeB, sizeB) {
				t.Fatal("zero size claimed a better rate")
			}
			return
		}
		left := new(big.Int).Mul(new(big.Int).SetUint64(feeA), new(big.Int).SetUint64(sizeB))
		right := new(big.Int).Mul(new(big.Int).SetUint64(feeB), new(big.Int).SetUint64(sizeA))
		if strictlyBetterFee(feeA, sizeA, feeB, sizeB) != (left.Cmp(right) > 0) {
			t.Fatalf("incorrect order: %d/%d vs %d/%d", feeA, sizeA, feeB, sizeB)
		}
	})
}

func TestStrictlyBetterFeeKeepsEqualsAndComparesWideProducts(t *testing.T) {
	if strictlyBetterFee(2, 2, 1, 1) {
		t.Fatal("equal rates must be retained")
	}
	if !strictlyBetterFee(3, 2, 4, 3) {
		t.Fatal("3/2 is strictly above 4/3")
	}
	if !strictlyBetterFee(^uint64(0), 2, 1, 2) {
		t.Fatal("wide product lost the higher rate")
	}
}

func TestEqualFeeIsRetainedAndInferiorDoesNotEvict(t *testing.T) {
	mp := NewMempool(TestMempoolConfig())
	resident := createValidTransaction("resident", 1000, 1, 1)
	if err := mp.AddTransaction(resident); err != nil {
		t.Fatal(err)
	}
	size := mp.calculateTransactionSize(resident)
	mp.maxSize = size

	equal := createValidTransaction("equal", 1000, 1, 1)
	equal.Inputs[0].PrevTxIndex = 1
	equal.Hash = equal.CalculateHash()
	if err := mp.AddTransaction(equal); err == nil {
		t.Fatal("equal fee replaced the resident")
	}
	if mp.GetTransaction(resident.Hash) == nil || mp.GetTransactionCount() != 1 {
		t.Fatal("equal-fee rejection removed the resident")
	}

	worse := createValidTransaction("worse", 300, 1, 1)
	worse.Inputs[0].PrevTxIndex = 2
	worse.Hash = worse.CalculateHash()
	if err := mp.AddTransaction(worse); err == nil {
		t.Fatal("inferior fee was admitted")
	}
	if mp.GetTransaction(resident.Hash) == nil || mp.currentSize != size {
		t.Fatalf("inferior rejection changed the pool: size %d count %d", mp.currentSize, mp.GetTransactionCount())
	}

	better := createValidTransaction("better", 2000, 1, 1)
	better.Inputs[0].PrevTxIndex = 3
	better.Hash = better.CalculateHash()
	if err := mp.AddTransaction(better); err != nil {
		t.Fatal(err)
	}
	if mp.GetTransaction(resident.Hash) != nil {
		t.Fatal("strictly better fee did not replace the resident")
	}
	if mp.GetTransaction(better.Hash) == nil || mp.currentSize > mp.maxSize {
		t.Fatalf("replacement left size %d max %d", mp.currentSize, mp.maxSize)
	}
}

func TestPolicyFeeUsesInputsNotDeclaredFee(t *testing.T) {
	mp := NewMempool(&MempoolConfig{MaxSize: 100000, MinFeeRate: 1, MaxTxSize: 100000, TestMode: false})
	prev := bytes32(9)
	state := utxo.NewUTXOSet()
	state.AddUTXO(&utxo.UTXO{TxHash: prev, TxIndex: 0, Value: 1000, ScriptPubKey: []byte{1}, Address: "a"})
	tx := &block.Transaction{
		Version: 1,
		Fee:     1,
		Inputs:  []*block.TxInput{{PrevTxHash: prev, PrevTxIndex: 0, ScriptSig: []byte{1}, Sequence: 1}},
		Outputs: []*block.TxOutput{{Value: 100, ScriptPubKey: []byte{2}}},
	}
	tx.Hash = tx.CalculateHash()
	fee, err := mp.policyFee(state, nil, tx)
	if err != nil {
		t.Fatal(err)
	}
	if fee != 900 {
		t.Fatalf("authoritative fee %d, declared was 1", fee)
	}
}

func TestPublicationGuardRejectsAdmission(t *testing.T) {
	mp := NewMempool(TestMempoolConfig())
	mp.SetPublicationGuard(func() error { return errPublication })
	tx := createValidTransaction("fenced", 1000, 1, 1)
	if err := mp.AddTransaction(tx); err == nil {
		t.Fatal("admission ignored the publication fence")
	}
	if mp.GetTransactionCount() != 0 {
		t.Fatal("fenced admission stored a transaction")
	}
}

var errPublication = errString("canonical marker requires reopen")

type errString string

func (e errString) Error() string { return string(e) }

func bytes32(b byte) []byte {
	out := make([]byte, 32)
	for i := range out {
		out[i] = b
	}
	return out
}

func TestCapacityPlanReconsidersNewlyEligibleParent(t *testing.T) {
	mp := NewMempool(TestMempoolConfig())
	parent := &block.Transaction{Hash: []byte("parent")}
	child := &block.Transaction{Hash: []byte("child"), Inputs: []*block.TxInput{{PrevTxHash: parent.Hash}}}
	resident := &block.Transaction{Hash: []byte("resident")}
	for i, tx := range []*block.Transaction{parent, child, resident} {
		mp.transactions[string(tx.Hash)] = &TransactionEntry{Transaction: tx, Size: 100, Fee: uint64(100 * (i + 1))}
	}
	drop, enough := mp.capacityPlan(200, func(*TransactionEntry) bool { return true })
	if !enough || len(drop) != 2 || drop[0].Transaction != child || drop[1].Transaction != parent {
		t.Fatalf("capacity plan order = %#v, enough=%t", drop, enough)
	}
	if len(mp.transactions) != 3 {
		t.Fatal("planning mutated the pool")
	}
}
