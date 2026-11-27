package miner

import (
	"testing"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/stretchr/testify/require"
)

func TestV1TemplateStaysWithinChainBytes(t *testing.T) {
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer store.Close()
	cfg := chain.DefaultChainConfig()
	cfg.MaxBlockSize = 2500
	cc := consensus.DefaultConsensusConfig()
	node, err := chain.NewChain(cfg, cc, store)
	require.NoError(t, err)
	pool := mempool.NewMempool(&mempool.MempoolConfig{MaxSize: 1 << 20, MinFeeRate: 1, MaxTxSize: 100000, TestMode: true})
	for i := 0; i < 30; i++ {
		prev := bytes32(byte(i + 1))
		// Value is above the 546-unit dust rule. The funded output pays that value plus the declared fee.
		node.UTXOSet.AddUTXO(utxo.NewUTXO(prev, uint32(i), 2000, []byte("pk"), "pk", false, 0))
		tx := &block.Transaction{
			Version:  1,
			Fee:      1000,
			LockTime: 0,
			Inputs: []*block.TxInput{{
				PrevTxHash:  prev,
				PrevTxIndex: uint32(i),
				ScriptSig:   []byte("sig"),
				Sequence:    0xffffffff,
			}},
			Outputs: []*block.TxOutput{{Value: 1000, ScriptPubKey: []byte("pk")}},
		}
		tx.Hash = tx.CalculateHash()
		require.NoError(t, pool.AddTransaction(tx))
	}
	minerCfg := DefaultMinerConfig()
	minerCfg.MaxBlockSize = 2500
	m := NewMiner(node, pool, minerCfg, cc)
	template := m.createNewBlock(node.GetBestBlock())
	require.NotNil(t, template)
	require.LessOrEqual(t, node.GetBlockSize(template), uint64(2500))
	require.Greater(t, len(template.Transactions), 1)
	require.Less(t, len(template.Transactions), 31)
	require.Greater(t, pool.GetTransactionCount(), len(template.Transactions)-1)
}

func bytes32(b byte) []byte {
	out := make([]byte, 32)
	for i := range out {
		out[i] = b
	}
	return out
}
