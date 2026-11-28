package chain

import (
	"encoding/binary"
	"fmt"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/stretchr/testify/require"
)

// The unrelated UTXOs are synthetic. The timed workload is AddBlock with
// one valid coinbase and a file-backed store. Mining is setup.
func BenchmarkIndependentExtension(b *testing.B) {
	for _, population := range []int{100, 10000, 100000} {
		b.Run(fmt.Sprint(population), func(b *testing.B) {
			store, err := storage.NewStorage(&storage.StorageConfig{DataDir: b.TempDir()})
			require.NoError(b, err)
			b.Cleanup(func() { require.NoError(b, store.Close()) })
			node, err := NewChain(DefaultChainConfig(), easyConsensus(), store)
			require.NoError(b, err)
			initialCount := node.UTXOSet.GetUTXOCount()
			for i := 0; i < population; i++ {
				hash := make([]byte, 32)
				binary.BigEndian.PutUint64(hash, uint64(i))
				node.UTXOSet.AddUTXO(utxo.NewUTXO(hash, 0, 1, []byte("benchmark-only"), "benchmark-only", false, 0))
			}
			require.Equal(b, population, node.UTXOSet.GetUTXOCount()-initialCount)
			parent := node.GetGenesisBlock()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				height := parent.Header.Height + 1
				value, err := node.BlockSubsidy(height)
				require.NoError(b, err)
				candidate := &block.Block{
					Header: &block.Header{
						Version: 1, PrevBlockHash: parent.CalculateHash(),
						Height: height, Difficulty: 1, Timestamp: parent.Header.Timestamp.Add(time.Second),
					},
					Transactions: []*block.Transaction{v1Coinbase(height, value)},
				}
				candidate.Header.MerkleRoot = candidate.CalculateMerkleRoot()
				mineTestBlock(candidate, 1)
				b.StartTimer()
				err = node.AddBlock(candidate)
				b.StopTimer()
				require.NoError(b, err)
				parent = candidate
				b.StartTimer()
			}
		})
	}
}
