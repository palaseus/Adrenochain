package sync

import (
	"encoding/hex"
	"math/big"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestNativeApplyAdoptsShorterHeavierHistory(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	defer store.Close()
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 2
	cfg.TargetBlockTime = 10 * time.Second
	cfg.DifficultyAdjustmentFactor = 4
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	node, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	var attempts uint64
	var headerUnix int64
	var elapsed time.Duration
	node.GetConsensus().SetMineObserver(func(sample consensus.MineSample) {
		attempts = sample.Attempts
		headerUnix = sample.HeaderUnix
		elapsed = sample.Ended.Sub(sample.Started)
	})
	genesis := node.GetGenesisBlock()
	light := genesis
	when := genesis.Header.Timestamp
	for height := uint64(1); height <= 4; height++ {
		when = when.Add(40 * time.Second)
		light = mineNative(t, node, light, height, 1, when, "light")
		require.NoError(t, node.AddBlock(light))
	}
	require.Equal(t, int64(10), node.ChainWork(node.GetTipHash()).Int64())
	heavy1 := mineNative(t, node, genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "heavy-1")
	heavyDiff, err := node.GetConsensus().ExpectedDifficulty(heavy1)
	require.NoError(t, err)
	require.Equal(t, uint64(3), heavyDiff)
	heavy2 := mineNative(t, node, heavy1, 2, heavyDiff, heavy1.Header.Timestamp.Add(time.Second), "heavy-2")
	require.Greater(t, attempts, uint64(0))
	require.Equal(t, heavy2.Header.Timestamp.Unix(), headerUnix)
	require.GreaterOrEqual(t, elapsed, time.Duration(0))
	require.NotEqual(t, elapsed, time.Duration(headerUnix)*time.Second)

	raw1, err := heavy1.Serialize()
	require.NoError(t, err)
	raw2, err := heavy2.Serialize()
	require.NoError(t, err)
	network, err := newChainHistory(node).Network()
	require.NoError(t, err)
	anchor := hashPoint(genesis.CalculateHash(), 0)
	page := Page{
		Network:        network,
		Anchor:         anchor,
		Snapshot:       hashPoint(heavy2.CalculateHash(), 2),
		TipReached:     true,
		AdvertisedWork: new(big.Int).Lsh(big.NewInt(1), 80),
		Blocks: []PageBlock{
			{Point: hashPoint(heavy1.CalculateHash(), 1), Parent: anchor.Hash, Raw: raw1},
			{Point: hashPoint(heavy2.CalculateHash(), 2), Parent: hashPoint(heavy1.CalculateHash(), 1).Hash, Raw: raw2},
		},
	}
	progress, err := ApplyPage(newChainHistory(node), []BlockPoint{anchor}, page, DefaultLimits())
	require.NoError(t, err)
	require.Equal(t, uint64(2), progress.Height)
	require.Equal(t, heavy2.CalculateHash(), node.GetTipHash())
	require.Equal(t, uint64(2), node.GetHeight())
	require.Equal(t, int64(12), node.ChainWork(node.GetTipHash()).Int64())
	require.Greater(t, node.ChainWork(node.GetTipHash()).Int64(), int64(10))
	supply, err := node.TotalValue()
	require.NoError(t, err)
	require.Equal(t, consensus.DevNetGenesisAllocation+2*consensus.DevNetInitialSubsidy, supply)
	require.Equal(t, uint64(0), node.UTXOSet.GetBalance(hex.EncodeToString([]byte("light"))))
	require.Equal(t, consensus.DevNetInitialSubsidy, node.UTXOSet.GetBalance(hex.EncodeToString([]byte("heavy-2"))))
	view, err := node.SyncView()
	require.NoError(t, err)
	require.Equal(t, 0, view.Work.Cmp(node.ChainWork(view.Tip)))
	require.NotEqual(t, 0, view.Work.Cmp(page.AdvertisedWork))

	restarted, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	require.Equal(t, node.GetTipHash(), restarted.GetTipHash())
	require.Equal(t, node.GetHeight(), restarted.GetHeight())
	require.Equal(t, node.ChainWork(node.GetTipHash()).Int64(), restarted.ChainWork(restarted.GetTipHash()).Int64())
	again, err := restarted.TotalValue()
	require.NoError(t, err)
	require.Equal(t, supply, again)
}

func hashPoint(sum []byte, height uint64) BlockPoint {
	var hash [32]byte
	copy(hash[:], sum)
	return BlockPoint{Height: height, Hash: hash}
}

func mineNative(t *testing.T, node *chain.Chain, parent *block.Block, height, difficulty uint64, when time.Time, script string) *block.Block {
	t.Helper()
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
	mined := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: append([]byte(nil), parent.CalculateHash()...),
			Timestamp:     when,
			Difficulty:    difficulty,
			Height:        height,
		},
		Transactions: []*block.Transaction{tx},
	}
	mined.Header.MerkleRoot = mined.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(mined, nil))
	return mined
}
