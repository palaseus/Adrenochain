package mempool

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/stretchr/testify/require"
)

func BenchmarkIndependentEmptyReconcile(b *testing.B) {
	for _, population := range []int{100, 10000, 100000} {
		b.Run(fmt.Sprint(population), func(b *testing.B) {
			pool := NewMempool(DefaultMempoolConfig())
			for i := 0; i < population; i++ {
				hash := make([]byte, 32)
				binary.BigEndian.PutUint64(hash, uint64(i))
				pool.utxoSet.AddUTXO(utxo.NewUTXO(hash, 0, 1, []byte("benchmark-only"), "benchmark-only", false, 0))
			}
			require.Equal(b, population, pool.utxoSet.GetUTXOCount())
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				require.NoError(b, pool.CanonicalCommitted(chain.CanonicalChange{}))
			}
		})
	}
}

// This isolates graph and selection work from signatures and disk. The
// fixture sizes are declared policy sizes. Each entry is independently priced.
func BenchmarkIndependentEvictionPlan(b *testing.B) {
	for _, count := range []int{10, 100, 400} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			const size = 250
			pool := NewMempool(DefaultMempoolConfig())
			for i := 0; i < count; i++ {
				hash := make([]byte, 32)
				binary.BigEndian.PutUint64(hash, uint64(i))
				tx := &block.Transaction{Hash: hash}
				pool.indexEntry(string(hash), &TransactionEntry{Transaction: tx, Size: size, Fee: 1000})
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				plan, ok := pool.capacityPlan(uint64(count*size), func(*TransactionEntry) bool { return true })
				require.True(b, ok)
				require.Len(b, plan, count)
			}
		})
	}
}

// Each resident is a validated, independent V1 spend. Existing pool policy
// and signature verification remain enabled during reconciliation.
func BenchmarkIndependentResidentReconcile(b *testing.B) {
	for _, count := range []int{1, 50, 300} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			network := bytes.Repeat([]byte{3}, 32)
			priv, pub := btcec.PrivKeyFromBytes(bytes.Repeat([]byte{1}, 32))
			program := hash160(pub.SerializeUncompressed())
			pool := NewMempool(DefaultMempoolConfig())
			require.NoError(b, pool.utxoSet.BindNetwork(network))
			for i := 0; i < count; i++ {
				hash := make([]byte, 32)
				binary.BigEndian.PutUint64(hash, uint64(i))
				tx := signedReviewSpend(b, network, priv, hash, program, 9000)
				pool.utxoSet.AddUTXO(utxo.NewUTXO(hash, 0, 10000, program, fmt.Sprintf("%x", program), false, 0))
				require.NoError(b, pool.AddTransaction(tx))
			}
			require.Equal(b, count, pool.GetTransactionCount())
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				require.NoError(b, pool.CanonicalCommitted(chain.CanonicalChange{}))
			}
			b.StopTimer()
			require.Equal(b, count, pool.GetTransactionCount())
		})
	}
}

func signedReviewSpend(t testing.TB, network []byte, key *btcec.PrivateKey, prev, program []byte, value uint64) *block.Transaction {
	t.Helper()
	tx := &block.Transaction{
		Version: 1, Fee: 1000,
		Inputs:  []*block.TxInput{{PrevTxHash: prev}},
		Outputs: []*block.TxOutput{{Value: value, ScriptPubKey: program}},
	}
	digest, err := block.SigningDigest(tx, 0, network)
	require.NoError(t, err)
	tx.Inputs[0].ScriptSig = append(key.PubKey().SerializeUncompressed(), ecdsa.SignCompact(key, digest, false)[1:]...)
	tx.Hash = tx.CalculateHash()
	return tx
}

func TestIndependentSparseViewMatchesFullReplay(t *testing.T) {
	network := bytes.Repeat([]byte{3}, 32)
	priv, pub := btcec.PrivKeyFromBytes(bytes.Repeat([]byte{1}, 32))
	program := hash160(pub.SerializeUncompressed())
	address := fmt.Sprintf("%x", program)
	canonical := utxo.NewUTXOSet()
	require.NoError(t, canonical.BindNetwork(network))
	base := bytes.Repeat([]byte{2}, 32)
	for i := uint32(0); i < 100; i++ {
		canonical.AddUTXO(utxo.NewUTXO(base, i, 10000, program, address, false, 0))
	}
	parent := signedReviewSpend(t, network, priv, base, program, 9000)
	child := signedReviewSpend(t, network, priv, parent.Hash, program, 8000)
	sparse, err := canonical.AdmissionView([]*block.Transaction{parent, child})
	require.NoError(t, err)
	full := canonical.Clone()
	require.Equal(t, 1, sparse.GetUTXOCount())
	for _, tx := range []*block.Transaction{parent, child} {
		for _, state := range []*utxo.UTXOSet{sparse, full} {
			require.NoError(t, state.ValidateTransaction(tx))
			require.NoError(t, state.ApplyBlock(&block.Block{Header: &block.Header{}, Transactions: []*block.Transaction{tx}}))
		}
		require.Equal(t, full.GetBalance(address), sparse.GetBalance(address))
	}
	require.Equal(t, full.GetUTXO(child.Hash, 0), sparse.GetUTXO(child.Hash, 0))
	require.Equal(t, 100, canonical.GetUTXOCount())
	require.NotNil(t, canonical.GetUTXO(base, 0))
	require.Nil(t, canonical.GetUTXO(child.Hash, 0))
}
