package chain

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"testing"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

type sampleMetric struct {
	ns     int64
	bytes  uint64
	allocs uint64
}

func summarizeSamples(samples []sampleMetric) (medNs, minNs, maxNs int64, medB, minB, maxB, medA, minA, maxA uint64) {
	n := len(samples)
	ns := make([]int64, n)
	bs := make([]uint64, n)
	as := make([]uint64, n)
	for i, s := range samples {
		ns[i] = s.ns
		bs[i] = s.bytes
		as[i] = s.allocs
	}
	sort.Slice(ns, func(i, j int) bool { return ns[i] < ns[j] })
	sort.Slice(bs, func(i, j int) bool { return bs[i] < bs[j] })
	sort.Slice(as, func(i, j int) bool { return as[i] < as[j] })
	mid := n / 2
	return ns[mid], ns[0], ns[n-1], bs[mid], bs[0], bs[n-1], as[mid], as[0], as[n-1]
}

func benchDeterministicKey(seedByte byte) *crypto_utils.TestKeyPair {
	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = seedByte
	}
	priv, pub := btcec.PrivKeyFromBytes(seed)
	h := sha256.Sum256(pub.SerializeUncompressed())
	addr := hex.EncodeToString(h[len(h)-20:])
	return &crypto_utils.TestKeyPair{
		PrivateKey: priv,
		PublicKey:  pub,
		Address:    addr,
	}
}

func copyStoreDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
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

// buildDurableFixture builds a durable file-backed chain with exact UTXO cardinality
// targetUTXOs via actual Chain.AddBlock calls using fixed easy difficulty
// (easyConsensus), plus an identical deterministic signed transaction-bearing
// candidate block ready for Chain.AddBlock.
func buildDurableFixture(b *testing.B, targetUTXOs int) (string, uint64, *block.Block) {
	b.Helper()
	t := &testing.T{}
	if targetUTXOs < 2 {
		b.Fatalf("targetUTXOs must be >= 2, got %d", targetUTXOs)
	}
	storeDir := filepath.Join(b.TempDir(), fmt.Sprintf("fixture-%d", targetUTXOs))
	st, err := storage.NewStorage(&storage.StorageConfig{DataDir: storeDir})
	require.NoError(b, err)
	ch, err := NewChain(DefaultChainConfig(), easyConsensus(), st)
	require.NoError(b, err)

	alice := benchDeterministicKey(0x11)
	bob := benchDeterministicKey(0x22)
	aliceScript, err := hex.DecodeString(alice.Address)
	require.NoError(b, err)
	bobScript, err := hex.DecodeString(bob.Address)
	require.NoError(b, err)

	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(ch.NetworkID())

	// Genesis creates 1 UTXO; remaining targetUTXOs-1 are added across parent blocks
	// with up to 1,000 outputs per coinbase so 100K/500K stay well within MaxBlockSize
	// and setup budget while exercising real Chain.AddBlock and durable storage.
	const perBlock = 1000
	remaining := targetUTXOs - 1
	numBlocks := (remaining + perBlock - 1) / perBlock

	var lastSpendableValue uint64
	for h := 1; h <= numBlocks; h++ {
		parent := ch.GetBestBlock()
		diff := difficultyAfter(t, ch, parent)
		nOut := perBlock
		if h == numBlocks {
			nOut = remaining - (numBlocks-1)*perBlock
		}
		outs := make([]*block.TxOutput, nOut)
		if h == numBlocks {
			firstVal := consensus.DevNetInitialSubsidy - uint64(nOut-1)
			lastSpendableValue = firstVal
			outs[0] = &block.TxOutput{Value: firstVal, ScriptPubKey: append([]byte(nil), aliceScript...)}
			for j := 1; j < nOut; j++ {
				sc := make([]byte, 20)
				binary.BigEndian.PutUint32(sc[0:4], uint32(h))
				binary.BigEndian.PutUint32(sc[4:8], uint32(j))
				outs[j] = &block.TxOutput{Value: 1, ScriptPubKey: sc}
			}
		} else {
			each := consensus.DevNetInitialSubsidy / uint64(nOut)
			remVal := consensus.DevNetInitialSubsidy - each*uint64(nOut)
			for j := 0; j < nOut; j++ {
				val := each
				if j == 0 {
					val += remVal
				}
				sc := make([]byte, 20)
				binary.BigEndian.PutUint32(sc[0:4], uint32(h))
				binary.BigEndian.PutUint32(sc[4:8], uint32(j))
				outs[j] = &block.TxOutput{Value: val, ScriptPubKey: sc}
			}
		}
		cb := &block.Transaction{
			Version:  1,
			LockTime: uint64(h),
			Outputs:  outs,
		}
		cb.Hash = cb.CalculateHash()
		mb := &block.Block{
			Header: &block.Header{
				Version:       1,
				PrevBlockHash: parent.CalculateHash(),
				Timestamp:     parent.Header.Timestamp.Add(time.Second),
				Difficulty:    diff,
				Height:        uint64(h),
			},
			Transactions: []*block.Transaction{cb},
		}
		mb.Header.MerkleRoot = mb.CalculateMerkleRoot()
		require.NoError(b, ch.GetConsensus().MineBlock(mb, nil))
		require.NoError(b, ch.AddBlock(mb))
	}

	require.Equal(b, targetUTXOs, ch.UTXOSet.GetUTXOCount())
	parent := ch.GetBestBlock()
	parentHeight := ch.GetHeight()

	fixtureDir := os.Getenv("ADRENO_FIXTURE_DIR")
	if fixtureDir == "" {
		fixtureDir = filepath.Join(b.TempDir(), "adreno-fixtures")
	}
	_ = os.MkdirAll(fixtureDir, 0755)
	cachePath := filepath.Join(fixtureDir, fmt.Sprintf("candidate-%d.block", targetUTXOs))

	// Reuse a serialized candidate block across configurations when present.
	if data, err := os.ReadFile(cachePath); err == nil {
		cand := &block.Block{}
		if err := cand.Deserialize(data); err == nil && len(cand.Header.PrevBlockHash) > 0 {
			if bytes.Equal(cand.Header.PrevBlockHash, parent.CalculateHash()) {
				require.NoError(b, st.Close())
				return storeDir, parentHeight, cand
			}
		}
	}

	const fee = uint64(1000)
	spend := signedSpend(t, keys, alice, parent.Transactions[0].Hash, bobScript, lastSpendableValue-fee, fee)
	nextDiff := difficultyAfter(t, ch, parent)
	subsidy, err := ch.BlockSubsidy(parentHeight + 1)
	require.NoError(b, err)
	candidate := blockWithSpend(t, parent, parentHeight+1, nextDiff, parent.Header.Timestamp.Add(time.Second), subsidy+fee, spend)
	mineTestBlock(candidate, candidate.Header.Difficulty)

	if data, err := candidate.Serialize(); err == nil {
		_ = os.WriteFile(cachePath, data, 0644)
	}

	require.NoError(b, st.Close())
	return storeDir, parentHeight, candidate
}

func benchmarkPopulations(b *testing.B) []int {
	if raw := os.Getenv("ADRENO_BENCH_POP"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 2 {
			b.Fatalf("invalid ADRENO_BENCH_POP %q", raw)
		}
		return []int{v}
	}
	if os.Getenv("ADRENO_BENCH_500K") == "1" {
		return []int{1000, 10000, 100000, 500000}
	}
	return []int{1000, 10000, 100000}
}

func BenchmarkGate2AddBlock(b *testing.B) {
	for _, pop := range benchmarkPopulations(b) {
		storeDir, parentHeight, candidate := buildDurableFixture(b, pop)
		candHash := hex.EncodeToString(candidate.CalculateHash())
		b.Run(fmt.Sprintf("utxos=%d", pop), func(b *testing.B) {
			samples := make([]sampleMetric, 0, b.N)
			workRoot := b.TempDir()
			var tipHex, digestHex string
			var outstanding uint64
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				sampleDir := filepath.Join(workRoot, fmt.Sprintf("s%d", i))
				if err := copyStoreDir(storeDir, sampleDir); err != nil {
					b.Fatal(err)
				}
				st, err := storage.NewStorage(&storage.StorageConfig{DataDir: sampleDir})
				if err != nil {
					b.Fatal(err)
				}
				ch, err := NewChain(DefaultChainConfig(), easyConsensus(), st)
				if err != nil {
					b.Fatal(err)
				}
				if ch.UTXOSet.GetUTXOCount() != pop || ch.GetHeight() != parentHeight {
					b.Fatalf("verified state mismatch: utxos=%d want=%d height=%d want=%d", ch.UTXOSet.GetUTXOCount(), pop, ch.GetHeight(), parentHeight)
				}
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)

				b.StartTimer()
				t0 := time.Now()
				err = ch.AddBlock(candidate)
				dt := time.Since(t0)
				b.StopTimer()

				runtime.ReadMemStats(&m1)
				if err != nil {
					b.Fatal(err)
				}
				if ch.GetHeight() != parentHeight+1 || ch.UTXOSet.GetUTXOCount() != pop+1 {
					b.Fatalf("post-AddBlock mismatch: height=%d utxos=%d want=%d", ch.GetHeight(), ch.UTXOSet.GetUTXOCount(), pop+1)
				}
				dig, err := ch.StateDigest()
				if err != nil {
					b.Fatal(err)
				}
				tot, err := ch.TotalValue()
				if err != nil {
					b.Fatal(err)
				}
				tipHex = hex.EncodeToString(ch.GetTipHash())
				digestHex = hex.EncodeToString(dig)
				outstanding = tot
				_ = st.Close()
				_ = os.RemoveAll(sampleDir)
				samples = append(samples, sampleMetric{
					ns:     dt.Nanoseconds(),
					bytes:  m1.TotalAlloc - m0.TotalAlloc,
					allocs: m1.Mallocs - m0.Mallocs,
				})
			}
			medNs, minNs, maxNs, medB, minB, maxB, medA, minA, maxA := summarizeSamples(samples)
			b.ReportMetric(float64(medNs), "median_ns/op")
			b.ReportMetric(float64(medB), "median_B/op")
			b.ReportMetric(float64(medA), "median_allocs/op")
			b.Logf("addblock utxos=%d candidate=%s tip=%s digest=%s outstanding=%d samples=%d latency_ns(med=%d min=%d max=%d) bytes(med=%d min=%d max=%d) allocs(med=%d min=%d max=%d)",
				pop, candHash[:16], tipHex[:16], digestHex[:16], outstanding, len(samples), medNs, minNs, maxNs, medB, minB, maxB, medA, minA, maxA)
		})
	}
}

func BenchmarkGate2FeeStaging(b *testing.B) {
	for _, pop := range benchmarkPopulations(b) {
		storeDir, parentHeight, candidate := buildDurableFixture(b, pop)
		candHash := hex.EncodeToString(candidate.CalculateHash())
		st, err := storage.NewStorage(&storage.StorageConfig{DataDir: storeDir})
		if err != nil {
			b.Fatal(err)
		}
		ch, err := NewChain(DefaultChainConfig(), easyConsensus(), st)
		if err != nil {
			b.Fatal(err)
		}
		if ch.UTXOSet.GetUTXOCount() != pop || ch.GetHeight() != parentHeight {
			b.Fatalf("verified state mismatch: utxos=%d want=%d height=%d want=%d", ch.UTXOSet.GetUTXOCount(), pop, ch.GetHeight(), parentHeight)
		}
		b.Run(fmt.Sprintf("utxos=%d", pop), func(b *testing.B) {
			samples := make([]sampleMetric, 0, b.N)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				b.StartTimer()
				t0 := time.Now()
				fees, err := ch.blockFees(ch.UTXOSet, candidate)
				dt := time.Since(t0)
				b.StopTimer()
				runtime.ReadMemStats(&m1)
				if err != nil || fees != 1000 {
					b.Fatalf("blockFees failed: fees=%d err=%v", fees, err)
				}
				samples = append(samples, sampleMetric{
					ns:     dt.Nanoseconds(),
					bytes:  m1.TotalAlloc - m0.TotalAlloc,
					allocs: m1.Mallocs - m0.Mallocs,
				})
			}
			medNs, minNs, maxNs, medB, minB, maxB, medA, minA, maxA := summarizeSamples(samples)
			b.ReportMetric(float64(medNs), "median_ns/op")
			b.ReportMetric(float64(medB), "median_B/op")
			b.ReportMetric(float64(medA), "median_allocs/op")
			b.Logf("feestaging utxos=%d candidate=%s samples=%d latency_ns(med=%d min=%d max=%d) bytes(med=%d min=%d max=%d) allocs(med=%d min=%d max=%d)",
				pop, candHash[:16], len(samples), medNs, minNs, maxNs, medB, minB, maxB, medA, minA, maxA)
		})
		_ = st.Close()
	}
}
