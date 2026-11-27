package sync

import "testing"

func TestWorkBudgetIsAggregateAndAtomic(t *testing.T) {
	w := &WorkSync{}
	w.SetWorkBudgetForTest(100)
	if !w.charge(60) {
		t.Fatal("first reservation")
	}
	if w.charge(50) {
		t.Fatal("budget allowed a reservation past the ceiling")
	}
	if w.sentBytes != 60 {
		t.Fatalf("failed reservation changed the counter to %d", w.sentBytes)
	}
	if !w.charge(40) {
		t.Fatal("remaining budget was refused")
	}
	if w.sentBytes != 100 {
		t.Fatalf("sent %d", w.sentBytes)
	}
}
