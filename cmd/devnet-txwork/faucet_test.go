package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testAllowNetwork() string {
	return strings.Repeat("ab", 32)
}

func testAddress(t *testing.T) string {
	t.Helper()
	address, _, err := createWallet(t.TempDir(), "devnet-local")
	if err != nil {
		t.Fatal(err)
	}
	return address
}

func TestFaucetPolicyFailsClosed(t *testing.T) {
	address := testAddress(t)
	allow := testAllowNetwork()
	now := time.Unix(1_700_000_000, 0)
	limits := faucetLimits{AllowNetwork: allow, MaxAmount: 1000, MaxTotal: 5000, MinInterval: time.Second}
	base := faucetRequest{ID: "req-1", Address: address, Amount: 1000, ObservedNetwork: allow, Now: now}

	if got := evaluateFaucet(faucetLimits{MaxAmount: 1000, MaxTotal: 5000}, faucetLedger{}, base); got.Allow || got.Reason == "" {
		t.Fatalf("empty allow-network: %+v", got)
	}
	mismatch := base
	mismatch.ObservedNetwork = strings.Repeat("cd", 32)
	if got := evaluateFaucet(limits, faucetLedger{}, mismatch); got.Allow || got.Reason != "network mismatch" {
		t.Fatalf("mismatch: %+v", got)
	}
	badAddress := base
	badAddress.Address = "not-an-address"
	if got := evaluateFaucet(limits, faucetLedger{}, badAddress); got.Allow || got.Reason != "invalid address" {
		t.Fatalf("address: %+v", got)
	}
	over := base
	over.Amount = 1001
	if got := evaluateFaucet(limits, faucetLedger{}, over); got.Allow || !strings.Contains(got.Reason, "cap") {
		t.Fatalf("amount cap: %+v", got)
	}
	ledger := faucetLedger{Distributed: 4500, AllowNetwork: allow}
	if got := evaluateFaucet(limits, ledger, base); got.Allow || !strings.Contains(got.Reason, "total") {
		t.Fatalf("total cap: %+v", got)
	}
	limited := faucetLedger{AllowNetwork: allow, LastUnix: now.Unix()}
	if got := evaluateFaucet(limits, limited, base); got.Allow || got.Reason != "faucet rate limit" {
		t.Fatalf("rate: %+v", got)
	}
	bound := faucetLedger{AllowNetwork: strings.Repeat("11", 32)}
	if got := evaluateFaucet(limits, bound, base); got.Allow || !strings.Contains(got.Reason, "another network") {
		t.Fatalf("bound state: %+v", got)
	}
	unknown := base
	unknown.ObservedNetwork = ""
	if got := evaluateFaucet(limits, faucetLedger{}, unknown); got.Reason != "node network is unknown" {
		t.Fatalf("unknown node: %+v", got)
	}
}

func TestFaucetDuplicateDoesNotAuthorizeAnotherSpend(t *testing.T) {
	address := testAddress(t)
	allow := testAllowNetwork()
	req := faucetRequest{ID: "same", Address: address, Amount: 1000, ObservedNetwork: allow, Now: time.Unix(1_700_000_100, 0)}
	ledger := faucetLedger{
		AllowNetwork: allow,
		Distributed:  1000,
		Requests: map[string]faucetRecord{
			"same": {Address: address, Amount: 1000, Tx: "abc", Accepted: true},
		},
	}
	got := evaluateFaucet(faucetLimits{AllowNetwork: allow, MaxAmount: 1000, MaxTotal: 1_000_000}, ledger, req)
	if !got.Duplicate || got.Allow || got.Record.Tx != "abc" {
		t.Fatalf("duplicate: %+v", got)
	}
	other := req
	other.Amount = 999
	changed := evaluateFaucet(faucetLimits{AllowNetwork: allow, MaxAmount: 1000, MaxTotal: 1_000_000}, ledger, other)
	if changed.Allow || changed.Duplicate {
		t.Fatalf("reused id: %+v", changed)
	}
	fresh := evaluateFaucet(faucetLimits{AllowNetwork: allow, MaxAmount: 1000, MaxTotal: 1_000_000}, faucetLedger{}, req)
	if !fresh.Allow {
		t.Fatalf("fresh request: %+v", fresh)
	}
	updated, err := commitFaucet(faucetLedger{}, "same", faucetRecord{Address: address, Amount: 1000, Tx: "abc", Accepted: true}, allow)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Distributed != 1000 || updated.Requests["same"].Tx != "abc" {
		t.Fatalf("commit: %+v", updated)
	}
	raw, err := json.Marshal(updated)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "private") || strings.Contains(string(raw), "passphrase") {
		t.Fatalf("state contains secret-looking fields: %s", raw)
	}
}

func TestFaucetLockAndCorruptState(t *testing.T) {
	dir := t.TempDir()
	first, err := lockFaucet(filepath.Join(dir, "faucet.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lockFaucet(filepath.Join(dir, "faucet.lock")); err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatalf("second lock: %v", err)
	}
	unlockFaucet(first)
	path := filepath.Join(dir, "faucet-state.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadFaucetLedger(path); err == nil || !strings.Contains(err.Error(), "corrupt") {
		t.Fatalf("corrupt load: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "{" {
		t.Fatalf("corrupt state was replaced: %q", body)
	}
}

func TestFaucetCommandRejectsWrongNetworkWithoutSpending(t *testing.T) {
	dir := t.TempDir()
	observed := strings.Repeat("ab", 32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"network": observed})
	}))
	defer server.Close()
	control := strings.TrimPrefix(server.URL, "http://")
	code := cmdFaucet([]string{
		"--dir", dir,
		"--control", control,
		"--allow-network", strings.Repeat("cd", 32),
		"--to", "not-an-address",
		"--request-id", "once",
		"--amount", "1000",
	})
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "faucet-state.json")); !os.IsNotExist(err) {
		t.Fatalf("state file created on mismatch: %v", err)
	}
	down := cmdFaucet([]string{
		"--dir", dir,
		"--control", "127.0.0.1:1",
		"--allow-network", observed,
		"--to", "not-an-address",
		"--request-id", "down",
	})
	if down != 1 {
		t.Fatalf("down exit %d", down)
	}
	empty := cmdFaucet([]string{
		"--dir", dir,
		"--control", control,
		"--allow-network", "",
		"--to", "not-an-address",
		"--request-id", "empty",
	})
	if empty != 1 {
		t.Fatalf("empty allow exit %d", empty)
	}
}
