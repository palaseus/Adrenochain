// replay-state validates a stopped file store using a disposable copy. It never
// copies peer/wallet keys, starts networking, or writes the source store.
package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
)

func run() error {
	source := flag.String("data-dir", "", "stopped file-store directory; read only")
	profile := flag.String("profile", "devnet", "devnet or endurance-custom")
	flag.Parse()
	if *source == "" {
		return fmt.Errorf("--data-dir is required")
	}
	cfg := consensus.DefaultConsensusConfig()
	switch *profile {
	case "devnet":
	case "endurance-custom":
		cfg.DifficultyAdjustmentFactor = 4
		cfg.DifficultyAdjustmentInterval = 2
		cfg.TargetBlockTime = 10 * time.Second
	default:
		return fmt.Errorf("unsupported profile")
	}
	// The marker must exist; a partial store must never become a new network.
	marker, err := os.ReadFile(filepath.Join(*source, "chainstate"))
	if err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "adreno-replay-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	entries, err := os.ReadDir(*source)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		_, decodeErr := hex.DecodeString(name)
		if entry.IsDir() || len(name) != 64 || decodeErr != nil {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("nonregular block record")
		}
		data, err := os.ReadFile(filepath.Join(*source, name))
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(temp, name), data, 0600); err != nil {
			return err
		}
	}
	if err = os.WriteFile(filepath.Join(temp, "chainstate"), marker, 0600); err != nil {
		return err
	}
	store, err := storage.NewStorage(storage.DefaultStorageConfig().WithDataDir(temp))
	if err != nil {
		return err
	}
	defer store.Close()
	c, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	if err != nil {
		return err
	}
	state, digest, err := c.DiagnosticView()
	if err != nil {
		return err
	}
	outputs := make([]map[string]interface{}, 0, len(state.UTXOs))
	for _, u := range state.UTXOs {
		outputs = append(outputs, map[string]interface{}{"tx_hash": hex.EncodeToString(u.TxHash), "index": u.TxIndex, "value": u.Value, "script": hex.EncodeToString(u.ScriptPubKey), "coinbase": u.IsCoinbase, "height": u.Height})
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]interface{}{"method": "native startup replay of disposable key-free copy; retrospective", "network": hex.EncodeToString(state.NetworkID), "tip": hex.EncodeToString(state.Tip), "height": state.Height, "work": state.Work.String(), "difficulty": c.TipDifficulty(), "state_digest": hex.EncodeToString(digest), "outstanding": state.Outstanding, "coinbase_paid": state.CoinbasePaid, "utxos": outputs})
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
