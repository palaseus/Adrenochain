package doccommit

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
)

func TestCommitExactBytes(t *testing.T) {
	empty, err := Commit(nil, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	blank, err := Commit([]byte{}, nil, nil, false)
	if err != nil || blank != empty {
		t.Fatalf("empty document changed: %x %x %v", empty, blank, err)
	}
	lf, err := Commit([]byte("alpha\n"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	crlf, err := Commit([]byte("alpha\r\n"), nil, nil, false)
	if err != nil || crlf == lf {
		t.Fatal("line ending was normalized")
	}
	present, err := Commit([]byte("alpha\n"), nil, nil, true)
	if err != nil || present == lf {
		t.Fatal("empty metadata collapsed into absence")
	}
	salt := bytes.Repeat([]byte{0x11}, SaltSize)
	salted, err := Commit([]byte("alpha\n"), salt, nil, false)
	if err != nil || salted == lf {
		t.Fatal("salt did not change the commitment")
	}
	if _, err := Commit([]byte{1}, []byte{2}, nil, false); err == nil {
		t.Fatal("short salt accepted")
	}
	if _, err := Commit([]byte{1}, nil, []byte{9}, false); err == nil {
		t.Fatal("dropped metadata")
	}
	if _, err := Commit(nil, nil, bytes.Repeat([]byte{1}, MaxMetadata+1), true); err == nil {
		t.Fatal("oversize metadata accepted")
	}
}

func TestCommitStreamsAndDoesNotModifyTheFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.bin")
	body := []byte("alpha\n\x00beta")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	sum, n, err := HashFile(path, nil, []byte("meta"), true)
	if err != nil || n != int64(len(body)) {
		t.Fatal(err, n)
	}
	again, err := Commit(body, nil, []byte("meta"), true)
	if err != nil || again != sum {
		t.Fatalf("stream diverged")
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatal("file changed")
	}
	if bytes.Contains(SignaturePreimage([32]byte{}, sum), body) {
		t.Fatal("signature preimage contains the document")
	}
}

type refuseRead struct{}

func (refuseRead) Read([]byte) (int, error) { return 0, errors.New("should not read") }

func TestCommitRejectsOversizeBeforeRead(t *testing.T) {
	if _, err := CommitReader(refuseRead{}, MaxDocument+1, nil, nil, false); err == nil {
		t.Fatal("oversize document accepted")
	}
	if _, err := CommitReader(bytes.NewReader([]byte{1}), 2, nil, nil, false); err == nil {
		t.Fatal("short document accepted")
	}
}

func TestDocumentTreeRejectsAmbiguity(t *testing.T) {
	a := bytes.Repeat([]byte{0x01}, 32)
	b := bytes.Repeat([]byte{0x02}, 32)
	c := bytes.Repeat([]byte{0x03}, 32)
	if _, err := DocumentRoot(nil); err == nil {
		t.Fatal("empty set accepted")
	}
	if _, err := DocumentRoot([][]byte{a, a}); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err := DocumentRoot([][]byte{a, b, a}); err == nil {
		t.Fatal("non-adjacent duplicate accepted")
	}
	root, err := DocumentRoot([][]byte{a, b, c})
	if err != nil {
		t.Fatal(err)
	}
	steps, proved, err := DocumentProof([][]byte{a, b, c}, 2)
	if err != nil || proved != root || len(steps) != 1 {
		t.Fatalf("steps=%d err=%v", len(steps), err)
	}
	if err := VerifyDocumentProof(c, 2, 3, steps, root[:]); err != nil {
		t.Fatal(err)
	}
	if err := VerifyDocumentProof(c, 0, 3, steps, root[:]); err == nil {
		t.Fatal("wrong index accepted")
	}
	swapped := [][]byte{bytes.Repeat([]byte{0x04}, 32)}
	if err := VerifyDocumentProof(c, 2, 3, swapped, root[:]); err == nil {
		t.Fatal("wrong sibling accepted")
	}
	if err := VerifyDocumentProof(c, 2, 3, nil, root[:]); err == nil {
		t.Fatal("truncated path accepted")
	}
	extra := append(append([][]byte{}, steps...), steps[0])
	if err := VerifyDocumentProof(c, 2, 3, extra, root[:]); err == nil {
		t.Fatal("extra step accepted")
	}
	txRoot, err := TransactionRoot([][]byte{a, b, c})
	if err != nil || bytes.Equal(txRoot, root[:]) {
		t.Fatal("document tree collapsed into the transaction tree")
	}
}

func TestTransactionProofMatchesNativeMerkle(t *testing.T) {
	txs := []*block.Transaction{
		sampleTx(1, 0, "one"),
		sampleTx(1, 7, "two"),
		sampleTx(1, 8, "three"),
	}
	for _, tx := range txs {
		tx.Hash = bytes.Repeat([]byte{0xff}, 32)
	}
	leaves := make([][]byte, len(txs))
	for i, tx := range txs {
		leaves[i] = tx.CalculateHash()
	}
	native, err := block.MerkleRoot(txs)
	if err != nil {
		t.Fatal(err)
	}
	root, err := TransactionRoot(leaves)
	if err != nil || !bytes.Equal(root, native) {
		t.Fatalf("root diverged %x %x %v", root, native, err)
	}
	blockRoot := (&block.Block{Transactions: txs}).CalculateMerkleRoot()
	if !bytes.Equal(blockRoot, root) {
		t.Fatal("block root diverged")
	}
	steps, proved, err := TransactionProof(leaves, 2)
	if err != nil || !bytes.Equal(proved, root) || len(steps) != 1 {
		t.Fatalf("odd tail steps=%d err=%v", len(steps), err)
	}
	if bytes.Equal(steps[0], leaves[2]) {
		t.Fatal("implied self-sibling was encoded")
	}
	if err := VerifyTransactionProof(leaves[2], 2, 3, steps, root); err != nil {
		t.Fatal(err)
	}
	if err := VerifyTransactionProof(leaves[2], 2, 3, append(steps, leaves[2]), root); err == nil {
		t.Fatal("explicit self-sibling accepted")
	}
	if err := VerifyTransactionProof(leaves[0], 0, 3, steps, root); err == nil {
		t.Fatal("wrong transaction index accepted")
	}
	flipped := append([]byte(nil), steps[0]...)
	flipped[0] ^= 0x01
	if err := VerifyTransactionProof(leaves[2], 2, 3, [][]byte{flipped}, root); err == nil {
		t.Fatal("mutated sibling accepted")
	}
	pair := []*block.Transaction{sampleTx(1, 1, "same"), sampleTx(1, 1, "same")}
	pairLeaves := [][]byte{pair[0].CalculateHash(), pair[1].CalculateHash()}
	if _, err := block.MerkleRoot(pair); err == nil {
		t.Fatal("native merkle accepted an identical adjacent pair")
	}
	if _, err := TransactionRoot(pairLeaves); err == nil {
		t.Fatal("transaction root accepted an identical adjacent pair")
	}
	one, _, err := TransactionProof(leaves[:1], 0)
	if err != nil || len(one) != 0 {
		t.Fatal(one, err)
	}
	twoSteps, twoRoot, err := TransactionProof(leaves[:2], 1)
	if err != nil || len(twoSteps) != 1 || len(twoRoot) != 32 {
		t.Fatal(err)
	}
}

func TestHeaderPreimageMatchesBlock(t *testing.T) {
	h := &block.Header{
		Version:       1,
		PrevBlockHash: bytes.Repeat([]byte{0x10}, 32),
		MerkleRoot:    bytes.Repeat([]byte{0x20}, 32),
		Timestamp:     time.Unix(1_700_000_000, 123),
		Difficulty:    3,
		Nonce:         99,
		Height:        4,
	}
	var prev, merkle [32]byte
	copy(prev[:], h.PrevBlockHash)
	copy(merkle[:], h.MerkleRoot)
	got := Header{Version: h.Version, Prev: prev, Merkle: merkle, Unix: uint64(h.Timestamp.Unix()), Difficulty: h.Difficulty, Nonce: h.Nonce, Height: h.Height}
	if !bytes.Equal(HeaderBytes(got), h.CanonicalBytes()) {
		t.Fatal("header preimage diverged")
	}
	sum := sha256.Sum256(h.CanonicalBytes())
	if HeaderHash(got) != sum {
		t.Fatal("header hash diverged")
	}
}

func TestBundleRejectsMalformedInput(t *testing.T) {
	raw := sampleBundle(t)
	if _, err := Parse(append(append([]byte(nil), raw...), 0)); err == nil {
		t.Fatal("trailing byte accepted")
	}
	if _, err := Parse(raw[:len(raw)-1]); err == nil {
		t.Fatal("truncated bundle accepted")
	}
	if _, err := Parse(nil); err == nil {
		t.Fatal("empty bundle accepted")
	}
	huge := make([]byte, MaxBundle+1)
	if _, err := Parse(huge); err == nil {
		t.Fatal("oversize bundle accepted")
	}
	if _, err := Parse(claimedSteps(t, 33)); err == nil {
		t.Fatal("step count above the bound accepted")
	}
	if _, err := Parse(claimedTxLen(t)); err == nil {
		t.Fatal("huge transaction preimage accepted")
	}
	again, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Marshal(again)
	if err != nil || !bytes.Equal(out, raw) {
		t.Fatal("marshal did not round-trip", err)
	}
	mut := append([]byte(nil), raw...)
	mut[len(mut)/2] ^= 0x01
	if parsed, perr := Parse(mut); perr == nil {
		rep, _ := Verify(Input{HaveDocument: true, Document: []byte("alpha\n"), Salt: nil, Bundle: mut})
		if rep.DocumentCommitment == StatusValid && rep.BatchInclusion == StatusValid && rep.BlockInclusion == StatusValid && rep.HeaderLink == StatusValid && bytes.Equal(parsed.Commitment[:], []byte{}) {
			t.Fatal("mutated bundle still verified")
		}
		if rep.DocumentCommitment == StatusValid && rep.BatchInclusion == StatusValid && rep.BlockInclusion == StatusValid && rep.HeaderLink == StatusValid {
			t.Fatal("mutated bundle still verified")
		}
	}
}

func TestVerifyOutcomes(t *testing.T) {
	doc := []byte("alpha\n")
	salt := bytes.Repeat([]byte{0x11}, SaltSize)
	commitment, err := Commit(doc, salt, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	raw := bundleFor(t, doc, salt, false)
	base := Input{Document: doc, HaveDocument: true, Salt: salt, Bundle: raw}
	rep, err := Verify(base)
	if err != nil {
		t.Fatal(err)
	}
	if rep.DocumentCommitment != StatusValid || rep.BatchInclusion != StatusValid || rep.BlockInclusion != StatusValid || rep.HeaderLink != StatusValid {
		t.Fatalf("%+v", rep)
	}
	if rep.TransactionBinding != StatusNotAnchored || rep.Finality != StatusNotClaimed || rep.CanonicalMembership != StatusNotClaimed || !rep.GenesisReached {
		t.Fatalf("%+v", rep)
	}
	if bytes.Contains(raw, doc) {
		t.Fatal("bundle contains the document")
	}
	wrong := base
	wrong.Document = []byte("beta\n")
	rep, err = Verify(wrong)
	if err != nil || rep.DocumentCommitment != StatusInvalid || rep.BlockInclusion != StatusValid {
		t.Fatalf("%+v %v", rep, err)
	}
	other := base
	other.Salt = bytes.Repeat([]byte{0x22}, SaltSize)
	rep, err = Verify(other)
	if err != nil || rep.DocumentCommitment != StatusInvalid {
		t.Fatal(rep, err)
	}
	b, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	b.Commitment[0] ^= 0xff
	mut, err := Marshal(b)
	if err == nil {
		t.Fatal("marshal accepted a commitment that is not in the batch")
	}
	_ = mut
	hist := &memHistory{
		net: b.Network,
		tip: 2,
		ok:  true,
		blocks: map[[32]byte]BlockInfo{
			HeaderHash(b.Chain.Header): {Height: 2, Canonical: true, Known: true},
		},
	}
	with := base
	with.History = hist
	with.MinConfirmations = 1
	rep, err = Verify(with)
	if err != nil || rep.CanonicalMembership != StatusMember || rep.Depth != StatusInsufficient || rep.Confirmations != 0 {
		t.Fatalf("%+v %v", rep, err)
	}
	with.MinConfirmations = 0
	rep, err = Verify(with)
	if err != nil || rep.Depth != StatusSufficient {
		t.Fatal(rep, err)
	}
	hist.tip = 4
	with.MinConfirmations = 1
	rep, err = Verify(with)
	if err != nil || rep.Confirmations != 2 || rep.Depth != StatusSufficient {
		t.Fatal(rep, err)
	}
	with.MinConfirmations = 3
	rep, err = Verify(with)
	if err != nil || rep.Depth != StatusInsufficient {
		t.Fatal(rep, err)
	}
	hist.blocks[HeaderHash(b.Chain.Header)] = BlockInfo{Height: 2, Canonical: false, Known: true}
	rep, err = Verify(with)
	if err != nil || rep.CanonicalMembership != StatusDisplaced || rep.Depth != StatusNotApplicable || rep.Confirmations != -1 || rep.BlockInclusion != StatusValid {
		t.Fatalf("%+v %v", rep, err)
	}
	delete(hist.blocks, HeaderHash(b.Chain.Header))
	rep, err = Verify(with)
	if err != nil || rep.CanonicalMembership != StatusUnknown {
		t.Fatal(rep, err)
	}
	hist.net[0] ^= 0x01
	rep, err = Verify(with)
	if err != nil || rep.CanonicalMembership != StatusWrongNetwork {
		t.Fatal(rep, err)
	}
	hist.ok = false
	rep, err = Verify(with)
	if err != nil || rep.CanonicalMembership != StatusUnavailable {
		t.Fatal(rep, err)
	}
	if _, err := Parse(raw[:10]); err == nil {
		t.Fatal("short proof parsed")
	}
	rep, err = Verify(Input{Bundle: raw[:10], HaveDocument: true, Document: doc})
	if err == nil || rep.DocumentCommitment != StatusInvalid || rep.Finality != StatusNotClaimed {
		t.Fatal(rep, err)
	}
	_ = commitment
}

func TestDocumentOnlyProofDoesNotClaimAChain(t *testing.T) {
	doc := []byte("alpha\n")
	sum, err := Commit(doc, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	steps, root, err := DocumentProof([][]byte{sum[:]}, 0)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := Marshal(Bundle{Commitment: sum, Batch: &Batch{Count: 1, Index: 0, Steps: steps, Root: root}})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := Verify(Input{
		Document: doc, HaveDocument: true, Bundle: raw,
		History: &memHistory{ok: true, net: [32]byte{1}, tip: 3, blocks: map[[32]byte]BlockInfo{}},
	})
	if err != nil || rep.BlockInclusion != StatusAbsent || rep.CanonicalMembership != StatusNotClaimed || rep.TransactionBinding != StatusNotAnchored {
		t.Fatalf("%+v %v", rep, err)
	}
}

func TestAnchorIsBlocked(t *testing.T) {
	got := AnchorBlocked()
	if got.Status != "ANCHOR_BLOCKED" || got.ConsensusChange != "not_activated" {
		t.Fatal(got)
	}
}

type memHistory struct {
	net    [32]byte
	tip    uint64
	ok     bool
	blocks map[[32]byte]BlockInfo
}

func (m *memHistory) Network() [32]byte          { return m.net }
func (m *memHistory) Available() bool            { return m.ok }
func (m *memHistory) TipHeight() uint64          { return m.tip }
func (m *memHistory) Block(h [32]byte) BlockInfo { return m.blocks[h] }

func sampleTx(version uint32, fee uint64, script string) *block.Transaction {
	tx := &block.Transaction{
		Version:  version,
		Fee:      fee,
		LockTime: 0,
		Outputs:  []*block.TxOutput{{Value: 1000, ScriptPubKey: []byte(script)}},
	}
	tx.Hash = tx.CalculateHash()
	return tx
}

func sampleBundle(t *testing.T) []byte {
	t.Helper()
	return bundleFor(t, []byte("alpha\n"), nil, false)
}

func bundleFor(t *testing.T, doc, salt []byte, meta bool) []byte {
	t.Helper()
	commitment, err := Commit(doc, salt, nil, meta)
	if err != nil {
		t.Fatal(err)
	}
	other, err := Commit([]byte("other"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	third, err := Commit([]byte("third"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	set := [][]byte{commitment[:], other[:], third[:]}
	steps, root, err := DocumentProof(set, 0)
	if err != nil {
		t.Fatal(err)
	}
	var network [32]byte
	for i := range network {
		network[i] = 0x42
	}
	txCanon := []byte("native-tx-preimage")
	leaf := sha256.Sum256(txCanon)
	side := bytes.Repeat([]byte{0x91}, 32)
	txSteps, txRoot, err := TransactionProof([][]byte{leaf[:], side}, 0)
	if err != nil || len(txSteps) != 1 {
		t.Fatal(err, len(txSteps))
	}
	var merkle [32]byte
	copy(merkle[:], txRoot)
	parent := Header{
		Version: 1, Prev: network, Merkle: [32]byte{0x02},
		Unix: 1_700_000_000, Difficulty: 1, Nonce: 1, Height: 0,
	}
	child := Header{
		Version: 1, Prev: HeaderHash(parent), Merkle: merkle,
		Unix: 1_700_000_001, Difficulty: 1, Nonce: 2, Height: 1,
	}
	raw, err := Marshal(Bundle{
		Network:    network,
		Commitment: commitment,
		Batch:      &Batch{Count: 3, Index: 0, Steps: steps, Root: root},
		Chain: &ChainInclusion{
			TxIndex: 0, TxCount: 2, Steps: txSteps, TxCanonical: txCanon, Header: child,
		},
		Ancestors: []Header{parent},
	})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, doc) {
		t.Fatal("document leaked into the bundle")
	}
	return raw
}

func claimedSteps(t *testing.T, n int) []byte {
	t.Helper()
	var buf bytes.Buffer
	writeDomain(&buf, proofDomain)
	writeU32(&buf, proofVersion)
	_, _ = buf.Write(bytes.Repeat([]byte{0x42}, 32))
	_, _ = buf.Write(bytes.Repeat([]byte{0x11}, 32))
	_ = buf.WriteByte(flagBatch)
	writeU32(&buf, 1)
	writeU32(&buf, 0)
	var c [2]byte
	c[0] = byte(uint16(n) >> 8)
	c[1] = byte(n)
	_, _ = buf.Write(c[:])
	return buf.Bytes()
}

func claimedTxLen(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	writeDomain(&buf, proofDomain)
	writeU32(&buf, proofVersion)
	_, _ = buf.Write(bytes.Repeat([]byte{0x42}, 64))
	_ = buf.WriteByte(flagChain)
	writeU32(&buf, 0)
	writeU32(&buf, 1)
	var zero [2]byte
	_, _ = buf.Write(zero[:])
	writeU32(&buf, 0x7fffffff)
	return buf.Bytes()
}
