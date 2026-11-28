package mempool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/stretchr/testify/require"
)

// auditFocusedPool independently reconstructs input reservations and output
// producers from the residents, then replays pending spends in a full view.
func auditFocusedPool(pool *Mempool) error {
	pool.mu.RLock()
	defer pool.mu.RUnlock()
	pending := make(map[string]*TransactionEntry)
	intents := make(map[string]*TransactionEntry)
	spends := make(map[pendingOutpoint]int)
	var size uint64
	for id, entry := range pool.transactions {
		tx := entry.Transaction
		if id != string(tx.Hash) || !bytes.Equal(tx.Hash, tx.CalculateHash()) {
			return fmt.Errorf("envelope identity mismatch")
		}
		calculatedSize := uint64(28)
		for _, input := range tx.Inputs {
			calculatedSize += 40 + uint64(len(input.ScriptSig))
		}
		for _, output := range tx.Outputs {
			calculatedSize += 8 + uint64(len(output.ScriptPubKey))
		}
		if entry.Size != calculatedSize {
			return fmt.Errorf("resident size mismatch")
		}
		size += calculatedSize
		producer := id
		if pool.utxoSet.NativeV2() {
			intent, err := nativev2.IntentOf(pool.utxoSet.NetworkID(), tx)
			if err != nil {
				return err
			}
			producer = string(intent[:])
			intents[producer] = entry
		}
		if _, exists := pending[producer]; exists {
			return fmt.Errorf("duplicate producer")
		}
		pending[producer] = entry
		for _, input := range tx.Inputs {
			outpoint := pendingOutpoint{string(input.PrevTxHash), input.PrevTxIndex}
			if spends[outpoint] != 0 {
				return fmt.Errorf("duplicate resident spend")
			}
			spends[outpoint]++
		}
	}
	if size != pool.currentSize || size > pool.maxSize {
		return fmt.Errorf("byte accounting mismatch")
	}
	if !reflect.DeepEqual(intents, pool.byIntent) || !reflect.DeepEqual(spends, pool.spentByResidents) {
		return fmt.Errorf("derived index mismatch")
	}
	if pool.byFee.Len() != len(pending) || pool.byTime.Len() != len(pending) {
		return fmt.Errorf("heap length mismatch")
	}
	for id, entry := range pool.transactions {
		if entry.feeIndex < 0 || entry.feeIndex >= len(pending) || (*pool.byFee)[entry.feeIndex] != entry ||
			entry.timeIndex < 0 || entry.timeIndex >= len(pending) || (*pool.byTime)[entry.timeIndex] != entry {
			return fmt.Errorf("heap backreference mismatch for %x", id)
		}
		if entry.feeIndex > 0 && pool.byFee.Less(entry.feeIndex, (entry.feeIndex-1)/2) ||
			entry.timeIndex > 0 && pool.byTime.Less(entry.timeIndex, (entry.timeIndex-1)/2) {
			return fmt.Errorf("heap ordering mismatch")
		}
	}
	state := pool.utxoSet.Clone()
	for len(pending) != 0 {
		before := len(pending)
		for id, entry := range pending {
			if err := state.ValidateTransaction(entry.Transaction); err != nil {
				continue
			}
			var in, out uint64
			for _, output := range entry.Transaction.Outputs {
				out += output.Value
			}
			for _, input := range entry.Transaction.Inputs {
				in += state.GetUTXO(input.PrevTxHash, input.PrevTxIndex).Value
			}
			if entry.Fee != in-out {
				return fmt.Errorf("fee differs from independent replay")
			}
			if err := state.ApplyBlock(&block.Block{Header: &block.Header{}, Transactions: []*block.Transaction{entry.Transaction}}); err != nil {
				return err
			}
			delete(pending, id)
		}
		if len(pending) == before {
			return fmt.Errorf("unresolved resident dependencies")
		}
	}
	return nil
}

func focusedFixture(t testing.TB) (*Mempool, *block.Transaction, *block.Transaction) {
	t.Helper()
	mp := NewMempool(DefaultMempoolConfig())
	network := bytes.Repeat([]byte{5}, 32)
	require.NoError(t, mp.utxoSet.BindNetwork(network))
	priv, pub := btcec.PrivKeyFromBytes(bytes.Repeat([]byte{2}, 32))
	program := hash160(pub.SerializeUncompressed())
	start := bytes.Repeat([]byte{6}, 32)
	mp.utxoSet.AddUTXO(utxo.NewUTXO(start, 0, 10000, program, fmt.Sprintf("%x", program), false, 0))
	parent := signedReviewSpend(t, network, priv, start, program, 9000)
	child := signedReviewSpend(t, network, priv, parent.Hash, program, 8000)
	return mp, parent, child
}

func TestFocusedRemovalAndConfirmation(t *testing.T) {
	for _, mode := range []string{"explicit", "expiry", "canonical", "canonical-explicit"} {
		t.Run(mode, func(t *testing.T) {
			mp, parent, child := focusedFixture(t)
			require.NoError(t, mp.AddTransaction(parent))
			require.NoError(t, mp.AddTransaction(child))
			require.NoError(t, auditFocusedPool(mp))
			switch mode {
			case "explicit":
				require.True(t, mp.RemoveTransaction(parent.Hash))
			case "expiry":
				mp.transactions[string(parent.Hash)].Timestamp = time.Now().Add(-2 * time.Hour)
				require.Equal(t, 2, mp.CleanupExpiredTransactions(time.Hour))
			case "canonical", "canonical-explicit":
				require.NoError(t, mp.utxoSet.ApplyBlock(&block.Block{Header: &block.Header{}, Transactions: []*block.Transaction{parent}}))
				if mode == "canonical-explicit" {
					require.True(t, mp.RemoveTransaction(parent.Hash))
				} else {
					require.NoError(t, mp.CanonicalCommitted(chain.CanonicalChange{Connected: []*block.Transaction{parent}}))
				}
				require.NotNil(t, mp.GetTransaction(child.Hash))
			}
			require.Nil(t, mp.GetTransaction(parent.Hash))
			if mode == "explicit" || mode == "expiry" {
				require.Nil(t, mp.GetTransaction(child.Hash))
				require.Empty(t, mp.GetTransactionsForBlock(mp.maxSize))
			}
			require.NoError(t, auditFocusedPool(mp))
		})
	}
}

func TestFocusedResidentOwnership(t *testing.T) {
	mp, parent, child := focusedFixture(t)
	require.NoError(t, mp.AddTransaction(parent))
	require.NoError(t, mp.AddTransaction(child))
	raw, err := json.Marshal(child)
	require.NoError(t, err)
	var original block.Transaction
	require.NoError(t, json.Unmarshal(raw, &original))
	snapshot := &original
	template := mp.GetTransactionsForBlock(mp.maxSize)
	require.Len(t, template, 2)
	require.Equal(t, parent.Hash, template[0].Hash)
	for _, tx := range []*block.Transaction{child, mp.GetTransaction(snapshot.Hash), template[1]} {
		tx.Hash[0] ^= 1
		tx.Inputs[0].PrevTxHash[0] ^= 1
		tx.Inputs[0].PrevTxIndex++
		tx.Inputs[0].ScriptSig[0] ^= 1
		tx.Outputs[0].Value++
		tx.Outputs[0].ScriptPubKey[0] ^= 1
		tx.Inputs[0] = nil
		tx.Outputs[0] = nil
		require.Equal(t, snapshot, mp.GetTransaction(snapshot.Hash))
		require.NoError(t, auditFocusedPool(mp))
	}
}

func TestFocusedRecoveryAncestorBoundary(t *testing.T) {
	node, keys, alice, script, common := fundedNode(t)
	pool := NewMempool(DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	node.SetCanonicalObserver(pool)

	var packageTxs []*block.Transaction
	previous := common.Transactions[0].Hash
	const fee = 1000
	for i := 1; i <= maxAdmissionAncestors+2; i++ {
		tx := signSpend(t, keys, alice, previous, script, consensus.DevNetInitialSubsidy-uint64(i*fee), fee)
		packageTxs = append(packageTxs, tx)
		previous = tx.Hash
		admission := pool.AddTransaction(tx)
		if i <= maxAdmissionAncestors+1 {
			require.NoError(t, admission)
		} else {
			require.ErrorContains(t, admission, "ancestor limit")
		}
		require.NoError(t, auditFocusedPool(pool))
	}
	light := mineSpendBlock(t, node, common, 2, 1, common.Header.Timestamp.Add(40*time.Second), consensus.DevNetInitialSubsidy, packageTxs[0])
	light.Transactions = append(light.Transactions, packageTxs[1:]...)
	light.Header.MerkleRoot = light.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(light, nil))
	require.NoError(t, node.AddBlock(light))
	require.Empty(t, pool.TransactionHashes())
	fast := mineCoinbase(t, node, common, 2, 1, common.Header.Timestamp.Add(time.Second), bytes.Repeat([]byte{0x75}, 20))
	require.NoError(t, node.AddBlock(fast))
	require.Equal(t, light.CalculateHash(), node.GetTipHash())
	diff, err := node.GetConsensus().ExpectedDifficulty(fast)
	require.NoError(t, err)
	winner := mineCoinbase(t, node, fast, 3, diff, fast.Header.Timestamp.Add(time.Second), bytes.Repeat([]byte{0x76}, 20))
	require.NoError(t, node.AddBlock(winner))
	require.Equal(t, winner.CalculateHash(), node.GetTipHash())
	require.Equal(t, maxAdmissionAncestors+1, pool.GetTransactionCount())
	require.Nil(t, pool.GetTransaction(packageTxs[len(packageTxs)-1].Hash))
	require.NoError(t, auditFocusedPool(pool))
}

func TestFocusedAncestorByteBoundary(t *testing.T) {
	pool, parent, child := focusedFixture(t)
	for _, bytes := range []uint64{maxAdmissionAncestorBytes - 1, maxAdmissionAncestorBytes, maxAdmissionAncestorBytes + 1} {
		entry := &TransactionEntry{Transaction: parent, Size: bytes}
		producer := func(id []byte) *TransactionEntry {
			if string(id) == string(parent.Hash) {
				return entry
			}
			return nil
		}
		_, _, err := pendingAncestors(child, pool.utxoSet, producer)
		if bytes > maxAdmissionAncestorBytes {
			require.ErrorContains(t, err, "ancestor limit")
		} else {
			require.NoError(t, err)
		}
	}
}

func TestFocusedInvariantSequences(t *testing.T) {
	rng := rand.New(rand.NewSource(104))
	mp, parent, child := focusedFixture(t)
	initial := mp.utxoSet.Clone()
	confirmed := initial.Clone()
	require.NoError(t, confirmed.ApplyBlock(&block.Block{Header: &block.Header{}, Transactions: []*block.Transaction{parent}}))
	parentCanonical := false
	var events []LifecycleEvent
	mp.SetLifecycleObserver(func(event LifecycleEvent) { events = append(events, event) })
	for i := 0; i < 100; i++ {
		switch rng.Intn(7) {
		case 0:
			_ = mp.AddTransaction(parent)
		case 1:
			_ = mp.AddTransaction(child)
		case 2:
			mp.RemoveTransaction(parent.Hash)
		case 3:
			mp.CleanupExpiredTransactions(-time.Second)
		case 4:
			require.NoError(t, mp.CanonicalCommitted(chain.CanonicalChange{Disconnected: []*block.Transaction{child, parent}}))
		case 5:
			mp.Clear()
		case 6:
			parentCanonical = !parentCanonical
			if parentCanonical {
				mp.utxoSet.Restore(confirmed)
				require.NoError(t, mp.CanonicalCommitted(chain.CanonicalChange{Connected: []*block.Transaction{parent}}))
			} else {
				mp.utxoSet.Restore(initial)
				require.NoError(t, mp.CanonicalCommitted(chain.CanonicalChange{Disconnected: []*block.Transaction{parent}}))
			}
		}
		require.NoError(t, auditFocusedPool(mp), "operation %d", i)
	}
	for i, event := range events {
		require.Equal(t, uint64(i+1), event.Sequence)
		require.NotEmpty(t, event.Tx)
	}
	mp.Clear()
	mp.utxoSet.Restore(initial)
	require.NoError(t, mp.AddTransaction(parent))
	mp.currentSize++
	require.ErrorContains(t, auditFocusedPool(mp), "byte accounting")
	mp.currentSize--
	mp.spentByResidents[pendingOutpoint{"unrelated", 0}]++
	require.ErrorContains(t, auditFocusedPool(mp), "derived index")
}

func BenchmarkFocusedOwnershipCopy(b *testing.B) {
	_, tx, _ := focusedFixture(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if copyTx := cloneTransaction(tx); len(copyTx.Hash) != 32 {
			b.Fatal("copy omitted identity")
		}
	}
}

func TestFocusedConcurrentIngressAndBlock(t *testing.T) {
	node, keys, alice, script, funded := fundedNode(t)
	pool := NewMempool(DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	node.SetCanonicalObserver(pool)
	const fee = 1000
	makeSpend := func(destination []byte) *block.Transaction {
		return signSpend(t, keys, alice, funded.Transactions[0].Hash, destination, consensus.DevNetInitialSubsidy-fee, fee)
	}
	resident := makeSpend(bytes.Repeat([]byte{0x22}, 20))
	confirmed := makeSpend(script)
	require.NoError(t, pool.AddTransaction(resident))
	candidate := mineSpendBlock(t, node, funded, 2, 1, funded.Header.Timestamp.Add(40*time.Second), consensus.DevNetInitialSubsidy, confirmed)
	competing := make([]*block.Transaction, 4)
	for i := range competing {
		competing[i] = makeSpend(bytes.Repeat([]byte{byte(i + 0x30)}, 20))
	}
	ready := make(chan struct{})
	stop := make(chan struct{})
	done := make(chan int, 4)
	started := make(chan struct{}, cap(done))
	for _, tx := range competing {
		go func(tx *block.Transaction) {
			<-ready
			_ = pool.AddTransaction(tx)
			started <- struct{}{}
			for i := 0; i < 40; i++ {
				select {
				case <-stop:
					done <- i
					return
				default:
					_ = pool.AddTransaction(tx)
				}
			}
			done <- 40
		}(tx)
	}
	close(ready)
	for i := 0; i < cap(done); i++ {
		<-started
	}
	err := node.AddBlock(candidate)
	close(stop)
	attempts := 0
	for i := 0; i < cap(done); i++ {
		attempts += <-done
	}
	t.Logf("admission attempts surrounding block commit: %d", attempts)
	require.NoError(t, err)
	require.Equal(t, candidate.CalculateHash(), node.GetTipHash())
	require.Nil(t, pool.GetTransaction(resident.Hash))
	require.Zero(t, pool.GetSize())
	require.NoError(t, auditFocusedPool(pool))

	fresh := signSpend(t, keys, alice, confirmed.Hash, script, consensus.DevNetInitialSubsidy-2*fee, fee)
	require.NoError(t, pool.AddTransaction(fresh))
	require.Equal(t, []*block.Transaction{fresh}, pool.GetTransactionsForBlock(pool.maxSize))
	require.NoError(t, auditFocusedPool(pool))
}

func TestFocusedCapacityAndConflictIndexes(t *testing.T) {
	node, keys, alice, script, first := fundedNode(t)
	difficulty, err := node.GetConsensus().ExpectedDifficulty(first)
	require.NoError(t, err)
	second := mineCoinbase(t, node, first, 2, difficulty, first.Header.Timestamp.Add(40*time.Second), script)
	require.NoError(t, node.AddBlock(second))
	source := first.Transactions[0].Hash
	const fee = 1000
	parent := signSpend(t, keys, alice, source, script, consensus.DevNetInitialSubsidy-fee, fee)
	child := signSpend(t, keys, alice, parent.Hash, script, consensus.DevNetInitialSubsidy-2*fee, fee)
	conflict := signSpend(t, keys, alice, source, script, consensus.DevNetInitialSubsidy-2*fee, 2*fee)
	higher := signSpend(t, keys, alice, second.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-3*fee, 3*fee)
	pool := NewMempool(DefaultMempoolConfig())
	pool.SetUTXOSet(node.UTXOSet)
	pool.maxSize = pool.calculateTransactionSize(parent) + pool.calculateTransactionSize(child)
	for _, tx := range []*block.Transaction{parent, child} {
		require.NoError(t, pool.AddTransaction(tx))
		require.NoError(t, auditFocusedPool(pool))
	}
	require.ErrorContains(t, pool.AddTransaction(conflict), "already spent")
	require.NoError(t, auditFocusedPool(pool))
	require.NoError(t, pool.AddTransaction(higher))
	require.Nil(t, pool.GetTransaction(child.Hash))
	require.NotNil(t, pool.GetTransaction(parent.Hash))
	require.NoError(t, auditFocusedPool(pool))
}

func TestFocusedRecoveryAncestorBytes(t *testing.T) {
	for _, size := range []int{(96 << 10) - 1, 96 << 10, (96 << 10) + 1} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			node, keys, alice, script, common := fundedNode(t)
			pool := NewMempool(DefaultMempoolConfig())
			pool.SetUTXOSet(node.UTXOSet)
			node.SetCanonicalObserver(pool)
			const fee = 100000
			const change = 1000
			value := consensus.DevNetInitialSubsidy - fee - change
			// Keep the spendable output conventional. An opaque fixture script
			// on a separate output makes the parent hit the exact policy size.
			const overhead = 28 + 40 + 129 + 8 + 20 + 8
			parent := keys.CreateSignedTransaction(
				[]*block.TxInput{{PrevTxHash: common.Transactions[0].Hash}},
				[]*block.TxOutput{
					{Value: value, ScriptPubKey: script},
					{Value: change, ScriptPubKey: bytes.Repeat([]byte{0x51}, size-overhead)},
				},
				map[string]*crypto_utils.TestKeyPair{alice.Address: alice}, fee,
			)
			parent.Hash = parent.CalculateHash()
			child := signSpend(t, keys, alice, parent.Hash, script, value-1000, 1000)
			require.Equal(t, uint64(size), pool.calculateTransactionSize(parent))
			require.LessOrEqual(t, uint64(size)+pool.calculateTransactionSize(child), pool.maxSize)
			require.NoError(t, pool.AddTransaction(parent))
			wantChild := size <= 96<<10
			if wantChild {
				require.NoError(t, pool.AddTransaction(child))
			} else {
				require.ErrorContains(t, pool.AddTransaction(child), "ancestor limit")
			}
			require.NoError(t, auditFocusedPool(pool))

			light := mineSpendBlock(t, node, common, 2, 1, common.Header.Timestamp.Add(40*time.Second), consensus.DevNetInitialSubsidy, parent)
			light.Transactions = append(light.Transactions, child)
			light.Header.MerkleRoot = light.CalculateMerkleRoot()
			require.NoError(t, node.GetConsensus().MineBlock(light, nil))
			require.NoError(t, node.AddBlock(light))
			require.Empty(t, pool.TransactionHashes())
			fast := mineCoinbase(t, node, common, 2, 1, common.Header.Timestamp.Add(time.Second), bytes.Repeat([]byte{0x75}, 20))
			require.NoError(t, node.AddBlock(fast))
			require.Equal(t, light.CalculateHash(), node.GetTipHash())
			diff, err := node.GetConsensus().ExpectedDifficulty(fast)
			require.NoError(t, err)
			winner := mineCoinbase(t, node, fast, 3, diff, fast.Header.Timestamp.Add(time.Second), bytes.Repeat([]byte{0x76}, 20))
			require.NoError(t, node.AddBlock(winner))
			require.Equal(t, winner.CalculateHash(), node.GetTipHash())
			require.NotNil(t, pool.GetTransaction(parent.Hash))
			require.Equal(t, wantChild, pool.GetTransaction(child.Hash) != nil)
			require.NoError(t, auditFocusedPool(pool))
		})
	}
}

func TestFocusedReadmissionAfterParentRemoval(t *testing.T) {
	pool, parent, child := focusedFixture(t)
	require.NoError(t, pool.AddTransaction(parent))
	require.NoError(t, pool.AddTransaction(child))
	require.True(t, pool.RemoveTransaction(parent.Hash))
	// Check both consequences before reintroducing the producer.
	if template := pool.GetTransactionsForBlock(pool.maxSize); len(template) != 0 {
		t.Errorf("template retained %d transaction(s) without their producer", len(template))
	}
	if size := pool.GetSize(); size != 0 {
		t.Errorf("resident bytes after parent removal: %d", size)
	}
	require.NoError(t, pool.AddTransaction(parent))

	key, _ := btcec.PrivKeyFromBytes(bytes.Repeat([]byte{2}, 32))
	alternate := signedReviewSpend(t, pool.utxoSet.NetworkID(), key, parent.Hash, parent.Outputs[0].ScriptPubKey, 7900)
	require.NoError(t, pool.AddTransaction(alternate))
	require.Equal(t, []*block.Transaction{parent, alternate}, pool.GetTransactionsForBlock(pool.maxSize))
	require.NoError(t, auditFocusedPool(pool))
}
