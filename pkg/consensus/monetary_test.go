package consensus

import (
	"math"
	"testing"
)

func TestDevNetSubsidyIsConstantAndSeparateFromGenesis(t *testing.T) {
	policy := DevNetMonetaryPolicy()
	genesis, err := policy.AuthorizedSubsidy(0)
	if err != nil || genesis != DevNetGenesisAllocation {
		t.Fatalf("genesis subsidy %d err %v", genesis, err)
	}
	later, err := policy.AuthorizedSubsidy(1)
	if err != nil || later != DevNetInitialSubsidy {
		t.Fatalf("post-genesis subsidy %d err %v", later, err)
	}
	if genesis == later {
		t.Fatal("genesis allocation must not be reused as the block subsidy")
	}
	again, err := policy.AuthorizedSubsidy(100)
	if err != nil || again != later {
		t.Fatalf("subsidy changed across heights: %d", again)
	}
}

func TestSubsidyReachesZeroAndRespectsCeiling(t *testing.T) {
	policy := DevNetMonetaryPolicy()
	policy.Name = "zero-subsidy-fixture"
	policy.InitialSubsidy = 1
	policy.HalvingInterval = 1
	first, err := policy.AuthorizedSubsidy(1)
	if err != nil || first != 1 {
		t.Fatalf("height 1 subsidy %d err %v", first, err)
	}
	second, err := policy.AuthorizedSubsidy(2)
	if err != nil || second != 0 {
		t.Fatalf("height 2 subsidy %d err %v", second, err)
	}

	capped := DevNetMonetaryPolicy()
	capped.Name = "capped-fixture"
	capped.MaxSupply = DevNetGenesisAllocation + 1
	capped.InitialSubsidy = 1_000_000
	got, err := capped.AuthorizedSubsidy(1)
	if err != nil || got != 1 {
		t.Fatalf("ceiling left %d err %v", got, err)
	}
	none, err := capped.AuthorizedSubsidy(2)
	if err != nil || none != 0 {
		t.Fatalf("ceiling exhausted %d err %v", none, err)
	}
}

func TestAddUint64Overflow(t *testing.T) {
	if _, err := AddUint64(math.MaxUint64, 1); err == nil {
		t.Fatal("expected overflow")
	}
	got, err := AddUint64(2, 3)
	if err != nil || got != 5 {
		t.Fatalf("sum %d err %v", got, err)
	}
}

func TestPolicyDigestChangesWithSubsidy(t *testing.T) {
	left := DevNetMonetaryPolicy().Digest()
	right := DevNetMonetaryPolicy()
	right.InitialSubsidy++
	if len(left) != 32 {
		t.Fatalf("digest length %d", len(left))
	}
	same := DevNetMonetaryPolicy().Digest()
	if string(left) != string(same) {
		t.Fatal("digest is not stable")
	}
	if string(left) == string(right.Digest()) {
		t.Fatal("subsidy change did not change the network digest")
	}
}
