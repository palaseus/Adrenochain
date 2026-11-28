package mempool

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/pqauth"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/txauth"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"github.com/stretchr/testify/require"
)

// Two hedged ML-DSA witnesses of one intent must not both be admitted.
// The chain test package cannot import this package: mempool already imports chain.
func TestNativeV2HedgedWitnessConflictsInMempool(t *testing.T) {
	priv, pub := newSecp(t)
	program := hash160(pub)
	mlPub, mlPriv := newML(t)
	desc := mlDescriptor(t, mlPub)
	lock := commitOf(t, desc)

	cons := consensus.DefaultConsensusConfig()
	cons.DifficultyAdjustmentInterval = 100000
	cons.MinDifficulty = 1
	cons.MaxDifficulty = 256
	cons.TargetBlockTime = 10 * time.Second
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	cfg := chain.DefaultChainConfig()
	cfg.MonetaryPolicy = nativev2.Policy()
	cfg.V2CoinbaseProgram = append([]byte(nil), program...)
	node, err := chain.NewChain(cfg, cons, store)
	require.NoError(t, err)
	require.True(t, node.UTXOSet.NativeV2())

	subsidy, err := node.BlockSubsidy(1)
	require.NoError(t, err)
	genesis := node.GetGenesisBlock()
	coinbase := nativeCoinbase(t, 1, subsidy, txv2.OutLegacy, program)
	block1 := mineOn(t, node, genesis, genesis.Header.Timestamp.Add(time.Second), coinbase)
	require.NoError(t, node.AddBlock(block1))
	coinID, err := nativev2.IntentOf(node.NetworkID(), coinbase)
	require.NoError(t, err)

	created := signNative(t, node.NetworkID(), []admitInput{{
		prev: coinID[:], index: 0, prevOut: txv2.Output{Type: txv2.OutLegacy, Value: subsidy, Body: program},
		sec: txauth.Secrets{Secp: priv},
	}}, 400_000, txv2.Output{Type: txv2.OutMLDSA, Value: 600_000, Body: lock})
	pay, err := node.BlockSubsidy(2)
	require.NoError(t, err)
	block2 := mineOn(t, node, block1, block1.Header.Timestamp.Add(time.Second),
		nativeCoinbase(t, 2, pay, txv2.OutLegacy, program), created)
	require.NoError(t, node.AddBlock(block2))
	createdID, err := nativev2.IntentOf(node.NetworkID(), created)
	require.NoError(t, err)
	require.NotNil(t, node.UTXOSet.GetUTXO(createdID[:], 0))

	prev := txv2.Output{Type: txv2.OutMLDSA, Value: 600_000, Body: lock}
	sec := txauth.Secrets{ML: mlPriv, Descriptor: desc}
	out := txv2.Output{Type: txv2.OutLegacy, Value: 500_000, Body: program}
	first := signNative(t, node.NetworkID(), []admitInput{{prev: createdID[:], index: 0, prevOut: prev, sec: sec}}, 100_000, out)
	second := signNative(t, node.NetworkID(), []admitInput{{prev: createdID[:], index: 0, prevOut: prev, sec: sec}}, 100_000, out)
	firstIntent, err := nativev2.IntentOf(node.NetworkID(), first)
	require.NoError(t, err)
	secondIntent, err := nativev2.IntentOf(node.NetworkID(), second)
	require.NoError(t, err)
	require.Equal(t, firstIntent, secondIntent)
	require.NotEqual(t, first.CalculateHash(), second.CalculateHash())

	mp := NewMempool(&MempoolConfig{MaxSize: 1 << 20, MinFeeRate: 1, MaxTxSize: 1 << 20, TestMode: false})
	mp.SetUTXOSet(node.UTXOSet)
	require.NoError(t, mp.AddTransaction(first))
	require.ErrorContains(t, mp.AddTransaction(second), "intent already in mempool")
	require.Equal(t, first, mp.pendingProducer(firstIntent[:]).Transaction)
	require.Nil(t, mp.pendingProducer(first.Hash))
	bad := cloneAdmit(first)
	bad.Inputs[0].ScriptSig[len(bad.Inputs[0].ScriptSig)-1] ^= 1
	bad.Hash = bad.CalculateHash()
	require.Error(t, mp.AddTransaction(bad))
	require.NotNil(t, node.UTXOSet.GetUTXO(createdID[:], 0))
}

// A child may spend a validated pending IntentID. Envelope hashes still
// address resident entries and cannot be used as Native V2 outpoints.
func TestNativeV2ChildUsesValidatedPendingParent(t *testing.T) {
	priv, pub := newSecp(t)
	program := hash160(pub)
	mlPub, mlPriv := newML(t)
	desc := mlDescriptor(t, mlPub)
	lock := commitOf(t, desc)
	cons := consensus.DefaultConsensusConfig()
	cons.DifficultyAdjustmentInterval = 100000
	cons.MinDifficulty = 1
	cons.MaxDifficulty = 256
	cons.TargetBlockTime = 10 * time.Second
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	cfg := chain.DefaultChainConfig()
	cfg.MonetaryPolicy = nativev2.Policy()
	cfg.V2CoinbaseProgram = append([]byte(nil), program...)
	node, err := chain.NewChain(cfg, cons, store)
	require.NoError(t, err)

	subsidy, err := node.BlockSubsidy(1)
	require.NoError(t, err)
	genesis := node.GetGenesisBlock()
	coinbase := nativeCoinbase(t, 1, subsidy, txv2.OutLegacy, program)
	block1 := mineOn(t, node, genesis, genesis.Header.Timestamp.Add(time.Second), coinbase)
	require.NoError(t, node.AddBlock(block1))
	coinID, err := nativev2.IntentOf(node.NetworkID(), coinbase)
	require.NoError(t, err)
	fund := signNative(t, node.NetworkID(), []admitInput{{
		prev: coinID[:], index: 0, prevOut: txv2.Output{Type: txv2.OutLegacy, Value: subsidy, Body: program},
		sec: txauth.Secrets{Secp: priv},
	}}, 400_000, txv2.Output{Type: txv2.OutMLDSA, Value: 600_000, Body: lock})
	pay, err := node.BlockSubsidy(2)
	require.NoError(t, err)
	block2 := mineOn(t, node, block1, block1.Header.Timestamp.Add(time.Second),
		nativeCoinbase(t, 2, pay, txv2.OutLegacy, program), fund)
	require.NoError(t, node.AddBlock(block2))
	fundID, err := nativev2.IntentOf(node.NetworkID(), fund)
	require.NoError(t, err)

	parent := signNative(t, node.NetworkID(), []admitInput{{
		prev: fundID[:], index: 0, prevOut: txv2.Output{Type: txv2.OutMLDSA, Value: 600_000, Body: lock},
		sec: txauth.Secrets{ML: mlPriv, Descriptor: desc},
	}}, 100_000, txv2.Output{Type: txv2.OutLegacy, Value: 500_000, Body: program})
	parentIntent, err := nativev2.IntentOf(node.NetworkID(), parent)
	require.NoError(t, err)
	require.NotEqual(t, parentIntent[:], parent.CalculateHash())
	child := signNative(t, node.NetworkID(), []admitInput{{
		prev: parentIntent[:], index: 0, prevOut: txv2.Output{Type: txv2.OutLegacy, Value: 500_000, Body: program},
		sec: txauth.Secrets{Secp: priv},
	}}, 2_000, txv2.Output{Type: txv2.OutLegacy, Value: 498_000, Body: program})

	mp := NewMempool(&MempoolConfig{MaxSize: 1 << 20, MinFeeRate: 1, MaxTxSize: 1 << 20, TestMode: false})
	mp.SetUTXOSet(node.UTXOSet)
	err = mp.AddTransaction(child)
	require.Error(t, err)
	require.Contains(t, err.Error(), "missing output")
	bad := *parent
	badInput := *parent.Inputs[0]
	badInput.ScriptSig = append([]byte(nil), badInput.ScriptSig...)
	badInput.ScriptSig[len(badInput.ScriptSig)-1] ^= 1
	bad.Inputs = []*block.TxInput{&badInput}
	bad.Hash = bad.CalculateHash()
	require.Error(t, mp.AddTransaction(&bad))
	require.ErrorContains(t, mp.AddTransaction(child), "missing output")
	require.NoError(t, mp.AddTransaction(parent))
	wrongOutpoint := signNative(t, node.NetworkID(), []admitInput{{
		prev: parent.Hash, prevOut: txv2.Output{Type: txv2.OutLegacy, Value: 500_000, Body: program},
		sec: txauth.Secrets{Secp: priv},
	}}, 2_000, txv2.Output{Type: txv2.OutLegacy, Value: 498_000, Body: program})
	require.ErrorContains(t, mp.AddTransaction(wrongOutpoint), "missing output")
	require.NoError(t, mp.AddTransaction(child))
	require.ErrorContains(t, mp.AddTransaction(child), "already in mempool")
	require.Nil(t, node.UTXOSet.GetUTXO(parentIntent[:], 0))
	require.Equal(t, []*block.Transaction{parent, child}, mp.GetTransactionsForBlock(1<<20))
	conflict := signNative(t, node.NetworkID(), []admitInput{{
		prev: parentIntent[:], prevOut: txv2.Output{Type: txv2.OutLegacy, Value: 500000, Body: program},
		sec: txauth.Secrets{Secp: priv},
	}}, 3000, txv2.Output{Type: txv2.OutLegacy, Value: 497000, Body: program})
	require.ErrorContains(t, mp.AddTransaction(conflict), "already spent in mempool")
	limited := NewMempool(&MempoolConfig{MaxSize: mp.calculateTransactionSize(parent), MinFeeRate: 1, MaxTxSize: 1 << 20})
	limited.SetUTXOSet(node.UTXOSet)
	require.NoError(t, limited.AddTransaction(parent))
	require.Error(t, limited.AddTransaction(child))
	require.NotNil(t, limited.GetTransaction(parent.Hash))
	require.Nil(t, limited.GetTransaction(child.Hash))
	deep := NewMempool(&MempoolConfig{MaxSize: 1 << 20, MinFeeRate: 1, MaxTxSize: 1 << 20})
	deep.SetUTXOSet(node.UTXOSet)
	require.NoError(t, deep.AddTransaction(parent))
	prev, value := parentIntent, uint64(500000)
	for depth := 1; depth <= maxAdmissionAncestors+1; depth++ {
		spend := signNative(t, node.NetworkID(), []admitInput{{prev: prev[:],
			prevOut: txv2.Output{Type: txv2.OutLegacy, Value: value, Body: program},
			sec:     txauth.Secrets{Secp: priv},
		}}, 2000, txv2.Output{Type: txv2.OutLegacy, Value: value - 2000, Body: program})
		if depth > maxAdmissionAncestors {
			require.ErrorContains(t, deep.AddTransaction(spend), "ancestor limit")
			break
		}
		require.NoError(t, deep.AddTransaction(spend))
		prev, err = nativev2.IntentOf(node.NetworkID(), spend)
		require.NoError(t, err)
		value -= 2000
	}
	require.True(t, mp.RemoveTransaction(child.Hash))
	require.True(t, mp.RemoveTransaction(parent.Hash))
	require.Nil(t, mp.pendingProducer(parentIntent[:]))
	require.ErrorContains(t, mp.AddTransaction(child), "missing output")
	require.NoError(t, mp.AddTransaction(parent))
	require.Equal(t, 1, mp.CleanupExpiredTransactions(-time.Second))
	require.Empty(t, mp.byIntent)
	require.NoError(t, mp.AddTransaction(parent))
	mp.Clear()
	require.Empty(t, mp.byIntent)

	next, err := node.BlockSubsidy(3)
	require.NoError(t, err)
	block3 := mineOn(t, node, block2, block2.Header.Timestamp.Add(time.Second),
		nativeCoinbase(t, 3, next, txv2.OutLegacy, program), parent)
	require.NoError(t, node.AddBlock(block3))
	require.NotNil(t, node.UTXOSet.GetUTXO(parentIntent[:], 0))
	require.NoError(t, mp.AddTransaction(child))
	require.NotNil(t, mp.GetTransaction(child.CalculateHash()))
}

func TestRecoveredNativeChildFollowsParent(t *testing.T) {
	priv, pub := newSecp(t)
	program := hash160(pub)
	mlPub, mlPriv := newML(t)
	desc := mlDescriptor(t, mlPub)
	lock := commitOf(t, desc)
	cons := consensus.DefaultConsensusConfig()
	cons.DifficultyAdjustmentInterval = 100000
	cons.MinDifficulty = 1
	cons.MaxDifficulty = 256
	cons.TargetBlockTime = 10 * time.Second
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	cfg := chain.DefaultChainConfig()
	cfg.MonetaryPolicy = nativev2.Policy()
	cfg.V2CoinbaseProgram = append([]byte(nil), program...)
	node, err := chain.NewChain(cfg, cons, store)
	require.NoError(t, err)
	subsidy, err := node.BlockSubsidy(1)
	require.NoError(t, err)
	genesis := node.GetGenesisBlock()
	coinbase := nativeCoinbase(t, 1, subsidy, txv2.OutLegacy, program)
	block1 := mineOn(t, node, genesis, genesis.Header.Timestamp.Add(time.Second), coinbase)
	require.NoError(t, node.AddBlock(block1))
	coinID, err := nativev2.IntentOf(node.NetworkID(), coinbase)
	require.NoError(t, err)
	fund := signNative(t, node.NetworkID(), []admitInput{{
		prev: coinID[:], index: 0, prevOut: txv2.Output{Type: txv2.OutLegacy, Value: subsidy, Body: program},
		sec: txauth.Secrets{Secp: priv},
	}}, 400_000, txv2.Output{Type: txv2.OutMLDSA, Value: 600_000, Body: lock})
	pay, err := node.BlockSubsidy(2)
	require.NoError(t, err)
	block2 := mineOn(t, node, block1, block1.Header.Timestamp.Add(time.Second),
		nativeCoinbase(t, 2, pay, txv2.OutLegacy, program), fund)
	require.NoError(t, node.AddBlock(block2))
	fundID, err := nativev2.IntentOf(node.NetworkID(), fund)
	require.NoError(t, err)
	parent := signNative(t, node.NetworkID(), []admitInput{{
		prev: fundID[:], index: 0, prevOut: txv2.Output{Type: txv2.OutMLDSA, Value: 600_000, Body: lock},
		sec: txauth.Secrets{ML: mlPriv, Descriptor: desc},
	}}, 1_000, txv2.Output{Type: txv2.OutLegacy, Value: 599_000, Body: program})
	parentIntent, err := nativev2.IntentOf(node.NetworkID(), parent)
	require.NoError(t, err)
	child := signNative(t, node.NetworkID(), []admitInput{{
		prev: parentIntent[:], index: 0, prevOut: txv2.Output{Type: txv2.OutLegacy, Value: 599_000, Body: program},
		sec: txauth.Secrets{Secp: priv},
	}}, 80_000, txv2.Output{Type: txv2.OutLegacy, Value: 519_000, Body: program})
	mp := NewMempool(&MempoolConfig{MaxSize: 1 << 20, MinFeeRate: 1, MaxTxSize: 1 << 20, TestMode: false})
	mp.SetUTXOSet(node.UTXOSet)
	mp.install([]*block.Transaction{child, parent})
	got := mp.GetTransactionsForBlock(1 << 20)
	require.Len(t, got, 2)
	require.Equal(t, parent.CalculateHash(), got[0].CalculateHash())
	require.Equal(t, child.CalculateHash(), got[1].CalculateHash())
	var events []LifecycleEvent
	mp.SetLifecycleObserver(func(event LifecycleEvent) { events = append(events, event) })
	parentEntry := mp.transactions[string(parent.Hash)]
	childEntry := mp.transactions[string(child.Hash)]
	require.False(t, mp.evictForAdmission(parentEntry.Fee+parentEntry.Size, parentEntry.Size, parentEntry.Size, nil))
	require.Len(t, mp.transactions, 2)
	require.Empty(t, events)
	require.True(t, mp.evictForAdmission(childEntry.Fee+childEntry.Size, childEntry.Size, parentEntry.Size+childEntry.Size, nil))
	require.Empty(t, mp.transactions)
	require.Empty(t, mp.byIntent)
	require.Len(t, events, 2)
	require.Equal(t, hex.EncodeToString(child.Hash), events[0].Tx)
	require.Equal(t, hex.EncodeToString(parent.Hash), events[1].Tx)
	for _, event := range events {
		require.Equal(t, "capacity_evicted", event.State)
		require.Len(t, event.IntentID, 64)
		require.Len(t, event.SignedID, 64)
	}

}

type admitInput struct {
	prev    []byte
	index   uint32
	prevOut txv2.Output
	sec     txauth.Secrets
}

func signNative(t *testing.T, network []byte, inputs []admitInput, fee uint64, outs ...txv2.Output) *block.Transaction {
	t.Helper()
	logical := &txv2.Tx{Fee: fee, Outputs: outs}
	copy(logical.Network[:], network)
	logical.Inputs = make([]txv2.Input, len(inputs))
	nativeIns := make([]*block.TxInput, len(inputs))
	for i, in := range inputs {
		copy(logical.Inputs[i].Prev[:], in.prev)
		logical.Inputs[i].Index = in.index
		wit, err := txauth.Sign(logical, i, in.prevOut, in.sec)
		require.NoError(t, err)
		logical.Inputs[i].Witness = wit
		script, err := txv2.WitnessScript(wit)
		require.NoError(t, err)
		nativeIns[i] = &block.TxInput{PrevTxHash: append([]byte(nil), in.prev...), PrevTxIndex: in.index, ScriptSig: script}
	}
	nativeOuts := make([]*block.TxOutput, len(outs))
	for i, out := range outs {
		lock, err := nativev2.LockScript(out.Type, out.Body)
		require.NoError(t, err)
		nativeOuts[i] = &block.TxOutput{Value: out.Value, ScriptPubKey: lock}
	}
	tx := &block.Transaction{Version: 1, Fee: fee, Inputs: nativeIns, Outputs: nativeOuts}
	tx.Hash = tx.CalculateHash()
	return tx
}

func nativeCoinbase(t *testing.T, height, value uint64, kind uint16, body []byte) *block.Transaction {
	t.Helper()
	lock, err := nativev2.LockScript(kind, body)
	require.NoError(t, err)
	tx := &block.Transaction{
		Version: 1, LockTime: height,
		Outputs: []*block.TxOutput{{Value: value, ScriptPubKey: lock}},
	}
	tx.Hash = tx.CalculateHash()
	return tx
}

func mineOn(t *testing.T, node *chain.Chain, parent *block.Block, when time.Time, txs ...*block.Transaction) *block.Block {
	t.Helper()
	diff, err := node.GetConsensus().ExpectedDifficulty(parent)
	require.NoError(t, err)
	b := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: append([]byte(nil), parent.CalculateHash()...),
			Timestamp: when, Difficulty: diff, Height: parent.Header.Height + 1,
		},
		Transactions: txs,
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	require.NotNil(t, b.Header.MerkleRoot)
	for nonce := uint64(0); nonce < 100000; nonce++ {
		b.Header.Nonce = nonce
		if consensus.ProofOfWorkMet(b.CalculateHash(), diff) {
			return b
		}
	}
	t.Fatal("proof of work not found")
	return nil
}

func newSecp(t *testing.T) (priv, pub []byte) {
	t.Helper()
	key, err := btcec.NewPrivateKey()
	require.NoError(t, err)
	return key.Serialize(), key.PubKey().SerializeUncompressed()
}

func newML(t *testing.T) (pub, priv []byte) {
	t.Helper()
	pub, priv, err := pqauth.GenerateMLDSA()
	require.NoError(t, err)
	return pub, priv
}

func mlDescriptor(t *testing.T, pub []byte) []byte {
	t.Helper()
	raw, err := (pqauth.Descriptor{Suite: pqauth.SuiteMLDSA65, Keys: []pqauth.Key{{Alg: pqauth.AlgMLDSA65, Public: pub}}}).Marshal()
	require.NoError(t, err)
	return raw
}

func commitOf(t *testing.T, descriptor []byte) []byte {
	t.Helper()
	sum, err := pqauth.Commitment(descriptor)
	require.NoError(t, err)
	return sum[:]
}

func hash160(pub []byte) []byte {
	sum := sha256.Sum256(pub)
	return append([]byte(nil), sum[12:]...)
}

func cloneAdmit(tx *block.Transaction) *block.Transaction {
	out := *tx
	out.Inputs = []*block.TxInput{{
		PrevTxHash:  append([]byte(nil), tx.Inputs[0].PrevTxHash...),
		PrevTxIndex: tx.Inputs[0].PrevTxIndex,
		ScriptSig:   append([]byte(nil), tx.Inputs[0].ScriptSig...),
	}}
	out.Outputs = []*block.TxOutput{{
		Value:        tx.Outputs[0].Value,
		ScriptPubKey: append([]byte(nil), tx.Outputs[0].ScriptPubKey...),
	}}
	out.Hash = append([]byte(nil), tx.Hash...)
	return &out
}
