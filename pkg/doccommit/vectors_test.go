package doccommit

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFrozenVectors(t *testing.T) {
	path := filepath.Join("testdata", "vectors.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("frozen vectors missing: %v", err)
	}
	var file vectorFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if file.Version != 1 || len(file.Commitments) == 0 || len(file.Verify) == 0 {
		t.Fatal("vector file is empty")
	}
	for _, row := range file.Commitments {
		got, err := Commit(mustHex(t, row.DocumentHex), mustHex(t, row.SaltHex), mustHex(t, row.MetadataHex), row.MetadataPresent)
		if err != nil {
			t.Fatalf("%s: %v", row.Name, err)
		}
		if hex.EncodeToString(got[:]) != row.Commitment {
			t.Fatalf("%s: got %x", row.Name, got)
		}
	}
	for _, row := range file.Rejects {
		if _, err := Commit(mustHex(t, row.DocumentHex), mustHex(t, row.SaltHex), mustHex(t, row.MetadataHex), row.MetadataPresent); err == nil {
			t.Fatalf("%s: accepted", row.Name)
		}
	}
	if _, err := CommitReader(refuseRead{}, uint64(file.Oversize), nil, nil, false); err == nil {
		t.Fatal("oversize accepted")
	}
	for _, row := range file.DocMerkle {
		steps, root, err := DocumentProof(mustList(t, row.Commitments), row.Index)
		if err != nil {
			t.Fatalf("%s: %v", row.Name, err)
		}
		if hex.EncodeToString(root[:]) != row.Root || !sameList(steps, row.Steps) {
			t.Fatalf("%s: proof drift", row.Name)
		}
	}
	for _, row := range file.DocReject {
		if _, err := DocumentRoot(mustList(t, row.Commitments)); err == nil {
			t.Fatalf("%s: accepted", row.Name)
		}
	}
	for _, row := range file.TxMerkle {
		steps, root, err := TransactionProof(mustList(t, row.Leaves), row.Index)
		if err != nil {
			t.Fatalf("%s: %v", row.Name, err)
		}
		if hex.EncodeToString(root) != row.Root || !sameList(steps, row.Steps) {
			t.Fatalf("%s: proof drift", row.Name)
		}
	}
	for _, row := range file.TxReject {
		if _, err := TransactionRoot(mustList(t, row.Leaves)); err == nil {
			t.Fatalf("%s: accepted", row.Name)
		}
	}
	pre := SignaturePreimage(must32(t, file.Sig.Network), must32(t, file.Sig.Commitment))
	if hex.EncodeToString(pre) != file.Sig.PreimageHex {
		t.Fatal("signature preimage drift")
	}
	msg := SignatureMessage(must32(t, file.Sig.Network), must32(t, file.Sig.Commitment))
	if hex.EncodeToString(msg[:]) != file.Sig.Message {
		t.Fatal("signature message drift")
	}
	for _, row := range file.ParseReject {
		if _, err := Parse(mustHex(t, row.Hex)); err == nil {
			t.Fatalf("%s: parsed", row.Name)
		}
	}
	for _, row := range file.Verify {
		rep, err := Verify(vectorInput(t, row))
		if row.Error {
			if err == nil {
				t.Fatalf("%s: expected rejection", row.Name)
			}
		} else if err != nil {
			t.Fatalf("%s: %v", row.Name, err)
		}
		if !reportMatches(rep, row.Expect) {
			t.Fatalf("%s: %+v", row.Name, rep)
		}
	}
}

func TestPythonReferenceAgrees(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "tools", "protocolref", "doccommit_ref.py"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(src, []byte("adreno_ref")) || bytes.Contains(src, []byte("subprocess")) || bytes.Contains(src, []byte("github.com/palaseus")) {
		t.Fatal("python reference is not independent")
	}
	cmd := exec.Command("python3", filepath.Join("..", "..", "tools", "protocolref", "doccommit_ref.py"), "--vectors", filepath.Join("testdata", "vectors.json"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("python reference: %v\n%s", err, out)
	}
	if !bytes.Contains(out, []byte("VECTOR_OK")) {
		t.Fatalf("python reference output: %s", out)
	}
}

func TestWriteVectors(t *testing.T) {
	if os.Getenv("DOCCOMMIT_WRITE_VECTORS") != "1" {
		t.Skip()
	}
	file := buildVectors(t)
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	if err := os.MkdirAll("testdata", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("testdata", "vectors.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func buildVectors(t *testing.T) vectorFile {
	t.Helper()
	doc := []byte("alpha\n")
	crlf := []byte("alpha\r\n")
	salt := bytes.Repeat([]byte{0x11}, SaltSize)
	meta := []byte("meta")
	rows := []vectorCommit{
		commitRow(t, "empty", nil, nil, nil, false),
		commitRow(t, "alpha_lf", doc, nil, nil, false),
		commitRow(t, "alpha_crlf", crlf, nil, nil, false),
		commitRow(t, "salted", doc, salt, nil, false),
		commitRow(t, "metadata_absent", doc, nil, nil, false),
		commitRow(t, "metadata_empty", doc, nil, nil, true),
		commitRow(t, "metadata_bytes", doc, salt, meta, true),
	}
	a := bytes.Repeat([]byte{0x01}, 32)
	b := bytes.Repeat([]byte{0x02}, 32)
	c := bytes.Repeat([]byte{0x03}, 32)
	docRows := []vectorMerkle{
		merkleRow(t, "one", [][]byte{a}, 0, true),
		merkleRow(t, "three_first", [][]byte{a, b, c}, 0, true),
		merkleRow(t, "three_mid", [][]byte{a, b, c}, 1, true),
		merkleRow(t, "three_last", [][]byte{a, b, c}, 2, true),
	}
	txRows := []vectorMerkle{
		merkleRow(t, "one", [][]byte{a}, 0, false),
		merkleRow(t, "two_right", [][]byte{a, b}, 1, false),
		merkleRow(t, "three_last", [][]byte{a, b, c}, 2, false),
	}
	raw := bundleFor(t, doc, salt, false)
	parsed, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	flipped := append([]byte(nil), raw...)
	at := bytes.Index(flipped, parsed.Batch.Steps[0])
	if at < 0 {
		t.Fatal("step not found")
	}
	flipped[at] ^= 0x01
	short := raw[:len(raw)-1]
	trail := append(append([]byte(nil), raw...), 0x00)
	var network [32]byte
	network[0] = 0x42
	pre := SignaturePreimage(network, parsed.Commitment)
	msg := SignatureMessage(network, parsed.Commitment)
	blockHash := HeaderHash(parsed.Chain.Header)
	block := hex.EncodeToString(blockHash[:])
	good := verifyRow(t, "cryptographic_only", doc, salt, false, nil, raw, nil, 0, false)
	member := verifyRow(t, "member_tip", doc, salt, false, nil, raw, &vectorHistory{
		Available: true, Network: hex.EncodeToString(parsed.Network[:]), TipHeight: 1,
		Blocks: []vectorBlock{{Hash: block, Height: 1, Canonical: true}},
	}, 0, false)
	shallow := verifyRow(t, "insufficient_depth", doc, salt, false, nil, raw, &vectorHistory{
		Available: true, Network: hex.EncodeToString(parsed.Network[:]), TipHeight: 1,
		Blocks: []vectorBlock{{Hash: block, Height: 1, Canonical: true}},
	}, 1, false)
	displaced := verifyRow(t, "displaced", doc, salt, false, nil, raw, &vectorHistory{
		Available: true, Network: hex.EncodeToString(parsed.Network[:]), TipHeight: 3,
		Blocks: []vectorBlock{{Hash: block, Height: 1, Canonical: false}},
	}, 0, false)
	unknown := verifyRow(t, "unknown", doc, salt, false, nil, raw, &vectorHistory{
		Available: true, Network: hex.EncodeToString(parsed.Network[:]), TipHeight: 3,
	}, 0, false)
	wrongNet := verifyRow(t, "wrong_network", doc, salt, false, nil, raw, &vectorHistory{
		Available: true, Network: hex.EncodeToString(bytes.Repeat([]byte{0x09}, 32)), TipHeight: 1,
		Blocks: []vectorBlock{{Hash: block, Height: 1, Canonical: true}},
	}, 0, false)
	unavailable := verifyRow(t, "unavailable", doc, salt, false, nil, raw, &vectorHistory{Available: false}, 0, false)
	wrongDoc := verifyRow(t, "wrong_document", crlf, salt, false, nil, raw, nil, 0, false)
	mutated := verifyRow(t, "mutated_step", doc, salt, false, nil, flipped, nil, 0, false)
	truncated := verifyRow(t, "truncated", doc, salt, false, nil, short, nil, 0, true)
	trailing := verifyRow(t, "trailing", doc, salt, false, nil, trail, nil, 0, true)
	return vectorFile{
		Version:     1,
		Commitments: rows,
		Rejects: []vectorCommit{
			{Name: "short_salt", DocumentHex: "00", SaltHex: "aa", MetadataPresent: false},
			{Name: "metadata_dropped", DocumentHex: "00", SaltHex: "", MetadataHex: "ff", MetadataPresent: false},
		},
		Oversize:  MaxDocument + 1,
		DocMerkle: docRows,
		DocReject: []vectorMerkle{{Name: "duplicate", Commitments: []string{hex.EncodeToString(a), hex.EncodeToString(a)}}, {Name: "empty"}},
		TxMerkle:  txRows,
		TxReject:  []vectorMerkle{{Name: "identical_pair", Leaves: []string{hex.EncodeToString(a), hex.EncodeToString(a)}}},
		Sig:       vectorSig{Network: hex.EncodeToString(network[:]), Commitment: hex.EncodeToString(parsed.Commitment[:]), PreimageHex: hex.EncodeToString(pre), Message: hex.EncodeToString(msg[:])},
		ParseReject: []vectorHex{
			{Name: "truncated", Hex: hex.EncodeToString(short)},
			{Name: "trailing", Hex: hex.EncodeToString(trail)},
			{Name: "too_many_steps", Hex: hex.EncodeToString(claimedSteps(t, 33))},
		},
		Verify: []vectorVerify{good, member, shallow, displaced, unknown, wrongNet, unavailable, wrongDoc, mutated, truncated, trailing},
	}
}

func commitRow(t *testing.T, name string, doc, salt, meta []byte, present bool) vectorCommit {
	t.Helper()
	sum, err := Commit(doc, salt, meta, present)
	if err != nil {
		t.Fatal(err)
	}
	return vectorCommit{
		Name: name, DocumentHex: hex.EncodeToString(doc), SaltHex: hex.EncodeToString(salt),
		MetadataHex: hex.EncodeToString(meta), MetadataPresent: present, Commitment: hex.EncodeToString(sum[:]),
	}
}

func merkleRow(t *testing.T, name string, leaves [][]byte, index int, document bool) vectorMerkle {
	t.Helper()
	var steps [][]byte
	var root []byte
	var err error
	if document {
		var got [32]byte
		steps, got, err = DocumentProof(leaves, index)
		root = got[:]
	} else {
		steps, root, err = TransactionProof(leaves, index)
	}
	if err != nil {
		t.Fatal(name, err)
	}
	hexes := make([]string, len(leaves))
	for i, leaf := range leaves {
		hexes[i] = hex.EncodeToString(leaf)
	}
	row := vectorMerkle{Name: name, Index: index, Steps: hexList(steps), Root: hex.EncodeToString(root)}
	if document {
		row.Commitments = hexes
	} else {
		row.Leaves = hexes
	}
	return row
}

func verifyRow(t *testing.T, name string, doc, salt []byte, present bool, meta []byte, bundle []byte, hist *vectorHistory, min uint64, wantErr bool) vectorVerify {
	t.Helper()
	rep, err := Verify(vectorInput(t, vectorVerify{
		DocumentHex: hex.EncodeToString(doc), SaltHex: hex.EncodeToString(salt),
		MetadataPresent: present, MetadataHex: hex.EncodeToString(meta),
		BundleHex: hex.EncodeToString(bundle), History: hist, MinConfirmations: min,
	}))
	if wantErr && err == nil {
		t.Fatalf("%s: expected error", name)
	}
	if !wantErr && err != nil {
		t.Fatal(name, err)
	}
	return vectorVerify{
		Name: name, DocumentHex: hex.EncodeToString(doc), SaltHex: hex.EncodeToString(salt),
		MetadataPresent: present, MetadataHex: hex.EncodeToString(meta), BundleHex: hex.EncodeToString(bundle),
		History: hist, MinConfirmations: min, Error: wantErr, Expect: reportExpect(rep),
	}
}

func vectorInput(t *testing.T, row vectorVerify) Input {
	t.Helper()
	in := Input{
		Document: mustHex(t, row.DocumentHex), HaveDocument: true,
		Salt: mustHex(t, row.SaltHex), Metadata: mustHex(t, row.MetadataHex),
		MetadataPresent: row.MetadataPresent, Bundle: mustHex(t, row.BundleHex),
		MinConfirmations: row.MinConfirmations,
	}
	if row.History != nil {
		in.History = historyFrom(*row.History)
	}
	return in
}

func historyFrom(h vectorHistory) History {
	blocks := map[[32]byte]BlockInfo{}
	for _, b := range h.Blocks {
		var hash [32]byte
		raw, _ := hex.DecodeString(b.Hash)
		copy(hash[:], raw)
		blocks[hash] = BlockInfo{Height: b.Height, Canonical: b.Canonical, Known: true}
	}
	var net [32]byte
	raw, _ := hex.DecodeString(h.Network)
	copy(net[:], raw)
	return &memHistory{net: net, tip: h.TipHeight, ok: h.Available, blocks: blocks}
}

func reportExpect(rep Report) vectorExpect {
	return vectorExpect{
		DocumentCommitment: rep.DocumentCommitment, BatchInclusion: rep.BatchInclusion,
		TransactionBinding: rep.TransactionBinding, BlockInclusion: rep.BlockInclusion,
		HeaderLink: rep.HeaderLink, GenesisReached: rep.GenesisReached,
		CanonicalMembership: rep.CanonicalMembership, Depth: rep.Depth,
		Confirmations: rep.Confirmations, Finality: rep.Finality,
	}
}

func reportMatches(rep Report, want vectorExpect) bool {
	return rep.DocumentCommitment == want.DocumentCommitment &&
		rep.BatchInclusion == want.BatchInclusion &&
		rep.TransactionBinding == want.TransactionBinding &&
		rep.BlockInclusion == want.BlockInclusion &&
		rep.HeaderLink == want.HeaderLink &&
		rep.GenesisReached == want.GenesisReached &&
		rep.CanonicalMembership == want.CanonicalMembership &&
		rep.Depth == want.Depth &&
		rep.Confirmations == want.Confirmations &&
		rep.Finality == want.Finality
}

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	if s == "" {
		return nil
	}
	raw, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func must32(t *testing.T, s string) [32]byte {
	t.Helper()
	raw := mustHex(t, s)
	if len(raw) != 32 {
		t.Fatalf("want 32 bytes, got %d", len(raw))
	}
	var out [32]byte
	copy(out[:], raw)
	return out
}

func mustList(t *testing.T, rows []string) [][]byte {
	t.Helper()
	out := make([][]byte, len(rows))
	for i, row := range rows {
		out[i] = mustHex(t, row)
	}
	return out
}

func sameList(got [][]byte, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if hex.EncodeToString(got[i]) != want[i] {
			return false
		}
	}
	return true
}

func hexList(rows [][]byte) []string {
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = hex.EncodeToString(row)
	}
	return out
}

type vectorFile struct {
	Version     int            `json:"version"`
	Commitments []vectorCommit `json:"commitments"`
	Rejects     []vectorCommit `json:"rejects"`
	Oversize    int            `json:"oversize"`
	DocMerkle   []vectorMerkle `json:"doc_merkle"`
	DocReject   []vectorMerkle `json:"doc_reject"`
	TxMerkle    []vectorMerkle `json:"tx_merkle"`
	TxReject    []vectorMerkle `json:"tx_reject"`
	Sig         vectorSig      `json:"sig"`
	ParseReject []vectorHex    `json:"parse_reject"`
	Verify      []vectorVerify `json:"verify"`
}

type vectorCommit struct {
	Name            string `json:"name"`
	DocumentHex     string `json:"document_hex"`
	SaltHex         string `json:"salt_hex"`
	MetadataHex     string `json:"metadata_hex"`
	MetadataPresent bool   `json:"metadata_present"`
	Commitment      string `json:"commitment,omitempty"`
}

type vectorMerkle struct {
	Name        string   `json:"name"`
	Commitments []string `json:"commitments,omitempty"`
	Leaves      []string `json:"leaves,omitempty"`
	Index       int      `json:"index"`
	Steps       []string `json:"steps,omitempty"`
	Root        string   `json:"root,omitempty"`
}

type vectorSig struct {
	Network     string `json:"network"`
	Commitment  string `json:"commitment"`
	PreimageHex string `json:"preimage_hex"`
	Message     string `json:"message"`
}

type vectorHex struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
}

type vectorVerify struct {
	Name             string         `json:"name"`
	DocumentHex      string         `json:"document_hex"`
	SaltHex          string         `json:"salt_hex"`
	MetadataHex      string         `json:"metadata_hex"`
	MetadataPresent  bool           `json:"metadata_present"`
	BundleHex        string         `json:"bundle_hex"`
	History          *vectorHistory `json:"history"`
	MinConfirmations uint64         `json:"min_confirmations"`
	Error            bool           `json:"error"`
	Expect           vectorExpect   `json:"expect"`
}

type vectorHistory struct {
	Available bool          `json:"available"`
	Network   string        `json:"network"`
	TipHeight uint64        `json:"tip_height"`
	Blocks    []vectorBlock `json:"blocks"`
}

type vectorBlock struct {
	Hash      string `json:"hash"`
	Height    uint64 `json:"height"`
	Canonical bool   `json:"canonical"`
}

type vectorExpect struct {
	DocumentCommitment  string `json:"document_commitment"`
	BatchInclusion      string `json:"batch_inclusion"`
	TransactionBinding  string `json:"transaction_binding"`
	BlockInclusion      string `json:"block_inclusion"`
	HeaderLink          string `json:"header_link"`
	GenesisReached      bool   `json:"genesis_reached"`
	CanonicalMembership string `json:"canonical_membership"`
	Depth               string `json:"depth"`
	Confirmations       int64  `json:"confirmations"`
	Finality            string `json:"finality"`
}
