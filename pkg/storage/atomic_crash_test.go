package storage

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAtomicMarkerCrashDuringTempWrite(t *testing.T) {
	const childDir = "ADRENO_TEST_MARKER_CRASH_DIR"
	const partial = `{"best_block_hash":`
	if dir := os.Getenv(childDir); dir != "" {
		store, err := NewStorage(&StorageConfig{DataDir: dir})
		require.NoError(t, err)
		err = store.writeAtomic("chainstate", func(file *os.File) error {
			if _, err := file.WriteString(partial); err != nil {
				return err
			}
			if err := file.Sync(); err != nil {
				return err
			}
			return syscall.Kill(os.Getpid(), syscall.SIGKILL)
		})
		t.Fatalf("marker writer returned: %v", err)
	}

	dir := t.TempDir()
	store, err := NewStorage(&StorageConfig{DataDir: dir})
	require.NoError(t, err)
	before := &ChainState{BestBlockHash: bytes.Repeat([]byte{1}, 32), Height: 9}
	require.NoError(t, store.StoreChainState(before))
	require.NoError(t, store.Close())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run", "^TestAtomicMarkerCrashDuringTempWrite$")
	cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%s", childDir, dir))
	out, err := cmd.CombinedOutput()
	require.NoError(t, ctx.Err())
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit, "%s", out)
	status, ok := exit.Sys().(syscall.WaitStatus)
	require.True(t, ok)
	require.Equal(t, syscall.SIGKILL, status.Signal(), "%s", out)

	leftovers, err := filepath.Glob(filepath.Join(dir, ".pending-*"))
	require.NoError(t, err)
	require.Len(t, leftovers, 1)
	raw, err := os.ReadFile(leftovers[0])
	require.NoError(t, err)
	require.Equal(t, partial, string(raw))

	reopened, err := NewStorage(&StorageConfig{DataDir: dir})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reopened.Close()) })
	marker, err := reopened.GetChainState()
	require.NoError(t, err)
	require.Equal(t, before, marker)
	after := &ChainState{BestBlockHash: bytes.Repeat([]byte{2}, 32), Height: 10}
	require.NoError(t, reopened.StoreChainState(after))
	marker, err = reopened.GetChainState()
	require.NoError(t, err)
	require.Equal(t, after, marker)
}
