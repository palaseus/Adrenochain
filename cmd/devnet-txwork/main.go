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

func main() {
	if len(os.Args) < 2 {
		fatalf("usage: devnet-txwork init|spend|loop")
	}
	switch os.Args[1] {
	case "init":
		os.Exit(cmdInit(os.Args[2:]))
	case "spend":
		os.Exit(cmdSpend(os.Args[2:]))
	case "loop":
		os.Exit(cmdLoop(os.Args[2:]))
	case "retarget":
		os.Exit(cmdRetarget(os.Args[2:]))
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
	pass := fs.String("passphrase", "devnet-local", "wallet passphrase")
	_ = fs.Parse(args)
	result := spendOnce(*dir, *from, *to, *control, *fee, *amount, *seed, *pass, nil)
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
	confirmed := map[string]struct{}{}
	exclude := map[string]struct{}{}
	var n uint64
	for time.Now().Before(deadline) {
		n++
		result := spendOnce(*dir, 0, 1, *control, *fee, *amount, *seed+n, *pass, exclude)
		if result.Outpoint != "" && (result.Accepted || result.Submitted > 0) {
			exclude[result.Outpoint] = struct{}{}
		}
		summary.Constructed += result.Constructed
		summary.Submitted += result.Submitted
		if result.Accepted {
			summary.Accepted++
			summary.AcceptedTxs = append(summary.AcceptedTxs, result.Tx)
		} else if result.Submitted > 0 {
			summary.Rejected++
		}
		noteConfirmations(*control, summary.AcceptedTxs, confirmed)
		_ = json.NewEncoder(os.Stdout).Encode(result)
		time.Sleep(*every)
	}
	noteConfirmations(*control, summary.AcceptedTxs, confirmed)
	summary.Confirmed = len(confirmed)
	summary.Pending = summary.Accepted - summary.Confirmed
	if summary.Pending < 0 {
		summary.Pending = 0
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
	Constructed int    `json:"constructed"`
	Submitted   int    `json:"submitted"`
	Accepted    bool   `json:"accepted"`
	Tx          string `json:"tx"`
	Outpoint    string `json:"outpoint,omitempty"`
	Error       string `json:"error,omitempty"`
	Seed        uint64 `json:"seed"`
}

type summary struct {
	Seed        uint64   `json:"seed"`
	Constructed int      `json:"constructed"`
	Submitted   int      `json:"submitted"`
	Accepted    int      `json:"accepted"`
	Rejected    int      `json:"rejected"`
	Confirmed   int      `json:"confirmed"`
	Pending     int      `json:"pending"`
	AcceptedTxs []string `json:"accepted_txs"`
}

type diagnostic struct {
	Network string `json:"network"`
	UTXOs   []struct {
		TxHash   string `json:"tx_hash"`
		Index    uint32 `json:"index"`
		Value    uint64 `json:"value"`
		Script   string `json:"script"`
		Coinbase bool   `json:"coinbase"`
		Height   uint64 `json:"height"`
	} `json:"utxos"`
}

type submitResponse struct {
	Accepted bool   `json:"accepted"`
	Error    string `json:"error"`
	Tx       string `json:"tx"`
}

func spendOnce(dir string, from, to int, control string, fee, amount, seed uint64, pass string, exclude map[string]struct{}) spendResult {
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
	recipient, err := openWallet(filepath.Join(dir, fmt.Sprintf("w%d", to)), pass, network)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer recipient.storage.Close()
	fromAcct := sender.wallet.GetDefaultAccount()
	toAcct := recipient.wallet.GetDefaultAccount()
	if fromAcct == nil || toAcct == nil {
		result.Error = "wallet has no account"
		return result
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
	if len(matched) == 0 {
		result.Error = "no unlocked output for sender"
		return result
	}
	chosen := matched[int(seed%uint64(len(matched)))]
	result.Outpoint = hex.EncodeToString(chosen.TxHash) + ":" + fmt.Sprintf("%d", chosen.TxIndex)
	sender.set.AddUTXO(chosen)
	tx, err := sender.wallet.CreateTransaction(fromAcct.Address, toAcct.Address, amount, fee)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Constructed = 1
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
	resp, err := http.Get("http://" + control + "/v1/diagnostic")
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
	resp, err := http.Post("http://"+control+"/v1/transaction", "application/json", bytes.NewReader(raw))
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
	var first *retargetEvent
	checked := 0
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
		if child.Header.Difficulty != parent.Header.Difficulty {
			checked++
			if first == nil {
				anchor := parent
				gaps := *interval - 1
				if *interval == 1 {
					gaps = 1
				}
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
				first = &retargetEvent{
					Height:      child.Header.Height,
					Parent:      parent.Header.Difficulty,
					Accepted:    child.Header.Difficulty,
					Calculated:  expected,
					ActualSec:   actual,
					ExpectedSec: int64(time.Duration(gaps) * *target / time.Second),
					Tip:         hex.EncodeToString(child.CalculateHash()),
				}
			}
		}
	}
	if first == nil {
		fmt.Fprintf(os.Stderr, "no difficulty change on the canonical chain of %d blocks\n", len(ordered))
		return 1
	}
	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(first); err != nil {
		fatalf("encode: %v", err)
	}
	fmt.Fprintf(os.Stderr, "RETARGET_CHANGES %d\n", checked)
	return 0
}

type retargetEvent struct {
	Height      uint64 `json:"height"`
	Parent      uint64 `json:"parent_difficulty"`
	Accepted    uint64 `json:"accepted_difficulty"`
	Calculated  uint64 `json:"calculated_difficulty"`
	ActualSec   int64  `json:"actual_sec"`
	ExpectedSec int64  `json:"expected_sec"`
	Tip         string `json:"tip"`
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
