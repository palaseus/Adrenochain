// Command doccommit is a local document-commitment tool.
// It hashes files on this machine. It does not upload them.
// anchor does not create a transaction: native anchoring has no consensus carrier.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/doccommit"
	"github.com/palaseus/adrenochain/pkg/storage"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: doccommit commit|salt|anchor|prove|verify|canon")
		return 2
	}
	switch args[0] {
	case "commit":
		return cmdCommit(args[1:], stdout, stderr)
	case "salt":
		return cmdSalt(stdout)
	case "anchor":
		return writeJSON(stdout, doccommit.AnchorBlocked(), 3)
	case "prove":
		return cmdProve(args[1:], stdout, stderr)
	case "verify":
		return cmdVerify(args[1:], stdout, stderr, false)
	case "canon":
		return cmdVerify(args[1:], stdout, stderr, true)
	default:
		fmt.Fprintln(stderr, "unknown command")
		return 2
	}
}

func cmdCommit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("commit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "", "document to hash")
	saltHex := fs.String("salt", "", "32-byte salt as hex")
	metaPath := fs.String("metadata-file", "", "opaque metadata bytes")
	if err := fs.Parse(args); err != nil || *file == "" {
		return 2
	}
	salt, meta, present, err := localInputs(fs, *saltHex, *metaPath)
	if err != nil {
		return fail(stdout, err)
	}
	sum, n, err := doccommit.HashFile(*file, salt, meta, present)
	if err != nil {
		return fail(stdout, err)
	}
	metaState := "absent"
	if present {
		metaState = "present"
	}
	return writeJSON(stdout, map[string]any{
		"operation":      "commit",
		"commitment":     hex.EncodeToString(sum[:]),
		"document_bytes": n,
		"salt_present":   len(salt) == doccommit.SaltSize,
		"metadata":       metaState,
	}, 0)
}

func cmdSalt(stdout io.Writer) int {
	salt, err := randomSalt()
	if err != nil {
		return fail(stdout, err)
	}
	return writeJSON(stdout, map[string]string{"salt": hex.EncodeToString(salt[:])}, 0)
}

func cmdProve(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("prove", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "", "document to commit")
	out := fs.String("out", "", "proof bundle path")
	saltHex := fs.String("salt", "", "32-byte salt as hex")
	metaPath := fs.String("metadata-file", "", "opaque metadata bytes")
	batchPath := fs.String("batch", "", "hex commitments, one per line")
	dataDir := fs.String("data-dir", "", "existing local chain directory")
	blockHash := fs.String("block-hash", "", "validated block hash")
	txIndex := fs.Int("tx-index", 0, "transaction index in that block")
	if err := fs.Parse(args); err != nil || *file == "" || *out == "" {
		return 2
	}
	salt, meta, present, err := localInputs(fs, *saltHex, *metaPath)
	if err != nil {
		return fail(stdout, err)
	}
	sum, _, err := doccommit.HashFile(*file, salt, meta, present)
	if err != nil {
		return fail(stdout, err)
	}
	bundle := doccommit.Bundle{Commitment: sum}
	batchState := "absent"
	blockState := "absent"
	if *batchPath != "" {
		set, err := readBatch(*batchPath, sum[:])
		if err != nil {
			return fail(stdout, err)
		}
		steps, root, err := doccommit.DocumentProof(set, indexOf(set, sum[:]))
		if err != nil {
			return fail(stdout, err)
		}
		bundle.Batch = &doccommit.Batch{Count: uint32(len(set)), Index: uint32(indexOf(set, sum[:])), Steps: steps, Root: root}
		batchState = "present"
	}
	if *dataDir != "" {
		if *blockHash == "" {
			fmt.Fprintln(stderr, "--block-hash is required with --data-dir")
			return 2
		}
		node, store, err := openChain(*dataDir)
		if err != nil {
			return fail(stdout, err)
		}
		defer store.Close()
		inc, ancestors, network, err := inclusion(node, *blockHash, *txIndex)
		if err != nil {
			return fail(stdout, err)
		}
		bundle.Network = network
		bundle.Chain = inc
		bundle.Ancestors = ancestors
		blockState = "present"
	}
	if bundle.Batch == nil && bundle.Chain == nil {
		steps, root, err := doccommit.DocumentProof([][]byte{sum[:]}, 0)
		if err != nil {
			return fail(stdout, err)
		}
		bundle.Batch = &doccommit.Batch{Count: 1, Index: 0, Steps: steps, Root: root}
		batchState = "present"
	}
	raw, err := doccommit.Marshal(bundle)
	if err != nil {
		return fail(stdout, err)
	}
	if leaked(raw, *file) {
		return fail(stdout, fmt.Errorf("proof bundle would contain the document"))
	}
	if err := os.WriteFile(*out, raw, 0o600); err != nil {
		return fail(stdout, err)
	}
	return writeJSON(stdout, map[string]any{
		"operation":           "prove",
		"commitment":          hex.EncodeToString(sum[:]),
		"bundle_bytes":        len(raw),
		"path":                *out,
		"batch_inclusion":     batchState,
		"block_inclusion":     blockState,
		"transaction_binding": doccommit.StatusNotAnchored,
	}, 0)
}

func cmdVerify(args []string, stdout, stderr io.Writer, canon bool) int {
	name := "verify"
	if canon {
		name = "canon"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "", "document to check")
	proof := fs.String("proof", "", "proof bundle")
	saltHex := fs.String("salt", "", "32-byte salt as hex")
	metaPath := fs.String("metadata-file", "", "opaque metadata bytes")
	dataDir := fs.String("data-dir", "", "existing local chain directory")
	minConf := fs.Uint64("min-confirmations", 1, "canonical depth required when a chain is opened")
	if err := fs.Parse(args); err != nil || *file == "" || *proof == "" {
		return 2
	}
	if canon && *dataDir == "" {
		fmt.Fprintln(stderr, "--data-dir is required")
		return 2
	}
	salt, meta, present, err := localInputs(fs, *saltHex, *metaPath)
	if err != nil {
		return fail(stdout, err)
	}
	raw, err := readLimited(*proof, doccommit.MaxBundle)
	if err != nil {
		return fail(stdout, err)
	}
	in := doccommit.Input{
		HaveDocument: true, Salt: salt, Metadata: meta, MetadataPresent: present,
		Bundle: raw, MinConfirmations: *minConf,
	}
	body, err := readLimited(*file, doccommit.MaxDocument)
	if err != nil {
		return fail(stdout, err)
	}
	in.Document = body
	rep, verr := doccommit.Verify(in)
	if *dataDir != "" {
		node, store, oerr := openChain(*dataDir)
		if oerr != nil {
			rep.CanonicalMembership = doccommit.StatusUnavailable
			rep.Depth = doccommit.StatusNotApplicable
			rep.Confirmations = -1
			fmt.Fprintln(stderr, oerr.Error())
			return writeJSON(stdout, rep, 1)
		}
		defer store.Close()
		in.History = chain.DocumentHistory(node)
		rep, verr = doccommit.Verify(in)
	}
	code := exitFor(rep, *dataDir != "")
	if verr != nil {
		code = 1
	}
	return writeJSON(stdout, rep, code)
}

func exitFor(rep doccommit.Report, canon bool) int {
	if rep.DocumentCommitment != doccommit.StatusValid {
		return 1
	}
	for _, status := range []string{rep.BatchInclusion, rep.BlockInclusion, rep.HeaderLink} {
		if status == doccommit.StatusInvalid {
			return 1
		}
	}
	if rep.TransactionBinding != doccommit.StatusNotAnchored {
		return 1
	}
	if !canon {
		return 0
	}
	if rep.CanonicalMembership == doccommit.StatusMember && rep.Depth == doccommit.StatusSufficient {
		return 0
	}
	return 1
}

func localInputs(fs *flag.FlagSet, saltHex, metaPath string) ([]byte, []byte, bool, error) {
	saltSet, metaSet := false, false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "salt" {
			saltSet = true
		}
		if f.Name == "metadata-file" {
			metaSet = true
		}
	})
	var salt []byte
	if saltSet && saltHex != "" {
		raw, err := hex.DecodeString(saltHex)
		if err != nil || len(raw) != doccommit.SaltSize {
			return nil, nil, false, fmt.Errorf("salt must be %d bytes of hex", doccommit.SaltSize)
		}
		salt = raw
	}
	if !metaSet {
		return salt, nil, false, nil
	}
	meta, err := readLimited(metaPath, doccommit.MaxMetadata)
	if err != nil {
		return nil, nil, false, err
	}
	return salt, meta, true, nil
}

func readBatch(path string, self []byte) ([][]byte, error) {
	raw, err := readLimited(path, 256*1024)
	if err != nil {
		return nil, err
	}
	var set [][]byte
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		item, err := hex.DecodeString(line)
		if err != nil || len(item) != 32 {
			return nil, fmt.Errorf("batch line is not a 32-byte commitment")
		}
		set = append(set, item)
	}
	if len(set) == 0 || len(set) > doccommit.MaxLeaves {
		return nil, fmt.Errorf("batch size is not supported")
	}
	if indexOf(set, self) < 0 {
		return nil, fmt.Errorf("batch does not contain the commitment exactly once")
	}
	return set, nil
}

func indexOf(set [][]byte, self []byte) int {
	found := -1
	for i, item := range set {
		if bytes.Equal(item, self) {
			if found >= 0 {
				return -1
			}
			found = i
		}
	}
	return found
}

func inclusion(node *chain.Chain, hashHex string, txIndex int) (*doccommit.ChainInclusion, []doccommit.Header, [32]byte, error) {
	var network [32]byte
	id := node.NetworkID()
	if len(id) != 32 {
		return nil, nil, network, fmt.Errorf("chain network is unavailable")
	}
	copy(network[:], id)
	hash, err := hex.DecodeString(hashHex)
	if err != nil || len(hash) != 32 {
		return nil, nil, network, fmt.Errorf("block hash must be 32 bytes of hex")
	}
	b := node.ValidatedBlock(hash)
	if b == nil || b.Header == nil {
		return nil, nil, network, fmt.Errorf("block is not in the validated tree")
	}
	if txIndex < 0 || txIndex >= len(b.Transactions) || b.Transactions[txIndex] == nil {
		return nil, nil, network, fmt.Errorf("transaction index is outside the block")
	}
	leaves := make([][]byte, len(b.Transactions))
	for i, tx := range b.Transactions {
		if tx == nil {
			return nil, nil, network, fmt.Errorf("nil transaction")
		}
		leaves[i] = tx.CalculateHash()
	}
	steps, root, err := doccommit.TransactionProof(leaves, txIndex)
	if err != nil {
		return nil, nil, network, err
	}
	if !bytes.Equal(root, b.Header.MerkleRoot) {
		return nil, nil, network, fmt.Errorf("transaction proof does not match the block merkle root")
	}
	var ancestors []doccommit.Header
	cur := b
	for len(ancestors) < doccommit.MaxHeaders && cur.Header.Height > 0 {
		parent := node.ValidatedBlock(cur.Header.PrevBlockHash)
		if parent == nil || parent.Header == nil {
			break
		}
		ancestors = append(ancestors, headerOf(parent.Header))
		cur = parent
	}
	return &doccommit.ChainInclusion{
		TxIndex: uint32(txIndex), TxCount: uint32(len(b.Transactions)),
		Steps: steps, TxCanonical: append([]byte(nil), b.Transactions[txIndex].CanonicalBytes()...),
		Header: headerOf(b.Header),
	}, ancestors, network, nil
}

func headerOf(h *block.Header) doccommit.Header {
	var prev, merkle [32]byte
	copy(prev[:], h.PrevBlockHash)
	copy(merkle[:], h.MerkleRoot)
	unix := uint64(0)
	if !h.Timestamp.IsZero() {
		unix = uint64(h.Timestamp.Unix())
	}
	return doccommit.Header{
		Version: h.Version, Prev: prev, Merkle: merkle, Unix: unix,
		Difficulty: h.Difficulty, Nonce: h.Nonce, Height: h.Height,
	}
}

func openChain(dir string) (*chain.Chain, *storage.Storage, error) {
	if err := refuse(dir); err != nil {
		return nil, nil, err
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return nil, nil, fmt.Errorf("data directory is not an existing directory")
	}
	raw, err := os.ReadFile(filepath.Join(abs, "chainstate"))
	if err != nil {
		return nil, nil, fmt.Errorf("chainstate is required; this command does not create a genesis")
	}
	var state storage.ChainState
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, nil, err
	}
	if len(state.BestBlockHash) == 0 {
		return nil, nil, fmt.Errorf("chainstate has no tip; refusing to create a genesis")
	}
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: abs})
	if err != nil {
		return nil, nil, err
	}
	node, err := chain.NewChain(chain.DefaultChainConfig(), consensus.DefaultConsensusConfig(), store)
	if err != nil {
		_ = store.Close()
		return nil, nil, err
	}
	return node, store, nil
}

func refuse(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	clean := filepath.Clean(abs)
	switch clean {
	case "/", "/tmp", "/home", "/home/genius", "/var", "/usr":
		return fmt.Errorf("refusing %s", clean)
	}
	if strings.Contains(clean, "adreno-tx-endurance") || strings.Contains(clean, "sM9lKh") {
		return fmt.Errorf("refusing endurance path")
	}
	return nil
}

func readLimited(path string, max int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file")
	}
	if info.Size() < 0 || info.Size() > max {
		return nil, fmt.Errorf("file is larger than %d bytes", max)
	}
	buf := make([]byte, info.Size())
	if _, err := io.ReadFull(f, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func leaked(bundle []byte, path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.Size() <= 0 || info.Size() > int64(len(bundle)) {
		return false
	}
	body, err := readLimited(path, info.Size())
	if err != nil || len(body) == 0 {
		return false
	}
	return bytes.Contains(bundle, body)
}

func randomSalt() ([32]byte, error) {
	var salt [32]byte
	_, err := rand.Read(salt[:])
	return salt, err
}

func fail(stdout io.Writer, err error) int {
	return writeJSON(stdout, map[string]string{"status": "error", "error": err.Error()}, 1)
}

func writeJSON(w io.Writer, value any, code int) int {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(value); err != nil {
		fmt.Fprintln(w, `{"status":"error","error":"encode"}`)
		return 1
	}
	return code
}
