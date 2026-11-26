package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSpentCanonicalTransactionStillClassifiesConfirmed(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/diagnostic", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"height": 1, "tip": "stable", "utxos": []interface{}{}, "mempool": []string{"pending"}})
	})
	mux.HandleFunc("/v1/block", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"transactions": []string{"spent-canonical"}})
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	confirmed, pending, absent, states := classifyAccepted(strings.TrimPrefix(server.URL, "http://"), []string{"spent-canonical", "pending", "unknown"})
	require.Equal(t, 1, confirmed)
	require.Equal(t, 1, pending)
	require.Equal(t, 1, absent)
	require.Equal(t, "confirmed", states[0].State)
}
