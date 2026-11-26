package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/palaseus/adrenochain/pkg/wallet"
	"net/http"
	"os"

	"github.com/palaseus/adrenochain/pkg/block"
)

type signedEnvelope struct {
	Network     string             `json:"network"`
	Recipient   string             `json:"recipient"`
	Amount      uint64             `json:"amount"`
	Fee         uint64             `json:"fee"`
	Transaction *block.Transaction `json:"transaction"`
}

func cmdPrepare(args []string) int {
	fs := flag.NewFlagSet("prepare", flag.ContinueOnError)
	dir := fs.String("dir", "", "local disposable wallets directory")
	from := fs.Int("from", 0, "sender index")
	to := fs.String("to", "", "recipient address")
	control := fs.String("control", "", "loopback node host:port")
	allow := fs.String("allow-network", "", "expected NetworkDigest")
	amount := fs.Uint64("amount", 1000, "recipient amount")
	fee := fs.Uint64("fee", 546, "fee")
	out := fs.String("out", "", "new signed envelope file; never overwritten")
	pass := fs.String("passphrase", "devnet-local", "local wallet passphrase")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	digest, err := normalizeDigest(*allow)
	if err != nil {
		return workflowError(err)
	}
	if *out == "" || *to == "" {
		return workflowError(fmt.Errorf("out and to are required"))
	}
	result := spendWithOptions(*dir, *from, 0, *control, *fee, *amount, 1, *pass, "", *to, nil, false, digest)
	if result.Constructed != 1 {
		return workflowError(fmt.Errorf("%s", result.Error))
	}
	envelope := signedEnvelope{digest, *to, *amount, *fee, result.Transaction}
	raw, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return workflowError(err)
	}
	file, err := os.OpenFile(*out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return workflowError(err)
	}
	_, err = file.Write(append(raw, '\n'))
	closeErr := file.Close()
	if err != nil {
		return workflowError(err)
	}
	if closeErr != nil {
		return workflowError(closeErr)
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]interface{}{"signed_file": *out, "network": digest, "recipient": *to, "amount": *amount, "fee": *fee, "tx": result.Tx, "broadcast": false})
	return 0
}

func cmdSubmit(args []string) int {
	fs := flag.NewFlagSet("submit", flag.ContinueOnError)
	file := fs.String("file", "", "reviewed signed envelope")
	control := fs.String("control", "", "loopback node host:port")
	allow := fs.String("allow-network", "", "expected NetworkDigest")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	digest, err := normalizeDigest(*allow)
	if err != nil {
		return workflowError(err)
	}
	raw, err := os.ReadFile(*file)
	if err != nil {
		return workflowError(err)
	}
	var envelope signedEnvelope
	if err = json.Unmarshal(raw, &envelope); err != nil {
		return workflowError(err)
	}
	if envelope.Network != digest {
		return workflowError(fmt.Errorf("network mismatch"))
	}
	view, err := fetchDiagnostic(*control)
	if err != nil {
		return workflowError(err)
	}
	if view.Network != digest {
		return workflowError(fmt.Errorf("network mismatch"))
	}
	tx := envelope.Transaction
	if tx == nil {
		return workflowError(fmt.Errorf("missing transaction"))
	}
	if err = tx.IsValid(); err != nil {
		return workflowError(err)
	}
	if hex.EncodeToString(tx.Hash) != hex.EncodeToString(tx.CalculateHash()) {
		return workflowError(fmt.Errorf("transaction identifier mismatch"))
	}
	// The envelope is review metadata; the signed transaction is authoritative.
	// Check its recipient and exact output value before submitting that transaction.
	if err = validateEnvelope(envelope); err != nil {
		return workflowError(err)
	}
	raw, err = json.Marshal(tx)
	if err != nil {
		return workflowError(err)
	}
	body, status, err := post(*control, raw)
	if err != nil {
		return workflowError(err)
	}
	fmt.Println(string(body))
	if status != http.StatusOK {
		return 1
	}
	return 0
}

func workflowError(err error) int { fmt.Fprintln(os.Stderr, err); return 1 }

func validateEnvelope(envelope signedEnvelope) error {
	hash, err := wallet.PubKeyHashFromAddress(envelope.Recipient)
	if err != nil {
		return fmt.Errorf("invalid recipient: %w", err)
	}
	if envelope.Transaction.Fee != envelope.Fee {
		return fmt.Errorf("review fee mismatch")
	}
	for _, output := range envelope.Transaction.Outputs {
		if output.Value == envelope.Amount && bytes.Equal(output.ScriptPubKey, hash) {
			return nil
		}
	}
	return fmt.Errorf("review recipient or amount mismatch")
}
