//go:build go1.20

package main

import (
	"bytes"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"github.com/stretchr/testify/require"
)

func TestNativeV2LookupSeparatesIntent(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	cfg := chain.DefaultChainConfig()
	program := bytes.Repeat([]byte{0x11}, txv2.LegacyScriptLen)
	cfg.MonetaryPolicy = nativev2.Policy()
	cfg.V2CoinbaseProgram = program
	cons := consensus.DefaultConsensusConfig()
	cons.DifficultyAdjustmentInterval = 100000
	cons.TargetBlockTime = 10 * time.Second
	node, err := chain.NewChain(cfg, cons, store)
	require.NoError(t, err)
	require.True(t, node.NativeV2())
	parent := node.GetBestBlock()
	subsidy, err := node.BlockSubsidy(1)
	require.NoError(t, err)
	lock, err := nativev2.LockScript(txv2.OutLegacy, program)
	require.NoError(t, err)
	coinbase := &block.Transaction{
		Version:  1,
		LockTime: 1,
		Outputs:  []*block.TxOutput{{Value: subsidy, ScriptPubKey: lock}},
	}
	coinbase.Hash = coinbase.CalculateHash()
	next := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: parent.CalculateHash(),
			Timestamp: parent.Header.Timestamp.Add(time.Second), Difficulty: 1, Height: 1,
		},
		Transactions: []*block.Transaction{coinbase},
	}
	next.Header.MerkleRoot = next.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(next, nil))
	require.NoError(t, node.AddBlock(next))

	intent, err := nativev2.IntentOf(node.NetworkID(), coinbase)
	require.NoError(t, err)
	envelope := coinbase.CalculateHash()
	require.NotEqual(t, intent[:], envelope)

	pool := mempool.NewMempool(mempool.TestMempoolConfig())
	server := httptest.NewServer((&controller{chain: node, pool: pool}).handler())
	defer server.Close()

	diag := getJSON(t, server.URL+"/v1/diagnostic")
	require.Equal(t, "native-v2", diag["consensus_profile"])
	require.Equal(t, "native-v1", diag["protocol"])

	byEnv := getJSON(t, server.URL+"/v1/transaction?hash="+hex.EncodeToString(envelope))
	require.Equal(t, true, byEnv["canonical"])
	require.Equal(t, "envelope", byEnv["matched_by"])
	require.Equal(t, hex.EncodeToString(intent[:]), byEnv["intent"])
	require.Equal(t, hex.EncodeToString(envelope), byEnv["envelope"])
	require.NotEmpty(t, byEnv["canonical_hex"])

	byIntent := getJSON(t, server.URL+"/v1/transaction?intent="+hex.EncodeToString(intent[:]))
	require.Equal(t, "intent", byIntent["matched_by"])
	require.Equal(t, byEnv["envelope"], byIntent["envelope"])

	require.Equal(t, http.StatusNotFound, getStatus(t, server.URL+"/v1/transaction?hash="+hex.EncodeToString(intent[:])))
	require.Equal(t, http.StatusNotFound, getStatus(t, server.URL+"/v1/transaction?intent="+hex.EncodeToString(envelope)))

	blockView := getJSON(t, server.URL+"/v1/block?height=1")
	details, ok := blockView["transaction_details"].([]interface{})
	require.True(t, ok)
	require.NotEmpty(t, details)
	txs, ok := blockView["transactions"].([]interface{})
	require.True(t, ok)
	require.Equal(t, hex.EncodeToString(envelope), txs[0])
}

func TestRefuseForeignProfile(t *testing.T) {
	dir := t.TempDir()
	cfg := chain.DefaultChainConfig()
	cons := consensus.DefaultConsensusConfig()
	digest, err := consensus.NetworkDigest(consensus.DevNetMonetaryPolicy(), cons)
	require.NoError(t, err)
	require.NoError(t, writeStoreProfile(dir, "devnet", digest))
	v2 := chain.DefaultChainConfig()
	v2.MonetaryPolicy = nativev2.Policy()
	v2.V2CoinbaseProgram = bytes.Repeat([]byte{0x11}, 20)
	err = refuseForeignStore(dir, "native-v2", v2, cons)
	require.Error(t, err)
	require.Contains(t, err.Error(), "refusing")
	err = refuseForeignStore(dir+"/adreno-tx-endurance", "devnet", cfg, cons)
	require.Error(t, err)
	require.Contains(t, err.Error(), "endurance")
	fresh := t.TempDir()
	require.NoError(t, refuseForeignStore(fresh, "devnet", cfg, cons))
}
