package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPendingLeftoverCountsAndCacheDoesNotRescan(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".pending-crash"), []byte("leftover-bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := NewStorage(&StorageConfig{DataDir: dir, MaxDataBytes: 20})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	opened := store.AccountScans()
	if opened != 1 {
		t.Fatalf("open scans %d", opened)
	}
	err = store.writeJSONAtomic("chainstate", map[string]int{"n": 1})
	if err == nil {
		t.Fatal("crash leftover was not counted against the quota")
	}
	if store.AccountScans() != opened {
		t.Fatalf("quota check rescanned: %d to %d", opened, store.AccountScans())
	}

	wide, err := NewStorage(&StorageConfig{DataDir: t.TempDir(), MaxDataBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	defer wide.Close()
	before := wide.AccountScans()
	if err := wide.writeJSONAtomic("chainstate", map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	if err := wide.writeJSONAtomic("chainstate", map[string]int{"n": 2}); err != nil {
		t.Fatal(err)
	}
	if wide.AccountScans() != before {
		t.Fatalf("cached writes rescanned: %d to %d", before, wide.AccountScans())
	}
}

func TestSSDAccountCacheVersusRescan(t *testing.T) {
	if os.Getenv("ADRENO_SSD_BENCH") != "1" {
		t.Skip("set ADRENO_SSD_BENCH=1 to write the project-SSD sample")
	}
	dir := t.TempDir()
	store, err := NewStorage(&StorageConfig{DataDir: dir, MaxDataBytes: 1 << 30})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const n = 32
	payload := map[string]string{"k": "0123456789abcdef"}
	start := time.Now()
	for i := 0; i < n; i++ {
		if err := store.writeJSONAtomic("f-"+itoa(i), payload); err != nil {
			t.Fatal(err)
		}
	}
	cached := time.Since(start)
	cachedScans := store.AccountScans()
	start = time.Now()
	for i := 0; i < n; i++ {
		store.invalidateAccount()
		if err := store.writeJSONAtomic("r-"+itoa(i), payload); err != nil {
			t.Fatal(err)
		}
	}
	rescanned := time.Since(start)
	t.Logf("filesystem=%s writes_per_phase=%d cached_scans=%d rescan_total=%d cached=%s forced_rescan=%s", dir, n, cachedScans, store.AccountScans(), cached, rescanned)
	if cachedScans != 1 {
		t.Fatalf("cached phase scans %d", cachedScans)
	}
	if store.AccountScans() < n {
		t.Fatalf("rescan phase scans %d", store.AccountScans())
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func TestSecondOpenerIsRejected(t *testing.T) {
	dir := t.TempDir()
	first, err := NewStorage(&StorageConfig{DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if _, err := NewStorage(&StorageConfig{DataDir: dir}); err != ErrStorageBusy {
		t.Fatalf("second opener: %v", err)
	}
}

func TestCachedAccountingTracksReplacementAndDeletion(t *testing.T) {
	dir := t.TempDir()
	s, err := NewStorage(&StorageConfig{DataDir: dir, MaxDataBytes: 20})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	key := []byte("wallet")
	if err := s.Write(key, make([]byte, 19)); err != nil {
		t.Fatal(err)
	}
	if err := s.Write(key, make([]byte, 2)); err != nil {
		t.Fatal(err)
	}
	if err := s.Write([]byte("extra"), make([]byte, 19)); !errors.Is(err, ErrOperationalCapacity) {
		t.Fatalf("quota rejection: %v", err)
	}
	if err := s.Delete(key); err != nil {
		t.Fatal(err)
	}
	if err := s.Write([]byte("extra"), make([]byte, 19)); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var total int64
	for _, entry := range entries {
		if entry.Name() == ".storage-owner" {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		total += info.Size()
	}
	if total != 19 || s.accountTotal != total || s.AccountScans() != 1 {
		t.Fatalf("filesystem=%d cache=%d scans=%d", total, s.accountTotal, s.AccountScans())
	}
}
