package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/palaseus/adrenochain/pkg/wallet"
)

// The faucet spends an existing funded development wallet. It does not mint
// coins, hold a general signing oracle, or convert test value into real assets.

const (
	defaultFaucetMaxAmount = uint64(1000)
	defaultFaucetMaxTotal  = uint64(1_000_000)
)

type faucetLimits struct {
	AllowNetwork string
	MaxAmount    uint64
	MaxTotal     uint64
	MinInterval  time.Duration
}

type faucetRecord struct {
	Address  string `json:"address"`
	Amount   uint64 `json:"amount"`
	Tx       string `json:"tx,omitempty"`
	At       string `json:"at"`
	Accepted bool   `json:"accepted"`
}

type faucetLedger struct {
	AllowNetwork string                  `json:"allow_network"`
	Distributed  uint64                  `json:"distributed"`
	LastUnix     int64                   `json:"last_unix"`
	Requests     map[string]faucetRecord `json:"requests"`
}

type faucetRequest struct {
	ID              string
	Address         string
	Amount          uint64
	ObservedNetwork string
	Now             time.Time
}

type faucetDecision struct {
	Allow        bool
	Duplicate    bool
	Reason       string
	AllowNetwork string
	Record       faucetRecord
}

func cmdFaucet(args []string) int {
	fs := flag.NewFlagSet("faucet", flag.ContinueOnError)
	dir := fs.String("dir", "", "directory of the existing funded wallet")
	from := fs.Int("from", 0, "funded wallet index")
	control := fs.String("control", "", "loopback control host:port")
	allow := fs.String("allow-network", "", "required NetworkDigest hex; empty is rejected")
	to := fs.String("to", "", "recipient development address")
	amount := fs.Uint64("amount", defaultFaucetMaxAmount, "amount")
	maxAmount := fs.Uint64("max-amount", defaultFaucetMaxAmount, "per-request cap")
	maxTotal := fs.Uint64("max-total", defaultFaucetMaxTotal, "total this state file may distribute")
	minInterval := fs.Duration("min-interval", time.Second, "minimum time between accepted spends")
	requestID := fs.String("request-id", "", "idempotency key")
	fee := fs.Uint64("fee", 546, "fee paid by the funding wallet")
	pass := fs.String("passphrase", "devnet-local", "funding wallet passphrase")
	statePath := fs.String("state", "", "state file; default <dir>/faucet-state.json")
	reply := map[string]interface{}{
		"note": "development-network faucet; spends an existing wallet; not a production service",
	}
	fail := func(reason string) int {
		reply["accepted"] = false
		reply["error"] = reason
		encodeFaucet(reply)
		return 1
	}
	if err := fs.Parse(args); err != nil {
		return fail(err.Error())
	}
	if *dir == "" || *control == "" {
		return fail("dir and control are required")
	}
	limits := faucetLimits{
		AllowNetwork: *allow,
		MaxAmount:    *maxAmount,
		MaxTotal:     *maxTotal,
		MinInterval:  *minInterval,
	}
	if _, err := normalizeDigest(limits.AllowNetwork); err != nil {
		return fail(err.Error())
	}
	view, err := fetchDiagnostic(*control)
	if err != nil {
		return fail("node unavailable: " + err.Error())
	}
	stateFile := *statePath
	if stateFile == "" {
		stateFile = filepath.Join(*dir, "faucet-state.json")
	}
	lock, err := lockFaucet(filepath.Join(filepath.Dir(stateFile), "faucet.lock"))
	if err != nil {
		return fail(err.Error())
	}
	defer unlockFaucet(lock)
	ledger, err := loadFaucetLedger(stateFile)
	if err != nil {
		return fail(err.Error())
	}
	decision := evaluateFaucet(limits, ledger, faucetRequest{
		ID:              *requestID,
		Address:         *to,
		Amount:          *amount,
		ObservedNetwork: view.Network,
		Now:             time.Now(),
	})
	reply["allow_network"] = decision.AllowNetwork
	reply["request_id"] = *requestID
	reply["address"] = *to
	reply["amount"] = *amount
	reply["distributed"] = ledger.Distributed
	if decision.Duplicate {
		reply["duplicate"] = true
		reply["accepted"] = decision.Record.Accepted
		reply["tx"] = decision.Record.Tx
		if !decision.Record.Accepted {
			reply["error"] = decision.Reason
		}
		encodeFaucet(reply)
		if decision.Record.Accepted {
			return 0
		}
		return 1
	}
	if !decision.Allow {
		return fail(decision.Reason)
	}
	result := spendWithOptions(*dir, *from, 0, *control, *fee, *amount, uint64(time.Now().UnixNano()), *pass, "", *to, nil, true, decision.AllowNetwork)
	reply["constructed"] = result.Constructed
	reply["submitted"] = result.Submitted
	reply["accepted"] = result.Accepted
	reply["tx"] = result.Tx
	if !result.Accepted {
		if result.Error != "" {
			reply["error"] = result.Error
		} else {
			reply["error"] = "spend was not accepted"
		}
		encodeFaucet(reply)
		return 1
	}
	updated, err := commitFaucet(ledger, *requestID, faucetRecord{
		Address:  *to,
		Amount:   *amount,
		Tx:       result.Tx,
		At:       time.Now().UTC().Format(time.RFC3339),
		Accepted: true,
	}, decision.AllowNetwork)
	if err != nil {
		reply["error"] = "spend was accepted but faucet state was not saved: " + err.Error()
		encodeFaucet(reply)
		return 1
	}
	if err := saveFaucetLedger(stateFile, updated); err != nil {
		reply["error"] = "spend was accepted but faucet state was not saved: " + err.Error()
		encodeFaucet(reply)
		return 1
	}
	reply["distributed"] = updated.Distributed
	encodeFaucet(reply)
	return 0
}

func evaluateFaucet(limits faucetLimits, ledger faucetLedger, req faucetRequest) faucetDecision {
	allow, err := normalizeDigest(limits.AllowNetwork)
	if err != nil {
		return faucetDecision{Reason: err.Error()}
	}
	if strings.TrimSpace(req.ObservedNetwork) == "" {
		return faucetDecision{AllowNetwork: allow, Reason: "node network is unknown"}
	}
	observed, err := normalizeDigest(req.ObservedNetwork)
	if err != nil {
		return faucetDecision{AllowNetwork: allow, Reason: "node network is not a digest: " + err.Error()}
	}
	if allow != observed {
		return faucetDecision{AllowNetwork: allow, Reason: "network mismatch"}
	}
	if ledger.AllowNetwork != "" && ledger.AllowNetwork != allow {
		return faucetDecision{AllowNetwork: allow, Reason: "faucet state is bound to another network"}
	}
	id := strings.TrimSpace(req.ID)
	if id == "" || len(id) > 128 || strings.ContainsAny(id, "\r\n") {
		return faucetDecision{AllowNetwork: allow, Reason: "request-id is required"}
	}
	if ledger.Requests != nil {
		if previous, ok := ledger.Requests[id]; ok {
			if previous.Address == req.Address && previous.Amount == req.Amount {
				return faucetDecision{Duplicate: true, AllowNetwork: allow, Record: previous, Reason: "duplicate request"}
			}
			return faucetDecision{AllowNetwork: allow, Reason: "request id already used for a different payout"}
		}
	}
	if limits.MaxAmount == 0 || req.Amount == 0 || req.Amount > limits.MaxAmount {
		return faucetDecision{AllowNetwork: allow, Reason: "amount is outside the faucet cap"}
	}
	if limits.MaxTotal == 0 || ledger.Distributed > limits.MaxTotal || req.Amount > limits.MaxTotal-ledger.Distributed {
		return faucetDecision{AllowNetwork: allow, Reason: "faucet total cap reached"}
	}
	if _, err := wallet.PubKeyHashFromAddress(req.Address); err != nil {
		return faucetDecision{AllowNetwork: allow, Reason: "invalid address"}
	}
	if limits.MinInterval > 0 && ledger.LastUnix > 0 {
		last := time.Unix(ledger.LastUnix, 0)
		if req.Now.Before(last.Add(limits.MinInterval)) {
			return faucetDecision{AllowNetwork: allow, Reason: "faucet rate limit"}
		}
	}
	return faucetDecision{Allow: true, AllowNetwork: allow}
}

func commitFaucet(ledger faucetLedger, id string, rec faucetRecord, allow string) (faucetLedger, error) {
	if ledger.Requests == nil {
		ledger.Requests = make(map[string]faucetRecord)
	}
	if _, ok := ledger.Requests[id]; ok {
		return ledger, fmt.Errorf("request already recorded")
	}
	if rec.Amount > ^uint64(0)-ledger.Distributed {
		return ledger, fmt.Errorf("distributed total overflow")
	}
	ledger.AllowNetwork = allow
	ledger.Distributed += rec.Amount
	ledger.LastUnix = time.Now().Unix()
	ledger.Requests[id] = rec
	return ledger, nil
}

func normalizeDigest(value string) (string, error) {
	text := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(value)), "0x")
	if text == "" {
		return "", fmt.Errorf("allow-network is required")
	}
	if len(text) != 64 {
		return "", fmt.Errorf("network digest must be 64 hex characters")
	}
	if _, err := hex.DecodeString(text); err != nil {
		return "", fmt.Errorf("network digest must be 64 hex characters")
	}
	return text, nil
}

func loadFaucetLedger(path string) (faucetLedger, error) {
	var ledger faucetLedger
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			ledger.Requests = make(map[string]faucetRecord)
			return ledger, nil
		}
		return ledger, err
	}
	if err := json.Unmarshal(raw, &ledger); err != nil {
		return ledger, fmt.Errorf("faucet state is corrupt and was not replaced: %w", err)
	}
	if ledger.Requests == nil {
		ledger.Requests = make(map[string]faucetRecord)
	}
	return ledger, nil
}

func saveFaucetLedger(path string, ledger faucetLedger) error {
	raw, err := json.MarshalIndent(ledger, "", "  ")
	if err != nil {
		return err
	}
	if strings.Contains(string(raw), "private") || strings.Contains(strings.ToLower(string(raw)), "passphrase") {
		return fmt.Errorf("refusing to write faucet state that mentions secret material")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".pending"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func lockFaucet(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("faucet lock is busy")
	}
	return file, nil
}

func unlockFaucet(file *os.File) {
	if file == nil {
		return
	}
	_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
	_ = file.Close()
}

func encodeFaucet(body map[string]interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(body)
}
