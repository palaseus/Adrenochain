package sync

import (
	"context"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

// Equal cumulative work must be transferred and indexed. The incumbent tip stays.
func TestEqualWorkSyncIndexesCompetingBranch(t *testing.T) {
	leftStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer leftStore.Close()
	rightStore, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer rightStore.Close()

	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 100000
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	cfg.TargetBlockTime = 10 * time.Second
	left := newSyncChain(t, cfg, leftStore)
	right := newSyncChain(t, cfg, rightStore)
	require.Equal(t, left.GetGenesisBlock().CalculateHash(), right.GetGenesisBlock().CalculateHash())

	when := left.GetGenesisBlock().Header.Timestamp.Add(10 * time.Second)
	leftBlock := mineSyncBlock(t, left.GetGenesisBlock(), when, "equal-left")
	rightBlock := mineSyncBlock(t, right.GetGenesisBlock(), when, "equal-right")
	require.NoError(t, left.AddBlock(leftBlock))
	require.NoError(t, right.AddBlock(rightBlock))
	require.Equal(t, 0, left.ChainWork(left.GetTipHash()).Cmp(right.ChainWork(right.GetTipHash())))
	require.NotEqual(t, left.GetTipHash(), right.GetTipHash())

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	hostLeft := newSyncHost(t)
	hostRight := newSyncHost(t)
	leftSync := NewWorkSync(hostLeft, left)
	NewWorkSync(hostRight, right)
	require.NoError(t, hostLeft.Connect(ctx, peer.AddrInfo{ID: hostRight.ID(), Addrs: hostRight.Addrs()}))

	incumbent := append([]byte(nil), left.GetTipHash()...)
	require.NoError(t, leftSync.Pull(ctx, hostRight.ID()))

	require.Equal(t, incumbent, left.GetTipHash())
	require.Equal(t, uint64(1), left.GetHeight())
	competitor := right.GetTipHash()
	require.Positive(t, left.ChainWork(competitor).Sign())
	require.Equal(t, 0, left.ChainWork(incumbent).Cmp(left.ChainWork(competitor)))
	require.Equal(t, incumbent, left.GetBlockByHeight(1).CalculateHash())
}

func newSyncChain(t *testing.T, cfg *consensus.ConsensusConfig, store storage.StorageInterface) *chain.Chain {
	t.Helper()
	node, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	return node
}

func newSyncHost(t *testing.T) host.Host {
	t.Helper()
	node, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = node.Close() })
	return node
}

func mineSyncBlock(t *testing.T, parent *block.Block, when time.Time, script string) *block.Block {
	t.Helper()
	tx := &block.Transaction{
		Version:  1,
		LockTime: parent.Header.Height + 1,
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
			Difficulty:    1,
			Height:        parent.Header.Height + 1,
		},
		Transactions: []*block.Transaction{tx},
	}
	mined.Header.MerkleRoot = mined.CalculateMerkleRoot()
	for nonce := uint64(0); nonce < 1000000; nonce++ {
		mined.Header.Nonce = nonce
		if consensus.ProofOfWorkMet(mined.CalculateHash(), 1) {
			return mined
		}
	}
	t.Fatal("difficulty 1 block was not found")
	return nil
}
