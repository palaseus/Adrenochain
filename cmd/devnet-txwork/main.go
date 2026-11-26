// Command devnet-txwork builds disposable development wallets and submits
// ordinary signed transactions to a local control API.
//
// Key material is created with crypto/rand and stored only in the wallet
// directory. The workload seed chooses which unlocked output to spend. It does
// not derive private keys. Do not point this tool at a network that holds
// value anyone cares about.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/palaseus/adrenochain/pkg/wallet"
)

var nodeHTTP = &http.Client{Timeout: 10 * time.Second}

func main() {
	if len(os.Args) < 2 {
		fatalf("usage: devnet-txwork init|spend|loop|balance|faucet|retarget|classify")
	}
	switch os.Args[1] {
	case "init":
		os.Exit(cmdInit(os.Args[2:]))
	case "prepare":
		os.Exit(cmdPrepare(os.Args[2:]))
	case "submit":
		os.Exit(cmdSubmit(os.Args[2:]))
	case "spend":
		os.Exit(cmdSpend(os.Args[2:]))
	case "loop":
		os.Exit(cmdLoop(os.Args[2:]))
	case "balance":
		os.Exit(cmdBalance(os.Args[2:]))
	case "faucet":
		os.Exit(cmdFaucet(os.Args[2:]))
	case "retarget":
		os.Exit(cmdRetarget(os.Args[2:]))
	case "classify":
		os.Exit(cmdClassify(os.Args[2:]))
	default:
		fatalf("unknown command %s", os.Args[1])
	}
}

func cmdInit(args []string) int {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	dir := fs.String("dir", "", "wallet directory")
	count := fs.Int("count", 2, "number of disposable wallets")
	pass := fs.String("passphrase", "devnet-local", "wallet passphrase")
	_ = fs.Parse(args)
	if *dir == "" || *count < 1 {
		fatalf("init requires --dir and a positive --count")
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		fatalf("mkdir: %v", err)
	}
	out := make([]map[string]string, 0, *count)
	for i := 0; i < *count; i++ {
		address, script, err := createWallet(filepath.Join(*dir, fmt.Sprintf("w%d", i)), *pass)
		if err != nil {
			fatalf("wallet %d: %v", i, err)
		}
		out = append(out, map[string]string{
			"index":      fmt.Sprintf("%d", i),
			"address":    address,
			"script_hex": script,
		})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fatalf("encode: %v", err)
	}
	return 0
}

func cmdSpend(args []string) int {
	fs := flag.NewFlagSet("spend", flag.ExitOnError)
	dir := fs.String("dir", "", "wallet directory")
	from := fs.Int("from", 0, "sender wallet index")
	to := fs.Int("to", 1, "recipient wallet index")
	control := fs.String("control", "", "control host:port")
	fee := fs.Uint64("fee", 546, "fee")
	amount := fs.Uint64("amount", 1000, "amount to send")
	seed := fs.Uint64("seed", 1, "selects an unlocked output; does not derive keys")
	outpoint := fs.String("outpoint", "", "spend this txid:index when it is unlocked")
	pass := fs.String("passphrase", "devnet-local", "wallet passphrase")
	_ = fs.Parse(args)
	result := spendOnce(*dir, *from, *to, *control, *fee, *amount, *seed, *pass, *outpoint, "", nil)
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		fatalf("encode: %v", err)
	}
	if !result.Accepted {
		return 1
	}
	return 0
}

func cmdLoop(args []string) int {
	fs := flag.NewFlagSet("loop", flag.ExitOnError)
	dir := fs.String("dir", "", "wallet directory")
	control := fs.String("control", "", "control host:port")
	seconds := fs.Int("seconds", 600, "how long to submit")
	every := fs.Duration("every", 2*time.Second, "time between attempts")
	fee := fs.Uint64("fee", 546, "fee")
	amount := fs.Uint64("amount", 1000, "amount")
	seed := fs.Uint64("seed", 1, "workload seed")
	pass := fs.String("passphrase", "devnet-local", "wallet passphrase")
	summaryPath := fs.String("summary", "", "summary JSON path")
	_ = fs.Parse(args)
	if *dir == "" || *control == "" {
		fatalf("loop requires --dir and --control")
	}
	deadline := time.Now().Add(time.Duration(*seconds) * time.Second)
	var summary summary
	summary.Seed = *seed
	exclude := map[string]struct{}{}
	unique := map[string]struct{}{}
	var n uint64
	for time.Now().Before(deadline) {
		n++
		result := spendOnce(*dir, 0, 1, *control, *fee, *amount, *seed+n, *pass, "", "", exclude)
		if result.Outpoint != "" && (result.Accepted || result.Submitted > 0) {
			exclude[result.Outpoint] = struct{}{}
		}
		summary.Constructed += result.Constructed
		summary.Submitted += result.Submitted
		if result.Accepted {
			summary.Accepted++
			if result.Tx != "" {
				if _, seen := unique[result.Tx]; !seen {
					unique[result.Tx] = struct{}{}
					summary.AcceptedTxs = append(summary.AcceptedTxs, result.Tx)
				}
			}
		} else if result.Submitted > 0 {
			summary.Rejected++
		}
		summary.UniqueAccepted = len(unique)
		_ = json.NewEncoder(os.Stdout).Encode(result)
		time.Sleep(*every)
	}
	summary.Confirmed, summary.InMempool, summary.Absent, summary.Disposition = classifyAccepted(*control, summary.AcceptedTxs)
	summary.Pending = summary.InMempool
	if summary.Confirmed+summary.InMempool+summary.Absent != summary.UniqueAccepted && summary.UniqueAccepted > 0 {
		summary.Pending = summary.UniqueAccepted - summary.Confirmed
		if summary.Pending < 0 {
			summary.Pending = 0
		}
	}
	if *summaryPath != "" {
		raw, err := json.MarshalIndent(summary, "", "  ")
		if err != nil {
			fatalf("summary: %v", err)
		}
		if err := os.WriteFile(*summaryPath, append(raw, '\n'), 0o644); err != nil {
			fatalf("write summary: %v", err)
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(summary); err != nil {
		fatalf("encode: %v", err)
	}
	return 0
}

type spendResult struct {
	Constructed int                `json:"constructed"`
	Submitted   int                `json:"submitted"`
	Accepted    bool               `json:"accepted"`
	Tx          string             `json:"tx"`
	Outpoint    string             `json:"outpoint,omitempty"`
	Error       string             `json:"error,omitempty"`
	Seed        uint64             `json:"seed"`
	Transaction *block.Transaction `json:"transaction,omitempty"`
}

type summary struct {
	Seed            uint64     `json:"seed"`
	Constructed     int        `json:"constructed"`
	Submitted       int        `json:"submitted"`
	Accepted        int        `json:"accepted"`
	UniqueAccepted  int        `json:"unique_accepted"`
	Rejected        int        `json:"rejected"`
	Confirmed       int        `json:"confirmed"`
	InMempool       int        `json:"in_mempool"`
	Absent          int        `json:"absent"`
	Pending         int        `json:"pending"`
	SteadyConfirmed int        `json:"steady_confirmed,omitempty"`
	SteadyPending   int        `json:"steady_pending,omitempty"`
	SteadyInMempool int        `json:"steady_in_mempool,omitempty"`
	SteadyAbsent    int        `json:"steady_absent,omitempty"`
	AcceptedTxs     []string   `json:"accepted_txs"`
	Disposition     []txStatus `json:"disposition,omitempty"`
}

type txStatus struct {
	Tx    string `json:"tx"`
	State string `json:"state"`
}

type diagnostic struct {
	Height  uint64 `json:"height"`
	Tip     string `json:"tip"`
	Network string `json:"network"`
	UTXOs   []struct {
		TxHash   string `json:"tx_hash"`
		Index    uint32 `json:"index"`
		Value    uint64 `json:"value"`
		Script   string `json:"script"`
		Coinbase bool   `json:"coinbase"`
		Height   uint64 `json:"height"`
	} `json:"utxos"`
	Mempool []string `json:"mempool"`
}

type submitResponse struct {
	Accepted bool   `json:"accepted"`
	Error    string `json:"error"`
	Tx       string `json:"tx"`
}

func spendOnce(dir string, from, to int, control string, fee, amount, seed uint64, pass, outpoint, toAddress string, exclude map[string]struct{}) spendResult {
	return spendWithOptions(dir, from, to, control, fee, amount, seed, pass, outpoint, toAddress, exclude, true, "")
}

func spendWithOptions(dir string, from, to int, control string, fee, amount, seed uint64, pass, outpoint, toAddress string, exclude map[string]struct{}, broadcast bool, expectedNetwork string) spendResult {
	result := spendResult{Seed: seed}
	if dir == "" || control == "" {
		result.Error = "dir and control are required"
		return result
	}
	view, err := fetchDiagnostic(control)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	if expectedNetwork != "" && view.Network != expectedNetwork {
		result.Error = "network mismatch"
		return result
	}
	if amount > math.MaxUint64-fee {
		result.Error = "amount plus fee overflow"
		return result
	}
	network, err := hex.DecodeString(view.Network)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	sender, err := openWallet(filepath.Join(dir, fmt.Sprintf("w%d", from)), pass, network)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer sender.storage.Close()
	fromAcct := sender.wallet.GetDefaultAccount()
	if fromAcct == nil {
		result.Error = "wallet has no account"
		return result
	}
	recipientAddress := toAddress
	if recipientAddress == "" {
		recipient, openErr := openWallet(filepath.Join(dir, fmt.Sprintf("w%d", to)), pass, network)
		if openErr != nil {
			result.Error = openErr.Error()
			return result
		}
		defer recipient.storage.Close()
		toAcct := recipient.wallet.GetDefaultAccount()
		if toAcct == nil {
			result.Error = "wallet has no account"
			return result
		}
		recipientAddress = toAcct.Address
	}
	script := scriptHex(fromAcct.PublicKey)
	var matched []*utxo.UTXO
	for _, output := range view.UTXOs {
		if output.Script != script || output.Value <= fee+amount {
			continue
		}
		hash, decErr := hex.DecodeString(output.TxHash)
		scriptBytes, scriptErr := hex.DecodeString(output.Script)
		if decErr != nil || scriptErr != nil {
			continue
		}
		outpoint := output.TxHash + ":" + fmt.Sprintf("%d", output.Index)
		if _, skip := exclude[outpoint]; skip {
			continue
		}
		matched = append(matched, utxo.NewUTXO(hash, output.Index, output.Value, scriptBytes, fromAcct.Address, output.Coinbase, output.Height))
	}
	if outpoint != "" {
		filtered := make([]*utxo.UTXO, 0, 1)
		for _, candidate := range matched {
			id := hex.EncodeToString(candidate.TxHash) + ":" + fmt.Sprintf("%d", candidate.TxIndex)
			if id == outpoint {
				filtered = append(filtered, candidate)
			}
		}
		matched = filtered
	}
	if len(matched) == 0 {
		if outpoint != "" {
			result.Error = "outpoint is not an unlocked output for the sender"
		} else {
			result.Error = "no unlocked output for sender"
		}
		return result
	}
	chosen := matched[int(seed%uint64(len(matched)))]
	if outpoint != "" {
		chosen = matched[0]
	}
	result.Outpoint = hex.EncodeToString(chosen.TxHash) + ":" + fmt.Sprintf("%d", chosen.TxIndex)
	sender.set.AddUTXO(chosen)
	tx, err := sender.wallet.CreateTransaction(fromAcct.Address, recipientAddress, amount, fee)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Constructed = 1
	result.Transaction = tx
	result.Tx = hex.EncodeToString(tx.CalculateHash())
	if !broadcast {
		return result
	}
	raw, err := json.Marshal(tx)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Submitted = 1
	body, status, err := post(control, raw)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	var parsed submitResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		result.Error = fmt.Sprintf("status %d: %s", status, err)
		return result
	}
	result.Accepted = parsed.Accepted && status == http.StatusOK
	result.Tx = parsed.Tx
	if result.Tx == "" && tx.Hash != nil {
		result.Tx = hex.EncodeToString(tx.Hash)
	}
	if !result.Accepted {
		if parsed.Error != "" {
			result.Error = parsed.Error
		} else {
			result.Error = fmt.Sprintf("rejected status %d", status)
		}
	}
	return result
}

func noteConfirmations(control string, accepted []string, confirmed map[string]struct{}) {
	if len(accepted) == 0 {
		return
	}
	view, err := fetchDiagnostic(control)
	if err != nil {
		return
	}
	present := make(map[string]struct{}, len(view.UTXOs))
	for _, output := range view.UTXOs {
		present[output.TxHash] = struct{}{}
	}
	for _, txid := range accepted {
		if _, ok := present[txid]; ok {
			confirmed[txid] = struct{}{}
		}
	}
}

func classifyAccepted(control string, accepted []string) (confirmed, inMempool, absent int, states []txStatus) {
	view, err := fetchDiagnostic(control)
	if err != nil {
		for _, txid := range accepted {
			if txid == "" {
				continue
			}
			absent++
			states = append(states, txStatus{Tx: txid, State: "unknown"})
		}
		return 0, 0, absent, states
	}
	present := make(map[string]struct{})
	// Inspect canonical block membership, including transactions whose outputs
	// have all been spent. UTXO presence alone cannot establish confirmation.
	for height := uint64(0); height <= view.Height; height++ {
		response, err := nodeHTTP.Get(fmt.Sprintf("http://%s/v1/block?height=%d", control, height))
		if err != nil {
			return 0, 0, len(accepted), nil
		}
		var b struct {
			Transactions []string `json:"transactions"`
		}
		err = json.NewDecoder(response.Body).Decode(&b)
		response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK {
			return 0, 0, len(accepted), nil
		}
		for _, id := range b.Transactions {
			present[id] = struct{}{}
		}
	}
	again, err := fetchDiagnostic(control)
	if err != nil || again.Tip != view.Tip {
		return 0, 0, len(accepted), nil
	}

	pooled := make(map[string]struct{}, len(view.Mempool))
	for _, txid := range view.Mempool {
		pooled[txid] = struct{}{}
	}
	seen := make(map[string]struct{}, len(accepted))
	for _, txid := range accepted {
		if txid == "" {
			continue
		}
		if _, ok := seen[txid]; ok {
			continue
		}
		seen[txid] = struct{}{}
		state := "absent"
		if _, ok := present[txid]; ok {
			confirmed++
			state = "confirmed"
		} else if _, ok := pooled[txid]; ok {
			inMempool++
			state = "mempool"
		} else {
			absent++
		}
		states = append(states, txStatus{Tx: txid, State: state})
	}
	return confirmed, inMempool, absent, states
}

func cmdClassify(args []string) int {
	fs := flag.NewFlagSet("classify", flag.ExitOnError)
	control := fs.String("control", "", "control host:port")
	summaryPath := fs.String("summary", "", "summary JSON path")
	_ = fs.Parse(args)
	if *control == "" || *summaryPath == "" {
		fatalf("classify requires --control and --summary")
	}
	raw, err := os.ReadFile(*summaryPath)
	if err != nil {
		fatalf("read summary: %v", err)
	}
	var summary summary
	if err := json.Unmarshal(raw, &summary); err != nil {
		fatalf("summary: %v", err)
	}
	summary.Confirmed, summary.InMempool, summary.Absent, summary.Disposition = classifyAccepted(*control, summary.AcceptedTxs)
	summary.Pending = summary.InMempool
	if summary.Confirmed+summary.InMempool+summary.Absent != summary.UniqueAccepted && summary.UniqueAccepted > 0 {
		summary.Pending = summary.UniqueAccepted - summary.Confirmed
		if summary.Pending < 0 {
			summary.Pending = 0
		}
	}
	encoded, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		fatalf("summary: %v", err)
	}
	if err := os.WriteFile(*summaryPath, append(encoded, '\n'), 0o644); err != nil {
		fatalf("write summary: %v", err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(summary); err != nil {
		fatalf("encode: %v", err)
	}
	return 0
}

type opened struct {
	wallet  *wallet.Wallet
	storage *storage.Storage
	set     *utxo.UTXOSet
}

func createWallet(dir, pass string) (string, string, error) {
	store, err := storage.NewStorage(storage.DefaultStorageConfig().WithDataDir(dir))
	if err != nil {
		return "", "", err
	}
	defer store.Close()
	cfg := wallet.DefaultWalletConfig()
	cfg.Passphrase = pass
	cfg.WalletFile = "wallet.dat"
	w, err := wallet.NewWallet(cfg, utxo.NewUTXOSet(), store)
	if err != nil {
		return "", "", err
	}
	if err := w.Save(); err != nil {
		return "", "", err
	}
	acct := w.GetDefaultAccount()
	if acct == nil {
		return "", "", fmt.Errorf("no account")
	}
	return acct.Address, scriptHex(acct.PublicKey), nil
}

func openWallet(dir, pass string, network []byte) (*opened, error) {
	store, err := storage.NewStorage(storage.DefaultStorageConfig().WithDataDir(dir))
	if err != nil {
		return nil, err
	}
	set := utxo.NewUTXOSet()
	if err := set.BindNetwork(network); err != nil {
		store.Close()
		return nil, err
	}
	cfg := wallet.DefaultWalletConfig()
	cfg.Passphrase = pass
	cfg.WalletFile = "wallet.dat"
	w, err := wallet.NewWallet(cfg, set, store)
	if err != nil {
		store.Close()
		return nil, err
	}
	if err := w.Load(); err != nil {
		store.Close()
		return nil, err
	}
	return &opened{wallet: w, storage: store, set: set}, nil
}

func scriptHex(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[len(sum)-20:])
}

func fetchDiagnostic(control string) (diagnostic, error) {
	var view diagnostic
	resp, err := nodeHTTP.Get("http://" + control + "/v1/diagnostic")
	if err != nil {
		return view, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return view, err
	}
	if resp.StatusCode != http.StatusOK {
		return view, fmt.Errorf("diagnostic status %d", resp.StatusCode)
	}
	err = json.Unmarshal(body, &view)
	return view, err
}

func post(control string, raw []byte) ([]byte, int, error) {
	resp, err := nodeHTTP.Post("http://"+control+"/v1/transaction", "application/json", bytes.NewReader(raw))
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return body, resp.StatusCode, err
}

func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}

// cmdRetarget recomputes ExpectedDifficulty for every canonical retarget
// height in a node data directory. It fails when the accepted difficulty
// disagrees with that calculation, or when difficulty never changed.
func cmdRetarget(args []string) int {
	fs := flag.NewFlagSet("retarget", flag.ExitOnError)
	dir := fs.String("data-dir", "", "node data directory")
	factor := fs.Float64("difficulty-factor", 4, "difficulty adjustment factor")
	interval := fs.Uint64("retarget-interval", 2, "retarget interval")
	target := fs.Duration("target-block-time", 10*time.Second, "target block time")
	_ = fs.Parse(args)
	if *dir == "" {
		fatalf("retarget requires --data-dir")
	}
	store, err := storage.NewStorage(storage.DefaultStorageConfig().WithDataDir(*dir))
	if err != nil {
		fatalf("storage: %v", err)
	}
	defer store.Close()
	blocks, err := store.ListBlocks()
	if err != nil {
		fatalf("list blocks: %v", err)
	}
	state, err := store.GetChainState()
	if err != nil {
		fatalf("chainstate: %v", err)
	}
	byHash := make(map[string]*block.Block, len(blocks))
	for _, b := range blocks {
		if b == nil || b.Header == nil {
			continue
		}
		byHash[hex.EncodeToString(b.CalculateHash())] = b
	}
	tip := byHash[hex.EncodeToString(state.BestBlockHash)]
	if tip == nil {
		fatalf("canonical tip is not in the block directory")
	}
	var ordered []*block.Block
	for tip != nil {
		ordered = append(ordered, tip)
		if tip.Header.Height == 0 {
			break
		}
		prev := byHash[hex.EncodeToString(tip.Header.PrevBlockHash)]
		if prev == nil {
			fatalf("missing parent of height %d", tip.Header.Height)
		}
		tip = prev
	}
	for i, j := 0, len(ordered)-1; i < j; i, j = i+1, j-1 {
		ordered[i], ordered[j] = ordered[j], ordered[i]
	}
	reader := &canonReader{byHash: byHash, byHeight: make(map[uint64]*block.Block, len(ordered))}
	for _, b := range ordered {
		reader.byHeight[b.Header.Height] = b
		reader.height = b.Header.Height
	}
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentFactor = *factor
	cfg.DifficultyAdjustmentInterval = *interval
	cfg.TargetBlockTime = *target
	if err := cfg.Validate(); err != nil {
		fatalf("consensus config: %v", err)
	}
	engine := consensus.NewConsensus(cfg, reader)
	gaps := *interval - 1
	if *interval == 1 {
		gaps = 1
	}
	expectedSec := int64(time.Duration(gaps) * *target / time.Second)
	if expectedSec < 1 {
		expectedSec = 1
	}
	factorWhole := int64(math.Round(*factor))
	if factorWhole < 1 {
		factorWhole = 1
	}
	report := retargetReport{
		Interval:  *interval,
		Factor:    *factor,
		TargetSec: int64(*target / time.Second),
		Blocks:    len(ordered),
	}
	for i := 1; i < len(ordered); i++ {
		parent := ordered[i-1]
		child := ordered[i]
		expected, err := engine.ExpectedDifficulty(parent)
		if err != nil {
			fatalf("height %d: %v", child.Header.Height, err)
		}
		if expected != child.Header.Difficulty {
			fatalf("height %d accepted difficulty %d, calculation %d", child.Header.Height, child.Header.Difficulty, expected)
		}
		if !retargetBoundary(child.Header.Height, *interval) {
			continue
		}
		anchor := parent
		for n := uint64(0); n < gaps && anchor.Header.Height > 0; n++ {
			prev := reader.byHash[hex.EncodeToString(anchor.Header.PrevBlockHash)]
			if prev == nil {
				break
			}
			anchor = prev
		}
		actual := parent.Header.Timestamp.Unix() - anchor.Header.Timestamp.Unix()
		if actual < 1 {
			actual = 1
		}
		bound := "unclamped"
		if actual*factorWhole < expectedSec {
			bound = "clamped_fast"
		} else if actual > expectedSec*factorWhole {
			bound = "clamped_slow"
		}
		oldWork := new(big.Int).Lsh(big.NewInt(1), uint(parent.Header.Difficulty))
		newWork := new(big.Int).Lsh(big.NewInt(1), uint(child.Header.Difficulty))
		changed := child.Header.Difficulty != parent.Header.Difficulty
		if changed {
			report.Changes++
		}
		report.Epochs++
		report.Events = append(report.Events, retargetEvent{
			Height:        child.Header.Height,
			ParentID:      hex.EncodeToString(parent.CalculateHash()),
			AnchorID:      hex.EncodeToString(anchor.CalculateHash()),
			AnchorHeight:  anchor.Header.Height,
			OldDifficulty: parent.Header.Difficulty,
			NewDifficulty: child.Header.Difficulty,
			Calculated:    expected,
			OldWork:       oldWork.String(),
			NewWork:       newWork.String(),
			ActualSec:     actual,
			ExpectedSec:   expectedSec,
			Ratio:         fmt.Sprintf("%d/%d", expectedSec, actual),
			AppliedShift:  int(child.Header.Difficulty) - int(parent.Header.Difficulty),
			Bound:         bound,
			ParentUnix:    parent.Header.Timestamp.Unix(),
			AnchorUnix:    anchor.Header.Timestamp.Unix(),
			Changed:       changed,
			Tip:           hex.EncodeToString(child.CalculateHash()),
		})
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fatalf("encode: %v", err)
	}
	fmt.Printf("%s\n", encoded)
	fmt.Fprintf(os.Stderr, "RETARGET_CHANGES %d EPOCHS %d BLOCKS %d\n", report.Changes, report.Epochs, report.Blocks)
	if report.Changes == 0 {
		fmt.Fprintf(os.Stderr, "no difficulty change on the canonical chain of %d blocks\n", len(ordered))
		return 1
	}
	return 0
}

func retargetBoundary(height, interval uint64) bool {
	if height == 0 || interval == 0 {
		return false
	}
	if interval == 1 {
		return height >= 2
	}
	return height >= interval && height%interval == 0
}

type retargetReport struct {
	Interval  uint64          `json:"interval"`
	Factor    float64         `json:"factor"`
	TargetSec int64           `json:"target_sec"`
	Blocks    int             `json:"blocks"`
	Changes   int             `json:"changes"`
	Epochs    int             `json:"epochs"`
	Events    []retargetEvent `json:"events"`
}

type retargetEvent struct {
	Height        uint64 `json:"height"`
	ParentID      string `json:"parent"`
	AnchorID      string `json:"anchor"`
	AnchorHeight  uint64 `json:"anchor_height"`
	OldDifficulty uint64 `json:"old_difficulty"`
	NewDifficulty uint64 `json:"new_difficulty"`
	Calculated    uint64 `json:"calculated_difficulty"`
	OldWork       string `json:"old_work"`
	NewWork       string `json:"new_work"`
	ActualSec     int64  `json:"actual_sec"`
	ExpectedSec   int64  `json:"expected_sec"`
	Ratio         string `json:"expected_over_actual"`
	AppliedShift  int    `json:"applied_shift"`
	Bound         string `json:"adjustment_bound"`
	ParentUnix    int64  `json:"parent_unix"`
	AnchorUnix    int64  `json:"anchor_unix"`
	Changed       bool   `json:"changed"`
	Tip           string `json:"tip"`
}

type canonReader struct {
	byHash   map[string]*block.Block
	byHeight map[uint64]*block.Block
	height   uint64
}

func (c *canonReader) GetHeight() uint64 { return c.height }

func (c *canonReader) GetBlockByHeight(height uint64) *block.Block {
	return c.byHeight[height]
}

func (c *canonReader) GetBlock(hash []byte) *block.Block {
	if c == nil || len(hash) == 0 {
		return nil
	}
	return c.byHash[hex.EncodeToString(hash)]
}

func (c *canonReader) GetAccumulatedDifficulty(uint64) (*big.Int, error) {
	return big.NewInt(0), nil
}
