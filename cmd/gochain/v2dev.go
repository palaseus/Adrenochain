//go:build go1.20

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/doccommit"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/pqauth"
	"github.com/palaseus/adrenochain/pkg/txauth"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"github.com/spf13/cobra"
)

// createV2DevCmd is a disposable local workflow for the experimental
// native-v2 profile. It is not a wallet, not a seed scheme, and not a release.
func createV2DevCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "v2dev",
		Short: "Disposable native-v2 development keys and transactions",
		Long: `Experimental local workflow for an isolated native-v2 node.
Keys are disposable development keys. Private keys stay in the key file.
This command does not claim finality, authorship, or a production wallet.`,
	}
	cmd.AddCommand(v2KeygenCmd(), v2SpendCmd(), v2AnchorCmd(), v2ProveCmd())
	return cmd
}

type devKeyFile struct {
	Kind        string `json:"kind"`
	SecpPrivate string `json:"secp_private_hex,omitempty"`
	MLPrivate   string `json:"ml_private_hex,omitempty"`
	Descriptor  string `json:"descriptor_hex,omitempty"`
	Program     string `json:"program_hex,omitempty"`
	LockBody    string `json:"lock_body_hex"`
	LockKind    string `json:"lock_kind"`
	Note        string `json:"note"`
}

type devKeyPublic struct {
	Kind       string `json:"kind"`
	LockKind   string `json:"lock_kind"`
	LockBody   string `json:"lock_body_hex"`
	Program    string `json:"program_hex,omitempty"`
	Descriptor string `json:"descriptor_hex,omitempty"`
	KeyFile    string `json:"key_file"`
	Note       string `json:"note"`
}

func v2KeygenCmd() *cobra.Command {
	var kind, out string
	cmd := &cobra.Command{
		Use:   "keygen",
		Short: "Write one disposable native-v2 development key",
		RunE: func(cmd *cobra.Command, args []string) error {
			pub, err := writeDevKey(out, kind)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(pub)
		},
	}
	cmd.Flags().StringVar(&kind, "kind", "classical", "classical, mldsa, or hybrid")
	cmd.Flags().StringVar(&out, "out", "", "key file path, created mode 0600")
	_ = cmd.MarkFlagRequired("out")
	return cmd
}

func writeDevKey(path, kind string) (devKeyPublic, error) {
	var zero devKeyPublic
	if path == "" {
		return zero, fmt.Errorf("key file path is required")
	}
	file, secretsNote, err := newDevKey(kind)
	if err != nil {
		return zero, err
	}
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return zero, err
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return zero, err
	}
	return devKeyPublic{
		Kind:       file.Kind,
		LockKind:   file.LockKind,
		LockBody:   file.LockBody,
		Program:    file.Program,
		Descriptor: file.Descriptor,
		KeyFile:    path,
		Note:       secretsNote,
	}, nil
}

func newDevKey(kind string) (devKeyFile, string, error) {
	var file devKeyFile
	file.Kind = kind
	file.Note = "disposable development key; do not publish this file"
	switch kind {
	case "classical":
		key, err := btcec.NewPrivateKey()
		if err != nil {
			return file, "", err
		}
		pub := key.PubKey().SerializeUncompressed()
		sum := sha256.Sum256(pub)
		file.SecpPrivate = hex.EncodeToString(key.Serialize())
		file.Program = hex.EncodeToString(sum[12:])
		file.LockBody = file.Program
		file.LockKind = "legacy"
	case "mldsa":
		pub, priv, err := pqauth.GenerateMLDSA()
		if err != nil {
			return file, "", err
		}
		raw, err := (pqauth.Descriptor{Suite: pqauth.SuiteMLDSA65, Keys: []pqauth.Key{{Alg: pqauth.AlgMLDSA65, Public: pub}}}).Marshal()
		if err != nil {
			return file, "", err
		}
		sum, err := pqauth.Commitment(raw)
		if err != nil {
			return file, "", err
		}
		file.MLPrivate = hex.EncodeToString(priv)
		file.Descriptor = hex.EncodeToString(raw)
		file.LockBody = hex.EncodeToString(sum[:])
		file.LockKind = "mldsa"
	case "hybrid":
		sec, err := btcec.NewPrivateKey()
		if err != nil {
			return file, "", err
		}
		mlPub, mlPriv, err := pqauth.GenerateMLDSA()
		if err != nil {
			return file, "", err
		}
		raw, err := (pqauth.Descriptor{Suite: pqauth.SuiteHybridAND, Keys: []pqauth.Key{
			{Alg: pqauth.AlgSecp256k1, Public: sec.PubKey().SerializeUncompressed()},
			{Alg: pqauth.AlgMLDSA65, Public: mlPub},
		}}).Marshal()
		if err != nil {
			return file, "", err
		}
		sum, err := pqauth.Commitment(raw)
		if err != nil {
			return file, "", err
		}
		file.SecpPrivate = hex.EncodeToString(sec.Serialize())
		file.MLPrivate = hex.EncodeToString(mlPriv)
		file.Descriptor = hex.EncodeToString(raw)
		file.LockBody = hex.EncodeToString(sum[:])
		file.LockKind = "hybrid"
	default:
		return file, "", fmt.Errorf("kind must be classical, mldsa, or hybrid")
	}
	return file, "private keys remain in the key file; this output has none", nil
}

func v2SpendCmd() *cobra.Command {
	var network, keyPath, prev, prevKind, prevBody, control, txOut string
	var index uint32
	var prevValue, fee uint64
	var outs []string
	cmd := &cobra.Command{
		Use:   "spend",
		Short: "Sign one native-v2 transaction and optionally submit it",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runV2Spend(network, keyPath, prev, prevKind, prevBody, control, txOut, index, prevValue, fee, outs, nil)
		},
	}
	addSpendFlags(cmd, &network, &keyPath, &prev, &prevKind, &prevBody, &control, &txOut, &index, &prevValue, &fee)
	cmd.Flags().StringArrayVar(&outs, "out", nil, "kind:bodyhex:value, kind is legacy, mldsa, hybrid, or data")
	return cmd
}

func v2AnchorCmd() *cobra.Command {
	var network, keyPath, prev, prevKind, prevBody, control, txOut, document, saltHex, changeBody string
	var index uint32
	var prevValue, fee, changeValue uint64
	cmd := &cobra.Command{
		Use:   "anchor",
		Short: "Sign a transaction that carries one document commitment",
		RunE: func(cmd *cobra.Command, args []string) error {
			doc, err := os.ReadFile(document)
			if err != nil {
				return err
			}
			var salt []byte
			if saltHex != "" {
				salt, err = hex.DecodeString(saltHex)
				if err != nil || len(salt) != doccommit.SaltSize {
					return fmt.Errorf("salt must be %d bytes of hex", doccommit.SaltSize)
				}
			}
			commitment, err := doccommit.Commit(doc, salt, nil, false)
			if err != nil {
				return err
			}
			outs := []string{"data:" + hex.EncodeToString(commitment[:]) + ":0"}
			if changeValue > 0 {
				if changeBody == "" {
					return fmt.Errorf("change value requires --change-body")
				}
				outs = append(outs, fmt.Sprintf("legacy:%s:%d", changeBody, changeValue))
			}
			return runV2Spend(network, keyPath, prev, prevKind, prevBody, control, txOut, index, prevValue, fee, outs, map[string]string{
				"commitment": hex.EncodeToString(commitment[:]),
				"finality":   "not_claimed",
			})
		},
	}
	addSpendFlags(cmd, &network, &keyPath, &prev, &prevKind, &prevBody, &control, &txOut, &index, &prevValue, &fee)
	cmd.Flags().StringVar(&document, "document", "", "document file")
	cmd.Flags().StringVar(&saltHex, "salt-hex", "", "optional 32-byte salt hex")
	cmd.Flags().StringVar(&changeBody, "change-body", "", "20-byte legacy change program hex")
	cmd.Flags().Uint64Var(&changeValue, "change-value", 0, "legacy change value")
	_ = cmd.MarkFlagRequired("document")
	return cmd
}

func addSpendFlags(cmd *cobra.Command, network, keyPath, prev, prevKind, prevBody, control, txOut *string, index *uint32, prevValue, fee *uint64) {
	cmd.Flags().StringVar(network, "network", "", "32-byte network digest hex")
	cmd.Flags().StringVar(keyPath, "key", "", "disposable key file")
	cmd.Flags().StringVar(prev, "prev", "", "previous output IntentID hex")
	cmd.Flags().Uint32Var(index, "index", 0, "previous output index")
	cmd.Flags().Uint64Var(prevValue, "prev-value", 0, "previous output value")
	cmd.Flags().Uint64Var(fee, "fee", 0, "declared fee; it must equal the unspent input remainder")
	cmd.Flags().StringVar(prevKind, "prev-kind", "", "override previous output kind")
	cmd.Flags().StringVar(prevBody, "prev-body", "", "override previous output body hex")
	cmd.Flags().StringVar(control, "control", "", "loopback control base URL")
	cmd.Flags().StringVar(txOut, "tx-out", "", "write the submission JSON; it contains signatures, not private keys")
	_ = cmd.MarkFlagRequired("network")
	_ = cmd.MarkFlagRequired("key")
	_ = cmd.MarkFlagRequired("prev")
	_ = cmd.MarkFlagRequired("prev-value")
}

func runV2Spend(networkHex, keyPath, prevHex, prevKind, prevBody, control, txOut string, index uint32, prevValue, fee uint64, outs []string, extra map[string]string) error {
	network, err := decode32(networkHex, "network")
	if err != nil {
		return err
	}
	prev, err := decode32(prevHex, "prev")
	if err != nil {
		return err
	}
	sec, prevOut, err := loadSpendKey(keyPath, prevKind, prevBody, prevValue)
	if err != nil {
		return err
	}
	outputs, err := parseOutputs(outs)
	if err != nil {
		return err
	}
	if err := walletConservation(prevValue, fee, outputs); err != nil {
		return err
	}
	tx, intent, signedID, err := signDevTx(network, prev, index, prevOut, sec, fee, outputs)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(tx)
	if err != nil {
		return err
	}
	if txOut != "" {
		if err := os.WriteFile(txOut, append(raw, '\n'), 0o600); err != nil {
			return err
		}
	}
	result := map[string]interface{}{
		"intent":      hex.EncodeToString(intent[:]),
		"signed_txid": hex.EncodeToString(signedID[:]),
		"envelope":    hex.EncodeToString(tx.CalculateHash()),
		"finality":    "not_claimed",
		"note":        "intent is the outpoint; envelope is the merkle leaf; signed_txid commits the witness",
	}
	for k, v := range extra {
		result[k] = v
	}
	if control != "" {
		if err := requireLoopback(control); err != nil {
			return err
		}
		body, status, postErr := postJSON(strings.TrimRight(control, "/")+"/v1/transaction", raw)
		result["http_status"] = status
		if postErr != nil {
			return postErr
		}
		var parsed map[string]interface{}
		_ = json.Unmarshal(body, &parsed)
		result["node"] = parsed
		if accepted, _ := parsed["accepted"].(bool); !accepted {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(result)
			return fmt.Errorf("node rejected the transaction")
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}

func loadSpendKey(path, prevKind, prevBody string, value uint64) (txauth.Secrets, txv2.Output, error) {
	var sec txauth.Secrets
	var out txv2.Output
	raw, err := os.ReadFile(path)
	if err != nil {
		return sec, out, err
	}
	var file devKeyFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return sec, out, err
	}
	if file.SecpPrivate != "" {
		sec.Secp, err = hex.DecodeString(file.SecpPrivate)
		if err != nil {
			return sec, out, err
		}
	}
	if file.MLPrivate != "" {
		sec.ML, err = hex.DecodeString(file.MLPrivate)
		if err != nil {
			return sec, out, err
		}
	}
	if file.Descriptor != "" {
		sec.Descriptor, err = hex.DecodeString(file.Descriptor)
		if err != nil {
			return sec, out, err
		}
	}
	kindName := file.LockKind
	bodyHex := file.LockBody
	if prevKind != "" {
		kindName = prevKind
	}
	if prevBody != "" {
		bodyHex = prevBody
	}
	kind, err := parseKind(kindName)
	if err != nil {
		return sec, out, err
	}
	body, err := hex.DecodeString(bodyHex)
	if err != nil {
		return sec, out, err
	}
	out = txv2.Output{Type: kind, Value: value, Body: body}
	return sec, out, nil
}

func parseOutputs(specs []string) ([]txv2.Output, error) {
	if len(specs) == 0 {
		return nil, fmt.Errorf("at least one --out is required")
	}
	outs := make([]txv2.Output, 0, len(specs))
	for _, spec := range specs {
		parts := strings.SplitN(spec, ":", 3)
		if len(parts) != 3 {
			return nil, fmt.Errorf("output %q must be kind:bodyhex:value", spec)
		}
		kind, err := parseKind(parts[0])
		if err != nil {
			return nil, err
		}
		body, err := hex.DecodeString(parts[1])
		if err != nil {
			return nil, fmt.Errorf("output body: %w", err)
		}
		value, err := strconv.ParseUint(parts[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("output value: %w", err)
		}
		outs = append(outs, txv2.Output{Type: kind, Value: value, Body: body})
	}
	return outs, nil
}

func parseKind(name string) (uint16, error) {
	switch name {
	case "legacy":
		return txv2.OutLegacy, nil
	case "data":
		return txv2.OutData, nil
	case "mldsa":
		return txv2.OutMLDSA, nil
	case "hybrid":
		return txv2.OutHybrid, nil
	default:
		return 0, fmt.Errorf("unknown output kind %q", name)
	}
}

func walletConservation(input, fee uint64, outs []txv2.Output) error {
	var spendable uint64
	for _, out := range outs {
		if out.Type == txv2.OutData {
			if out.Value != 0 {
				return fmt.Errorf("data output value must be zero")
			}
			continue
		}
		if out.Value < txv2.Dust {
			return fmt.Errorf("spendable output below dust")
		}
		if spendable > ^uint64(0)-out.Value {
			return fmt.Errorf("output value overflow")
		}
		spendable += out.Value
	}
	if spendable > input {
		return fmt.Errorf("outputs exceed the input")
	}
	actual := input - spendable
	if actual != fee {
		return fmt.Errorf("declared fee %d does not equal the unspent remainder %d", fee, actual)
	}
	if fee > input/2 {
		return fmt.Errorf("fee exceeds half the input")
	}
	return nil
}

func signDevTx(network, prev []byte, index uint32, prevOut txv2.Output, sec txauth.Secrets, fee uint64, outs []txv2.Output) (*block.Transaction, [32]byte, [32]byte, error) {
	var intent, signed [32]byte
	logical := &txv2.Tx{Fee: fee, Outputs: outs}
	if len(network) != txv2.DigestLen {
		return nil, intent, signed, txv2.ErrMalformed
	}
	copy(logical.Network[:], network)
	logical.Inputs = []txv2.Input{{Index: index}}
	copy(logical.Inputs[0].Prev[:], prev)
	wit, err := txauth.Sign(logical, 0, prevOut, sec)
	if err != nil {
		return nil, intent, signed, err
	}
	logical.Inputs[0].Witness = wit
	script, err := txv2.WitnessScript(wit)
	if err != nil {
		return nil, intent, signed, err
	}
	nativeOuts := make([]*block.TxOutput, len(outs))
	for i, out := range outs {
		lock, lockErr := nativev2.LockScript(out.Type, out.Body)
		if lockErr != nil {
			return nil, intent, signed, lockErr
		}
		nativeOuts[i] = &block.TxOutput{Value: out.Value, ScriptPubKey: lock}
	}
	tx := &block.Transaction{
		Version: 1,
		Fee:     fee,
		Inputs:  []*block.TxInput{{PrevTxHash: append([]byte(nil), prev...), PrevTxIndex: index, ScriptSig: script}},
		Outputs: nativeOuts,
	}
	tx.Hash = tx.CalculateHash()
	gotIntent, gotEnv, err := nativev2.Classify(network, tx)
	if err != nil {
		return nil, intent, signed, err
	}
	signed, err = txv2.ID(logical)
	if err != nil {
		return nil, intent, signed, err
	}
	if bytes.Equal(gotIntent[:], gotEnv[:]) || bytes.Equal(gotIntent[:], signed[:]) {
		return nil, intent, signed, fmt.Errorf("identifier domains collided")
	}
	return tx, gotIntent, signed, nil
}

func decode32(text, name string) ([]byte, error) {
	raw, err := hex.DecodeString(text)
	if err != nil || len(raw) != 32 {
		return nil, fmt.Errorf("%s must be 32 bytes of hex", name)
	}
	return raw, nil
}

func requireLoopback(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return err
	}
	host := parsed.Hostname()
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fmt.Errorf("control URL must be loopback")
	}
	return nil
}

func postJSON(target string, body []byte) ([]byte, int, error) {
	req, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	limited, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return limited, resp.StatusCode, nil
}

func v2ProveCmd() *cobra.Command {
	var control, envelope, document, saltHex string
	var minConf uint64
	var requireMember bool
	cmd := &cobra.Command{
		Use:   "prove",
		Short: "Build a portable document proof from a running native-v2 node",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runV2Prove(control, envelope, document, saltHex, minConf, requireMember)
		},
	}
	cmd.Flags().StringVar(&control, "control", "", "loopback control base URL")
	cmd.Flags().StringVar(&envelope, "envelope", "", "merkle-leaf transaction identifier hex")
	cmd.Flags().StringVar(&document, "document", "", "local document file")
	cmd.Flags().StringVar(&saltHex, "salt-hex", "", "optional 32-byte salt hex")
	cmd.Flags().Uint64Var(&minConf, "min-confirmations", 1, "depth required for a sufficient report")
	cmd.Flags().BoolVar(&requireMember, "require-member", false, "exit nonzero unless the block is currently canonical")
	_ = cmd.MarkFlagRequired("control")
	_ = cmd.MarkFlagRequired("envelope")
	_ = cmd.MarkFlagRequired("document")
	return cmd
}

func runV2Prove(control, envelopeHex, document, saltHex string, minConf uint64, requireMember bool) error {
	if err := requireLoopback(control); err != nil {
		return err
	}
	base := strings.TrimRight(control, "/")
	doc, err := os.ReadFile(document)
	if err != nil {
		return err
	}
	var salt []byte
	if saltHex != "" {
		salt, err = hex.DecodeString(saltHex)
		if err != nil || len(salt) != doccommit.SaltSize {
			return fmt.Errorf("salt must be %d bytes of hex", doccommit.SaltSize)
		}
	}
	commitment, err := doccommit.Commit(doc, salt, nil, false)
	if err != nil {
		return err
	}
	txBody, err := getBody(base + "/v1/transaction?hash=" + envelopeHex)
	if err != nil {
		return err
	}
	var txView struct {
		Found     bool   `json:"found"`
		Height    uint64 `json:"height"`
		Canonical bool   `json:"canonical"`
		Intent    string `json:"intent"`
		Envelope  string `json:"envelope"`
		Finality  string `json:"finality"`
	}
	if err := json.Unmarshal(txBody, &txView); err != nil {
		return err
	}
	if !txView.Found {
		return fmt.Errorf("transaction was not found")
	}
	blockBody, err := getBody(fmt.Sprintf("%s/v1/block?height=%d", base, txView.Height))
	if err != nil {
		return err
	}
	var view remoteBlock
	if err := json.Unmarshal(blockBody, &view); err != nil {
		return err
	}
	bundle, err := bundleFromBlock(view, envelopeHex, commitment)
	if err != nil {
		return err
	}
	raw, err := doccommit.Marshal(*bundle)
	if err != nil {
		return err
	}
	diagBody, err := getBody(base + "/v1/diagnostic")
	if err != nil {
		return err
	}
	var diag struct {
		Network          string `json:"network"`
		Height           uint64 `json:"height"`
		ConsensusProfile string `json:"consensus_profile"`
	}
	if err := json.Unmarshal(diagBody, &diag); err != nil {
		return err
	}
	if diag.ConsensusProfile != "native-v2" {
		return fmt.Errorf("control endpoint is profile %s", diag.ConsensusProfile)
	}
	network, err := decode32(diag.Network, "network")
	if err != nil {
		return err
	}
	var net [32]byte
	copy(net[:], network)
	rep, err := doccommit.Verify(doccommit.Input{
		Document: doc, HaveDocument: true, Salt: salt, Bundle: raw,
		History:          remoteHistory{base: base, network: net, tip: diag.Height},
		MinConfirmations: minConf,
	})
	if err != nil {
		return err
	}
	result := map[string]interface{}{
		"proof_library":        "doccommit",
		"independent_verifier": false,
		"intent":               txView.Intent,
		"envelope":             txView.Envelope,
		"commitment":           hex.EncodeToString(commitment[:]),
		"document_commitment":  rep.DocumentCommitment,
		"transaction_binding":  rep.TransactionBinding,
		"block_inclusion":      rep.BlockInclusion,
		"canonical_membership": rep.CanonicalMembership,
		"confirmations":        rep.Confirmations,
		"depth":                rep.Depth,
		"finality":             rep.Finality,
		"block_hash":           rep.BlockHash,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(result); err != nil {
		return err
	}
	if rep.DocumentCommitment != doccommit.StatusValid || rep.TransactionBinding != doccommit.StatusValid || rep.BlockInclusion != doccommit.StatusValid {
		return fmt.Errorf("document proof did not verify")
	}
	if requireMember && rep.CanonicalMembership != doccommit.StatusMember {
		return fmt.Errorf("block membership is %s", rep.CanonicalMembership)
	}
	return nil
}

type remoteBlock struct {
	Hash       string `json:"hash"`
	Height     uint64 `json:"height"`
	Version    uint32 `json:"version"`
	Previous   string `json:"previous"`
	Merkle     string `json:"merkle"`
	Unix       int64  `json:"unix"`
	Difficulty uint64 `json:"difficulty"`
	Nonce      uint64 `json:"nonce"`
	Canonical  bool   `json:"canonical"`
	Network    string `json:"network"`
	Details    []struct {
		Index        int    `json:"index"`
		Envelope     string `json:"envelope"`
		Intent       string `json:"intent"`
		CanonicalHex string `json:"canonical_hex"`
	} `json:"transaction_details"`
}

func bundleFromBlock(view remoteBlock, envelopeHex string, commitment [32]byte) (*doccommit.Bundle, error) {
	if len(view.Details) == 0 {
		return nil, fmt.Errorf("block has no transaction details")
	}
	leaves := make([][]byte, len(view.Details))
	index := -1
	var canonical []byte
	for i, item := range view.Details {
		raw, err := hex.DecodeString(item.CanonicalHex)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != item.Envelope {
			return nil, fmt.Errorf("transaction %d envelope does not match its canonical bytes", i)
		}
		leaves[i] = sum[:]
		if item.Envelope == envelopeHex {
			index = item.Index
			canonical = raw
		}
	}
	if index < 0 {
		return nil, fmt.Errorf("envelope is not in the block")
	}
	steps, root, err := doccommit.TransactionProof(leaves, index)
	if err != nil {
		return nil, err
	}
	if hex.EncodeToString(root) != view.Merkle {
		return nil, fmt.Errorf("recomputed merkle root does not match the block")
	}
	header, err := remoteHeader(view)
	if err != nil {
		return nil, err
	}
	sum := doccommit.HeaderHash(header)
	if hex.EncodeToString(sum[:]) != view.Hash {
		return nil, fmt.Errorf("recomputed block hash does not match the node")
	}
	network, err := decode32(view.Network, "block network")
	if err != nil {
		return nil, err
	}
	var net, prev, merkle [32]byte
	copy(net[:], network)
	copy(prev[:], header.Prev[:])
	copy(merkle[:], header.Merkle[:])
	return &doccommit.Bundle{
		Network:    net,
		Commitment: commitment,
		Chain: &doccommit.ChainInclusion{
			TxIndex:     uint32(index),
			TxCount:     uint32(len(leaves)),
			Steps:       steps,
			TxCanonical: canonical,
			Header:      header,
		},
	}, nil
}

func remoteHeader(view remoteBlock) (doccommit.Header, error) {
	var header doccommit.Header
	prev, err := decode32(view.Previous, "previous")
	if err != nil {
		return header, err
	}
	merkle, err := decode32(view.Merkle, "merkle")
	if err != nil {
		return header, err
	}
	header.Version = view.Version
	copy(header.Prev[:], prev)
	copy(header.Merkle[:], merkle)
	if view.Unix < 0 {
		return header, fmt.Errorf("negative timestamp")
	}
	header.Unix = uint64(view.Unix)
	header.Difficulty = view.Difficulty
	header.Nonce = view.Nonce
	header.Height = view.Height
	return header, nil
}

type remoteHistory struct {
	base    string
	network [32]byte
	tip     uint64
}

func (h remoteHistory) Network() [32]byte { return h.network }
func (h remoteHistory) Available() bool   { return h.base != "" }
func (h remoteHistory) TipHeight() uint64 { return h.tip }
func (h remoteHistory) Block(hash [32]byte) doccommit.BlockInfo {
	body, err := getBody(h.base + "/v1/block?hash=" + hex.EncodeToString(hash[:]))
	if err != nil {
		return doccommit.BlockInfo{}
	}
	var view remoteBlock
	if json.Unmarshal(body, &view) != nil || view.Hash == "" {
		return doccommit.BlockInfo{}
	}
	return doccommit.BlockInfo{Height: view.Height, Canonical: view.Canonical, Known: true}
}

func getBody(target string) ([]byte, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(target)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", target, strings.TrimSpace(string(body)))
	}
	return body, nil
}
