package chain

import (
	"bytes"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func copyBlock(src *block.Block) *block.Block {
	hdr := *src.Header
	hdr.PrevBlockHash = append([]byte(nil), src.Header.PrevBlockHash...)
	hdr.MerkleRoot = append([]byte(nil), src.Header.MerkleRoot...)
	txs := make([]*block.Transaction, len(src.Transactions))
	for i, tx := range src.Transactions {
		outs := make([]*block.TxOutput, len(tx.Outputs))
		for j, out := range tx.Outputs {
			outs[j] = &block.TxOutput{Value: out.Value, ScriptPubKey: append([]byte(nil), out.ScriptPubKey...)}
		}
		txs[i] = &block.Transaction{
			Version: tx.Version, LockTime: tx.LockTime, Fee: tx.Fee,
			Outputs: outs, Hash: append([]byte(nil), tx.Hash...),
		}
	}
	return &block.Block{Header: &hdr, Transactions: txs}
}

func reseal(b *block.Block) {
	for _, tx := range b.Transactions {
		tx.Hash = tx.CalculateHash()
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
}

func plantHeightZero(t *testing.T, store storage.StorageInterface, b *block.Block) {
	t.Helper()
	require.NoError(t, store.StoreBlock(b))
	require.NoError(t, store.StoreChainState(&storage.ChainState{BestBlockHash: b.CalculateHash(), Height: 0}))
}

func TestGenesisIdentity(t *testing.T) {
	cons := consensus.DefaultConsensusConfig()
	cfg := DefaultChainConfig()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	chain, err := NewChain(cfg, cons, store)
	require.NoError(t, err)
	genesis := chain.GetGenesisBlock()
	require.Equal(t, uint64(0), genesis.Header.Nonce)
	require.Equal(t, uint64(1), genesis.Header.Difficulty)
	require.Equal(t, int64(1231006505), genesis.Header.Timestamp.Unix())
	require.Equal(t, chain.NetworkID(), genesis.Header.PrevBlockHash)
	require.Equal(t, []byte("COINBASE_0"), genesis.Transactions[0].Outputs[0].ScriptPubKey)
	require.Equal(t, consensus.DevNetGenesisAllocation, genesis.Transactions[0].Outputs[0].Value)

	restarted, err := NewChain(cfg, cons, store)
	require.NoError(t, err)
	require.Equal(t, genesis.CalculateHash(), restarted.GetGenesisBlock().CalculateHash())

	impostor := copyBlock(genesis)
	impostor.Header.Nonce = 1
	reseal(impostor)
	err = chain.AddBlock(impostor)
	require.Error(t, err)
	require.Contains(t, err.Error(), "genesis block is created with the chain")

	parent := copyBlock(genesis)
	parent.Header.PrevBlockHash = bytes.Repeat([]byte{0x11}, 32)
	reseal(parent)
	plantHeightZero(t, store, parent)
	_, err = NewChain(cfg, cons, store)
	require.Error(t, err)
	require.Contains(t, err.Error(), "does not commit network")

	plantHeightZero(t, store, genesis)
	allocation := copyBlock(genesis)
	allocation.Transactions[0].Outputs[0].Value++
	reseal(allocation)
	plantHeightZero(t, store, allocation)
	_, err = NewChain(cfg, cons, store)
	require.Error(t, err)
	require.Contains(t, err.Error(), "configured genesis")

	script := copyBlock(genesis)
	script.Transactions[0].Outputs[0].ScriptPubKey = append([]byte(nil), script.Transactions[0].Outputs[0].ScriptPubKey...)
	script.Transactions[0].Outputs[0].ScriptPubKey[len(script.Transactions[0].Outputs[0].ScriptPubKey)-1] ^= 1
	reseal(script)
	plantHeightZero(t, store, script)
	_, err = NewChain(cfg, cons, store)
	require.Error(t, err)
	require.Contains(t, err.Error(), "configured genesis")

	nonce := copyBlock(genesis)
	nonce.Header.Nonce = 9
	reseal(nonce)
	plantHeightZero(t, store, nonce)
	_, err = NewChain(cfg, cons, store)
	require.Error(t, err)
	require.Contains(t, err.Error(), "configured genesis")

	plantHeightZero(t, store, genesis)
	ordinary := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "later")
	for n := uint64(0); n < 64; n++ {
		ordinary.Header.Nonce = n
		if consensus.ProofOfWorkMet(ordinary.CalculateHash(), ordinary.Header.Difficulty) {
			continue
		}
		err = chain.AddBlock(ordinary)
		require.Error(t, err)
		require.Contains(t, err.Error(), "proof of work")
		return
	}
	t.Fatal("no height-1 header failed proof of work")
}

func TestGenesisIdentityNativeV2Program(t *testing.T) {
	program := bytes.Repeat([]byte{0x11}, 20)
	cons := easyConsensus()
	chain, store := openV2(t, cons, program, t.TempDir())
	defer store.Close()
	genesis := chain.GetGenesisBlock()
	restarted, err := NewChain(chain.config, cons, store)
	require.NoError(t, err)
	require.Equal(t, genesis.CalculateHash(), restarted.GetGenesisBlock().CalculateHash())

	other := bytes.Repeat([]byte{0x22}, 20)
	cfg := chain.config
	cfg.V2CoinbaseProgram = other
	_, err = NewChain(cfg, cons, store)
	require.Error(t, err)
	require.Contains(t, err.Error(), "configured genesis")
}

func TestShorterHeavierBranchWins(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	cfg := testConsensusConfig()
	chain := newTestChain(t, cfg, store)
	genesis := chain.GetGenesisBlock()
	slow := genesis
	for i := 1; i <= 3; i++ {
		diff, err := chain.consensus.ExpectedDifficulty(slow)
		require.NoError(t, err)
		require.Equal(t, uint64(1), diff)
		slow = minedBlock(slow, uint64(i), diff, genesis.Header.Timestamp.Add(time.Duration(i*40)*time.Second), "slow")
		require.NoError(t, chain.AddBlock(slow))
	}
	require.Equal(t, uint64(3), chain.GetHeight())
	fast1Diff, err := chain.consensus.ExpectedDifficulty(genesis)
	require.NoError(t, err)
	fast1 := minedBlock(genesis, 1, fast1Diff, genesis.Header.Timestamp.Add(time.Second), "fast-1")
	require.NoError(t, chain.AddBlock(fast1))
	require.Equal(t, slow.CalculateHash(), chain.GetTipHash())
	fast2Diff, err := chain.consensus.ExpectedDifficulty(fast1)
	require.NoError(t, err)
	require.Greater(t, fast2Diff, uint64(1))
	fast2 := minedBlock(fast1, 2, fast2Diff, genesis.Header.Timestamp.Add(2*time.Second), "fast-2")
	require.NoError(t, chain.AddBlock(fast2))
	require.Equal(t, fast2.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(2), chain.GetHeight())
	require.Equal(t, consensus.DevNetGenesisAllocation+2*consensus.DevNetInitialSubsidy, mustTotal(t, chain))
	require.True(t, chain.ChainWork(fast2.CalculateHash()).Cmp(chain.ChainWork(slow.CalculateHash())) > 0)
}
