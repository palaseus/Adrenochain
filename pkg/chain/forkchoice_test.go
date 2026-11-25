package chain

import (
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func testConsensusConfig() *consensus.ConsensusConfig {
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 2
	cfg.TargetBlockTime = 10 * time.Second
	cfg.DifficultyAdjustmentFactor = 4
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	return cfg
}

func newTestChain(t *testing.T, cfg *consensus.ConsensusConfig, store storage.StorageInterface) *Chain {
	t.Helper()
	chainCfg := DefaultChainConfig()
	chainCfg.MaxReorgDepth = 1 // Local pruning hint. It must not reject a heavier fork.
	chain, err := NewChain(chainCfg, cfg, store)
	require.NoError(t, err)
	return chain
}

func minedBlock(parent *block.Block, height, difficulty uint64, when time.Time, script string) *block.Block {
	tx := &block.Transaction{
		Version:  1,
		Inputs:   []*block.TxInput{},
		LockTime: height,
		Outputs: []*block.TxOutput{{
			Value:        consensus.DevNetInitialSubsidy,
			ScriptPubKey: []byte(script),
		}},
	}
	tx.Hash = tx.CalculateHash()
	b := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: parent.CalculateHash(),
			Timestamp:     when,
			Difficulty:    difficulty,
			Height:        height,
		},
		Transactions: []*block.Transaction{tx},
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	mineTestBlock(b, difficulty)
	return b
}

func scriptBalance(chain *Chain, script string) uint64 {
	return chain.UTXOSet.GetBalance(hex.EncodeToString([]byte(script)))
}

func TestRetargetMakesFastBlocksHarderOnChain(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	fast := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "fast-1")
	require.NoError(t, chain.AddBlock(fast))
	require.Equal(t, uint64(3), chain.CalculateNextDifficulty())

	slowStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer slowStore.Close()
	slowChain := newTestChain(t, testConsensusConfig(), slowStore)
	slowGenesis := slowChain.GetGenesisBlock()
	slow := minedBlock(slowGenesis, 1, 1, slowGenesis.Header.Timestamp.Add(40*time.Second), "slow-1")
	require.NoError(t, slowChain.AddBlock(slow))
	require.Equal(t, uint64(1), slowChain.CalculateNextDifficulty())
}

func TestRetargetIsStableAcrossRestart(t *testing.T) {
	store := tempStore(t)
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	fast := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "restart-fast")
	require.NoError(t, chain.AddBlock(fast))
	before := chain.CalculateNextDifficulty()
	require.Equal(t, uint64(3), before)
	restarted, err := NewChain(DefaultChainConfig(), testConsensusConfig(), store)
	require.NoError(t, err)
	require.Equal(t, before, restarted.CalculateNextDifficulty())
	require.Equal(t, chain.ChainWork(chain.GetTipHash()), restarted.ChainWork(restarted.GetTipHash()))
}

func TestForkChoiceReorganizesToGreaterWork(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	cfg := testConsensusConfig()
	chain := newTestChain(t, cfg, store)
	genesis := chain.GetGenesisBlock()

	// Longer branch, difficulty stays at 1. Five blocks including genesis: work 5 * 2^1 = 10.
	light := genesis
	lightTime := genesis.Header.Timestamp
	for height := uint64(1); height <= 4; height++ {
		lightTime = lightTime.Add(40 * time.Second)
		nextDiff := uint64(1)
		if height%2 == 0 {
			require.Equal(t, uint64(1), chain.CalculateNextDifficulty())
		}
		light = minedBlock(light, height, nextDiff, lightTime, fmt.Sprintf("light-%d", height))
		require.NoError(t, chain.AddBlock(light))
	}
	require.Equal(t, uint64(4), chain.GetHeight())
	lightTip := append([]byte(nil), chain.GetTipHash()...)
	require.Equal(t, int64(10), chain.ChainWork(lightTip).Int64())
	lightRaw, err := chain.GetAccumulatedDifficulty(4)
	require.NoError(t, err)
	require.Equal(t, int64(4), lightRaw.Int64(), "legacy API sums difficulty exponents, not 2^D")
	require.Equal(t, uint64(1_000_000), scriptBalance(chain, "light-4"))

	// Shorter branch. Height 2 retargets by floor(log2(4)) = 2, so difficulty 1 becomes 3.
	// Work = 2 + 2 + 2^3 = 12, which is still greater than the light chain's 10.
	heavy1 := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "heavy-1")
	require.NoError(t, chain.AddBlock(heavy1))
	require.Equal(t, lightTip, chain.GetTipHash(), "equal-or-lower work must not replace the canonical tip")
	require.NotNil(t, chain.GetBlock(heavy1.CalculateHash()))

	heavyDiff := difficultyAfter(t, chain, heavy1)
	require.Equal(t, uint64(3), heavyDiff)
	heavy2 := minedBlock(heavy1, 2, heavyDiff, heavy1.Header.Timestamp.Add(time.Second), "heavy-2")
	require.NoError(t, chain.AddBlock(heavy2))
	require.Equal(t, heavy2.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(2), chain.GetHeight())
	require.Equal(t, int64(12), chain.ChainWork(chain.GetTipHash()).Int64())
	heavyRaw, err := chain.GetAccumulatedDifficulty(2)
	require.NoError(t, err)
	require.Equal(t, lightRaw.Int64(), heavyRaw.Int64())
	require.Greater(t, chain.ChainWork(chain.GetTipHash()).Int64(), int64(10))
	require.Equal(t, uint64(0), scriptBalance(chain, "light-4"))
	require.Equal(t, uint64(1_000_000), scriptBalance(chain, "heavy-1"))
	require.Equal(t, uint64(1_000_000), scriptBalance(chain, "heavy-2"))
	require.Equal(t, uint64(5), scriptBalance(chain, "COINBASE_0"))
	// Disconnected light-chain subsidies are not part of the canonical supply.
	reorgSupply, err := chain.TotalValue()
	require.NoError(t, err)
	require.Equal(t, consensus.DevNetGenesisAllocation+2*consensus.DevNetInitialSubsidy, reorgSupply)

	restarted, err := NewChain(chain.config, cfg, store)
	require.NoError(t, err)
	require.Equal(t, chain.GetTipHash(), restarted.GetTipHash())
	require.Equal(t, chain.GetHeight(), restarted.GetHeight())
	require.Equal(t, chain.ChainWork(chain.GetTipHash()), restarted.ChainWork(restarted.GetTipHash()))
	require.Equal(t, scriptBalance(chain, "heavy-2"), scriptBalance(restarted, "heavy-2"))
	require.Equal(t, uint64(0), scriptBalance(restarted, "light-4"))
}

func TestEqualWorkKeepsFirstCanonicalChain(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	first := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(2*time.Second), "first")
	second := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(3*time.Second), "second")
	require.NoError(t, chain.AddBlock(first))
	require.NoError(t, chain.AddBlock(second))
	require.Equal(t, first.CalculateHash(), chain.GetTipHash())
	require.Equal(t, chain.ChainWork(first.CalculateHash()).Int64(), chain.ChainWork(second.CalculateHash()).Int64())
	require.Equal(t, uint64(1_000_000), scriptBalance(chain, "first"))
	require.Equal(t, uint64(0), scriptBalance(chain, "second"))
}

func TestInvalidBranchDoesNotChangeCanonicalState(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	tip := append([]byte(nil), chain.GetTipHash()...)
	stats := chain.UTXOSet.GetStats()
	bad := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "bad")
	bad.Header.Difficulty = 2
	require.Error(t, chain.AddBlock(bad))
	require.Equal(t, tip, chain.GetTipHash())
	require.Equal(t, stats, chain.UTXOSet.GetStats())
}

func TestOrphanConnectsWhenParentArrives(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	parent := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "parent")
	child := minedBlock(parent, 2, 1, parent.Header.Timestamp.Add(40*time.Second), "child")
	require.ErrorContains(t, chain.AddBlock(child), "parent block unknown")
	require.Equal(t, uint64(0), chain.GetHeight())
	require.NoError(t, chain.AddBlock(parent))
	require.Equal(t, child.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(1_000_000), scriptBalance(chain, "child"))
}

func TestReorgPersistenceFailureKeepsPriorState(t *testing.T) {
	base, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer base.Close()
	failing := &MockFailingStorage{StorageInterface: base}
	chain := newTestChain(t, testConsensusConfig(), failing)
	genesis := chain.GetGenesisBlock()
	slow := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "slow")
	require.NoError(t, chain.AddBlock(slow))
	slow2 := minedBlock(slow, 2, 1, slow.Header.Timestamp.Add(40*time.Second), "slow-2")
	require.NoError(t, chain.AddBlock(slow2))
	slow3 := minedBlock(slow2, 3, 1, slow2.Header.Timestamp.Add(40*time.Second), "slow-3")
	require.NoError(t, chain.AddBlock(slow3))

	heavy1 := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "heavy")
	require.NoError(t, chain.AddBlock(heavy1))
	heavy2 := minedBlock(heavy1, 2, 3, heavy1.Header.Timestamp.Add(time.Second), "heavy-tip")
	tip := append([]byte(nil), chain.GetTipHash()...)
	stats := chain.UTXOSet.GetStats()
	failing.failOnStoreChainState = true
	require.Error(t, chain.AddBlock(heavy2))
	require.Equal(t, tip, chain.GetTipHash())
	require.Equal(t, uint64(3), chain.GetHeight())
	require.Equal(t, stats, chain.UTXOSet.GetStats())

	failing.failOnStoreChainState = false
	require.NoError(t, chain.AddBlock(heavy2))
	require.Equal(t, heavy2.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(0), scriptBalance(chain, "slow-3"))
	require.Equal(t, uint64(1_000_000), scriptBalance(chain, "heavy-tip"))
}

func TestIndependentNodesConvergeOnHeavierChain(t *testing.T) {
	cfg := testConsensusConfig()
	build := func(t *testing.T) *Chain {
		t.Helper()
		store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
		require.NoError(t, err)
		t.Cleanup(func() { store.Close() })
		return newTestChain(t, cfg, store)
	}
	left := build(t)
	right := build(t)
	require.Equal(t, left.GetGenesisBlock().CalculateHash(), right.GetGenesisBlock().CalculateHash())

	genesis := left.GetGenesisBlock()
	heavy1 := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "shared-heavy")
	heavy2 := minedBlock(heavy1, 2, 3, heavy1.Header.Timestamp.Add(time.Second), "shared-tip")
	light := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(50*time.Second), "shared-light")
	light2 := minedBlock(light, 2, 1, light.Header.Timestamp.Add(50*time.Second), "shared-light-2")
	light3 := minedBlock(light2, 3, 1, light2.Header.Timestamp.Add(50*time.Second), "shared-light-3")

	for _, b := range []*block.Block{light, light2, light3, heavy1, heavy2} {
		require.NoError(t, left.AddBlock(b))
	}
	for _, b := range []*block.Block{heavy1, heavy2, light, light2, light3} {
		require.NoError(t, right.AddBlock(b))
	}
	require.Equal(t, left.GetTipHash(), right.GetTipHash())
	require.Equal(t, heavy2.CalculateHash(), left.GetTipHash())
	require.Equal(t, left.ChainWork(left.GetTipHash()), right.ChainWork(right.GetTipHash()))
	require.Equal(t, scriptBalance(left, "shared-tip"), scriptBalance(right, "shared-tip"))
	require.Equal(t, uint64(0), scriptBalance(left, "shared-light-3"))
	require.Equal(t, uint64(0), scriptBalance(right, "shared-light-3"))
}

// Two miners can produce one header in the same Unix second and store different
// nanosecond clocks. A child of that header must still be accepted.
func TestSameUnixSecondChildAcceptedWhenParentNanosAreLater(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	base := genesis.Header.Timestamp.Add(10 * time.Second)
	parent := minedBlock(genesis, 1, 1, base, "same-second-parent")
	require.NoError(t, chain.AddBlock(parent))
	parent.Header.Timestamp = base.Add(800 * time.Millisecond)
	require.Equal(t, base.Unix(), parent.Header.Timestamp.Unix())
	child := minedBlock(parent, 2, 1, base.Add(100*time.Millisecond), "same-second-child")
	require.Equal(t, base.Unix(), child.Header.Timestamp.Unix())
	require.NoError(t, chain.AddBlock(child))
	require.Equal(t, child.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(2), chain.GetHeight())
	require.Equal(t, uint64(1_000_000), scriptBalance(chain, "same-second-child"))
}

func TestEarlierUnixSecondIsRejected(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	base := genesis.Header.Timestamp.Add(10 * time.Second)
	parent := minedBlock(genesis, 1, 1, base, "second-parent")
	require.NoError(t, chain.AddBlock(parent))
	tip := append([]byte(nil), chain.GetTipHash()...)
	stats := chain.UTXOSet.GetStats()
	child := minedBlock(parent, 2, 1, base.Add(-time.Second), "second-child")
	require.ErrorContains(t, chain.AddBlock(child), "timestamp unix")
	require.Equal(t, tip, chain.GetTipHash())
	require.Equal(t, uint64(1), chain.GetHeight())
	require.Equal(t, stats, chain.UTXOSet.GetStats())
}

// A competing block is checked against its own parent, not against the canonical
// block at the same height. An earlier sibling can then carry a heavier child.
func TestEarlierSiblingIsIndexedAndHeavierChildWins(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	chain := newTestChain(t, testConsensusConfig(), store)
	genesis := chain.GetGenesisBlock()
	base := genesis.Header.Timestamp.Add(10 * time.Second)
	shared := minedBlock(genesis, 1, 1, base, "shared")
	require.NoError(t, chain.AddBlock(shared))
	local := minedBlock(shared, 2, 1, base.Add(30*time.Second), "local-tip")
	require.NoError(t, chain.AddBlock(local))
	sibling := minedBlock(shared, 2, 1, base.Add(5*time.Second), "earlier-sibling")
	require.True(t, sibling.Header.Timestamp.Before(local.Header.Timestamp))
	require.NoError(t, chain.AddBlock(sibling))
	require.Equal(t, local.CalculateHash(), chain.GetTipHash(), "equal work must keep the first tip")
	heavier := minedBlock(sibling, 3, 1, base.Add(15*time.Second), "heavier-child")
	require.NoError(t, chain.AddBlock(heavier))
	require.Equal(t, heavier.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(3), chain.GetHeight())
	require.Equal(t, uint64(1_000_000), scriptBalance(chain, "heavier-child"))
	require.Equal(t, uint64(0), scriptBalance(chain, "local-tip"))
}
