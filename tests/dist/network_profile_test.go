package dist_test

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNetworkProfile(t *testing.T) {
	root := moduleRoot(t)
	bin := filepath.Join(t.TempDir(), "adrenochain")
	build := exec.Command("go", "build", "-o", bin, "./cmd/gochain")
	build.Dir = root
	out, err := build.CombinedOutput()
	require.NoError(t, err, string(out))

	script := "00112233445566778899aabbccddeeff00112233"
	mainnet := exec.Command(bin, "--network", "mainnet", "--data-dir", t.TempDir(), "--port", "0", "--no-discovery")
	mainOut, err := mainnet.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(mainOut), "not configured")

	override := exec.Command(bin, "--network", "devnet", "--difficulty-factor", "4", "--data-dir", t.TempDir(), "--port", "0", "--no-discovery")
	overrideOut, err := override.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(overrideOut), "devnet rejects")

	node := startNode(t, bin, script, 0)
	mined := mineUntil(t, node, 1)
	restarted := restartNode(t, bin, node, script, 0)
	defer stopNode(restarted)
	require.Equal(t, mined.Tip, getDiag(t, restarted).Tip)
	require.Equal(t, mined.StateDigest, getDiag(t, restarted).StateDigest)
	dir := restarted.dir
	stopNode(restarted)

	foreign := exec.Command(bin, "--network", "custom", "--difficulty-factor", "4", "--data-dir", dir, "--port", "0", "--no-discovery")
	foreignOut, err := foreign.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(foreignOut), "refusing to open it as custom")
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	reopened := startInDir(t, bin, dir, script)
	defer stopNode(reopened)
	require.Equal(t, mined.Tip, getDiag(t, reopened).Tip)
	require.Equal(t, mined.Network, getDiag(t, reopened).Network)
}

func startInDir(t *testing.T, bin, dir, script string) *node {
	t.Helper()
	logPath := filepath.Join(dir, "reopen.log")
	logFile, err := os.Create(logPath)
	require.NoError(t, err)
	n := &node{dir: dir, logPath: logPath, done: make(chan struct{})}
	cmd := exec.Command(bin,
		"--data-dir", dir,
		"--port", "0",
		"--control", "127.0.0.1:0",
		"--no-discovery",
		"--mine-interval", "200ms",
		"--coinbase-script-hex", script,
	)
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
	return n
}
