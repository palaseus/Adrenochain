package sync

import (
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

// TestNativePaginationPeerAndFork uses real chain histories.
// A long history is not this test. 9999 and above stay outside it.
func TestNativePaginationPeerAndFork(t *testing.T) {
	cons := easyConsensus()
	src, srcStore, _ := openNode(t, cons)
	peer, peerStore, _ := openNode(t, cons)
	dst, dstStore, dstDir := openNode(t, cons)
	defer srcStore.Close()
	defer peerStore.Close()
	extend(t, src, src.GetGenesisBlock(), 5, time.Second, []byte("syncqualify"))
	extend(t, peer, peer.GetGenesisBlock(), 5, time.Second, []byte("syncqualify"))
	require.Equal(t, src.GetTipHash(), peer.GetTipHash())

	source := newChainHistory(src)
	substitute := newChainHistory(peer)
	network, err := source.Network()
	require.NoError(t, err)
	genesis := blockPoint(src.GetGenesisBlock())
	limits := DefaultLimits()

	wrong := network
	wrong[0] ^= 0xff
	_, err = ServePage(source, Request{Network: wrong, Locators: []BlockPoint{genesis}, MaxBlocks: 2, MaxBytes: 1 << 20}, limits)
	require.ErrorIs(t, err, ErrIncompatibleNetwork)
	missing := genesis
	missing.Hash[0] ^= 0xff
	_, err = ServePage(source, Request{Network: network, Locators: []BlockPoint{missing}, MaxBlocks: 2, MaxBytes: 1 << 20}, limits)
	require.ErrorIs(t, err, ErrNoAncestor)
	_, err = ServePage(source, Request{Network: network, Locators: []BlockPoint{genesis}, MaxBlocks: 8, MaxBytes: 1}, limits)
	require.ErrorIs(t, err, ErrIncomplete)
	tight := limits
	tight.MaxPageBlocks = 1
	one, err := ServePage(source, Request{Network: network, Locators: []BlockPoint{genesis}, MaxBlocks: 8, MaxBytes: 1 << 20}, tight)
	require.NoError(t, err)
	require.Len(t, one.Blocks, 1)
	budget := NewLimiter(Limits{
		MaxStreamsGlobal: 1, MaxStreamsPerPeer: 1,
		PeerBytesPerWindow: 32, GlobalBytesPerWindow: 32, PeerRequestsPerWindow: 2,
		Window: time.Minute,
	})
	require.NoError(t, budget.Charge("peer-a", 20))
	require.ErrorIs(t, budget.Charge("peer-a", 20), ErrBudget)

	first, err := ServePage(source, Request{Network: network, Locators: []BlockPoint{genesis}, MaxBlocks: 2, MaxBytes: 1 << 20}, limits)
	require.NoError(t, err)
	require.Len(t, first.Blocks, 2)
	require.False(t, first.TipReached)
	malformed := first
	malformed.Blocks = append([]PageBlock(nil), first.Blocks...)
	malformed.Blocks[0].Parent[0] ^= 1
	receiver := newChainHistory(dst)
	_, err = ApplyPage(receiver, []BlockPoint{genesis}, malformed, limits)
	require.ErrorIs(t, err, ErrMalformed)
	require.Equal(t, uint64(0), dst.GetHeight())
	foreign := first
	foreign.Network = wrong
	_, err = ApplyPage(receiver, []BlockPoint{genesis}, foreign, limits)
	require.ErrorIs(t, err, ErrIncompatibleNetwork)
	require.Equal(t, uint64(0), dst.GetHeight())

	progress, err := ApplyPage(receiver, []BlockPoint{genesis}, first, limits)
	require.NoError(t, err)
	require.Equal(t, uint64(2), progress.Height)
	require.Equal(t, uint64(2), dst.GetHeight())
	require.NoError(t, dstStore.Close())
	reopened, err := storage.NewStorage(&storage.StorageConfig{DataDir: dstDir})
	require.NoError(t, err)
	defer reopened.Close()
	resumed, err := chain.NewChain(chain.DefaultChainConfig(), cons, reopened)
	require.NoError(t, err)
	require.Equal(t, uint64(2), resumed.GetHeight())
	require.Equal(t, progress.Hash[:], resumed.GetTipHash())

	rest, err := ServePage(substitute, Request{Network: network, Locators: []BlockPoint{progress}, MaxBlocks: 64, MaxBytes: 1 << 20}, limits)
	require.NoError(t, err)
	require.True(t, rest.TipReached)
	require.NotEmpty(t, rest.Blocks)
	_, err = ApplyPage(newChainHistory(resumed), []BlockPoint{progress}, rest, limits)
	require.NoError(t, err)
	require.Equal(t, src.GetTipHash(), resumed.GetTipHash())
	require.Equal(t, src.GetHeight(), resumed.GetHeight())

	fork := retargetConsensus()
	light, lightStore, _ := openNode(t, fork)
	equal, equalStore, _ := openNode(t, fork)
	heavy, heavyStore, _ := openNode(t, fork)
	defer lightStore.Close()
	defer equalStore.Close()
	defer heavyStore.Close()
	light1 := extend(t, light, light.GetGenesisBlock(), 1, time.Second, []byte("shared"))
	equal1 := extend(t, equal, equal.GetGenesisBlock(), 1, time.Second, []byte("shared"))
	heavy1 := extend(t, heavy, heavy.GetGenesisBlock(), 1, time.Second, []byte("shared"))
	require.Equal(t, light1.CalculateHash(), equal1.CalculateHash())
	require.Equal(t, light1.CalculateHash(), heavy1.CalculateHash())
	lightTip := extend(t, light, light1, 4, 40*time.Second, []byte("light"))
	equalTip := extend(t, equal, equal1, 4, 40*time.Second, []byte("equal"))
	heavyTip := extend(t, heavy, heavy1, 3, time.Second, []byte("heavy"))
	require.Equal(t, uint64(1), lightTip.Header.Difficulty)
	require.Equal(t, uint64(3), heavyTip.Header.Difficulty)
	require.Equal(t, light.ChainWork(lightTip.CalculateHash()).Int64(), equal.ChainWork(equalTip.CalculateHash()).Int64())
	require.Greater(t, heavy.ChainWork(heavyTip.CalculateHash()).Int64(), light.ChainWork(lightTip.CalculateHash()).Int64())

	anchor := blockPoint(light1)
	same, err := ServePage(newChainHistory(equal), Request{
		Network: networkOf(t, equal), Locators: []BlockPoint{anchor}, MaxBlocks: 16, MaxBytes: 1 << 20,
	}, limits)
	require.NoError(t, err)
	_, err = ApplyPage(newChainHistory(light), []BlockPoint{anchor}, same, limits)
	require.NoError(t, err)
	require.Equal(t, lightTip.CalculateHash(), light.GetTipHash())

	shorter, err := ServePage(newChainHistory(heavy), Request{
		Network: networkOf(t, heavy), Locators: []BlockPoint{anchor}, MaxBlocks: 16, MaxBytes: 1 << 20,
	}, limits)
	require.NoError(t, err)
	_, err = ApplyPage(newChainHistory(light), []BlockPoint{anchor}, shorter, limits)
	require.NoError(t, err)
	require.Equal(t, heavyTip.CalculateHash(), light.GetTipHash())
	require.Equal(t, uint64(4), light.GetHeight())
	_, canonical, known := light.SyncValidatedBlock(lightTip.CalculateHash())
	require.True(t, known)
	require.False(t, canonical)
	require.Equal(t, heavyTip.CalculateHash(), light.GetBlockByHeight(4).CalculateHash())
}

func easyConsensus() *consensus.ConsensusConfig {
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 100000
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	cfg.TargetBlockTime = 10 * time.Second
	return cfg
}

func retargetConsensus() *consensus.ConsensusConfig {
	cfg := easyConsensus()
	cfg.DifficultyAdjustmentInterval = 4
	cfg.DifficultyAdjustmentFactor = 4
	return cfg
}

func openNode(t *testing.T, cons *consensus.ConsensusConfig) (*chain.Chain, storage.StorageInterface, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	node, err := chain.NewChain(chain.DefaultChainConfig(), cons, store)
	require.NoError(t, err)
	return node, store, dir
}

func extend(t *testing.T, node *chain.Chain, parent *block.Block, n int, step time.Duration, script []byte) *block.Block {
	t.Helper()
	when := parent.Header.Timestamp
	for i := 0; i < n; i++ {
		when = when.Add(step)
		parent = mineExpected(t, node, parent, when, script)
		require.NoError(t, node.AddBlock(parent))
	}
	return parent
}

func mineExpected(t *testing.T, node *chain.Chain, parent *block.Block, when time.Time, script []byte) *block.Block {
	t.Helper()
	height := parent.Header.Height + 1
	reward, err := node.BlockSubsidy(height)
	require.NoError(t, err)
	tx := &block.Transaction{
		Version: 1, LockTime: height,
		Outputs: []*block.TxOutput{{Value: reward, ScriptPubKey: append([]byte(nil), script...)}},
	}
	tx.Hash = tx.CalculateHash()
	mined := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: append([]byte(nil), parent.CalculateHash()...),
			Timestamp: when, Height: height,
		},
		Transactions: []*block.Transaction{tx},
	}
	diff, err := node.GetConsensus().ExpectedDifficulty(parent)
	require.NoError(t, err)
	mined.Header.Difficulty = diff
	mined.Header.MerkleRoot = mined.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(mined, nil))
	return mined
}

func blockPoint(b *block.Block) BlockPoint {
	var hash [32]byte
	copy(hash[:], b.CalculateHash())
	return BlockPoint{Height: b.Header.Height, Hash: hash}
}

func networkOf(t *testing.T, node *chain.Chain) [32]byte {
	t.Helper()
	network, err := newChainHistory(node).Network()
	require.NoError(t, err)
	return network
}
