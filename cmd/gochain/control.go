//go:build go1.20

package main

import (
	"context"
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
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/miner"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	netpkg "github.com/palaseus/adrenochain/pkg/net"
	"github.com/palaseus/adrenochain/pkg/storage"
	nodesync "github.com/palaseus/adrenochain/pkg/sync"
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
	chain      *chain.Chain
	pool       *mempool.Mempool
	miner      *miner.Miner
	net        *netpkg.Network
	announce   func([]byte)
	retransmit func(context.Context, peer.ID, []byte) error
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
	mux.HandleFunc("/v1/transaction/retransmit", c.retransmitTransaction)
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
	profile := "native-v1"
	if c.chain.NativeV2() {
		profile = "native-v2"
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"software":                    version.Software,
		"protocol":                    version.Protocol,
		"consensus_profile":           profile,
		"release":                     version.Release,
		"network":                     hex.EncodeToString(state.NetworkID),
		"tip":                         hex.EncodeToString(state.Tip),
		"tip_scope":                   "local",
		"publication_reopen_required": c.chain.PublicationError() != nil,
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

// retransmitTransaction is a loopback operator action for one resident
// envelope and one connected peer. It never admits or broadcasts a duplicate.
func (c *controller) retransmitTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	if c.retransmit == nil {
		http.Error(w, "relay unavailable", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		Peer     string `json:"peer"`
		Envelope string `json:"envelope"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "malformed relay request", 400)
		return
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		http.Error(w, "trailing request data", 400)
		return
	}
	id, peerErr := peer.Decode(req.Peer)
	hash, hashErr := hex.DecodeString(req.Envelope)
	if peerErr != nil || hashErr != nil || len(hash) != 32 {
		http.Error(w, "invalid peer or envelope", 400)
		return
	}
	if err := c.chain.PublicationError(); err != nil {
		http.Error(w, err.Error(), 503)
		return
	}
	tx := c.pool.GetTransaction(hash)
	if tx == nil {
		http.Error(w, "envelope is not resident", 404)
		return
	}
	raw, err := json.Marshal(tx)
	if err != nil {
		http.Error(w, "encode resident transaction", 500)
		return
	}
	if err = c.retransmit(r.Context(), id, raw); err != nil {
		if errors.Is(err, nodesync.ErrBudget) {
			http.Error(w, "relay budget exhausted", 429)
			return
		}
		http.Error(w, err.Error(), 502)
		return
	}
	writeJSON(w, 200, map[string]bool{"sent": true})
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
	body := map[string]interface{}{
		"accepted": err == nil,
		"error":    errorText(err),
		"tx":       txHash(tx),
	}
	if tx != nil {
		body["envelope"] = hex.EncodeToString(tx.CalculateHash())
		if id, ok := c.nativeIntent(tx); ok {
			body["intent"] = hex.EncodeToString(id)
		}
	}
	writeJSON(w, status, body)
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
	intentText := r.URL.Query().Get("intent")
	if hashText == "" && intentText == "" {
		http.Error(w, "hash or intent is required", http.StatusBadRequest)
		return
	}
	var wantEnv, wantIntent []byte
	if hashText != "" {
		raw, err := hex.DecodeString(hashText)
		if err != nil || len(raw) != 32 {
			http.Error(w, "hash must be 32 bytes", http.StatusBadRequest)
			return
		}
		wantEnv = raw
	}
	if intentText != "" {
		if !c.chain.NativeV2() {
			http.Error(w, "intent lookup requires the native-v2 profile", http.StatusBadRequest)
			return
		}
		raw, err := hex.DecodeString(intentText)
		if err != nil || len(raw) != 32 {
			http.Error(w, "intent must be 32 bytes", http.StatusBadRequest)
			return
		}
		wantIntent = raw
	}
	found, status, msg := c.locateTransaction(wantEnv, wantIntent)
	if status == http.StatusOK {
		writeJSON(w, http.StatusOK, found)
		return
	}
	http.Error(w, msg, status)
}

type txHit struct {
	height  uint64
	index   int
	tx      *block.Transaction
	mempool bool
}

func (c *controller) locateTransaction(wantEnv, wantIntent []byte) (map[string]interface{}, int, string) {
	var envHits, intentHits, aliasHits []txHit
	tip := c.chain.GetHeight()
	for height := uint64(0); height <= tip; height++ {
		current := c.chain.GetBlockByHeight(height)
		if current == nil {
			continue
		}
		for index, tx := range current.Transactions {
			if tx == nil {
				continue
			}
			c.classifyHit(tx, height, index, false, wantEnv, wantIntent, &envHits, &intentHits, &aliasHits)
		}
	}
	if c.pool != nil {
		for _, hash := range c.pool.TransactionHashes() {
			tx := c.pool.GetTransaction(hash)
			if tx == nil {
				continue
			}
			c.classifyHit(tx, 0, 0, true, wantEnv, wantIntent, &envHits, &intentHits, &aliasHits)
		}
	}
	envHits = preferCanonical(envHits)
	intentHits = preferCanonical(intentHits)
	if len(aliasHits) > 0 && (len(envHits) > 0 || len(intentHits) > 0) {
		return nil, http.StatusConflict, "identifier matches an envelope and a different intent"
	}
	if wantEnv != nil && wantIntent != nil {
		if len(envHits) == 1 && len(intentHits) == 1 && sameHit(envHits[0], intentHits[0]) {
			return c.txView(envHits[0], tip, "envelope+intent"), http.StatusOK, ""
		}
		if len(envHits) == 0 && len(intentHits) == 0 {
			return nil, http.StatusNotFound, "transaction not in the local canonical chain or mempool"
		}
		return nil, http.StatusConflict, "hash and intent do not name the same transaction"
	}
	if wantEnv != nil {
		if len(envHits) > 1 {
			return nil, http.StatusConflict, "envelope identifier is ambiguous"
		}
		if len(envHits) == 1 {
			return c.txView(envHits[0], tip, "envelope"), http.StatusOK, ""
		}
	}
	if wantIntent != nil {
		if len(intentHits) > 1 {
			return nil, http.StatusConflict, "intent identifier is ambiguous"
		}
		if len(intentHits) == 1 {
			return c.txView(intentHits[0], tip, "intent"), http.StatusOK, ""
		}
	}
	return nil, http.StatusNotFound, "transaction not in the local canonical chain or mempool"
}

func (c *controller) classifyHit(tx *block.Transaction, height uint64, index int, mempool bool, wantEnv, wantIntent []byte, envHits, intentHits, aliasHits *[]txHit) {
	envelope := tx.CalculateHash()
	hit := txHit{height: height, index: index, tx: tx, mempool: mempool}
	envMatch := wantEnv != nil && bytesEqual(envelope, wantEnv)
	var intent []byte
	var intentOK bool
	if c.chain.NativeV2() {
		if id, ok := c.nativeIntent(tx); ok {
			intent = id
			intentOK = true
		}
	}
	intentMatch := wantIntent != nil && intentOK && bytesEqual(intent, wantIntent)
	if envMatch {
		*envHits = append(*envHits, hit)
	}
	if intentMatch {
		*intentHits = append(*intentHits, hit)
	}
	if intentOK && wantEnv != nil && bytesEqual(intent, wantEnv) && !bytesEqual(envelope, wantEnv) {
		*aliasHits = append(*aliasHits, hit)
	}
	if intentOK && wantIntent != nil && bytesEqual(envelope, wantIntent) && !bytesEqual(intent, wantIntent) {
		*aliasHits = append(*aliasHits, hit)
	}
}

func preferCanonical(hits []txHit) []txHit {
	canonical := hits[:0]
	for _, hit := range hits {
		if !hit.mempool {
			canonical = append(canonical, hit)
		}
	}
	if len(canonical) > 0 {
		return canonical
	}
	return hits
}

func sameHit(a, b txHit) bool {
	return a.mempool == b.mempool && a.height == b.height && a.index == b.index && bytesEqual(a.tx.CalculateHash(), b.tx.CalculateHash())
}

func (c *controller) txView(hit txHit, tip uint64, matchedBy string) map[string]interface{} {
	tx := hit.tx
	envelope := hex.EncodeToString(tx.CalculateHash())
	body := map[string]interface{}{
		"found":         true,
		"canonical":     !hit.mempool,
		"tip_scope":     "local",
		"confirmations": 0,
		"finality":      "unconfirmed",
		"tx":            envelope,
		"envelope":      envelope,
		"matched_by":    matchedBy,
		"canonical_hex": hex.EncodeToString(tx.CanonicalBytes()),
	}
	if id, ok := c.nativeIntent(tx); ok {
		body["intent"] = hex.EncodeToString(id)
	}
	if hit.mempool {
		body["in_mempool"] = true
		return body
	}
	body["height"] = hit.height
	body["index"] = hit.index
	body["confirmations"] = tip - hit.height
	body["finality"] = "not_irreversible"
	body["version"] = tx.Version
	body["lock_time"] = tx.LockTime
	body["declared_fee"] = tx.Fee
	body["inputs"] = len(tx.Inputs)
	body["outputs"] = outputSummaries(tx)
	return body
}

func (c *controller) nativeIntent(tx *block.Transaction) ([]byte, bool) {
	if c == nil || c.chain == nil || !c.chain.NativeV2() || tx == nil {
		return nil, false
	}
	id, err := nativev2.IntentOf(c.chain.NetworkID(), tx)
	if err != nil {
		return nil, false
	}
	return append([]byte(nil), id[:]...), true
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
	details := make([]map[string]interface{}, 0, len(b.Transactions))
	for i, tx := range b.Transactions {
		if tx == nil {
			continue
		}
		envelope := hex.EncodeToString(tx.CalculateHash())
		txs = append(txs, envelope)
		item := map[string]interface{}{
			"index":         i,
			"envelope":      envelope,
			"canonical_hex": hex.EncodeToString(tx.CanonicalBytes()),
		}
		if node.NativeV2() {
			if id, err := nativev2.IntentOf(node.NetworkID(), tx); err == nil {
				item["intent"] = hex.EncodeToString(id[:])
			}
		}
		details = append(details, item)
	}
	return map[string]interface{}{
		"hash":                hex.EncodeToString(hash),
		"height":              b.Header.Height,
		"version":             b.Header.Version,
		"previous":            hex.EncodeToString(b.Header.PrevBlockHash),
		"merkle":              hex.EncodeToString(b.Header.MerkleRoot),
		"unix":                b.Header.Timestamp.Unix(),
		"difficulty":          b.Header.Difficulty,
		"nonce":               b.Header.Nonce,
		"canonical":           canonical,
		"validated_work":      node.ChainWork(hash).Text(10),
		"tip_scope":           "local",
		"confirmations":       depth,
		"finality":            "not_irreversible",
		"transactions":        txs,
		"transaction_details": details,
		"network":             hex.EncodeToString(node.NetworkID()),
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
	liveness := "live"
	integrity := "startup_replay_verified"
	if peers > 0 {
		readiness = "connected_local"
	}
	if err := c.chain.OperationalCapacity(); err != nil {
		capacity = err.Error()
		readiness = "resource_limited"
	}
	// An uncertain canonical marker is already visible in memory. Nested health
	// must not keep reporting a verified startup while mutation is fenced.
	if err := c.chain.PublicationError(); err != nil {
		liveness = "degraded"
		integrity = "reopen_required"
		readiness = "reopen_required"
	}
	syncState := "unknown"
	if height == 0 {
		syncState = "genesis_only"
	}
	return map[string]interface{}{
		"liveness": liveness, "storage_integrity": integrity, "synchronization": syncState,
		"connectivity": map[string]interface{}{"peers": peers, "isolated": peers == 0},
		"readiness":    readiness, "mining": c.miner != nil && c.miner.IsMining(),
		"resource_limits": capacity, "scope": "local", "global_readiness": "unknown",
		"publication_reopen_required": c.chain.PublicationError() != nil,
	}
}
