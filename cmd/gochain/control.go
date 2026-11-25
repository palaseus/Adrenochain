//go:build go1.20

package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/miner"
	netpkg "github.com/palaseus/adrenochain/pkg/net"
)

// relayPool reconciles the mempool after a canonical commit, then republishes
// the surviving pending transactions. Confirmed and conflicting transactions
// are already gone, so they are not announced again.
type relayPool struct {
	pool    *mempool.Mempool
	publish func([]byte)
}

func (r *relayPool) CanonicalCommitted(change chain.CanonicalChange) error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("mempool is nil")
	}
	// Announce only transactions that reconciliation newly admitted. Transactions
	// that were already in the pool, confirmed, conflicting, or coinbase are not
	// pushed again.
	before := make(map[string]struct{})
	for _, hash := range r.pool.TransactionHashes() {
		before[string(hash)] = struct{}{}
	}
	err := r.pool.CanonicalCommitted(change)
	if r.publish == nil {
		return err
	}
	for _, hash := range r.pool.TransactionHashes() {
		if _, seen := before[string(hash)]; seen {
			continue
		}
		tx := r.pool.GetTransaction(hash)
		if tx == nil || tx.IsCoinbase() {
			continue
		}
		raw, mErr := json.Marshal(tx)
		if mErr != nil {
			continue
		}
		r.publish(raw)
	}
	return err
}

type controller struct {
	chain    *chain.Chain
	pool     *mempool.Mempool
	miner    *miner.Miner
	net      *netpkg.Network
	announce func([]byte)
}

func (c *controller) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/diagnostic", c.diagnostic)
	mux.HandleFunc("/v1/peers", c.peers)
	mux.HandleFunc("/v1/mining", c.mining)
	mux.HandleFunc("/v1/connect", c.connect)
	mux.HandleFunc("/v1/disconnect", c.disconnect)
	mux.HandleFunc("/v1/transaction", c.transaction)
	mux.HandleFunc("/v1/block", c.block)
	return mux
}

func startControl(addr string, ctl *controller) (string, error) {
	if addr == "" {
		return "", nil
	}
	hostName, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("control address: %w", err)
	}
	if hostName != "127.0.0.1" && hostName != "localhost" && hostName != "::1" {
		return "", fmt.Errorf("control address must be loopback")
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	server := &http.Server{
		Handler:           ctl.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
	}
	go func() { _ = server.Serve(ln) }()
	return ln.Addr().String(), nil
}

func advertiseAddr(h host.Host) string {
	if h == nil {
		return ""
	}
	id := h.ID().String()
	fallback := ""
	for _, addr := range h.Addrs() {
		text := addr.String()
		if strings.Contains(text, "/ws") {
			continue
		}
		text = strings.Replace(text, "/ip4/0.0.0.0/", "/ip4/127.0.0.1/", 1)
		candidate := text + "/p2p/" + id
		if strings.Contains(text, "/ip4/127.0.0.1/tcp/") {
			return candidate
		}
		if fallback == "" {
			fallback = candidate
		}
	}
	return fallback
}

func (c *controller) diagnostic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	state, digest, err := c.chain.DiagnosticView()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	work := "0"
	if state.Work != nil {
		work = state.Work.Text(10)
	}
	utxos := make([]map[string]interface{}, 0, len(state.UTXOs))
	for _, output := range state.UTXOs {
		if output == nil {
			continue
		}
		utxos = append(utxos, map[string]interface{}{
			"tx_hash":  hex.EncodeToString(output.TxHash),
			"index":    output.TxIndex,
			"value":    output.Value,
			"script":   hex.EncodeToString(output.ScriptPubKey),
			"coinbase": output.IsCoinbase,
			"height":   output.Height,
		})
	}
	hashes := c.pool.TransactionHashes()
	pending := make([]string, len(hashes))
	for i, hash := range hashes {
		pending[i] = hex.EncodeToString(hash)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"network":       hex.EncodeToString(state.NetworkID),
		"tip":           hex.EncodeToString(state.Tip),
		"height":        state.Height,
		"work":          work,
		"difficulty":    c.chain.TipDifficulty(),
		"state_digest":  hex.EncodeToString(digest),
		"outstanding":   state.Outstanding,
		"coinbase_paid": state.CoinbasePaid,
		"utxo_count":    len(utxos),
		"goroutines":    runtime.NumGoroutine(),
		"utxos":         utxos,
		"mempool":       pending,
	})
}

func (c *controller) peers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	ids := c.net.ConnectedPeers()
	list := make([]string, len(ids))
	for i, id := range ids {
		list[i] = id.String()
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"self":      advertiseAddr(c.net.GetHost()),
		"connected": list,
		"count":     len(list),
	})
}

func (c *controller) mining(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.Enabled {
		if err := c.miner.StartMining(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		c.miner.StopMining()
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"mining": c.miner.IsMining()})
}

func (c *controller) connect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Addr string `json:"addr"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := c.net.Connect(r.Context(), body.Addr); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"connected": true})
}

func (c *controller) disconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	c.net.DisconnectAll()
	writeJSON(w, http.StatusOK, map[string]interface{}{"disconnected": true})
}

func (c *controller) transaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	tx, err := acceptNetworkTransaction(c.pool, raw)
	status := http.StatusOK
	if err != nil {
		status = http.StatusBadRequest
	} else if c.net != nil {
		_ = c.net.PublishTransaction(raw)
		if c.announce != nil {
			c.announce(raw)
		}
	}
	writeJSON(w, status, map[string]interface{}{
		"accepted": err == nil,
		"error":    errorText(err),
		"tx":       txHash(tx),
	})
}

func (c *controller) block(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	accepted, err := acceptNetworkBlock(c.chain, raw)
	status := http.StatusOK
	if err != nil {
		status = http.StatusBadRequest
	}
	tip := ""
	if c.chain != nil {
		tip = hex.EncodeToString(c.chain.GetTipHash())
	}
	var blockHash string
	if accepted != nil {
		blockHash = hex.EncodeToString(accepted.CalculateHash())
	}
	writeJSON(w, status, map[string]interface{}{
		"accepted":   err == nil,
		"error":      errorText(err),
		"block":      blockHash,
		"tip":        tip,
		"height":     c.chain.GetHeight(),
		"state_note": "rejection leaves the committed tip unchanged",
	})
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func txHash(tx *block.Transaction) string {
	if tx == nil || len(tx.Hash) == 0 {
		return ""
	}
	return hex.EncodeToString(tx.Hash)
}
