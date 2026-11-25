package miner

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

// TestStopMiningJoinsWorkerBeforeStorageCleanup fails if a mining worker
// keeps writing after StopMining returns. The earlier TempDir failure was
// "directory not empty" during cleanup, which a joined worker must not cause.
func TestStopMiningJoinsWorkerBeforeStorageCleanup(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	chainInstance, err := chain.NewChain(chain.DefaultChainConfig(), consensus.DefaultConsensusConfig(), store)
	require.NoError(t, err)
	cfg := DefaultMinerConfig()
	cfg.BlockTime = time.Millisecond
	worker := NewMiner(chainInstance, mempool.NewMempool(mempool.TestMempoolConfig()), cfg, consensus.DefaultConsensusConfig())
	require.NoError(t, worker.StartMining())
	time.Sleep(30 * time.Millisecond)
	worker.StopMining()
	require.False(t, worker.IsMining())
	worker.StopMining()
	require.NoError(t, worker.Close())
	require.NoError(t, store.Close())
	require.NoError(t, os.RemoveAll(dir))
}

func TestRepeatedStartAndStopJoins(t *testing.T) {
	worker, store := miningWorker(t)
	for i := 0; i < 8; i++ {
		require.NoError(t, worker.StartMining())
		worker.StopMining()
		require.False(t, worker.IsMining())
	}
	worker.StopMining()
	require.NoError(t, worker.Close())
	require.NoError(t, store.Close())
}

func TestConcurrentStopMiningJoins(t *testing.T) {
	worker, store := miningWorker(t)
	require.NoError(t, worker.StartMining())
	var group sync.WaitGroup
	for i := 0; i < 4; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			worker.StopMining()
		}()
	}
	group.Wait()
	require.False(t, worker.IsMining())
	require.NoError(t, worker.Close())
	require.NoError(t, store.Close())
}

func miningWorker(t *testing.T) (*Miner, *storage.Storage) {
	t.Helper()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	chainInstance, err := chain.NewChain(chain.DefaultChainConfig(), consensus.DefaultConsensusConfig(), store)
	require.NoError(t, err)
	cfg := DefaultMinerConfig()
	cfg.BlockTime = time.Millisecond
	return NewMiner(chainInstance, mempool.NewMempool(mempool.TestMempoolConfig()), cfg, consensus.DefaultConsensusConfig()), store
}
