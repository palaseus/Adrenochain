package main

import (
	"encoding/json"
	"flag"
	"os"
	"runtime"
	"runtime/pprof"
	"syscall"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
)

type measuredStore struct {
	*storage.Storage
	Reads                               int
	BodyTime, MarkerTime, InventoryTime time.Duration
}

func (s *measuredStore) GetBlock(hash []byte) (*block.Block, error) {
	t := time.Now()
	defer func() { s.Reads++; s.BodyTime += time.Since(t) }()
	return s.Storage.GetBlock(hash)
}
func (s *measuredStore) ListBlocks() ([]*block.Block, error) {
	t := time.Now()
	defer func() { s.InventoryTime += time.Since(t) }()
	return s.Storage.ListBlocks()
}
func (s *measuredStore) GetChainState() (*storage.ChainState, error) {
	t := time.Now()
	defer func() { s.MarkerTime += time.Since(t) }()
	return s.Storage.GetChainState()
}
func main() {
	dir := flag.String("dir", "", "disposable copied sender store")
	profile := flag.String("cpu", "", "new CPU profile path")
	flag.Parse()
	if *dir == "" {
		panic("directory required")
	}
	if *profile != "" {
		f, err := os.OpenFile(*profile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			panic(err)
		}
		defer pprof.StopCPUProfile()
	}
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 100000
	cfg.TargetBlockTime = 10 * time.Second
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	t := time.Now()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: *dir})
	if err != nil {
		panic(err)
	}
	defer store.Close()
	open := time.Since(t)
	s := &measuredStore{Storage: store}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	var cpuBefore, cpuAfter syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &cpuBefore)
	t = time.Now()
	node, err := chain.NewChain(chain.DefaultChainConfig(), cfg, s)
	if err != nil {
		panic(err)
	}
	elapsed := time.Since(t)
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &cpuAfter)
	runtime.ReadMemStats(&after)
	snapshot, digest, err := node.DiagnosticView()
	if err != nil {
		panic(err)
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"height": snapshot.Height, "tip": node.GetTipHash(), "digest": digest, "work": snapshot.Work.String(), "outstanding": snapshot.Outstanding,
		"open_ns": open.Nanoseconds(), "new_chain_ns": elapsed.Nanoseconds(), "marker_ns": s.MarkerTime.Nanoseconds(), "body_ns": s.BodyTime.Nanoseconds(), "body_reads": s.Reads,
		"inventory_ns": s.InventoryTime.Nanoseconds(), "unattributed_replay_ns": (elapsed - s.MarkerTime - s.BodyTime - s.InventoryTime).Nanoseconds(),
		"allocated_bytes": after.TotalAlloc - before.TotalAlloc, "mallocs": after.Mallocs - before.Mallocs, "max_rss_kib": cpuAfter.Maxrss,
		"cpu_us": cpuAfter.Utime.Nano()/1000 + cpuAfter.Stime.Nano()/1000 - cpuBefore.Utime.Nano()/1000 - cpuBefore.Stime.Nano()/1000,
	})
}
