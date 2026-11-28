package mempool

import (
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
)

func TestBytesToFreeDoesNotWrap(t *testing.T) {
	need, over := bytesToFree(^uint64(0), 1, 100)
	if !over || need != ^uint64(0)-99 {
		t.Fatalf("over-cap current: need %d over %v", need, over)
	}
	need, over = bytesToFree(90, 20, 100)
	if !over || need != 10 {
		t.Fatalf("partial fit: need %d over %v", need, over)
	}
	need, over = bytesToFree(50, 20, 100)
	if over || need != 0 {
		t.Fatalf("already fits: need %d over %v", need, over)
	}
	need, over = bytesToFree(0, 101, 100)
	if over || need != 0 {
		t.Fatalf("single tx above cap is the caller's reject: need %d over %v", need, over)
	}
}

func TestInstallRestoresCapAndLaterAdmitStaysInside(t *testing.T) {
	mp := NewMempool(TestMempoolConfig())
	first := createValidTransaction("a", 1000, 1, 1)
	second := createValidTransaction("b", 1000, 1, 1)
	second.Inputs[0].PrevTxIndex = 1
	second.Hash = second.CalculateHash()
	one := mp.calculateTransactionSize(first)
	if one == 0 || one > mp.maxSize {
		t.Fatalf("fixture size %d against test max %d", one, mp.maxSize)
	}
	mp.maxSize = one
	mp.install([]*block.Transaction{first, second})
	if mp.currentSize > mp.maxSize {
		t.Fatalf("install left %d bytes in a %d byte pool", mp.currentSize, mp.maxSize)
	}
	if mp.GetTransactionCount() != 1 {
		t.Fatalf("cap should keep one transaction, have %d", mp.GetTransactionCount())
	}
	extra := createValidTransaction("c", 1000, 1, 1)
	extra.Inputs[0].PrevTxIndex = 2
	extra.Hash = extra.CalculateHash()
	err := mp.AddTransaction(extra)
	if err == nil && mp.currentSize > mp.maxSize {
		t.Fatalf("admit grew the pool to %d", mp.currentSize)
	}
	if mp.currentSize > mp.maxSize {
		t.Fatalf("pool stayed over cap at %d", mp.currentSize)
	}
}
