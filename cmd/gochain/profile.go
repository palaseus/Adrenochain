package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/nativev2"
)

const storeProfileName = "network-profile.txt"

// refuseForeignStore rejects a labeled data directory before NewChain writes a genesis.
// An unlabeled directory still fails closed inside NewChain when the genesis previous
// hash does not match. This function does not delete or rewrite chain files.
func refuseForeignStore(dataDir, profile string, cfg *chain.ChainConfig, cons *consensus.ConsensusConfig) error {
	if strings.Contains(dataDir, "adreno-tx-endurance") || strings.Contains(dataDir, "sM9lKh") {
		return fmt.Errorf("refusing the live endurance data directory")
	}
	policy := cfg.MonetaryPolicy
	if policy.Name == "" {
		policy = consensus.DevNetMonetaryPolicy()
	}
	digest, err := consensus.NetworkDigest(policy, cons)
	if err != nil {
		return err
	}
	storedName, storedNet, exists, err := readStoreProfile(dataDir)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if storedName != profile || storedNet != hex.EncodeToString(digest) {
		return fmt.Errorf("data directory is profile %s network %s; refusing to open it as %s", storedName, storedNet, profile)
	}
	return nil
}

func writeStoreProfile(dataDir, profile string, network []byte) error {
	storedName, storedNet, exists, err := readStoreProfile(dataDir)
	if err != nil {
		return err
	}
	want := hex.EncodeToString(network)
	if exists {
		if storedName != profile || storedNet != want {
			return fmt.Errorf("data directory profile changed under the node; chain files were not rewritten")
		}
		return nil
	}
	protocol := "native-v1"
	if profile == "native-v2" {
		protocol = nativev2.ProtocolID
	}
	body := fmt.Sprintf("profile=%s\nprotocol=%s\nnetwork=%s\n", profile, protocol, want)
	path := filepath.Join(dataDir, storeProfileName)
	return os.WriteFile(path, []byte(body), 0o644)
}

func readStoreProfile(dataDir string) (profile, network string, exists bool, err error) {
	raw, err := os.ReadFile(filepath.Join(dataDir, storeProfileName))
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", false, nil
		}
		return "", "", false, err
	}
	fields := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || key == "" || value == "" {
			return "", "", true, fmt.Errorf("network profile file is malformed")
		}
		fields[key] = value
	}
	profile = fields["profile"]
	network = fields["network"]
	if profile == "" || len(network) != 64 {
		return "", "", true, fmt.Errorf("network profile file is incomplete")
	}
	if _, err := hex.DecodeString(network); err != nil {
		return "", "", true, fmt.Errorf("network profile digest is not hex")
	}
	return profile, network, true, nil
}
