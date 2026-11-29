package dist_test

import (
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/stretchr/testify/require"
)

func startSlowSet(t *testing.T, bin, script string, n int) []*node {
	t.Helper()
	nodes := make([]*node, n)
	for i := 0; i < n; i++ {
		// Use a 600ms mine interval in the controlled experiment so 100ms
		// diagnostic polling stops mining cleanly at the exact target height.
		nodes[i] = launchNode(t, bin, script, []string{"--mine-interval", "600ms"})
	}
	return nodes
}

func mineToExactHeight(t *testing.T, n *node, target uint64) diag {
	t.Helper()
	cur := getDiag(t, n)
	if cur.Height >= target {
		return cur
	}
	postJSON(t, n, "/v1/mining", map[string]bool{"enabled": true})
	waitUntil(t, 60*time.Second, func() bool {
		cur = getDiag(t, n)
		return cur.Height >= target
	})
	postJSON(t, n, "/v1/mining", map[string]bool{"enabled": false})
	cur = getDiag(t, n)
	return cur
}

// TestGate3EqualWorkRecoveryBehavior deterministically reproduces the retained
// E-recover failure condition (height=3, work=8, identical outstanding,
// different tips) and distinguishes expected equal-work fork choice from
// strictly-heavier-work synchronization and spend recovery.
func TestGate3EqualWorkRecoveryBehavior(t *testing.T) {
	bin := os.Getenv("ADRENO_DIST_BIN")
	if bin == "" {
		root := moduleRoot(t)
		bin = filepath.Join(t.TempDir(), "adrenochain")
		build := exec.Command("go", "build", "-o", bin, "./cmd/gochain")
		build.Dir = root
		out, err := build.CombinedOutput()
		require.NoError(t, err, string(out))
	}

	keys := crypto_utils.NewCryptoTestUtils(t)
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)

	nodes := startSlowSet(t, bin, scriptHex(script), 2)
	defer stopAll(nodes)
	bindKeys(t, keys, nodes[0])
	connectAll(t, nodes)

	// Step 1: Common ancestor at height 1 (work 4).
	base := mineToExactHeight(t, nodes[0], 1)
	require.Equal(t, uint64(1), base.Height)
	require.Equal(t, "4", base.Work)
	waitSame(t, nodes, 30*time.Second)

	coin := mustCoinbase(t, getDiag(t, nodes[0]), scriptHex(script))
	disconnectAll(t, nodes)

	// Step 2: Node 0 confirms spend and reaches height 3 (work 8) — modelling
	// the +1 block overshoot before StopMining in E-recover.
	fee := uint64(1000)
	spend := signSpend(t, keys, alice, coin, script, consensus.DevNetInitialSubsidy-fee, fee)
	postRaw(t, nodes[0], "/v1/transaction", mustJSON(t, spend), 200)
	node0Confirmed := mineUntilConfirmed(t, nodes[0], spend, base.Height+1)
	if node0Confirmed.Height < base.Height+2 {
		node0Confirmed = mineToExactHeight(t, nodes[0], base.Height+2)
	}
	require.Equal(t, uint64(3), node0Confirmed.Height)
	require.Equal(t, "8", node0Confirmed.Work)
	require.False(t, hasUTXO(node0Confirmed, coin.TxHash, coin.Index))

	// Step 3: Node 1 mines base.Height+2 (height 3, work 8) without spend.
	node1Equal := mineToExactHeight(t, nodes[1], base.Height+2)
	require.Equal(t, uint64(3), node1Equal.Height)
	require.Equal(t, "8", node1Equal.Work)
	require.True(t, hasUTXO(node1Equal, coin.TxHash, coin.Index))
	require.Equal(t, node0Confirmed.Outstanding, node1Equal.Outstanding)
	require.NotEqual(t, node0Confirmed.Tip, node1Equal.Tip)

	// Step 4: Connect equal-work peers. Consensus requires strictly greater work
	// to reorganize, so both nodes must keep their incumbent canonical tips.
	connectAll(t, nodes)
	time.Sleep(4 * time.Second)
	eqSnap := snapshot(t, nodes)
	require.Equal(t, uint64(3), eqSnap[0].Height)
	require.Equal(t, uint64(3), eqSnap[1].Height)
	require.Equal(t, "8", eqSnap[0].Work)
	require.Equal(t, "8", eqSnap[1].Work)
	require.Equal(t, eqSnap[0].Outstanding, eqSnap[1].Outstanding)
	require.NotEqual(t, eqSnap[0].Tip, eqSnap[1].Tip)
	t.Logf("equal_work_divergence_reproduced: node0(h=%d work=%s out=%d tip=%s) node1(h=%d work=%s out=%d tip=%s)",
		eqSnap[0].Height, eqSnap[0].Work, eqSnap[0].Outstanding, eqSnap[0].Tip[:16],
		eqSnap[1].Height, eqSnap[1].Work, eqSnap[1].Outstanding, eqSnap[1].Tip[:16])

	// Step 5: Node 1 establishes a strictly heavier branch (height 4, work 10).
	// Node 0 must reorganize, restore coin, recover spend to mempool, and relay it.
	heavy := mineToExactHeight(t, nodes[1], 4)
	require.Equal(t, uint64(4), heavy.Height)
	require.Equal(t, "10", heavy.Work)
	waitSame(t, nodes, 45*time.Second)

	reorged := snapshot(t, nodes)
	require.Equal(t, heavy.Tip, reorged[0].Tip)
	require.Equal(t, reorged[0].StateDigest, reorged[1].StateDigest)
	require.True(t, hasUTXO(reorged[0], coin.TxHash, coin.Index))

	want := hex.EncodeToString(spend.Hash)
	waitUntil(t, 20*time.Second, func() bool {
		return containsHash(getDiag(t, nodes[0]).Mempool, want) && containsHash(getDiag(t, nodes[1]).Mempool, want)
	})

	settledTip := mineUntilConfirmed(t, nodes[1], spend, reorged[0].Height+1)
	waitSame(t, nodes, 45*time.Second)
	settled := snapshot(t, nodes)
	require.Equal(t, settledTip.Tip, settled[0].Tip)
	require.Equal(t, settled[0].StateDigest, settled[1].StateDigest)
	require.True(t, hasUTXO(settled[0], want, 0))
	require.True(t, hasUTXO(settled[1], want, 0))
	t.Logf("heavier_branch_recovery_converged: height=%d work=%s tip=%s", settled[0].Height, settled[0].Work, settled[0].Tip[:16])
}
