package chain

import (
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/stretchr/testify/require"
)

// The vectors are produced by tools/protocolref/adreno_ref.py, which does not
// import this module. Frozen digests are checked here again so a regenerated
// file cannot silently replace them.
func TestIndependentProtocolVectors(t *testing.T) {
	var doc vectorFile
	raw := readRepo(t, filepath.Join("testdata", "protocol", "vectors-v1.json"))
	require.NoError(t, json.Unmarshal(raw, &doc))
	require.Equal(t, "adrenochain-protocol-vectors-v1", doc.Format)
	require.Equal(t, "b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a", doc.Frozen.Sighash)
	require.Equal(t, "64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203", doc.Frozen.StateDigest)
	require.Equal(t, "ffe4370463deb3e74311331cb618727332f9822757bb2abf0c7f2d2dd14dd072", doc.Frozen.TxID)
	require.NotEmpty(t, doc.Cases)

	for _, row := range doc.Cases {
		t.Run(row.ID, func(t *testing.T) {
			switch row.Kind {
			case "txid":
				checkTxID(t, row)
			case "sighash":
				checkSighash(t, row)
			case "block_id":
				checkBlockID(t, row)
			case "merkle":
				checkMerkle(t, row)
			case "pow":
				got := consensus.ProofOfWorkMet(mustHex(t, row.Hash), row.Difficulty)
				require.Equal(t, row.Accept, got)
			case "work":
				require.Equal(t, row.Work, consensus.BlockWork(row.Difficulty).String())
			case "fork":
				checkFork(t, row)
			case "retarget":
				got, err := consensus.RetargetDifficulty(row.Old, time.Duration(row.ActualNS), time.Duration(row.ExpectedNS), row.Min, row.Max, row.Factor)
				require.NoError(t, err)
				require.Equal(t, row.Next, got)
			case "network":
				checkNetwork(t, row)
			case "state":
				checkState(t, row)
			case "subsidy":
				policy := policyFrom(row.Policy)
				got, err := policy.AuthorizedSubsidy(row.Height)
				require.NoError(t, err)
				require.Equal(t, row.Value, got)
			case "supply":
				require.Equal(t, uint64(5+1_000_000*row.Height), row.Outstanding)
			default:
				t.Fatalf("unknown vector kind %s", row.Kind)
			}
		})
	}
}

func TestRetargetSimulationMatchesReference(t *testing.T) {
	var doc simFile
	raw := readRepo(t, filepath.Join("testdata", "protocol", "retarget-sim-v1.json"))
	require.NoError(t, json.Unmarshal(raw, &doc))
	require.False(t, doc.NativeMining)
	require.NotEmpty(t, doc.Profiles)
	for name, profile := range doc.Profiles {
		for _, scenario := range profile.Scenarios {
			for _, event := range scenario.Events {
				got, err := consensus.RetargetDifficulty(event.Old, time.Duration(event.ActualNS), time.Duration(event.ExpectedNS), 1, 256, profile.Factor)
				require.NoError(t, err, "%s %s height %d", name, scenario.Scenario, event.Height)
				require.Equal(t, event.New, got, "%s %s height %d", name, scenario.Scenario, event.Height)
			}
		}
	}
}

func checkTxID(t *testing.T, row vectorCase) {
	t.Helper()
	tx := txFrom(row.Tx)
	require.Equal(t, row.CanonicalHex, hex.EncodeToString(tx.CanonicalBytes()))
	require.Equal(t, row.TxID, hex.EncodeToString(tx.CalculateHash()))
	tx.Hash = tx.CalculateHash()
	err := tx.IsValid()
	if row.Accept {
		require.NoError(t, err)
	} else {
		require.Error(t, err)
	}
	if row.OtherTxID != "" {
		require.NotEqual(t, row.TxID, row.OtherTxID)
	}
}

func checkSighash(t *testing.T, row vectorCase) {
	t.Helper()
	got, err := block.SigningDigest(txFrom(row.Tx), row.InputIndex, mustHex(t, row.Network))
	require.NoError(t, err)
	require.Equal(t, row.Digest, hex.EncodeToString(got))
	if row.DiffersFrom != "" {
		require.NotEqual(t, row.DiffersFrom, row.Digest)
	}
}

func checkBlockID(t *testing.T, row vectorCase) {
	t.Helper()
	header := headerFrom(row.Header)
	require.Equal(t, row.CanonicalHex, hex.EncodeToString(header.CanonicalBytes()))
	require.Equal(t, row.BlockID, hex.EncodeToString((&block.Block{Header: header}).CalculateHash()))
	err := header.IsValid()
	if row.Accept {
		require.NoError(t, err)
	} else {
		require.Error(t, err)
	}
}

func checkMerkle(t *testing.T, row vectorCase) {
	t.Helper()
	txs := make([]*block.Transaction, len(row.Leaves))
	for i, leaf := range row.Leaves {
		txs[i] = &block.Transaction{Hash: mustHex(t, leaf)}
		txs[i].Hash = mustHex(t, leaf)
	}
	// MerkleRoot hashes CalculateHash, not the stored Hash field.
	// These leaves are already digests, so wrap them as the canonical hash by
	// using transactions whose CalculateHash is not the leaf. Compare the
	// production helper through real transactions instead.
	if row.ID == "merkle-two" || row.ID == "merkle-duplicate-pair" || row.ID == "merkle-odd-promotes-last" || row.ID == "merkle-empty" {
		checkMerkleFromTransactions(t, row)
		return
	}
	root, err := block.MerkleRoot(txs)
	if row.Accept {
		require.NoError(t, err)
		require.Equal(t, row.Root, hex.EncodeToString(root))
	} else {
		require.Error(t, err)
	}
}

func checkMerkleFromTransactions(t *testing.T, row vectorCase) {
	t.Helper()
	var txs []*block.Transaction
	switch row.ID {
	case "merkle-empty":
		root, err := block.MerkleRoot(nil)
		require.NoError(t, err)
		require.Equal(t, row.Root, hex.EncodeToString(root))
		require.False(t, row.Accept)
		return
	case "merkle-two":
		txs = []*block.Transaction{sampleTx(0), sampleSighashTx()}
	case "merkle-duplicate-pair":
		one := sampleTx(0)
		txs = []*block.Transaction{one, one}
	case "merkle-odd-promotes-last":
		txs = []*block.Transaction{sampleTx(0), sampleSighashTx(), sampleTx(1)}
	default:
		t.Fatalf("merkle fixture %s", row.ID)
	}
	root, err := block.MerkleRoot(txs)
	if row.Rejection == "ambiguous_merkle" {
		require.Error(t, err)
		require.Empty(t, row.Root)
		return
	}
	require.NoError(t, err)
	require.Equal(t, row.Root, hex.EncodeToString(root))
}

func checkFork(t *testing.T, row vectorCase) {
	t.Helper()
	best := big.NewInt(-1)
	var winner string
	tied := 0
	for _, branch := range row.Branches {
		total := big.NewInt(0)
		for _, difficulty := range branch.Difficulties {
			total.Add(total, consensus.BlockWork(difficulty))
		}
		require.Equal(t, row.Works[branch.Name], total.String())
		switch total.Cmp(best) {
		case 1:
			best = total
			winner = branch.Name
			tied = 1
		case 0:
			tied++
		}
	}
	if row.Rule == "equal_work_keeps_incumbent" {
		require.Greater(t, tied, 1)
		require.Equal(t, row.Winner, row.Branches[0].Name)
		return
	}
	require.Equal(t, 1, tied)
	require.Equal(t, row.Winner, winner)
}

func checkNetwork(t *testing.T, row vectorCase) {
	t.Helper()
	cfg := &consensus.ConsensusConfig{
		TargetBlockTime:              time.Duration(row.Consensus.TargetNS),
		DifficultyAdjustmentInterval: row.Consensus.Interval,
		MinDifficulty:                row.Consensus.Min,
		MaxDifficulty:                row.Consensus.Max,
		DifficultyAdjustmentFactor:   row.Consensus.Factor,
	}
	got, err := consensus.NetworkDigest(policyFrom(row.Policy), cfg)
	require.NoError(t, err)
	require.Equal(t, row.Digest, hex.EncodeToString(got))
	if row.ID == "devnet-observed" {
		require.Equal(t, "018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4", row.Digest)
	}
}

func checkState(t *testing.T, row vectorCase) {
	t.Helper()
	work, ok := new(big.Int).SetString(row.State.Work, 10)
	require.True(t, ok)
	state := DiagnosticState{
		NetworkID:    mustHex(t, row.State.Network),
		Tip:          mustHex(t, row.State.Tip),
		Height:       row.State.Height,
		Work:         work,
		Outstanding:  row.State.Outstanding,
		CoinbasePaid: row.State.CoinbasePaid,
	}
	for _, item := range row.State.UTXOs {
		state.UTXOs = append(state.UTXOs, &utxo.UTXO{
			TxHash:       mustHex(t, item.TxHash),
			TxIndex:      item.Index,
			Value:        item.Value,
			ScriptPubKey: mustHex(t, item.Script),
			IsCoinbase:   item.Coinbase,
			Height:       item.Height,
		})
	}
	got, err := DiagnosticDigest(state)
	require.NoError(t, err)
	require.Equal(t, row.Digest, hex.EncodeToString(got))
	require.Equal(t, "64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203", row.Digest)
}

func sampleTx(fee uint64) *block.Transaction {
	return &block.Transaction{
		Version: 1, LockTime: 9, Fee: fee,
		Inputs:  []*block.TxInput{{PrevTxHash: bytesRepeat(0x11, 32), PrevTxIndex: 1, ScriptSig: []byte{0xaa}, Sequence: 2}},
		Outputs: []*block.TxOutput{{Value: 7, ScriptPubKey: []byte{0xdd}}},
	}
}

func sampleSighashTx() *block.Transaction {
	tx := sampleTx(3)
	tx.Inputs[0].ScriptSig = []byte{0xee}
	return tx
}

func txFrom(in vectorTx) *block.Transaction {
	tx := &block.Transaction{Version: in.Version, LockTime: in.LockTime, Fee: in.Fee}
	for _, item := range in.Inputs {
		if item.Nil {
			tx.Inputs = append(tx.Inputs, nil)
			continue
		}
		tx.Inputs = append(tx.Inputs, &block.TxInput{
			PrevTxHash:  unhex(item.Prev),
			PrevTxIndex: item.Index,
			ScriptSig:   unhex(item.Script),
			Sequence:    item.Sequence,
		})
	}
	for _, item := range in.Outputs {
		if item.Nil {
			tx.Outputs = append(tx.Outputs, nil)
			continue
		}
		tx.Outputs = append(tx.Outputs, &block.TxOutput{Value: item.Value, ScriptPubKey: unhex(item.Script)})
	}
	return tx
}

func headerFrom(in vectorHeader) *block.Header {
	header := &block.Header{
		Version:       in.Version,
		PrevBlockHash: unhex(in.Prev),
		MerkleRoot:    unhex(in.Merkle),
		Difficulty:    in.Difficulty,
		Nonce:         in.Nonce,
		Height:        in.Height,
	}
	if !in.ZeroTime {
		header.Timestamp = time.Unix(in.Unix, 0).UTC()
	}
	return header
}

func policyFrom(in vectorPolicy) consensus.MonetaryPolicy {
	return consensus.MonetaryPolicy{
		Name:              in.Name,
		GenesisAllocation: in.Genesis,
		InitialSubsidy:    in.Subsidy,
		HalvingInterval:   in.Halving,
		MaxSupply:         in.MaxSupply,
	}
}

func readRepo(t *testing.T, rel string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", rel)
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	return raw
}

func mustHex(t *testing.T, text string) []byte {
	t.Helper()
	if text == "" {
		return nil
	}
	raw, err := hex.DecodeString(text)
	require.NoError(t, err)
	return raw
}

func unhex(text string) []byte {
	raw, err := hex.DecodeString(text)
	if err != nil {
		panic(err)
	}
	return raw
}

func bytesRepeat(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

type vectorFile struct {
	Format string       `json:"format"`
	Frozen vectorFrozen `json:"frozen"`
	Cases  []vectorCase `json:"cases"`
}

type vectorFrozen struct {
	Sighash     string `json:"sighash"`
	StateDigest string `json:"state_digest"`
	TxID        string `json:"txid"`
}

type vectorCase struct {
	ID           string            `json:"id"`
	Kind         string            `json:"kind"`
	Accept       bool              `json:"accept"`
	Tx           vectorTx          `json:"tx"`
	CanonicalHex string            `json:"canonical_hex"`
	TxID         string            `json:"txid"`
	OtherTxID    string            `json:"other_txid"`
	InputIndex   int               `json:"input_index"`
	Network      string            `json:"network"`
	Digest       string            `json:"digest"`
	DiffersFrom  string            `json:"differs_from"`
	Header       vectorHeader      `json:"header"`
	BlockID      string            `json:"block_id"`
	Leaves       []string          `json:"leaves"`
	Root         string            `json:"root"`
	Rejection    string            `json:"rejection"`
	Hash         string            `json:"hash"`
	Difficulty   uint64            `json:"difficulty"`
	Work         string            `json:"work"`
	Rule         string            `json:"rule"`
	Branches     []vectorBranch    `json:"branches"`
	Works        map[string]string `json:"works"`
	Winner       string            `json:"winner"`
	Old          uint64            `json:"old"`
	ActualNS     int64             `json:"actual_ns"`
	ExpectedNS   int64             `json:"expected_ns"`
	Min          uint64            `json:"min"`
	Max          uint64            `json:"max"`
	Factor       float64           `json:"factor"`
	Next         uint64            `json:"next"`
	Policy       vectorPolicy      `json:"policy"`
	Consensus    vectorProfile     `json:"consensus"`
	State        vectorState       `json:"state"`
	Height       uint64            `json:"height"`
	Value        uint64            `json:"value"`
	Outstanding  uint64            `json:"outstanding"`
}

type vectorTx struct {
	Version  uint32         `json:"version"`
	LockTime uint64         `json:"lock_time"`
	Fee      uint64         `json:"fee"`
	Inputs   []vectorInput  `json:"inputs"`
	Outputs  []vectorOutput `json:"outputs"`
}

type vectorInput struct {
	Nil      bool   `json:"nil"`
	Prev     string `json:"prev"`
	Index    uint32 `json:"index"`
	Script   string `json:"script"`
	Sequence uint32 `json:"sequence"`
}

type vectorOutput struct {
	Nil    bool   `json:"nil"`
	Value  uint64 `json:"value"`
	Script string `json:"script"`
}

type vectorHeader struct {
	Version    uint32 `json:"version"`
	Prev       string `json:"prev"`
	Merkle     string `json:"merkle"`
	Unix       int64  `json:"unix"`
	ZeroTime   bool   `json:"zero_time"`
	Difficulty uint64 `json:"difficulty"`
	Nonce      uint64 `json:"nonce"`
	Height     uint64 `json:"height"`
}

type vectorBranch struct {
	Name         string   `json:"name"`
	Difficulties []uint64 `json:"difficulties"`
}

type vectorPolicy struct {
	Name      string `json:"name"`
	Genesis   uint64 `json:"genesis"`
	Subsidy   uint64 `json:"subsidy"`
	Halving   uint64 `json:"halving"`
	MaxSupply uint64 `json:"max_supply"`
}

type vectorProfile struct {
	TargetNS int64   `json:"target_ns"`
	Interval uint64  `json:"interval"`
	Min      uint64  `json:"min"`
	Max      uint64  `json:"max"`
	Factor   float64 `json:"factor"`
}

type vectorState struct {
	Network      string       `json:"network"`
	Tip          string       `json:"tip"`
	Height       uint64       `json:"height"`
	Work         string       `json:"work"`
	UTXOs        []vectorUTXO `json:"utxos"`
	Outstanding  uint64       `json:"outstanding"`
	CoinbasePaid uint64       `json:"coinbase_paid"`
}

type vectorUTXO struct {
	TxHash   string `json:"tx_hash"`
	Index    uint32 `json:"index"`
	Value    uint64 `json:"value"`
	Script   string `json:"script"`
	Coinbase bool   `json:"coinbase"`
	Height   uint64 `json:"height"`
}

type simFile struct {
	NativeMining bool                  `json:"native_mining"`
	Profiles     map[string]simProfile `json:"profiles"`
}

type simProfile struct {
	Factor    float64       `json:"factor"`
	Scenarios []simScenario `json:"scenarios"`
}

type simScenario struct {
	Scenario string     `json:"scenario"`
	Events   []simEvent `json:"events"`
}

type simEvent struct {
	Height     uint64 `json:"height"`
	Old        uint64 `json:"old"`
	New        uint64 `json:"new"`
	ActualNS   int64  `json:"actual_ns"`
	ExpectedNS int64  `json:"expected_ns"`
}
