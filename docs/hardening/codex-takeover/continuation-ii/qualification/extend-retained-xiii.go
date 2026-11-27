// Command syncqualify mines an isolated development chain with the XIII
// native implementation. It is a qualification runner, not a network node.
// The XIX harness must not start it while the endurance service is active.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
)

type result struct {
	Status  string `json:"status"`
	Blocks  int    `json:"blocks"`
	Height  uint64 `json:"height"`
	Tip     string `json:"tip"`
	Work    string `json:"work"`
	Supply  uint64 `json:"supply"`
	Restart bool   `json:"restart_tip_match"`
	Invalid bool   `json:"invalid_block_rejected"`
	Profile string `json:"profile"`
	Note    string `json:"note"`
}

func main() {
	blocks := flag.Int("blocks", 0, "native blocks to mine after genesis")
	dir := flag.String("dir", "", "isolated data directory")
	profile := flag.String("profile", "history", "profile name recorded in the result")
	maxDisk := flag.Int64("max-disk-bytes", 1<<30, "refuse before mining when the block budget exceeds this")
	flag.Parse()
	if err := run(*blocks, *dir, *profile, *maxDisk); err != nil {
		fmt.Fprintf(os.Stderr, "syncqualify: %v\n", err)
		os.Exit(1)
	}
}

func run(blocks int, dir, profile string, maxDisk int64) error {
	if blocks < 1 {
		return fmt.Errorf("blocks must be positive")
	}
	if err := refuse(dir); err != nil {
		return err
	}
	const bytesPerBlock = 4096
	if int64(blocks)*bytesPerBlock > maxDisk {
		return fmt.Errorf("block budget exceeds max-disk-bytes")
	}
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 100000
	cfg.TargetBlockTime = 10 * time.Second
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir, MaxDataBytes: maxDisk})
	if err != nil {
		return err
	}
	node, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	if err != nil {
		_ = store.Close()
		return err
	}
	parent := node.GetBestBlock()
	if parent.Header.Height != 9999 || fmt.Sprintf("%x", parent.CalculateHash()) != "58890b9711755894278eab62718dfca208fb1aae4f4223b049e8dc66cb62f625" || blocks != 10301 {
		_ = store.Close()
		return fmt.Errorf("extension requires the verified 9999 sender and the specified target 10301")
	}
	when := parent.Header.Timestamp
	for height := int(parent.Header.Height)+1; height <= blocks; height++ {
		when = when.Add(cfg.TargetBlockTime)
		mined, err := mine(node, parent, uint64(height), when)
		if err != nil {
			_ = store.Close()
			return err
		}
		if err := node.AddBlock(mined); err != nil {
			_ = store.Close()
			return fmt.Errorf("height %d: %w", height, err)
		}
		parent = mined
	}
	invalidRejected := false
	bad, err := mine(node, parent, parent.Header.Height+1, when.Add(cfg.TargetBlockTime))
	if err != nil {
		_ = store.Close()
		return err
	}
	bad.Transactions[0].Outputs[0].Value++
	bad.Transactions[0].Hash = bad.Transactions[0].CalculateHash()
	bad.Header.MerkleRoot = bad.CalculateMerkleRoot()
	if err := node.GetConsensus().MineBlock(bad, nil); err != nil {
		_ = store.Close()
		return err
	}
	if err := node.AddBlock(bad); err != nil {
		invalidRejected = true
	}
	tip := fmt.Sprintf("%x", node.GetTipHash())
	height := node.GetHeight()
	work := node.ChainWork(node.GetTipHash()).String()
	supply, err := node.TotalValue()
	if err != nil {
		_ = store.Close()
		return err
	}
	if err := store.Close(); err != nil {
		return err
	}
	restored, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir, MaxDataBytes: maxDisk})
	if err != nil {
		return err
	}
	defer restored.Close()
	again, err := chain.NewChain(chain.DefaultChainConfig(), cfg, restored)
	if err != nil {
		return err
	}
	match := fmt.Sprintf("%x", again.GetTipHash()) == tip && again.GetHeight() == height
	out := result{
		Status:  "PASS",
		Blocks:  blocks,
		Height:  height,
		Tip:     tip,
		Work:    work,
		Supply:  supply,
		Restart: match,
		Invalid: invalidRejected,
		Profile: profile,
		Note:    "native AddBlock history; not a multi-peer run; not physical power loss",
	}
	if !match || !invalidRejected {
		out.Status = "FAIL"
	}
	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(out); err != nil {
		return err
	}
	if out.Status != "PASS" {
		return fmt.Errorf("history checks failed")
	}
	return nil
}

func mine(node *chain.Chain, parent *block.Block, height uint64, when time.Time) (*block.Block, error) {
	reward, err := node.BlockSubsidy(height)
	if err != nil {
		return nil, err
	}
	tx := &block.Transaction{
		Version:  1,
		Inputs:   []*block.TxInput{},
		LockTime: height,
		Outputs: []*block.TxOutput{{
			Value:        reward,
			ScriptPubKey: []byte("syncqualify"),
		}},
	}
	tx.Hash = tx.CalculateHash()
	mined := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: append([]byte(nil), parent.CalculateHash()...),
			Timestamp:     when,
			Height:        height,
		},
		Transactions: []*block.Transaction{tx},
	}
	diff, err := node.GetConsensus().ExpectedDifficulty(parent)
	if err != nil {
		return nil, err
	}
	mined.Header.Difficulty = diff
	mined.Header.MerkleRoot = mined.CalculateMerkleRoot()
	if err := node.GetConsensus().MineBlock(mined, nil); err != nil {
		return nil, err
	}
	return mined, nil
}

func refuse(dir string) error {
	if dir == "" {
		return fmt.Errorf("dir is required")
	}
	clean := dir
	switch clean {
	case "/", "/tmp", "/home", "/home/genius", "/var", "/usr":
		return fmt.Errorf("refusing root path %s", clean)
	}
	if strings.Contains(clean, "adreno-tx-endurance") || strings.Contains(clean, "sM9lKh") {
		return fmt.Errorf("refusing endurance path")
	}
	return nil
}
