package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func cmdBalance(args []string) int {
	fs := flag.NewFlagSet("balance", flag.ContinueOnError)
	dir := fs.String("dir", "", "wallet directory")
	index := fs.Int("index", 0, "wallet index")
	control := fs.String("control", "", "loopback control host:port")
	pass := fs.String("passphrase", "devnet-local", "wallet passphrase")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 2
	}
	if *dir == "" || *control == "" {
		fmt.Fprintln(os.Stderr, "balance requires --dir and --control")
		return 2
	}
	view, err := fetchDiagnostic(*control)
	if err != nil {
		fmt.Fprintf(os.Stderr, "node unavailable: %v\n", err)
		return 1
	}
	network, err := hex.DecodeString(view.Network)
	if err != nil || len(network) != 32 {
		fmt.Fprintf(os.Stderr, "node network is not a digest\n")
		return 1
	}
	opened, err := openWallet(filepath.Join(*dir, fmt.Sprintf("w%d", *index)), *pass, network)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	defer opened.storage.Close()
	account := opened.wallet.GetDefaultAccount()
	if account == nil {
		fmt.Fprintln(os.Stderr, "wallet has no account")
		return 1
	}
	script := scriptHex(account.PublicKey)
	sum, count, err := sumMatchingUTXOs(view, script)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	payload := map[string]interface{}{
		"network":            view.Network,
		"address":            account.Address,
		"confirmed_utxo_sum": sum,
		"utxo_count":         count,
		"tip_scope":          "local",
		"note":               "sum of unspent outputs visible to this node; mempool receipts are not included; a later spend removes the output from this sum",
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	return 0
}

func sumMatchingUTXOs(view diagnostic, script string) (uint64, int, error) {
	var sum uint64
	count := 0
	for _, output := range view.UTXOs {
		if output.Script != script {
			continue
		}
		if sum > ^uint64(0)-output.Value {
			return 0, 0, fmt.Errorf("utxo sum overflow")
		}
		sum += output.Value
		count++
	}
	return sum, count, nil
}
