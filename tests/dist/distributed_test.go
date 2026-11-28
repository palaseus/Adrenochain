package dist_test

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/stretchr/testify/require"
)

type diag struct {
	Network      string   `json:"network"`
	Tip          string   `json:"tip"`
	Height       uint64   `json:"height"`
	Work         string   `json:"work"`
	StateDigest  string   `json:"state_digest"`
	Outstanding  uint64   `json:"outstanding"`
	CoinbasePaid uint64   `json:"coinbase_paid"`
	Mempool      []string `json:"mempool"`
	UTXOs        []utxo   `json:"utxos"`
}

type utxo struct {
	TxHash   string `json:"tx_hash"`
	Index    uint32 `json:"index"`
	Value    uint64 `json:"value"`
	Script   string `json:"script"`
	Coinbase bool   `json:"coinbase"`
	Height   uint64 `json:"height"`
}

type peerView struct {
	Self      string   `json:"self"`
	Connected []string `json:"connected"`
	Count     int      `json:"count"`
}

type node struct {
	mu      sync.Mutex
	cmd     *exec.Cmd
	dir     string
	logPath string
	control string
	peer    string
	network string
	done    chan struct{}
}

func (n *node) note(line string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	switch {
	case strings.HasPrefix(line, "ADRENO_READY control="):
		n.control = strings.TrimPrefix(line, "ADRENO_READY control=")
	case strings.HasPrefix(line, "ADRENO_PEER "):
		n.peer = strings.TrimPrefix(line, "ADRENO_PEER ")
	case strings.HasPrefix(line, "ADRENO_NETWORK "):
		n.network = strings.TrimPrefix(line, "ADRENO_NETWORK ")
	}
}

func (n *node) ready() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.control != "" && n.peer != "" && n.network != ""
}

func (n *node) endpoint() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.control
}

func (n *node) peerAddr() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.peer
}

func (n *node) networkID() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.network
}

func TestDistributedNativeNodes(t *testing.T) {
	root := moduleRoot(t)
	var evidenceDir string
	if parent := os.Getenv("ADRENOCHAIN_DIST_EVIDENCE"); parent != "" {
		require.True(t, filepath.IsAbs(parent), "ADRENOCHAIN_DIST_EVIDENCE must be an absolute path")
		require.NoError(t, os.MkdirAll(parent, 0700))
		var err error
		evidenceDir, err = os.MkdirTemp(parent, "native-dist-")
		require.NoError(t, err)
		t.Logf("distributed evidence: %s", evidenceDir)
	} else {
		evidenceDir = t.TempDir()
	}
	bin := filepath.Join(t.TempDir(), "adrenochain")
	buildArgs := []string{"build", "-o", bin, "./cmd/gochain"}
	if parentRace || os.Getenv("ADRENOCHAIN_RACE_NODES") == "1" {
		buildArgs = []string{"build", "-race", "-o", bin, "./cmd/gochain"}
	}
	t.Logf("child race instrumentation=%v", buildArgs[1] == "-race")
	build := exec.Command("go", buildArgs...)
	build.Dir = root
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))

	keys := crypto_utils.NewCryptoTestUtils(t)
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)
	require.Len(t, script, 20)

	binaryFile, err := os.Open(bin)
	require.NoError(t, err)
	binaryHash := sha256.New()
	_, hashErr := io.Copy(binaryHash, binaryFile)
	require.NoError(t, binaryFile.Close())
	require.NoError(t, hashErr)
	report := map[string]interface{}{
		"binary":        bin,
		"binary_sha256": hex.EncodeToString(binaryHash.Sum(nil)),
		"head":          gitHead(root),
	}
	var results []map[string]interface{}
	record := func(t *testing.T, name string, result map[string]interface{}) {
		t.Helper()
		if listed, ok := result["nodes"].([]map[string]string); ok {
			for i, n := range listed {
				raw, err := os.ReadFile(n["log"])
				if err == nil && bytes.Contains(raw, []byte("DATA RACE")) {
					t.Fatalf("experiment %s node %d reported a data race", name, i)
				}
			}
		}
		preserveLogs(t, evidenceDir, name, result)
		result["experiment"] = name
		results = append(results, result)
		report["experiments"] = results
		raw, err := json.MarshalIndent(report, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(evidenceDir, "results.json"), raw, 0600))
	}

	t.Run("A-sync", func(t *testing.T) {
		nodes := startSet(t, bin, scriptHex(script), 0, 3)
		defer stopAll(nodes)
		connectAll(t, nodes)
		mined := mineUntil(t, nodes[0], 2)
		waitSame(t, nodes, 45*time.Second)
		final := snapshot(t, nodes)
		require.Equal(t, mined.StateDigest, final[1].StateDigest)
		require.Equal(t, mined.Tip, final[2].Tip)
		require.Equal(t, mined.Work, final[0].Work)
		require.Greater(t, final[0].Height, uint64(0))
		record(t, "A", passResult(nodes, final, "three processes synchronized to one tip"))
	})

	t.Run("B-compete", func(t *testing.T) {
		nodes := startSet(t, bin, scriptHex(script), 0, 2)
		defer stopAll(nodes)
		light := mineUntil(t, nodes[0], 1)
		heavy := mineUntil(t, nodes[1], 3)
		require.NotEqual(t, light.Tip, heavy.Tip)
		connectAll(t, nodes)
		waitSame(t, nodes, 45*time.Second)
		final := snapshot(t, nodes)
		require.Equal(t, heavy.Tip, final[0].Tip)
		require.Equal(t, heavy.StateDigest, final[1].StateDigest)
		require.Equal(t, heavy.Work, final[0].Work)
		record(t, "B", passResult(nodes, final, "greater-work history adopted"))
	})

	t.Run("C-partition", func(t *testing.T) {
		nodes := startSet(t, bin, scriptHex(script), 0, 3)
		defer stopAll(nodes)
		connectAll(t, nodes)
		base := mineUntil(t, nodes[0], 1)
		waitSame(t, nodes, 45*time.Second)
		disconnectAll(t, nodes)
		require.Never(t, func() bool {
			return peerCount(t, nodes[0]) != 0 || peerCount(t, nodes[1]) != 0 || peerCount(t, nodes[2]) != 0
		}, 2*time.Second, 200*time.Millisecond, "partition did not hold")
		heavy := mineUntil(t, nodes[0], base.Height+2)
		light := mineUntil(t, nodes[1], base.Height+1)
		require.Equal(t, base.Tip, getDiag(t, nodes[2]).Tip, "partitioned node received a block")
		require.NotEqual(t, heavy.Tip, light.Tip)
		connectAll(t, nodes)
		waitSame(t, nodes, 45*time.Second)
		final := snapshot(t, nodes)
		require.Equal(t, heavy.Tip, final[1].Tip)
		require.Equal(t, heavy.StateDigest, final[2].StateDigest)
		require.Equal(t, final[0].Outstanding, final[1].Outstanding)
		record(t, "C", passResult(nodes, final, "partition healed onto the greater-work branch"))
	})

	t.Run("D-conflict", func(t *testing.T) {
		nodes := startSet(t, bin, scriptHex(script), 0, 2)
		defer stopAll(nodes)
		bindKeys(t, keys, nodes[0])
		connectAll(t, nodes)
		base := mineUntil(t, nodes[0], 1)
		waitSame(t, nodes, 45*time.Second)
		coin := mustCoinbase(t, getDiag(t, nodes[0]), scriptHex(script))
		disconnectAll(t, nodes)
		require.Zero(t, peerCount(t, nodes[0]))
		require.Zero(t, peerCount(t, nodes[1]))
		fee := uint64(1000)
		win := signSpend(t, keys, alice, coin, script, consensus.DevNetInitialSubsidy-fee, fee)
		lose := signSpend(t, keys, alice, coin, bytes.Repeat([]byte{0x55}, 20), consensus.DevNetInitialSubsidy-fee, fee)
		postRaw(t, nodes[0], "/v1/transaction", mustJSON(t, win), http.StatusOK)
		postRaw(t, nodes[1], "/v1/transaction", mustJSON(t, lose), http.StatusOK)
		heavy := mineUntilConfirmed(t, nodes[0], win, base.Height+2)
		_ = mineUntilConfirmed(t, nodes[1], lose, base.Height+1)
		connectAll(t, nodes)
		waitSame(t, nodes, 45*time.Second)
		final := snapshot(t, nodes)
		require.Equal(t, heavy.Tip, final[1].Tip)
		require.Equal(t, final[0].StateDigest, final[1].StateDigest)
		require.NotContains(t, final[0].Mempool, hex.EncodeToString(lose.Hash))
		require.NotContains(t, final[1].Mempool, hex.EncodeToString(lose.Hash))
		require.False(t, hasUTXO(final[0], coin.TxHash, coin.Index))
		record(t, "D", passResult(nodes, final, "losing conflicting spend stayed out of the mempool"))
	})

	t.Run("E-recover", func(t *testing.T) {
		nodes := startSet(t, bin, scriptHex(script), 0, 2)
		defer stopAll(nodes)
		bindKeys(t, keys, nodes[0])
		connectAll(t, nodes)
		base := mineUntil(t, nodes[0], 1)
		waitSame(t, nodes, 45*time.Second)
		coin := mustCoinbase(t, getDiag(t, nodes[0]), scriptHex(script))
		disconnectAll(t, nodes)
		fee := uint64(1000)
		spend := signSpend(t, keys, alice, coin, script, consensus.DevNetInitialSubsidy-fee, fee)
		postRaw(t, nodes[0], "/v1/transaction", mustJSON(t, spend), http.StatusOK)
		_ = mineUntilConfirmed(t, nodes[0], spend, base.Height+1)
		heavy := mineUntil(t, nodes[1], base.Height+2)
		require.True(t, hasUTXO(heavy, coin.TxHash, coin.Index))
		connectAll(t, nodes)
		waitSame(t, nodes, 45*time.Second)
		final := snapshot(t, nodes)
		require.Equal(t, heavy.Tip, final[0].Tip)
		require.Equal(t, final[0].StateDigest, final[1].StateDigest)
		require.True(t, hasUTXO(final[0], coin.TxHash, coin.Index))
		require.Contains(t, final[0].Mempool, hex.EncodeToString(spend.Hash))
		want := hex.EncodeToString(spend.Hash)
		waitUntil(t, 20*time.Second, func() bool {
			return containsHash(getDiag(t, nodes[0]).Mempool, want) && containsHash(getDiag(t, nodes[1]).Mempool, want)
		})
		confirmed := mineUntilConfirmed(t, nodes[1], spend, final[0].Height+1)
		waitSame(t, nodes, 45*time.Second)
		settled := snapshot(t, nodes)
		require.Equal(t, confirmed.Tip, settled[0].Tip)
		require.Equal(t, settled[0].StateDigest, settled[1].StateDigest)
		require.False(t, containsHash(settled[0].Mempool, want))
		require.False(t, containsHash(settled[1].Mempool, want))
		require.True(t, hasUTXO(settled[0], want, 0))
		require.True(t, hasUTXO(settled[1], want, 0))
		record(t, "E", passResult(nodes, settled, "recovered spend was relayed, admitted by the peer, and mined"))
	})

	t.Run("F-restart", func(t *testing.T) {
		nodes := startSet(t, bin, scriptHex(script), 0, 2)
		defer stopAll(nodes)
		_ = mineUntil(t, nodes[0], 1)
		heavy := mineUntil(t, nodes[1], 3)
		restarted := restartNode(t, bin, nodes[1], scriptHex(script), 0)
		nodes[1] = restarted
		require.Equal(t, heavy.Tip, getDiag(t, nodes[1]).Tip)
		require.Equal(t, heavy.StateDigest, getDiag(t, nodes[1]).StateDigest)
		connectAll(t, nodes)
		waitSame(t, nodes, 45*time.Second)
		final := snapshot(t, nodes)
		require.Equal(t, heavy.Tip, final[0].Tip)
		require.Equal(t, heavy.StateDigest, final[1].StateDigest)
		record(t, "F", passResult(nodes, final, "restarted heavier branch won after reconnect"))
	})

	t.Run("G-invalid", func(t *testing.T) {
		nodes := startSet(t, bin, scriptHex(script), 0, 1)
		defer stopAll(nodes)
		bindKeys(t, keys, nodes[0])
		before := mineUntil(t, nodes[0], 1)
		coin := mustCoinbase(t, before, scriptHex(script))
		fee := uint64(1000)
		badSig := signSpend(t, keys, alice, coin, script, consensus.DevNetInitialSubsidy-fee, fee)
		badSig.Inputs[0].ScriptSig[80] ^= 0xff
		badSig.Hash = badSig.CalculateHash()
		postRaw(t, nodes[0], "/v1/transaction", mustJSON(t, badSig), http.StatusBadRequest)
		postRaw(t, nodes[0], "/v1/transaction", []byte("{"), http.StatusBadRequest)
		postRaw(t, nodes[0], "/v1/block", []byte("{"), http.StatusBadRequest)
		over := overSubsidy(t, before)
		postRaw(t, nodes[0], "/v1/block", mustJSON(t, over), http.StatusBadRequest)
		badMerkle := overSubsidy(t, before)
		badMerkle.Header.MerkleRoot = bytes.Repeat([]byte{0x11}, 32)
		postRaw(t, nodes[0], "/v1/block", mustJSON(t, badMerkle), http.StatusBadRequest)
		afterReject := getDiag(t, nodes[0])
		require.Equal(t, before.Tip, afterReject.Tip)
		require.Equal(t, before.StateDigest, afterReject.StateDigest)
		require.Equal(t, before.Outstanding, afterReject.Outstanding)
		require.Empty(t, afterReject.Mempool)
		valid := mineUntil(t, nodes[0], before.Height+1)
		require.NotEqual(t, before.Tip, valid.Tip)
		record(t, "G", passResult(nodes, []diag{valid}, "invalid payloads rejected and a later valid block was accepted"))
	})

	t.Run("H-network", func(t *testing.T) {
		local := startSet(t, bin, scriptHex(script), 0, 1)
		foreign := startSet(t, bin, scriptHex(script), 4, 1)
		defer stopAll(append(local, foreign...))
		require.NotEqual(t, local[0].networkID(), foreign[0].networkID())
		postJSON(t, local[0], "/v1/connect", map[string]string{"addr": foreign[0].peerAddr()})
		waitUntil(t, 20*time.Second, func() bool {
			return peerCount(t, local[0]) >= 1 && peerCount(t, foreign[0]) >= 1
		})
		mined := mineUntil(t, local[0], 1)
		time.Sleep(3 * time.Second)
		other := getDiag(t, foreign[0])
		require.Equal(t, uint64(0), other.Height)
		require.NotEqual(t, mined.Tip, other.Tip)
		require.NotEqual(t, mined.Network, other.Network)
		require.NotEqual(t, mined.StateDigest, other.StateDigest)
		require.GreaterOrEqual(t, peerCount(t, local[0]), 1)
		record(t, "H", passResult(append(local, foreign...), []diag{mined, other}, "transport connected and the foreign network was not adopted"))
	})

	t.Run("I-shorter-heavier", func(t *testing.T) {
		// Isolated custom profile. Default devnet interval stays 2016.
		// Blocks are submitted through each node's acceptance path, then the
		// work-sync stream selects the shorter branch because its validated
		// cumulative work is greater.
		nodes := []*node{
			launchNode(t, bin, scriptHex(script), profileArgs(4, 2, 10*time.Second)),
			launchNode(t, bin, scriptHex(script), profileArgs(4, 2, 10*time.Second)),
		}
		defer stopAll(nodes)
		light := getDiag(t, nodes[0])
		heavy := getDiag(t, nodes[1])
		require.Equal(t, light.Network, heavy.Network)
		require.Equal(t, uint64(0), light.Height)
		genesis := rebuildGenesis(t, light.Network)
		require.Equal(t, light.Tip, hex.EncodeToString(genesis.CalculateHash()))
		cfg := consensus.DefaultConsensusConfig()
		cfg.DifficultyAdjustmentInterval = 2
		cfg.TargetBlockTime = 10 * time.Second
		cfg.DifficultyAdjustmentFactor = 4
		engine := consensus.NewConsensus(cfg, nil)
		lightTip := genesis
		when := genesis.Header.Timestamp
		for height := uint64(1); height <= 4; height++ {
			when = when.Add(40 * time.Second)
			lightTip = extendBlock(t, engine, lightTip, height, 1, when, fmt.Sprintf("light-%d", height))
			postRaw(t, nodes[0], "/v1/block", mustJSON(t, lightTip), http.StatusOK)
		}
		require.Equal(t, uint64(4), getDiag(t, nodes[0]).Height)
		require.Equal(t, "10", getDiag(t, nodes[0]).Work)
		heavy1 := extendBlock(t, engine, genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "heavy-1")
		postRaw(t, nodes[1], "/v1/block", mustJSON(t, heavy1), http.StatusOK)
		heavy2 := extendBlock(t, engine, heavy1, 2, 3, heavy1.Header.Timestamp.Add(time.Second), "heavy-2")
		postRaw(t, nodes[1], "/v1/block", mustJSON(t, heavy2), http.StatusOK)
		short := getDiag(t, nodes[1])
		require.Equal(t, uint64(2), short.Height)
		require.Equal(t, "12", short.Work)
		require.Greater(t, short.Work, getDiag(t, nodes[0]).Work)
		connectAll(t, nodes)
		waitSame(t, nodes, 45*time.Second)
		final := snapshot(t, nodes)
		require.Equal(t, short.Tip, final[0].Tip)
		require.Equal(t, uint64(2), final[0].Height)
		require.Equal(t, "12", final[0].Work)
		require.Equal(t, final[0].StateDigest, final[1].StateDigest)
		require.Equal(t, final[0].Outstanding, final[1].Outstanding)
		record(t, "I", passResult(nodes, final, "shorter heavier history adopted over the work-sync stream"))
	})

	t.Run("J-equal-work", func(t *testing.T) {
		// Posted blocks. The interval miner can append another block before
		// mining is disabled, and it repeats a block when the parent, second,
		// difficulty, and coinbase script all match.
		nodes := []*node{
			startNode(t, bin, scriptHex(script), 0),
			startNode(t, bin, scriptHex(bytes.Repeat([]byte{0x22}, 20)), 0),
		}
		defer stopAll(nodes)
		origin := getDiag(t, nodes[0])
		require.Equal(t, origin.Network, getDiag(t, nodes[1]).Network)
		genesis := rebuildGenesis(t, origin.Network)
		engine := consensus.NewConsensus(consensus.DefaultConsensusConfig(), nil)
		when := genesis.Header.Timestamp.Add(time.Second)
		leftBlock := extendBlock(t, engine, genesis, 1, 1, when, "equal-left")
		rightBlock := extendBlock(t, engine, genesis, 1, 1, when, "equal-right")
		postRaw(t, nodes[0], "/v1/block", mustJSON(t, leftBlock), http.StatusOK)
		postRaw(t, nodes[1], "/v1/block", mustJSON(t, rightBlock), http.StatusOK)
		left := getDiag(t, nodes[0])
		right := getDiag(t, nodes[1])
		require.Equal(t, uint64(1), left.Height)
		require.Equal(t, uint64(1), right.Height)
		require.Equal(t, "4", left.Work)
		require.Equal(t, "4", right.Work)
		require.Equal(t, hex.EncodeToString(leftBlock.CalculateHash()), left.Tip)
		require.Equal(t, hex.EncodeToString(rightBlock.CalculateHash()), right.Tip)
		connectAll(t, nodes)
		time.Sleep(4 * time.Second)
		require.Equal(t, left.Tip, getDiag(t, nodes[0]).Tip)
		require.Equal(t, right.Tip, getDiag(t, nodes[1]).Tip)
		require.Equal(t, "4", getDiag(t, nodes[0]).Work)
		require.GreaterOrEqual(t, peerCount(t, nodes[0]), 1)

		// A real peer sends blocks only when its work is strictly greater.
		// The pull client still applies frames, so a scripted peer delivers
		// the sibling. Equal work must keep the existing tip. A later
		// difficulty-1 child of that sibling has work 6 and is adopted.
		peer := newScriptPeer(t)
		postJSON(t, nodes[0], "/v1/connect", map[string]string{"addr": peer.addr})
		waitUntil(t, 20*time.Second, func() bool { return peerCount(t, nodes[0]) >= 2 })
		hits := peer.hits.Load()
		peer.set(blockFrames(left.Network, left.Work, rightBlock))
		waitUntil(t, 20*time.Second, func() bool { return peer.hits.Load() > hits })
		time.Sleep(time.Second)
		held := getDiag(t, nodes[0])
		require.Equal(t, left.Tip, held.Tip)
		require.Equal(t, "4", held.Work)
		require.Equal(t, left.StateDigest, held.StateDigest)
		child := extendBlock(t, engine, rightBlock, 2, 1, when.Add(time.Second), "equal-child")
		peer.set(blockFrames(left.Network, "6", child))
		childTip := hex.EncodeToString(child.CalculateHash())
		waitUntil(t, 20*time.Second, func() bool { return getDiag(t, nodes[0]).Tip == childTip })
		adopted := getDiag(t, nodes[0])
		require.Equal(t, uint64(2), adopted.Height)
		require.Equal(t, "6", adopted.Work)
		waitUntil(t, 30*time.Second, func() bool { return getDiag(t, nodes[1]).Tip == childTip })
		followed := getDiag(t, nodes[1])
		require.Equal(t, "6", followed.Work)
		require.Equal(t, adopted.StateDigest, followed.StateDigest)
		record(t, "J", passResult(nodes, []diag{adopted, followed}, "equal work kept the first tip; the heavier sibling child was then adopted by both nodes"))
	})
}

func startSet(t *testing.T, bin, script string, factor float64, n int) []*node {
	t.Helper()
	nodes := make([]*node, n)
	for i := 0; i < n; i++ {
		nodes[i] = startNode(t, bin, script, factor)
	}
	return nodes
}

func launchNode(t *testing.T, bin, script string, extra []string) *node {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "node.log")
	logFile, err := os.Create(logPath)
	require.NoError(t, err)
	n := &node{dir: dir, logPath: logPath, done: make(chan struct{})}
	args := []string{
		"--data-dir", dir,
		"--port", "0",
		"--control", "127.0.0.1:0",
		"--no-discovery",
		"--mine-interval", "200ms",
		"--coinbase-script-hex", script,
	}
	args = append(args, extra...)
	cmd := exec.Command(bin, args...)
	// The repository config enables public API listeners and a file logger.
	// A test node must not inherit that. Its working directory is its own data dir.
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	cmd.Stderr = logFile
	require.NoError(t, cmd.Start())
	n.cmd = cmd
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			fmt.Fprintln(logFile, line)
			n.note(line)
		}
		close(n.done)
	}()
	waitUntil(t, 30*time.Second, func() bool { return n.ready() })
	t.Cleanup(func() { stopNode(n) })
	return n
}

func startNode(t *testing.T, bin, script string, factor float64) *node {
	t.Helper()
	dir := t.TempDir()
	logPath := filepath.Join(dir, "node.log")
	logFile, err := os.Create(logPath)
	require.NoError(t, err)
	n := &node{dir: dir, logPath: logPath, done: make(chan struct{})}
	args := []string{
		"--data-dir", dir,
		"--port", "0",
		"--control", "127.0.0.1:0",
		"--no-discovery",
		"--mine-interval", "200ms",
		"--coinbase-script-hex", script,
	}
	args = append(args, profileArgs(factor, 0, 0)...)
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	cmd.Stderr = logFile
	require.NoError(t, cmd.Start())
	n.cmd = cmd
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			fmt.Fprintln(logFile, line)
			n.note(line)
		}
		close(n.done)
	}()
	waitUntil(t, 30*time.Second, func() bool {
		return n.ready()
	})
	t.Cleanup(func() { stopNode(n) })
	return n
}

func restartNode(t *testing.T, bin string, old *node, script string, factor float64) *node {
	t.Helper()
	dir := old.dir
	stopNode(old)
	// startNode uses t.TempDir(). Reuse the persisted directory explicitly.
	logPath := filepath.Join(dir, "restart.log")
	logFile, err := os.Create(logPath)
	require.NoError(t, err)
	n := &node{dir: dir, logPath: logPath, done: make(chan struct{})}
	args := []string{
		"--data-dir", dir,
		"--port", "0",
		"--control", "127.0.0.1:0",
		"--no-discovery",
		"--mine-interval", "200ms",
		"--coinbase-script-hex", script,
	}
	args = append(args, profileArgs(factor, 0, 0)...)
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	cmd.Stderr = logFile
	require.NoError(t, cmd.Start())
	n.cmd = cmd
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			fmt.Fprintln(logFile, line)
			n.note(line)
		}
		close(n.done)
	}()
	waitUntil(t, 30*time.Second, func() bool {
		return n.ready()
	})
	return n
}

func stopAll(nodes []*node) {
	for _, n := range nodes {
		stopNode(n)
	}
}

func stopNode(n *node) {
	if n == nil {
		return
	}
	n.mu.Lock()
	cmd := n.cmd
	n.cmd = nil
	done := n.done
	n.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	select {
	case <-done:
	case <-time.After(4 * time.Second):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
	}
}

func connectAll(t *testing.T, nodes []*node) {
	t.Helper()
	for i := 0; i < len(nodes); i++ {
		for j := i + 1; j < len(nodes); j++ {
			postJSON(t, nodes[i], "/v1/connect", map[string]string{"addr": nodes[j].peerAddr()})
		}
	}
	waitUntil(t, 20*time.Second, func() bool {
		for _, n := range nodes {
			if peerCount(t, n) < len(nodes)-1 {
				return false
			}
		}
		return true
	})
}

func disconnectAll(t *testing.T, nodes []*node) {
	t.Helper()
	for _, n := range nodes {
		postJSON(t, n, "/v1/disconnect", map[string]bool{"all": true})
	}
	waitUntil(t, 10*time.Second, func() bool {
		for _, n := range nodes {
			if peerCount(t, n) != 0 {
				return false
			}
		}
		return true
	})
}

func mineUntil(t *testing.T, n *node, height uint64) diag {
	t.Helper()
	postJSON(t, n, "/v1/mining", map[string]bool{"enabled": true})
	var current diag
	waitUntil(t, 60*time.Second, func() bool {
		current = getDiag(t, n)
		return current.Height >= height
	})
	postJSON(t, n, "/v1/mining", map[string]bool{"enabled": false})
	current = getDiag(t, n)
	require.GreaterOrEqual(t, current.Height, height)
	return current
}

func mineUntilConfirmed(t *testing.T, n *node, tx *block.Transaction, minHeight uint64) diag {
	t.Helper()
	want := hex.EncodeToString(tx.Hash)
	postJSON(t, n, "/v1/mining", map[string]bool{"enabled": true})
	var current diag
	waitUntil(t, 60*time.Second, func() bool {
		current = getDiag(t, n)
		if current.Height < minHeight {
			return false
		}
		for _, hash := range current.Mempool {
			if hash == want {
				return false
			}
		}
		return !hasUTXO(current, hex.EncodeToString(tx.Inputs[0].PrevTxHash), tx.Inputs[0].PrevTxIndex)
	})
	postJSON(t, n, "/v1/mining", map[string]bool{"enabled": false})
	return getDiag(t, n)
}

func waitSame(t *testing.T, nodes []*node, limit time.Duration) {
	t.Helper()
	var last []diag
	ok := false
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		last = snapshot(t, nodes)
		match := last[0].Height > 0 && last[0].StateDigest != ""
		for _, other := range last[1:] {
			if other.Tip != last[0].Tip || other.StateDigest != last[0].StateDigest || other.Work != last[0].Work || other.Network != last[0].Network || other.Outstanding != last[0].Outstanding {
				match = false
			}
		}
		if match {
			ok = true
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !ok {
		for i, state := range last {
			t.Logf("node %d height=%d tip=%s work=%s digest=%s outstanding=%d mempool=%v", i, state.Height, state.Tip, state.Work, state.StateDigest, state.Outstanding, state.Mempool)
		}
		for i, n := range nodes {
			t.Logf("node %d peers=%d", i, peerCount(t, n))
			raw, err := os.ReadFile(n.logPath)
			if err != nil {
				continue
			}
			dir := filepath.Join(os.TempDir(), "adreno-dist-last-failure")
			_ = os.MkdirAll(dir, 0755)
			_ = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.log", i)), raw, 0644)
		}
		t.Fatalf("nodes did not converge within %s", limit)
	}
}

func waitUntil(t *testing.T, limit time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatalf("condition not met within %s", limit)
}

func getDiag(t *testing.T, n *node) diag {
	t.Helper()
	var out diag
	status := getJSON(t, n, "/v1/diagnostic", &out)
	require.Equal(t, http.StatusOK, status)
	return out
}

func peerCount(t *testing.T, n *node) int {
	t.Helper()
	var out peerView
	status := getJSON(t, n, "/v1/peers", &out)
	require.Equal(t, http.StatusOK, status)
	return out.Count
}

func getJSON(t *testing.T, n *node, path string, dest interface{}) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://"+n.endpoint()+path, nil)
	require.NoError(t, err)
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(body, dest), string(body))
	return resp.StatusCode
}

func postJSON(t *testing.T, n *node, path string, body interface{}) {
	t.Helper()
	status := postRaw(t, n, path, mustJSON(t, body), 0)
	require.True(t, status >= 200 && status < 300, "POST %s status %d", path, status)
}

func postRaw(t *testing.T, n *node, path string, body []byte, want int) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, "http://"+n.endpoint()+path, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if want != 0 && resp.StatusCode != want {
		t.Fatalf("POST %s status %d body %s", path, resp.StatusCode, raw)
	}
	return resp.StatusCode
}

func snapshot(t *testing.T, nodes []*node) []diag {
	t.Helper()
	out := make([]diag, len(nodes))
	for i, n := range nodes {
		out[i] = getDiag(t, n)
	}
	return out
}

func passResult(nodes []*node, final []diag, detail string) map[string]interface{} {
	ids := make([]map[string]string, len(nodes))
	for i, n := range nodes {
		if n == nil {
			continue
		}
		peerAddr, network, control, logPath := n.peerAddr(), n.networkID(), n.endpoint(), n.logPath
		ids[i] = map[string]string{"peer": peerAddr, "network": network, "control": control, "log": logPath}
	}
	return map[string]interface{}{
		"status":  "PASS",
		"detail":  detail,
		"nodes":   ids,
		"final":   final,
		"process": len(nodes),
	}
}

func preserveLogs(t *testing.T, evidenceDir, experiment string, result map[string]interface{}) {
	t.Helper()
	nodes, ok := result["nodes"].([]map[string]string)
	if !ok {
		return
	}
	relativeDir := filepath.Join("logs", experiment)
	dir := filepath.Join(evidenceDir, relativeDir)
	require.NoError(t, os.MkdirAll(dir, 0700))
	for i, n := range nodes {
		if n == nil || n["log"] == "" {
			continue
		}
		raw, err := os.ReadFile(n["log"])
		require.NoError(t, err)
		name := fmt.Sprintf("%d.log", i)
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), raw, 0600))
		n["log"] = filepath.Join(relativeDir, name)
	}
}

func bindKeys(t *testing.T, keys *crypto_utils.CryptoTestUtils, n *node) {
	t.Helper()
	raw, err := hex.DecodeString(n.networkID())
	require.NoError(t, err)
	keys.SetNetworkID(raw)
}

func mustCoinbase(t *testing.T, state diag, script string) utxo {
	t.Helper()
	for _, output := range state.UTXOs {
		if output.Coinbase && output.Script == script && output.Value == consensus.DevNetInitialSubsidy {
			return output
		}
	}
	t.Fatalf("funded coinbase output not found")
	return utxo{}
}

func hasUTXO(state diag, txHash string, index uint32) bool {
	for _, output := range state.UTXOs {
		if output.TxHash == txHash && output.Index == index {
			return true
		}
	}
	return false
}

func signSpend(t *testing.T, keys *crypto_utils.CryptoTestUtils, alice *crypto_utils.TestKeyPair, coin utxo, script []byte, value, fee uint64) *block.Transaction {
	t.Helper()
	prev, err := hex.DecodeString(coin.TxHash)
	require.NoError(t, err)
	tx := keys.CreateSignedTransaction(
		[]*block.TxInput{{PrevTxHash: prev, PrevTxIndex: coin.Index, Sequence: 0xffffffff}},
		[]*block.TxOutput{{Value: value, ScriptPubKey: append([]byte(nil), script...)}},
		map[string]*crypto_utils.TestKeyPair{alice.Address: alice},
		fee,
	)
	tx.Hash = tx.CalculateHash()
	return tx
}

func overSubsidy(t *testing.T, parent diag) *block.Block {
	t.Helper()
	prev, err := hex.DecodeString(parent.Tip)
	require.NoError(t, err)
	tx := &block.Transaction{
		Version: 1, LockTime: parent.Height + 1,
		Outputs: []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy + 1, ScriptPubKey: []byte("over")}},
	}
	tx.Hash = tx.CalculateHash()
	b := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: prev, Timestamp: time.Now().Add(time.Second),
			Difficulty: 1, Height: parent.Height + 1,
		},
		Transactions: []*block.Transaction{tx},
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	require.NoError(t, consensus.NewConsensus(consensus.DefaultConsensusConfig(), nil).MineBlock(b, nil))
	return b
}

func rebuildGenesis(t *testing.T, networkHex string) *block.Block {
	t.Helper()
	prev, err := hex.DecodeString(networkHex)
	require.NoError(t, err)
	require.Len(t, prev, 32)
	tx := &block.Transaction{
		Version:  1,
		LockTime: 0,
		Outputs:  []*block.TxOutput{{Value: consensus.DevNetGenesisAllocation, ScriptPubKey: []byte("COINBASE_0")}},
	}
	tx.Hash = tx.CalculateHash()
	genesis := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: prev, Timestamp: time.Unix(1231006505, 0),
			Difficulty: 1, Nonce: 0, Height: 0,
		},
		Transactions: []*block.Transaction{tx},
	}
	genesis.Header.MerkleRoot = genesis.CalculateMerkleRoot()
	return genesis
}

func extendBlock(t *testing.T, engine *consensus.Consensus, parent *block.Block, height, difficulty uint64, when time.Time, script string) *block.Block {
	t.Helper()
	tx := &block.Transaction{
		Version:  1,
		LockTime: height,
		Outputs:  []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: []byte(script)}},
	}
	tx.Hash = tx.CalculateHash()
	child := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: parent.CalculateHash(), Timestamp: when,
			Difficulty: difficulty, Height: height,
		},
		Transactions: []*block.Transaction{tx},
	}
	child.Header.MerkleRoot = child.CalculateMerkleRoot()
	require.NoError(t, engine.MineBlock(child, nil))
	return child
}

func profileArgs(factor float64, interval uint64, target time.Duration) []string {
	if factor == 0 && interval == 0 && target == 0 {
		return nil
	}
	args := []string{"--network", "custom"}
	if factor != 0 {
		args = append(args, "--difficulty-factor", fmt.Sprintf("%g", factor))
	}
	if interval != 0 {
		args = append(args, "--retarget-interval", fmt.Sprintf("%d", interval))
	}
	if target != 0 {
		args = append(args, "--target-block-time", target.String())
	}
	return args
}

func containsHash(hashes []string, want string) bool {
	for _, hash := range hashes {
		if hash == want {
			return true
		}
	}
	return false
}

func scriptHex(script []byte) string { return hex.EncodeToString(script) }

func mustJSON(t *testing.T, v interface{}) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return raw
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatal("go.mod not found")
		}
		wd = parent
	}
}

func gitHead(root string) string {
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
