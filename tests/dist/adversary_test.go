package dist_test

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/stretchr/testify/require"
)

// TestAdversarialWorkSync sends invalid objects through the work-sync stream
// the node already pulls. Diagnostic HTTP is used only to observe state.
func TestAdversarialWorkSync(t *testing.T) {
	root := moduleRoot(t)
	bin := filepath.Join(t.TempDir(), "adrenochain")
	args := []string{"build", "-o", bin, "./cmd/gochain"}
	if parentRace || os.Getenv("ADRENOCHAIN_RACE_NODES") == "1" {
		args = []string{"build", "-race", "-o", bin, "./cmd/gochain"}
	}
	build := exec.Command("go", args...)
	build.Dir = root
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))

	keys := crypto_utils.NewCryptoTestUtils(t)
	alice := keys.GenerateTestKeyPair()
	script, err := hexDecode(alice.Address)
	require.NoError(t, err)
	node := startNode(t, bin, scriptHex(script), 0)
	bindKeys(t, keys, node)
	before := mineUntil(t, node, 1)
	engine := consensus.NewConsensus(consensus.DefaultConsensusConfig(), nil)

	peer := newScriptPeer(t)
	postJSON(t, node, "/v1/connect", map[string]string{"addr": peer.addr})
	waitUntil(t, 20*time.Second, func() bool { return peerCount(t, node) >= 1 })

	reasons := map[string]string{}
	reject := func(name, needle string, frames [][]byte) {
		t.Helper()
		mark := logLen(t, node)
		peer.set(frames)
		waitLogAfter(t, node, needle, mark, &peer.hits)
		after := getDiag(t, node)
		require.Equal(t, before.Tip, after.Tip, name)
		require.Equal(t, before.Height, after.Height, name)
		require.Equal(t, before.Work, after.Work, name)
		require.Equal(t, before.StateDigest, after.StateDigest, name)
		require.Equal(t, before.Outstanding, after.Outstanding, name)
		require.Equal(t, len(before.UTXOs), len(after.UTXOs), name)
		reasons[name] = needle
		require.NotNil(t, getDiag(t, node))
	}

	parent := extendFromTip(t, engine, node, before, 1, "adv-ok")
	badPow := cloneBlock(parent)
	invalidateNonce(t, engine, badPow)
	reject("invalid-proof-of-work", "invalid proof of work", blockFrames(before.Network, "999999999999", badPow))

	wrongDiff := extendFromTip(t, engine, node, before, 2, "adv-diff")
	reject("wrong-difficulty", "does not match expected", blockFrames(before.Network, before.Work, wrongDiff))

	badVersion := extendFromTip(t, engine, node, before, 1, "adv-version")
	badVersion.Header.Version = 2
	badVersion.Header.MerkleRoot = badVersion.CalculateMerkleRoot()
	require.NoError(t, engine.MineBlock(badVersion, nil))
	reject("unsupported-version", "unsupported header version", blockFrames(before.Network, before.Work, badVersion))

	over := extendFromTip(t, engine, node, before, 1, "adv-over")
	over.Transactions[0].Outputs[0].Value = consensus.DevNetInitialSubsidy + 1
	over.Transactions[0].Hash = over.Transactions[0].CalculateHash()
	over.Header.MerkleRoot = over.CalculateMerkleRoot()
	require.NoError(t, engine.MineBlock(over, nil))
	reject("excessive-coinbase", "exceed authorized subsidy", blockFrames(before.Network, before.Work, over))

	coin := mustCoinbase(t, before, scriptHex(script))
	fee := uint64(1000)
	badSig := signSpend(t, keys, alice, coin, script, consensus.DevNetInitialSubsidy-fee, fee)
	badSig.Inputs[0].ScriptSig[80] ^= 0xff
	badSig.Hash = badSig.CalculateHash()
	reject("invalid-signature", "invalid signature", blockFrames(before.Network, before.Work, blockWithSpend(t, engine, before, badSig)))

	keys.SetNetworkID(bytesRepeat(0x5A, 32))
	foreign := signSpend(t, keys, alice, coin, script, consensus.DevNetInitialSubsidy-fee, fee)
	bindKeys(t, keys, node)
	reject("wrong-network-signature", "invalid signature", blockFrames(before.Network, before.Work, blockWithSpend(t, engine, before, foreign)))

	altered := signSpend(t, keys, alice, coin, script, consensus.DevNetInitialSubsidy-fee, fee)
	altered.Outputs[0].ScriptPubKey = bytesRepeat(0x44, 20)
	altered.Hash = altered.CalculateHash()
	reject("altered-recipient", "invalid signature", blockFrames(before.Network, before.Work, blockWithSpend(t, engine, before, altered)))

	alteredValue := signSpend(t, keys, alice, coin, script, consensus.DevNetInitialSubsidy-fee, fee)
	alteredValue.Outputs[0].Value--
	alteredValue.Hash = alteredValue.CalculateHash()
	reject("altered-value", "invalid signature", blockFrames(before.Network, before.Work, blockWithSpend(t, engine, before, alteredValue)))

	badMerkle := extendFromTip(t, engine, node, before, 1, "adv-merkle")
	badMerkle.Header.MerkleRoot = bytesRepeat(0x11, 32)
	require.NoError(t, engine.MineBlock(badMerkle, nil))
	reject("invalid-merkle", "merkle root", blockFrames(before.Network, before.Work, badMerkle))

	badTxID := extendFromTip(t, engine, node, before, 1, "adv-txid")
	badTxID.Transactions[0].Hash[0] ^= 0xff
	reject("incorrect-txid", "transaction hash is not canonical", blockFrames(before.Network, before.Work, badTxID))

	dup := extendFromTip(t, engine, node, before, 1, "adv-dup")
	dup.Transactions = append(dup.Transactions, dup.Transactions[0])
	dup.Header.MerkleRoot = bytesRepeat(0x22, 32)
	reject("duplicate-txid", "ambiguous merkle pair", blockFrames(before.Network, before.Work, dup))

	orphan := extendFromTip(t, engine, node, before, 1, "adv-orphan")
	orphan.Header.PrevBlockHash = bytesRepeat(0xAB, 32)
	orphan.Header.MerkleRoot = orphan.CalculateMerkleRoot()
	require.NoError(t, engine.MineBlock(orphan, nil))
	reject("invalid-parent", "parent block unknown", blockFrames(before.Network, before.Work, orphan))

	mark := logLen(t, node)
	peer.set([][]byte{encodeFrame(map[string]string{"kind": "future-protocol"})})
	waitLogAfter(t, node, "unknown work sync frame", mark, &peer.hits)
	require.Equal(t, before.Tip, getDiag(t, node).Tip)
	reasons["unsupported-protocol-frame"] = "unknown work sync frame"

	mark = logLen(t, node)
	peer.set([][]byte{encodeFrame(workFrame{Kind: "block", Block: json.RawMessage("1")})})
	waitLogAfter(t, node, "decode synced block", mark, &peer.hits)
	require.Equal(t, before.Tip, getDiag(t, node).Tip)
	reasons["malformed-encoding"] = "decode synced block"

	// Out of order: a child whose parent was not sent first does not move the tip.
	// The following pull delivers the parent and then the child.
	gapParent := extendFromTip(t, engine, node, before, 1, "adv-order-parent")
	gapChild := extendBlock(t, engine, gapParent, before.Height+2, 1, gapParent.Header.Timestamp.Add(time.Second), "adv-order-child")
	reject("missing-ancestor", "parent block unknown", blockFrames(before.Network, "1", gapChild))
	mark = logLen(t, node)
	peer.set(append(blockFrames(before.Network, before.Work, gapParent), encodeFrame(workFrame{
		Kind:  "block",
		Block: mustJSON(t, gapChild),
	})))
	waitUntil(t, 20*time.Second, func() bool {
		return getDiag(t, node).Height >= before.Height+2
	})
	_ = mark
	adopted := getDiag(t, node)
	require.Equal(t, hexEncode(gapChild.CalculateHash()), adopted.Tip)
	// A second announcement of the same blocks must not move the tip or stop the node.
	mark = logLen(t, node)
	peer.set(append(blockFrames(before.Network, adopted.Work, gapParent), encodeFrame(workFrame{
		Kind:  "block",
		Block: mustJSON(t, gapChild),
	})))
	time.Sleep(3 * time.Second)
	repeated := getDiag(t, node)
	require.Equal(t, adopted.Tip, repeated.Tip)
	require.Equal(t, adopted.StateDigest, repeated.StateDigest)
	require.Equal(t, adopted.Outstanding, repeated.Outstanding)
	require.GreaterOrEqual(t, peer.hits.Load(), int64(1))
	_ = mark
	t.Logf("rejection reasons: %#v", reasons)
}

type scriptPeer struct {
	addr string
	hits atomic.Int64
	mu   sync.Mutex
	out  [][]byte
}

func newScriptPeer(t *testing.T) *scriptPeer {
	t.Helper()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	t.Cleanup(func() { h.Close() })
	peer := &scriptPeer{}
	h.SetStreamHandler(protocol.ID("/adrenochain/work/1.0.0"), peer.handle)
	peer.addr = advertise(h)
	require.NotEmpty(t, peer.addr)
	return peer
}

func (p *scriptPeer) set(frames [][]byte) {
	p.mu.Lock()
	p.out = frames
	p.mu.Unlock()
}

func (p *scriptPeer) handle(stream network.Stream) {
	p.hits.Add(1)
	defer stream.Close()
	_ = stream.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := readRaw(stream); err != nil {
		return
	}
	p.mu.Lock()
	frames := append([][]byte(nil), p.out...)
	p.mu.Unlock()
	for _, frame := range frames {
		if _, err := stream.Write(frame); err != nil {
			return
		}
	}
}

func advertise(h host.Host) string {
	id := h.ID().String()
	for _, addr := range h.Addrs() {
		text := addr.String()
		if strings.Contains(text, "/ip4/127.0.0.1/tcp/") && !strings.Contains(text, "/ws") {
			return text + "/p2p/" + id
		}
	}
	return ""
}

type workFrame struct {
	Kind   string          `json:"kind"`
	Status *workStatus     `json:"status,omitempty"`
	Block  json.RawMessage `json:"block,omitempty"`
}

type workStatus struct {
	Network string `json:"network"`
	Tip     string `json:"tip"`
	Height  uint64 `json:"height"`
	Work    string `json:"work"`
}

func blockFrames(network, work string, b *block.Block) [][]byte {
	status := encodeFrame(workFrame{Kind: "status", Status: &workStatus{Network: network, Tip: "00", Height: 1, Work: work}})
	payload, err := json.Marshal(b)
	if err != nil {
		panic(err)
	}
	raw := encodeFrame(workFrame{Kind: "block", Block: payload})
	return [][]byte{status, raw}
}

func encodeFrame(v interface{}) []byte {
	payload, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	frame := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(frame[:4], uint32(len(payload)))
	copy(frame[4:], payload)
	return frame
}

func readRaw(r io.Reader) ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

func extendFromTip(t *testing.T, engine *consensus.Consensus, n *node, parent diag, difficulty uint64, script string) *block.Block {
	t.Helper()
	prev := decodeHex(t, parent.Tip)
	stamp := time.Unix(time.Now().Unix()+1, 0)
	tx := &block.Transaction{
		Version: 1, LockTime: parent.Height + 1,
		Outputs: []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: []byte(script)}},
	}
	tx.Hash = tx.CalculateHash()
	b := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: prev, Timestamp: stamp,
			Difficulty: difficulty, Height: parent.Height + 1,
		},
		Transactions: []*block.Transaction{tx},
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	require.NoError(t, engine.MineBlock(b, nil))
	_ = n
	return b
}

func blockWithSpend(t *testing.T, engine *consensus.Consensus, parent diag, spend *block.Transaction) *block.Block {
	t.Helper()
	coinbase := &block.Transaction{
		Version: 1, LockTime: parent.Height + 1,
		Outputs: []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: []byte("adv-coinbase")}},
	}
	coinbase.Hash = coinbase.CalculateHash()
	b := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: decodeHex(t, parent.Tip),
			Timestamp:  time.Unix(time.Now().Unix()+1, 0),
			Difficulty: 1, Height: parent.Height + 1,
		},
		Transactions: []*block.Transaction{coinbase, spend},
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	require.NoError(t, engine.MineBlock(b, nil))
	return b
}

func invalidateNonce(t *testing.T, engine *consensus.Consensus, b *block.Block) {
	t.Helper()
	for nonce := uint64(0); nonce < 10000; nonce++ {
		b.Header.Nonce = nonce
		if !engine.ValidateProofOfWork(b) {
			return
		}
	}
	t.Fatal("did not find an invalid nonce")
}

func cloneBlock(b *block.Block) *block.Block {
	raw, err := json.Marshal(b)
	if err != nil {
		panic(err)
	}
	var out block.Block
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(err)
	}
	return &out
}

func logLen(t *testing.T, n *node) int {
	t.Helper()
	raw, err := os.ReadFile(n.logPath)
	require.NoError(t, err)
	return len(raw)
}

func waitLogAfter(t *testing.T, n *node, needle string, after int, hits *atomic.Int64) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		raw, err := os.ReadFile(n.logPath)
		require.NoError(t, err)
		if len(raw) >= after && strings.Contains(string(raw[after:]), needle) {
			for _, line := range strings.Split(string(raw[after:]), "\n") {
				if strings.Contains(line, needle) {
					t.Logf("rejection %s", strings.TrimSpace(line))
					break
				}
			}
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	raw, _ := os.ReadFile(n.logPath)
	tail := raw
	if len(tail) > 4000 {
		tail = tail[len(tail)-4000:]
	}
	seen := int64(0)
	if hits != nil {
		seen = hits.Load()
	}
	t.Fatalf("log missing %q after offset %d streams=%d\n%s", needle, after, seen, tail)
}

func decodeHex(t *testing.T, s string) []byte {
	t.Helper()
	out, err := hexDecode(s)
	require.NoError(t, err)
	return out
}

func hexEncode(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, v := range b {
		out[i*2] = digits[v>>4]
		out[i*2+1] = digits[v&0x0f]
	}
	return string(out)
}

func hexDecode(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, io.ErrUnexpectedEOF
	}
	out := make([]byte, len(s)/2)
	for i := 0; i < len(out); i++ {
		hi, err := hexVal(s[i*2])
		if err != nil {
			return nil, err
		}
		lo, err := hexVal(s[i*2+1])
		if err != nil {
			return nil, err
		}
		out[i] = hi<<4 | lo
	}
	return out, nil
}

func hexVal(c byte) (byte, error) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', nil
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, nil
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, nil
	default:
		return 0, io.ErrUnexpectedEOF
	}
}

func bytesRepeat(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}
