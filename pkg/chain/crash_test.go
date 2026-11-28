package chain

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestProcessCrashAtPersistenceBoundaries(t *testing.T) {
	if os.Getenv("ADRENOCHAIN_CRASH_CHILD") == "1" {
		if err := crashChild(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	stages := []struct {
		stage     string
		committed bool
	}{
		{CommitBeforeStore, false},
		{CommitAfterStore, false},
		{CommitBeforePublish, true},
		{CommitAfterPublish, true},
	}
	for _, tc := range stages {
		t.Run(tc.stage, func(t *testing.T) {
			dir := t.TempDir()
			cfg := testConsensusConfig()
			store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
			require.NoError(t, err)
			node := newTestChain(t, cfg, store)
			preTip := append([]byte(nil), node.GetTipHash()...)
			preDigest := mustDigest(t, node)
			preTotal := mustTotal(t, node)
			genesis := node.GetGenesisBlock()
			next := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "crash-block")
			require.NoError(t, store.Close())

			cmd := exec.Command(os.Args[0], "-test.run", "^TestProcessCrashAtPersistenceBoundaries$", "-test.v")
			cmd.Env = append(os.Environ(),
				"ADRENOCHAIN_CRASH_CHILD=1",
				"ADRENOCHAIN_CRASH_DIR="+dir,
				"ADRENOCHAIN_CRASH_AT="+tc.stage,
			)
			out, err := cmd.CombinedOutput()
			requireSIGKILL(t, err, out)
			restartedStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
			require.NoError(t, err)
			t.Cleanup(func() { restartedStore.Close() })
			restarted, err := NewChain(DefaultChainConfig(), cfg, restartedStore)
			require.NoError(t, err)
			if tc.committed {
				require.Equal(t, next.CalculateHash(), restarted.GetTipHash())
				require.Equal(t, uint64(1), restarted.GetHeight())
				require.Equal(t, preTotal+consensusSubsidy(), mustTotal(t, restarted))
				require.NotEqual(t, preDigest, mustDigest(t, restarted))
				require.NotNil(t, restarted.UTXOSet.GetUTXO(next.Transactions[0].Hash, 0))
			} else {
				require.Equal(t, preTip, restarted.GetTipHash())
				require.Equal(t, uint64(0), restarted.GetHeight())
				require.Equal(t, preDigest, mustDigest(t, restarted))
				require.Equal(t, preTotal, mustTotal(t, restarted))
				require.Nil(t, restarted.UTXOSet.GetUTXO(next.Transactions[0].Hash, 0))
			}
			if tc.stage == CommitAfterStore {
				require.NotNil(t, restarted.GetBlock(next.CalculateHash()))
				require.NotEqual(t, restarted.GetTipHash(), next.CalculateHash())
			}
			if tc.stage == CommitBeforeStore {
				require.Nil(t, restarted.GetBlock(next.CalculateHash()))
			}
		})
	}
}

func requireSIGKILL(t *testing.T, err error, out []byte) {
	t.Helper()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit, "child output:\n%s", out)
	status, ok := exit.Sys().(syscall.WaitStatus)
	require.True(t, ok)
	require.Equal(t, syscall.SIGKILL, status.Signal(), "child output:\n%s", out)
}

func killSelf() error {
	proc, err := os.FindProcess(os.Getpid())
	if err != nil {
		return err
	}
	_ = proc.Signal(syscall.SIGKILL)
	time.Sleep(2 * time.Second)
	return fmt.Errorf("process did not terminate")
}

func crashChild() error {
	dir := os.Getenv("ADRENOCHAIN_CRASH_DIR")
	stage := os.Getenv("ADRENOCHAIN_CRASH_AT")
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	if err != nil {
		return err
	}
	node, err := NewChain(DefaultChainConfig(), testConsensusConfig(), store)
	if err != nil {
		return err
	}
	node.SetCommitProbe(stage, killSelf)
	genesis := node.GetGenesisBlock()
	next := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "crash-block")
	return node.AddBlock(next)
}

func TestProcessCrashDuringStartupReplay(t *testing.T) {
	if os.Getenv("ADRENOCHAIN_CRASH_CHILD") == "startup" {
		if err := startupCrashChild(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	dir := t.TempDir()
	cfg := testConsensusConfig()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	next := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "startup-block")
	require.NoError(t, node.AddBlock(next))
	tip := append([]byte(nil), node.GetTipHash()...)
	digest := mustDigest(t, node)
	total := mustTotal(t, node)
	require.NoError(t, store.Close())
	for _, stage := range []string{CommitStartupHistory, CommitStartup, CommitStartupBranches, CommitStartupIntegrity} {
		t.Run(stage, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run", "^TestProcessCrashDuringStartupReplay$", "-test.v")
			cmd.Env = append(os.Environ(),
				"ADRENOCHAIN_CRASH_CHILD=startup",
				"ADRENOCHAIN_CRASH_DIR="+dir,
				"ADRENOCHAIN_CRASH_AT="+stage,
			)
			out, err := cmd.CombinedOutput()
			requireSIGKILL(t, err, out)
			restartedStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
			require.NoError(t, err)
			t.Cleanup(func() { restartedStore.Close() })
			restarted, err := NewChain(DefaultChainConfig(), cfg, restartedStore)
			require.NoError(t, err)
			require.Equal(t, tip, restarted.GetTipHash())
			require.Equal(t, uint64(1), restarted.GetHeight())
			require.Equal(t, digest, mustDigest(t, restarted))
			require.Equal(t, total, mustTotal(t, restarted))
			require.NotNil(t, restarted.UTXOSet.GetUTXO(next.Transactions[0].Hash, 0))
		})
	}
}

func startupCrashChild() error {
	InstallPendingCommitProbe(os.Getenv("ADRENOCHAIN_CRASH_AT"), killSelf)
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: os.Getenv("ADRENOCHAIN_CRASH_DIR")})
	if err != nil {
		return err
	}
	_, err = NewChain(DefaultChainConfig(), testConsensusConfig(), store)
	return err
}

func TestProcessCrashDuringReorganization(t *testing.T) {
	if os.Getenv("ADRENOCHAIN_CRASH_CHILD") == "reorg" {
		if err := reorgCrashChild(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	stages := []struct {
		stage     string
		committed bool
	}{
		{CommitBeforeStore, false},
		{CommitAfterStore, false},
		{CommitBeforePublish, true},
		{CommitAfterPublish, true},
	}
	for _, tc := range stages {
		t.Run(tc.stage, func(t *testing.T) {
			dir := t.TempDir()
			cfg := testConsensusConfig()
			store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
			require.NoError(t, err)
			node := newTestChain(t, cfg, store)
			genesis := node.GetGenesisBlock()
			light := genesis
			when := genesis.Header.Timestamp
			for height := uint64(1); height <= 4; height++ {
				when = when.Add(40 * time.Second)
				light = minedBlock(light, height, 1, when, "reorg-light")
				require.NoError(t, node.AddBlock(light))
			}
			heavy1 := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "reorg-heavy-1")
			heavy2 := minedBlock(heavy1, 2, 3, heavy1.Header.Timestamp.Add(time.Second), "reorg-heavy-2")
			lightTip := append([]byte(nil), node.GetTipHash()...)
			lightDigest := mustDigest(t, node)
			lightTotal := mustTotal(t, node)
			require.NoError(t, store.Close())
			cmd := exec.Command(os.Args[0], "-test.run", "^TestProcessCrashDuringReorganization$", "-test.v")
			cmd.Env = append(os.Environ(),
				"ADRENOCHAIN_CRASH_CHILD=reorg",
				"ADRENOCHAIN_CRASH_DIR="+dir,
				"ADRENOCHAIN_CRASH_AT="+tc.stage,
			)
			out, err := cmd.CombinedOutput()
			requireSIGKILL(t, err, out)
			restartedStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
			require.NoError(t, err)
			t.Cleanup(func() { restartedStore.Close() })
			restarted, err := NewChain(DefaultChainConfig(), cfg, restartedStore)
			require.NoError(t, err)
			if tc.committed {
				require.Equal(t, heavy2.CalculateHash(), restarted.GetTipHash())
				require.Equal(t, uint64(2), restarted.GetHeight())
				require.Equal(t, int64(12), restarted.ChainWork(restarted.GetTipHash()).Int64())
				require.Equal(t, consensusSubsidy()*2+5, mustTotal(t, restarted))
			} else {
				require.Equal(t, lightTip, restarted.GetTipHash())
				require.Equal(t, uint64(4), restarted.GetHeight())
				require.Equal(t, lightDigest, mustDigest(t, restarted))
				require.Equal(t, lightTotal, mustTotal(t, restarted))
				require.Nil(t, restarted.UTXOSet.GetUTXO(heavy2.Transactions[0].Hash, 0))
			}
			if tc.stage == CommitAfterStore {
				require.NotNil(t, restarted.GetBlock(heavy2.CalculateHash()))
				require.NotEqual(t, restarted.GetTipHash(), heavy2.CalculateHash())
			}
			if tc.stage == CommitBeforeStore {
				require.Nil(t, restarted.GetBlock(heavy2.CalculateHash()))
			}
		})
	}
}

func reorgCrashChild() error {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: os.Getenv("ADRENOCHAIN_CRASH_DIR")})
	if err != nil {
		return err
	}
	node, err := NewChain(DefaultChainConfig(), testConsensusConfig(), store)
	if err != nil {
		return err
	}
	node.SetCommitProbe(os.Getenv("ADRENOCHAIN_CRASH_AT"), killSelf)
	genesis := node.GetGenesisBlock()
	heavy1 := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "reorg-heavy-1")
	if err := node.AddBlock(heavy1); err != nil {
		return err
	}
	heavy2 := minedBlock(heavy1, 2, 3, heavy1.Header.Timestamp.Add(time.Second), "reorg-heavy-2")
	return node.AddBlock(heavy2)
}

func consensusSubsidy() uint64 { return 1_000_000 }
