package main

import (
	"fmt"
	"testing"

	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/health"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestLocalHealthStartupIsolationCapacityAndRecovery(t *testing.T) {
	s, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer s.Close()
	node, err := chain.NewChain(chain.DefaultChainConfig(), consensus.DefaultConsensusConfig(), s)
	require.NoError(t, err)
	check, err := health.NewChainHealthChecker(node).Check()
	require.NoError(t, err)
	require.Equal(t, health.StatusHealthy, check.Status, "historic genesis alone is not degradation")
	ctl := &controller{chain: node}
	state := ctl.operationalHealth(0, 0)
	require.Equal(t, "live", state["liveness"])
	require.Equal(t, "genesis_only", state["synchronization"])
	require.Equal(t, "isolated", state["readiness"])
	require.Equal(t, "unknown", state["global_readiness"])
	state = ctl.operationalHealth(5, 2)
	require.Equal(t, "unknown", state["synchronization"])
	require.Equal(t, "connected_local", state["readiness"])
	s.SetCapacity(1, 0)
	state = ctl.operationalHealth(0, 1)
	require.Equal(t, "resource_limited", state["readiness"])
	s.SetCapacity(0, 0)
	state = ctl.operationalHealth(0, 1)
	require.Equal(t, "available", state["resource_limits"])
	require.Equal(t, "connected_local", state["readiness"])
	require.Equal(t, "live", state["liveness"])
	require.Equal(t, false, state["publication_reopen_required"])

	node.SetPublicationErrorForTest(fmt.Errorf("canonical marker requires reopen"))
	state = ctl.operationalHealth(5, 2)
	require.Equal(t, "degraded", state["liveness"])
	require.Equal(t, "reopen_required", state["storage_integrity"])
	require.Equal(t, "reopen_required", state["readiness"])
	require.Equal(t, true, state["publication_reopen_required"])
	require.Equal(t, "unknown", state["synchronization"])
	degraded, err := health.NewChainHealthChecker(node).Check()
	require.NoError(t, err)
	require.Equal(t, health.StatusDegraded, degraded.Status)
	require.Equal(t, true, degraded.Details["publication_reopen_required"])
	node.SetPublicationErrorForTest(nil)
	state = ctl.operationalHealth(5, 2)
	require.Equal(t, "live", state["liveness"])
	require.Equal(t, "startup_replay_verified", state["storage_integrity"])
}
