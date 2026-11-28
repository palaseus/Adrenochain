package sync

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCursorReplacementProcessCrash(t *testing.T) {
	const pathEnv = "ADRENO_TEST_CURSOR_PATH"
	const stageEnv = "ADRENO_TEST_CURSOR_STAGE"
	history := chainHistoryFixture(4)
	old := BlockPoint{Height: 1, Hash: history.hashAt[1]}
	next := BlockPoint{Height: 2, Hash: history.hashAt[2]}
	if path := os.Getenv(pathEnv); path != "" {
		raw, err := json.Marshal(storedCursor{
			Version: 1, Network: hex.EncodeToString(history.network[:]), Hash: hex.EncodeToString(next.Hash[:]), Height: next.Height,
		})
		require.NoError(t, err)
		crash := func() error { return syscall.Kill(os.Getpid(), syscall.SIGKILL) }
		stage := os.Getenv(stageEnv)
		err = replaceCursor(path, func(file *os.File) error {
			if stage == "partial-write" {
				if _, err := file.Write(raw[:len(raw)/2]); err != nil {
					return err
				}
				if err := file.Sync(); err != nil {
					return err
				}
				return crash()
			}
			_, err := file.Write(raw)
			return err
		}, func(from, to string) error {
			switch stage {
			case "before-rename":
				return crash()
			case "after-rename":
				if err := os.Rename(from, to); err != nil {
					return err
				}
				return crash()
			}
			t.Fatalf("unknown stage %q", stage)
			return nil
		})
		t.Fatalf("child returned from replacement: %v", err)
	}
	for _, tc := range []struct {
		stage    string
		want     BlockPoint
		leftover bool
	}{
		{"partial-write", old, true},
		{"before-rename", old, true},
		{"after-rename", next, false},
	} {
		t.Run(tc.stage, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "sync-progress-v2.json")
			require.NoError(t, rememberCursor(history, path, old))
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run", "^TestCursorReplacementProcessCrash$")
			cmd.Env = append(os.Environ(), pathEnv+"="+path, stageEnv+"="+tc.stage)
			out, err := cmd.CombinedOutput()
			require.NoError(t, ctx.Err())
			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit, "%s", out)
			status, ok := exit.Sys().(syscall.WaitStatus)
			require.True(t, ok)
			require.Equal(t, syscall.SIGKILL, status.Signal(), "%s", out)
			point, err := cursorFromHistory(history, path)
			require.NoError(t, err)
			require.Equal(t, &tc.want, point)
			leftovers, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".sync-progress-*"))
			require.NoError(t, err)
			if tc.leftover {
				require.Len(t, leftovers, 1)
				raw, err := os.ReadFile(leftovers[0])
				require.NoError(t, err)
				require.Equal(t, tc.stage == "before-rename", json.Valid(raw))
			} else {
				require.Empty(t, leftovers)
			}
			require.NoError(t, rememberCursor(history, path, next))
		})
	}
}

func TestCursorCannotSkipUnverifiedHistory(t *testing.T) {
	history := chainHistoryFixture(4)
	known := history.hashAt[2]
	path := filepath.Join(t.TempDir(), "sync-progress-v2.json")
	cursor := storedCursor{
		Version: 1, Network: hex.EncodeToString(history.network[:]), Hash: hex.EncodeToString(known[:]), Height: 100,
	}
	require.NoError(t, storeCursor(path, cursor))
	point, err := cursorFromHistory(history, path)
	require.NoError(t, err)
	require.Equal(t, &BlockPoint{Height: 2, Hash: history.hashAt[2]}, point)
	cursor.Hash = hex.EncodeToString(make([]byte, 32))
	require.NoError(t, storeCursor(path, cursor))
	point, err = cursorFromHistory(history, path)
	require.NoError(t, err)
	require.Nil(t, point)
	locators, err := buildLocators(history, point, 65)
	require.NoError(t, err)
	require.Equal(t, history.hashAt[history.height], locators[0].Hash)
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	point, err = cursorFromHistory(history, path)
	require.Error(t, err)
	require.Nil(t, point)
}
