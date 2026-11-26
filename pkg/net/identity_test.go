package net

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/stretchr/testify/require"
)

func TestPeerIdentityPersistsAndCopyIsTheSameIdentity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p2p.key")
	first := startIdentityNode(t, path, nil)
	id := first.GetHost().ID()
	require.NoError(t, first.Close())

	second := startIdentityNode(t, path, nil)
	require.Equal(t, id, second.GetHost().ID())
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	other := startIdentityNode(t, filepath.Join(t.TempDir(), "p2p.key"), nil)
	require.NotEqual(t, id, other.GetHost().ID())

	copied := filepath.Join(t.TempDir(), "copied.key")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(copied, raw, 0o600))
	duplicate := startIdentityNode(t, copied, nil)
	require.Equal(t, id, duplicate.GetHost().ID(), "copying the key file copies the peer identity")

	require.NoError(t, second.Close())
	require.NoError(t, other.Close())
	require.NoError(t, duplicate.Close())
}

func TestCorruptPeerIdentityIsNotRegenerated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p2p.key")
	require.NoError(t, os.WriteFile(path, []byte("not-a-key"), 0o600))
	cfg := quietNetConfig(nil)
	cfg.IdentityPath = path
	_, err := NewNetwork(cfg, &chain.Chain{}, mempool.NewMempool(mempool.TestMempoolConfig()))
	require.Error(t, err)
	raw, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	require.Equal(t, "not-a-key", string(raw))
}

func TestBootstrapPauseStopsRetries(t *testing.T) {
	_, pub, err := crypto.GenerateKeyPair(crypto.Ed25519, 256)
	require.NoError(t, err)
	id, err := peer.IDFromPublicKey(pub)
	require.NoError(t, err)
	addr := fmt.Sprintf("/ip4/127.0.0.1/tcp/1/p2p/%s", id)
	node := startIdentityNode(t, "", []string{addr, addr, "not-a-multiaddr"})
	defer node.Close()

	deadline := time.Now().Add(2 * time.Second)
	for node.BootstrapDials() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	require.Greater(t, node.BootstrapDials(), uint64(0))

	node.DisconnectAll()
	require.True(t, node.BootstrapPaused())
	time.Sleep(80 * time.Millisecond)
	stalled := node.BootstrapDials()
	time.Sleep(250 * time.Millisecond)
	require.Equal(t, stalled, node.BootstrapDials(), "a paused bootstrap must not redial")

	node.ResumeBootstrap()
	require.False(t, node.BootstrapPaused())
	deadline = time.Now().Add(2 * time.Second)
	for node.BootstrapDials() == stalled && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	require.Greater(t, node.BootstrapDials(), stalled)
}

func startIdentityNode(t *testing.T, path string, peers []string) *Network {
	t.Helper()
	cfg := quietNetConfig(peers)
	cfg.IdentityPath = path
	node, err := NewNetwork(cfg, &chain.Chain{}, mempool.NewMempool(mempool.TestMempoolConfig()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = node.Close() })
	return node
}

func quietNetConfig(peers []string) *NetworkConfig {
	cfg := DefaultNetworkConfig()
	cfg.EnableMDNS = false
	cfg.DisableDiscovery = true
	cfg.ListenPort = 0
	cfg.BootstrapPeers = peers
	cfg.BootstrapInitialBackoff = 40 * time.Millisecond
	cfg.BootstrapMaxBackoff = 80 * time.Millisecond
	cfg.BootstrapDialTimeout = 30 * time.Millisecond
	return cfg
}
