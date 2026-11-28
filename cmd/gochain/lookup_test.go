package main

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestReadOnlyLookupStaysLocalAndNonFinal(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 2
	cfg.TargetBlockTime = 10 * time.Second
	cfg.DifficultyAdjustmentFactor = 4
	node, err := chain.NewChain(chain.DefaultChainConfig(), cfg, store)
	require.NoError(t, err)
	parent := node.GetBestBlock()
	coinbase := &block.Transaction{
		Version:  1,
		LockTime: 1,
		Outputs:  []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: []byte("lookup")}},
	}
	coinbase.Hash = coinbase.CalculateHash()
	next := &block.Block{
		Header: &block.Header{
			Version: 1, PrevBlockHash: parent.CalculateHash(),
			Timestamp: parent.Header.Timestamp.Add(40 * time.Second), Difficulty: 1, Height: 1,
		},
		Transactions: []*block.Transaction{coinbase},
	}
	next.Header.MerkleRoot = next.CalculateMerkleRoot()
	require.NoError(t, node.GetConsensus().MineBlock(next, nil))
	require.NoError(t, node.AddBlock(next))

	pool := mempool.NewMempool(mempool.TestMempoolConfig())
	pending := &block.Transaction{
		Version: 1,
		Fee:     200,
		Inputs:  []*block.TxInput{{PrevTxHash: bytes32(7), PrevTxIndex: 0}},
		Outputs: []*block.TxOutput{{Value: 1000, ScriptPubKey: []byte{2}}},
	}
	pending.Hash = pending.CalculateHash()
	require.NoError(t, pool.AddTransaction(pending))

	server := httptest.NewServer((&controller{chain: node, pool: pool}).handler())
	defer server.Close()

	diag := getJSON(t, server.URL+"/v1/diagnostic")
	require.Equal(t, "local", diag["tip_scope"])
	require.Equal(t, "0.8.0-dev", diag["software"])
	require.Equal(t, "unreleased", diag["release"])
	require.Equal(t, "native-v1", diag["protocol"])
	require.Equal(t, "native-v1", diag["consensus_profile"])
	require.NotContains(t, mustJSON(t, diag), "private")

	tip := getJSON(t, server.URL+"/v1/block")
	require.Equal(t, true, tip["canonical"])
	require.Equal(t, "local", tip["tip_scope"])
	require.Equal(t, "not_irreversible", tip["finality"])
	require.Equal(t, float64(0), tip["confirmations"])

	genesis := getJSON(t, server.URL+"/v1/block?height=0")
	require.Equal(t, true, genesis["canonical"])
	require.Equal(t, float64(1), genesis["confirmations"])
	require.Equal(t, "not_irreversible", genesis["finality"])

	badHeight := getStatus(t, server.URL+"/v1/block?height=nope")
	require.Equal(t, http.StatusBadRequest, badHeight)
	unknownHeight := getStatus(t, server.URL+"/v1/block?height=99")
	require.Equal(t, http.StatusNotFound, unknownHeight)
	badHash := getStatus(t, server.URL+"/v1/block?hash=zz")
	require.Equal(t, http.StatusBadRequest, badHash)

	confirmed := getJSON(t, server.URL+"/v1/transaction?hash="+hex.EncodeToString(coinbase.CalculateHash()))
	require.Equal(t, true, confirmed["canonical"])
	require.Equal(t, "not_irreversible", confirmed["finality"])
	require.Equal(t, float64(0), confirmed["confirmations"])

	genesisTx := node.GetBlockByHeight(0).Transactions[0]
	older := getJSON(t, server.URL+"/v1/transaction?hash="+hex.EncodeToString(genesisTx.CalculateHash()))
	require.Equal(t, true, older["canonical"])
	require.Equal(t, float64(1), older["confirmations"])

	queued := getJSON(t, server.URL+"/v1/transaction?hash="+hex.EncodeToString(pending.Hash))
	require.Equal(t, false, queued["canonical"])
	require.Equal(t, true, queued["in_mempool"])
	require.Equal(t, "unconfirmed", queued["finality"])
	require.Equal(t, float64(0), queued["confirmations"])

	missing := getStatus(t, server.URL+"/v1/transaction?hash="+hex.EncodeToString(bytes32(9)))
	require.Equal(t, http.StatusNotFound, missing)
}

func bytes32(fill byte) []byte {
	out := make([]byte, 32)
	for i := range out {
		out[i] = fill
	}
	return out
}

func getJSON(t *testing.T, url string) map[string]interface{} {
	t.Helper()
	resp, err := http.Get(url)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	var decoded map[string]interface{}
	require.NoError(t, json.Unmarshal(body, &decoded))
	return decoded
}

func getStatus(t *testing.T, url string) int {
	t.Helper()
	resp, err := http.Get(url)
	require.NoError(t, err)
	defer resp.Body.Close()
	_, _ = io.ReadAll(resp.Body)
	return resp.StatusCode
}

func mustJSON(t *testing.T, value interface{}) string {
	t.Helper()
	raw, err := json.Marshal(value)
	require.NoError(t, err)
	return string(raw)
}
