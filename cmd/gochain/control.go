//go:build go1.20

package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/miner"
	netpkg "github.com/palaseus/adrenochain/pkg/net"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/version"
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
	mux.HandleFunc("/v1/bootstrap", c.bootstrap)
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
	peerID := ""
	peerCount := 0
	bootstrapPaused := false
	if c.net != nil && c.net.GetHost() != nil {
		peerID = c.net.GetHost().ID().String()
		peerCount = len(c.net.ConnectedPeers())
		bootstrapPaused = c.net.BootstrapPaused()
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"software":                    version.Software,
		"protocol":                    version.Protocol,
		"release":                     version.Release,
		"network":                     hex.EncodeToString(state.NetworkID),
		"tip":                         hex.EncodeToString(state.Tip),
		"tip_scope":                   "local",
		"height":                      state.Height,
		"work":                        work,
		"difficulty":                  c.chain.TipDifficulty(),
		"state_digest":                hex.EncodeToString(digest),
		"outstanding":                 state.Outstanding,
		"coinbase_paid":               state.CoinbasePaid,
		"utxo_count":                  len(utxos),
		"peer_id":                     peerID,
		"peer_count":                  peerCount,
		"bootstrap_paused":            bootstrapPaused,
		"bootstrap_dials":             c.net.BootstrapDials(),
		"publication_reopen_required": c.chain.PublicationError() != nil,
		"health":                      c.operationalHealth(state.Height, peerCount),
		"goroutines":                  runtime.NumGoroutine(),
		"utxos":                       utxos,
		"mempool":                     pending,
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

func (c *controller) bootstrap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Paused bool `json:"paused"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if c.net == nil {
		http.Error(w, "network is not started", http.StatusServiceUnavailable)
		return
	}
	if body.Paused {
		c.net.PauseBootstrap()
	} else {
		c.net.ResumeBootstrap()
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"bootstrap_paused": c.net.BootstrapPaused()})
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
	if r.Method == http.MethodGet {
		c.readTransaction(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	if err := c.chain.PublicationError(); err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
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
	} else if c.announce != nil {
		c.announce(raw)
	}
	writeJSON(w, status, map[string]interface{}{
		"accepted": err == nil,
		"error":    errorText(err),
		"tx":       txHash(tx),
	})
}

func (c *controller) block(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		c.readBlock(w, r)
		return
	}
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
	if errors.Is(err, storage.ErrOperationalCapacity) {
		// The block was not rejected by consensus. The node could not store it.
		status = http.StatusInsufficientStorage
	} else if err != nil {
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

func (c *controller) readBlock(w http.ResponseWriter, r *http.Request) {
	if c.chain == nil {
		http.Error(w, "chain is not started", http.StatusServiceUnavailable)
		return
	}
	heightText := r.URL.Query().Get("height")
	hashText := r.URL.Query().Get("hash")
	var found *block.Block
	switch {
	case heightText != "":
		height, err := strconv.ParseUint(heightText, 10, 64)
		if err != nil {
			http.Error(w, "height must be a number", http.StatusBadRequest)
			return
		}
		if height > c.chain.GetHeight() {
			http.Error(w, "unknown height", http.StatusNotFound)
			return
		}
		found = c.chain.GetBlockByHeight(height)
	case hashText != "":
		raw, err := hex.DecodeString(hashText)
		if err != nil || len(raw) != 32 {
			http.Error(w, "hash must be 32 bytes", http.StatusBadRequest)
			return
		}
		found = c.chain.GetBlock(raw)
	default:
		found = c.chain.GetBlockByHeight(c.chain.GetHeight())
	}
	if found == nil || found.Header == nil {
		http.Error(w, "block not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, blockSummary(c.chain, found))
}

func (c *controller) readTransaction(w http.ResponseWriter, r *http.Request) {
	if c.chain == nil {
		http.Error(w, "chain is not started", http.StatusServiceUnavailable)
		return
	}
	hashText := r.URL.Query().Get("hash")
	raw, err := hex.DecodeString(hashText)
	if err != nil || len(raw) != 32 {
		http.Error(w, "hash must be 32 bytes", http.StatusBadRequest)
		return
	}
	tip := c.chain.GetHeight()
	for height := uint64(0); height <= tip; height++ {
		current := c.chain.GetBlockByHeight(height)
		if current == nil {
			continue
		}
		for index, tx := range current.Transactions {
			if tx == nil || !bytesEqual(tx.CalculateHash(), raw) {
				continue
			}
			depth := tip - height
			writeJSON(w, http.StatusOK, map[string]interface{}{
				"found":         true,
				"canonical":     true,
				"tip_scope":     "local",
				"height":        height,
				"index":         index,
				"confirmations": depth,
				"finality":      "not_irreversible",
				"tx":            hex.EncodeToString(tx.CalculateHash()),
				"version":       tx.Version,
				"lock_time":     tx.LockTime,
				"declared_fee":  tx.Fee,
				"inputs":        len(tx.Inputs),
				"outputs":       outputSummaries(tx),
			})
			return
		}
	}
	pending := false
	if c.pool != nil {
		for _, hash := range c.pool.TransactionHashes() {
			if bytesEqual(hash, raw) {
				pending = true
				break
			}
		}
	}
	if pending {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"found":         true,
			"canonical":     false,
			"in_mempool":    true,
			"confirmations": 0,
			"finality":      "unconfirmed",
			"tx":            hashText,
		})
		return
	}
	http.Error(w, "transaction not in the local canonical chain or mempool", http.StatusNotFound)
}

func blockSummary(node *chain.Chain, b *block.Block) map[string]interface{} {
	hash := b.CalculateHash()
	canonical := false
	if onHeight := node.GetBlockByHeight(b.Header.Height); onHeight != nil && bytesEqual(onHeight.CalculateHash(), hash) {
		canonical = true
	}
	depth := uint64(0)
	if canonical && node.GetHeight() >= b.Header.Height {
		depth = node.GetHeight() - b.Header.Height
	}
	txs := make([]string, 0, len(b.Transactions))
	for _, tx := range b.Transactions {
		if tx == nil {
			continue
		}
		txs = append(txs, hex.EncodeToString(tx.CalculateHash()))
	}
	return map[string]interface{}{
		"hash":          hex.EncodeToString(hash),
		"height":        b.Header.Height,
		"version":       b.Header.Version,
		"previous":      hex.EncodeToString(b.Header.PrevBlockHash),
		"merkle":        hex.EncodeToString(b.Header.MerkleRoot),
		"unix":          b.Header.Timestamp.Unix(),
		"difficulty":    b.Header.Difficulty,
		"nonce":         b.Header.Nonce,
		"canonical":     canonical,
		"tip_scope":     "local",
		"confirmations": depth,
		"finality":      "not_irreversible",
		"transactions":  txs,
		"network":       hex.EncodeToString(node.NetworkID()),
	}
}

func outputSummaries(tx *block.Transaction) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(tx.Outputs))
	for i, output := range tx.Outputs {
		if output == nil {
			continue
		}
		out = append(out, map[string]interface{}{
			"index":  i,
			"value":  output.Value,
			"script": hex.EncodeToString(output.ScriptPubKey),
		})
	}
	return out
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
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

// Local observations cannot establish global synchronization or network readiness.
func (c *controller) operationalHealth(height uint64, peers int) map[string]interface{} {
	capacity := "available"
	readiness := "isolated"
	if peers > 0 {
		readiness = "connected_local"
	}
	if err := c.chain.OperationalCapacity(); err != nil {
		capacity = err.Error()
		readiness = "resource_limited"
	}
	if c.chain.PublicationError() != nil {
		readiness = "reopen_required"
	}
	syncState := "unknown"
	if height == 0 {
		syncState = "genesis_only"
	}
	return map[string]interface{}{
		"liveness": "live", "storage_integrity": "startup_replay_verified", "synchronization": syncState,
		"connectivity": map[string]interface{}{"peers": peers, "isolated": peers == 0},
		"readiness":    readiness, "mining": c.miner != nil && c.miner.IsMining(),
		"resource_limits": capacity, "scope": "local", "global_readiness": "unknown",
	}
}
