package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBalanceSumsOnlyTheWalletScript(t *testing.T) {
	dir := t.TempDir()
	address, script, err := createWallet(dir+"/w0", "devnet-local")
	if err != nil {
		t.Fatal(err)
	}
	if address == "" || script == "" {
		t.Fatal("wallet")
	}
	view := diagnostic{Network: strings.Repeat("ab", 32)}
	view.UTXOs = []struct {
		TxHash   string `json:"tx_hash"`
		Index    uint32 `json:"index"`
		Value    uint64 `json:"value"`
		Script   string `json:"script"`
		Coinbase bool   `json:"coinbase"`
		Height   uint64 `json:"height"`
	}{
		{Script: script, Value: 1000},
		{Script: script, Value: 50},
		{Script: "aa", Value: 9999},
	}
	sum, count, err := sumMatchingUTXOs(view, script)
	if err != nil || sum != 1050 || count != 2 {
		t.Fatalf("sum=%d count=%d err=%v", sum, count, err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(view)
	}))
	defer server.Close()
	code := cmdBalance([]string{"--dir", dir, "--control", strings.TrimPrefix(server.URL, "http://"), "--index", "0"})
	if code != 0 {
		t.Fatalf("balance exit %d", code)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"network": "zz"})
	}))
	defer bad.Close()
	if cmdBalance([]string{"--dir", dir, "--control", strings.TrimPrefix(bad.URL, "http://")}) != 1 {
		t.Fatal("bad network was accepted")
	}
}
