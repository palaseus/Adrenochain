package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/doccommit"
	"github.com/palaseus/adrenochain/pkg/storage"
)

func TestCLICommitProveAndReject(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.bin")
	body := []byte("alpha\n")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if code := run([]string{"commit", "--file", path}, &out, &errBuf); code != 0 {
		t.Fatal(code, errBuf.String(), out.String())
	}
	var commit map[string]any
	if err := json.Unmarshal(out.Bytes(), &commit); err != nil {
		t.Fatal(err)
	}
	want, err := doccommit.Commit(body, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if commit["commitment"] != hex.EncodeToString(want[:]) {
		t.Fatal(commit)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatal("document changed")
	}
	other := filepath.Join(dir, "crlf.bin")
	if err := os.WriteFile(other, []byte("alpha\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run([]string{"commit", "--file", other}, &out, &errBuf); code != 0 {
		t.Fatal(code)
	}
	var second map[string]any
	if err := json.Unmarshal(out.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if second["commitment"] == commit["commitment"] {
		t.Fatal("line ending was normalized")
	}

	out.Reset()
	if code := run([]string{"salt"}, &out, &errBuf); code != 0 {
		t.Fatal(code)
	}
	var salt map[string]string
	if err := json.Unmarshal(out.Bytes(), &salt); err != nil {
		t.Fatal(err)
	}
	rawSalt, err := hex.DecodeString(salt["salt"])
	if err != nil || len(rawSalt) != doccommit.SaltSize {
		t.Fatal(salt)
	}

	out.Reset()
	if code := run([]string{"anchor", "--file", path}, &out, &errBuf); code != 3 {
		t.Fatalf("anchor code %d %s", code, out.String())
	}
	var blocked map[string]string
	if err := json.Unmarshal(out.Bytes(), &blocked); err != nil {
		t.Fatal(err)
	}
	if blocked["status"] != "ANCHOR_BLOCKED" || blocked["consensus_change"] != "not_activated" {
		t.Fatal(blocked)
	}

	proof := filepath.Join(dir, "proof.bin")
	out.Reset()
	if code := run([]string{"prove", "--file", path, "--out", proof}, &out, &errBuf); code != 0 {
		t.Fatal(code, errBuf.String(), out.String())
	}
	bundle, err := os.ReadFile(proof)
	if err != nil || bytes.Contains(bundle, body) {
		t.Fatal("bundle missing or contains the document", err)
	}
	out.Reset()
	if code := run([]string{"verify", "--file", path, "--proof", proof}, &out, &errBuf); code != 0 {
		t.Fatal(code, out.String())
	}
	var rep map[string]any
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep["document_commitment"] != "valid" || rep["transaction_binding"] != "not_anchored" || rep["finality"] != "not_claimed" || rep["canonical_membership"] != "not_claimed" {
		t.Fatal(rep)
	}
	out.Reset()
	if code := run([]string{"verify", "--file", other, "--proof", proof}, &out, &errBuf); code != 1 {
		t.Fatal("wrong document accepted", code, out.String())
	}

	empty := filepath.Join(dir, "empty-chain")
	if err := os.Mkdir(empty, 0o700); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"canon", "--file", path, "--proof", proof, "--data-dir", empty, "--min-confirmations", "0"}, &out, &errBuf); code != 1 {
		t.Fatal(code, out.String(), errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(empty, "chainstate")); !os.IsNotExist(err) {
		t.Fatal("canon created a chain", err)
	}
	if !strings.Contains(errBuf.String(), "does not create a genesis") {
		t.Fatal(errBuf.String())
	}
	blockedPath := filepath.Join(dir, "adreno-tx-endurance")
	if err := os.Mkdir(blockedPath, 0o700); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"canon", "--file", path, "--proof", proof, "--data-dir", blockedPath}, &out, &errBuf); code != 1 {
		t.Fatal(code)
	}
	if !strings.Contains(errBuf.String(), "endurance") {
		t.Fatal(errBuf.String())
	}
}

func TestCLIReadsALocalGenesisBlock(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	node, err := chain.NewChain(chain.DefaultChainConfig(), consensus.DefaultConsensusConfig(), store)
	if err != nil {
		t.Fatal(err)
	}
	genesis := node.GetGenesisBlock()
	hash := hex.EncodeToString(genesis.CalculateHash())
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "note.bin")
	if err := os.WriteFile(path, []byte("alpha\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	proof := filepath.Join(dir, "proof.bin")
	var out, errBuf bytes.Buffer
	code := run([]string{"prove", "--file", path, "--out", proof, "--data-dir", dir, "--block-hash", hash, "--tx-index", "0"}, &out, &errBuf)
	if code != 0 {
		t.Fatal(code, errBuf.String(), out.String())
	}
	var proved map[string]any
	if err := json.Unmarshal(out.Bytes(), &proved); err != nil {
		t.Fatal(err)
	}
	if proved["transaction_binding"] != "not_anchored" || proved["block_inclusion"] != "present" {
		t.Fatal(proved)
	}
	out.Reset()
	code = run([]string{"canon", "--file", path, "--proof", proof, "--data-dir", dir, "--min-confirmations", "0"}, &out, &errBuf)
	if code != 0 {
		t.Fatal(code, errBuf.String(), out.String())
	}
	var rep map[string]any
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep["block_inclusion"] != "valid" || rep["transaction_binding"] != "not_anchored" || rep["canonical_membership"] != "member" || rep["depth"] != "sufficient" || rep["confirmations"] != float64(0) || rep["finality"] != "not_claimed" {
		t.Fatal(rep)
	}
}
