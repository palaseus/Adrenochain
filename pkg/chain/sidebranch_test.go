package chain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestPersistedSideBranchCanWinAfterRestart(t *testing.T) {
	store := tempStore(t)
	cfg := testConsensusConfig()
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	light := genesis
	lightTime := genesis.Header.Timestamp
	for height := uint64(1); height <= 4; height++ {
		lightTime = lightTime.Add(40 * time.Second)
		light = minedBlock(light, height, 1, lightTime, "branch-a")
		require.NoError(t, node.AddBlock(light))
	}
	heavy1 := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "branch-b1")
	require.NoError(t, node.AddBlock(heavy1))
	side := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(2*time.Second), "branch-c")
	require.NoError(t, node.AddBlock(side))
	require.Equal(t, light.CalculateHash(), node.GetTipHash())
	original := mustDigest(t, node)

	restarted, err := NewChain(DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	require.Equal(t, light.CalculateHash(), restarted.GetTipHash())
	require.NotNil(t, restarted.blocks[string(heavy1.CalculateHash())])
	require.NotNil(t, restarted.blocks[string(side.CalculateHash())])
	require.Equal(t, node.ChainWork(heavy1.CalculateHash()).Int64(), restarted.ChainWork(heavy1.CalculateHash()).Int64())
	require.Equal(t, node.ChainWork(side.CalculateHash()).Int64(), restarted.ChainWork(side.CalculateHash()).Int64())
	require.Equal(t, original, mustDigest(t, restarted))
	repeated, err := NewChain(DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	require.Equal(t, original, mustDigest(t, repeated))

	heavyDiff := difficultyAfter(t, restarted, heavy1)
	require.Equal(t, uint64(3), heavyDiff)
	heavy2 := minedBlock(heavy1, 2, heavyDiff, heavy1.Header.Timestamp.Add(time.Second), "branch-b2")
	require.NoError(t, restarted.AddBlock(heavy2))
	require.Equal(t, heavy2.CalculateHash(), restarted.GetTipHash())
	require.Equal(t, uint64(1_000_000), scriptBalance(restarted, "branch-b2"))
	require.Equal(t, uint64(0), scriptBalance(restarted, "branch-a"))
	require.Equal(t, uint64(0), scriptBalance(restarted, "branch-c"))
	require.NotNil(t, restarted.blocks[string(side.CalculateHash())])
	require.Equal(t, consensus.DevNetGenesisAllocation+2*consensus.DevNetInitialSubsidy, mustTotal(t, restarted))
	require.NotEqual(t, original, mustDigest(t, restarted))
}

func TestSideBranchMemoryReloadsHeavierChild(t *testing.T) {
	cfg := testConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 1000
	store := tempStore(t)
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	tip := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "canonical")
	require.NoError(t, node.AddBlock(tip))

	siblings := make([]*block.Block, 0, maxSideBlocks+3)
	for i := 0; i < maxSideBlocks+3; i++ {
		sibling := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), fmt.Sprintf("side-%d", i))
		require.NoError(t, node.AddBlock(sibling))
		siblings = append(siblings, sibling)
	}
	var evicted *block.Block
	for _, sibling := range siblings {
		if node.blocks[string(sibling.CalculateHash())] == nil {
			evicted = sibling
			break
		}
	}
	require.NotNil(t, evicted)
	require.LessOrEqual(t, sideBlockCount(node), maxSideBlocks)
	stored, err := store.GetBlock(evicted.CalculateHash())
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.Nil(t, node.blocks[string(evicted.CalculateHash())])

	child := minedBlock(evicted, 2, 1, evicted.Header.Timestamp.Add(time.Second), "winner")
	require.NoError(t, node.AddBlock(child))
	require.Equal(t, child.CalculateHash(), node.GetTipHash())
	require.LessOrEqual(t, sideBlockCount(node), maxSideBlocks)
}

func sideBlockCount(node *Chain) int {
	node.mu.RLock()
	defer node.mu.RUnlock()
	canonical, _ := node.canonicalSetLocked()
	count := 0
	for key := range node.blocks {
		if _, ok := canonical[key]; !ok {
			count++
		}
	}
	return count
}

func TestTamperedCanonicalBodyFailsStartup(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	cfg := testConsensusConfig()
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	next := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "tamper")
	require.NoError(t, node.AddBlock(next))
	require.NoError(t, store.Close())

	path := filepath.Join(dir, next.HexHash())
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var decoded block.Block
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.NotEmpty(t, decoded.Transactions)
	require.NotEmpty(t, decoded.Transactions[0].Outputs)
	decoded.Transactions[0].Outputs[0].Value++
	rewritten, err := json.Marshal(&decoded)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, rewritten, 0644))

	reopened, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	t.Cleanup(func() { reopened.Close() })
	_, err = NewChain(DefaultChainConfig(), cfg, reopened)
	require.Error(t, err)
	_, statErr := os.Stat(path)
	require.NoError(t, statErr)
}

func TestRestartDoesNotAdoptUncommittedHeavierBlock(t *testing.T) {
	store := tempStore(t)
	cfg := testConsensusConfig()
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	next := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "uncommitted")
	node.SetCommitProbe(CommitAfterStore, func() error { return probeError{} })
	require.Error(t, node.AddBlock(next))
	require.Equal(t, genesis.CalculateHash(), node.GetTipHash())
	restarted, err := NewChain(DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	require.Equal(t, genesis.CalculateHash(), restarted.GetTipHash())
	require.Equal(t, uint64(0), restarted.GetHeight())
	require.NotNil(t, restarted.GetBlock(next.CalculateHash()))
	require.Equal(t, mustDigest(t, node), mustDigest(t, restarted))
	require.NoError(t, restarted.AddBlock(next))
	require.Equal(t, next.CalculateHash(), restarted.GetTipHash())
}

func TestInvalidPersistedRecordsStayNonAuthoritative(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	cfg := testConsensusConfig()
	node := newTestChain(t, cfg, store)
	genesis := node.GetGenesisBlock()
	good := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "kept")
	require.NoError(t, node.AddBlock(good))

	corruptName := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	require.NoError(t, os.WriteFile(filepath.Join(dir, corruptName), []byte("not-json"), 0600))

	bad := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(41*time.Second), "bad-merkle")
	bad.Header.MerkleRoot = bytes.Repeat([]byte{0x11}, 32)
	require.NoError(t, store.StoreBlock(bad))

	orphan := minedBlock(good, 2, 1, good.Header.Timestamp.Add(time.Second), "missing-parent")
	orphan.Header.PrevBlockHash = bytes.Repeat([]byte{0x22}, 32)
	orphan.Header.MerkleRoot = orphan.CalculateMerkleRoot()
	mineTestBlock(orphan, 1)
	require.NoError(t, store.StoreBlock(orphan))

	restarted, err := NewChain(DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	require.Equal(t, good.CalculateHash(), restarted.GetTipHash())
	badHash := bad.CalculateHash()
	orphanHash := orphan.CalculateHash()
	require.Nil(t, restarted.blocks[string(badHash)], "invalid merkle record is not a candidate")
	require.Nil(t, restarted.chainWork[string(badHash)])
	require.Nil(t, restarted.blocks[string(orphanHash)], "missing-parent record is not a candidate")
	require.Nil(t, restarted.chainWork[string(orphanHash)])
	require.NotNil(t, restarted.GetBlock(badHash), "the file remains readable and is still not indexed")
	require.Nil(t, restarted.blocks[string(badHash)])
	require.Nil(t, restarted.chainWork[string(badHash)])
	_, statErr := os.Stat(filepath.Join(dir, corruptName))
	require.NoError(t, statErr)
	_, badStat := os.Stat(filepath.Join(dir, fmtHex(badHash)))
	require.NoError(t, badStat)
	child := minedBlock(bad, 2, 3, bad.Header.Timestamp.Add(time.Second), "bad-child")
	require.Error(t, restarted.AddBlock(child))
	require.Equal(t, good.CalculateHash(), restarted.GetTipHash())
	require.Equal(t, uint64(0), scriptBalance(restarted, "bad-child"))
	require.Equal(t, uint64(0), restarted.ChainWork(badHash).Uint64())
	second, err := NewChain(DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	require.Equal(t, good.CalculateHash(), second.GetTipHash())
	require.Nil(t, second.blocks[string(badHash)])
	require.Nil(t, second.chainWork[string(orphanHash)])
	require.Equal(t, mustDigest(t, restarted), mustDigest(t, second))
	require.Equal(t, consensus.DevNetGenesisAllocation+consensus.DevNetInitialSubsidy, mustTotal(t, second))
}

func fmtHex(raw []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(raw)*2)
	for i, b := range raw {
		out[i*2] = digits[b>>4]
		out[i*2+1] = digits[b&0x0f]
	}
	return string(out)
}

func mustDigest(t *testing.T, node *Chain) []byte {
	t.Helper()
	digest, err := node.StateDigest()
	require.NoError(t, err)
	require.Len(t, digest, 32)
	return digest
}

type probeError struct{}

func (probeError) Error() string { return "commit probe" }
