package chain

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/palaseus/adrenochain/pkg/storage"
)

func copyDir(b *testing.B, src, dst string) error {
	b.Helper()
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
}

func buildParentChain(b *testing.B, n int) (string, *block.Block) {
	t := &testing.T{}
	dir := b.TempDir()
	st, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	if err != nil {
		b.Fatal(err)
	}
	cfg := DefaultChainConfig()
	cons := testConsensusConfig()
	ch, err := NewChain(cfg, cons, st)
	if err != nil {
		b.Fatal(err)
	}
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(ch.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	if err != nil {
		b.Fatal(err)
	}
	genesis := ch.GetGenesisBlock()
	for h := 1; h <= n; h++ {
		parent := ch.GetBestBlock()
		if parent == nil {
			parent = genesis
		}
		diff := difficultyAfter(t, ch, parent)
		mb := minedValueBlock(parent, uint64(h), diff, parent.Header.Timestamp.Add(time.Second), "cb", consensus.DevNetInitialSubsidy)
		mb.Transactions[0].Outputs[0].ScriptPubKey = append([]byte(nil), script...)
		mb.Transactions[0].Hash = mb.Transactions[0].CalculateHash()
		mb.Header.MerkleRoot = mb.CalculateMerkleRoot()
		if err := ch.GetConsensus().MineBlock(mb, nil); err != nil {
			b.Fatalf("mine parent %d: %v", h, err)
		}
		if err := ch.AddBlock(mb); err != nil {
			b.Fatalf("add parent %d: %v", h, err)
		}
	}
	if ch.UTXOSet.GetUTXOCount() != n+1 {
		b.Fatalf("cardinality %d != %d", ch.UTXOSet.GetUTXOCount(), n+1)
	}
	subsidy, _ := ch.BlockSubsidy(uint64(n + 1))
	fee := uint64(1000)
	spend := signedSpend(t, keys, alice, ch.GetBestBlock().Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	parent := ch.GetBestBlock()
	next := difficultyAfter(t, ch, parent)
	block := blockWithSpend(t, parent, uint64(n+1), next, parent.Header.Timestamp.Add(time.Second), subsidy+fee, spend)
	mineTestBlock(block, block.Header.Difficulty)
	return dir, block
}

func BenchmarkChainAddBlockFeeStaging(b *testing.B) {
	for _, n := range []int{999} {
		storeDir, blk := buildParentChain(b, n)
		b.Run("n=999", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				dir := b.TempDir()
				copyDir(b, storeDir, dir)
				st, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
				if err != nil {
					b.Fatal(err)
				}
				chain, err := NewChain(DefaultChainConfig(), testConsensusConfig(), st)
				if err != nil {
					b.Fatal(err)
				}
				if chain.GetHeight() != uint64(n) {
					b.Fatalf("reconstructed height %d != %d", chain.GetHeight(), n)
				}
				b.StartTimer()
				if err := chain.AddBlock(blk); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
