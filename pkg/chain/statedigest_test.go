package chain

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/big"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/stretchr/testify/require"
)

func TestStateDigestIndependentVector(t *testing.T) {
	work := new(big.Int).Lsh(big.NewInt(1), 9)
	state := DiagnosticState{
		NetworkID: bytes.Repeat([]byte{0xA1}, 32),
		Tip:       bytes.Repeat([]byte{0xB2}, 32),
		Height:    4,
		Work:      work,
		UTXOs: []*utxo.UTXO{
			{TxHash: bytes.Repeat([]byte{0x02}, 32), TxIndex: 1, Value: 9, ScriptPubKey: []byte{0x22}, IsCoinbase: false, Height: 3},
			{TxHash: bytes.Repeat([]byte{0x01}, 32), TxIndex: 0, Value: 7, ScriptPubKey: []byte{0x11, 0x12}, IsCoinbase: true, Height: 1},
		},
		Outstanding:  16,
		CoinbasePaid: 12,
	}
	// Encoder requires sorted UTXOs. The fixture is intentionally unsorted.
	_, err := DiagnosticDigest(state)
	require.Error(t, err)
	state.UTXOs[0], state.UTXOs[1] = state.UTXOs[1], state.UTXOs[0]
	got, err := DiagnosticDigest(state)
	require.NoError(t, err)
	require.Equal(t, referenceDiagnostic(t, state), got)
	// Frozen ADRENOCHAIN_STATE_V1 known answer. Both encoders must match this
	// exact digest. Do not replace it to follow an accidental encoding change.
	const frozenStateDigest = "64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203"
	require.Equal(t, frozenStateDigest, hex.EncodeToString(got))
}

func TestStateDigestTracksCanonicalChanges(t *testing.T) {
	leftStore := tempStore(t)
	rightStore := tempStore(t)
	cfg := testConsensusConfig()
	left := newTestChain(t, cfg, leftStore)
	right := newTestChain(t, cfg, rightStore)
	require.Equal(t, mustDigest(t, left), mustDigest(t, right))

	otherCfg := testConsensusConfig()
	otherCfg.TargetBlockTime = 11 * otherCfg.TargetBlockTime
	other, err := NewChain(DefaultChainConfig(), otherCfg, tempStore(t))
	require.NoError(t, err)
	require.NotEqual(t, left.NetworkID(), other.NetworkID())
	require.NotEqual(t, mustDigest(t, left), mustDigest(t, other))

	genesis := left.GetGenesisBlock()
	blockA := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "alpha")
	require.NoError(t, left.AddBlock(blockA))
	require.NotEqual(t, mustDigest(t, right), mustDigest(t, left))
	require.NoError(t, right.AddBlock(blockA))
	require.Equal(t, mustDigest(t, left), mustDigest(t, right))

	restarted, err := NewChain(DefaultChainConfig(), cfg, leftStore)
	require.NoError(t, err)
	require.Equal(t, mustDigest(t, left), mustDigest(t, restarted))

	blockB := minedBlock(blockA, 2, 1, blockA.Header.Timestamp.Add(40*time.Second), "beta")
	require.NoError(t, left.AddBlock(blockB))
	require.NotEqual(t, mustDigest(t, restarted), mustDigest(t, left))
	require.Equal(t, consensus.DevNetGenesisAllocation+2*consensus.DevNetInitialSubsidy, mustTotal(t, left))
}

func TestDiagnosticViewOwnsWork(t *testing.T) {
	node := newTestChain(t, testConsensusConfig(), tempStore(t))
	genesis := node.GetGenesisBlock()
	first := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "before-retarget")
	require.NoError(t, node.AddBlock(first))
	difficulty, err := node.GetConsensus().ExpectedDifficulty(first)
	require.NoError(t, err)
	require.Greater(t, difficulty, first.Header.Difficulty)
	tip := minedBlock(first, 2, difficulty, first.Header.Timestamp.Add(time.Second), "after-retarget")
	require.NoError(t, node.AddBlock(tip))
	view, digest, err := node.DiagnosticView()
	require.NoError(t, err)
	require.Equal(t, tip.CalculateHash(), view.Tip)
	require.Equal(t, difficulty, view.Difficulty)
	want := new(big.Int).Set(view.Work)
	view.Work.SetUint64(0)
	require.Equal(t, want, node.ChainWork(view.Tip))
	require.Equal(t, digest, mustDigest(t, node))
}

func TestUTXOOrderDoesNotChangeDigest(t *testing.T) {
	one := utxo.NewUTXOSet()
	two := utxo.NewUTXOSet()
	require.NoError(t, one.BindNetwork(bytes.Repeat([]byte{0xA1}, 32)))
	require.NoError(t, two.BindNetwork(bytes.Repeat([]byte{0xA1}, 32)))
	first := &utxo.UTXO{TxHash: []byte{2}, TxIndex: 0, Value: 5, ScriptPubKey: []byte{9}, Address: "09", Height: 1}
	second := &utxo.UTXO{TxHash: []byte{1}, TxIndex: 0, Value: 8, ScriptPubKey: []byte{8}, Address: "08", Height: 2, IsCoinbase: true}
	one.AddUTXO(first)
	one.AddUTXO(second)
	two.AddUTXO(second)
	two.AddUTXO(first)
	left, err := DiagnosticDigest(DiagnosticState{
		NetworkID: bytes.Repeat([]byte{0xA1}, 32), Tip: bytes.Repeat([]byte{0x01}, 32),
		Height: 2, Work: big.NewInt(4), UTXOs: one.Entries(), Outstanding: 13, CoinbasePaid: 13,
	})
	require.NoError(t, err)
	right, err := DiagnosticDigest(DiagnosticState{
		NetworkID: bytes.Repeat([]byte{0xA1}, 32), Tip: bytes.Repeat([]byte{0x01}, 32),
		Height: 2, Work: big.NewInt(4), UTXOs: two.Entries(), Outstanding: 13, CoinbasePaid: 13,
	})
	require.NoError(t, err)
	require.Equal(t, left, right)
	changed := two.Entries()
	changed[0].Value++
	different, err := DiagnosticDigest(DiagnosticState{
		NetworkID: bytes.Repeat([]byte{0xA1}, 32), Tip: bytes.Repeat([]byte{0x01}, 32),
		Height: 2, Work: big.NewInt(4), UTXOs: changed, Outstanding: 14, CoinbasePaid: 13,
	})
	require.NoError(t, err)
	require.NotEqual(t, left, different)
	changed[0].Value--
	changed[0].ScriptPubKey = []byte{7}
	scripted, err := DiagnosticDigest(DiagnosticState{
		NetworkID: bytes.Repeat([]byte{0xA1}, 32), Tip: bytes.Repeat([]byte{0x01}, 32),
		Height: 2, Work: big.NewInt(4), UTXOs: changed, Outstanding: 13, CoinbasePaid: 14,
	})
	require.NoError(t, err)
	require.NotEqual(t, left, scripted)
}

func referenceDiagnostic(t *testing.T, state DiagnosticState) []byte {
	t.Helper()
	var buf []byte
	putU32 := func(v uint32) {
		var raw [4]byte
		binary.BigEndian.PutUint32(raw[:], v)
		buf = append(buf, raw[:]...)
	}
	putU64 := func(v uint64) {
		var raw [8]byte
		binary.BigEndian.PutUint64(raw[:], v)
		buf = append(buf, raw[:]...)
	}
	putU32(uint32(len(StateDigestDomain)))
	buf = append(buf, StateDigestDomain...)
	putU32(StateDigestVersion)
	buf = append(buf, state.NetworkID...)
	buf = append(buf, state.Tip...)
	putU64(state.Height)
	work := state.Work.Bytes()
	putU32(uint32(len(work)))
	buf = append(buf, work...)
	putU64(uint64(len(state.UTXOs)))
	for _, output := range state.UTXOs {
		putU32(uint32(len(output.TxHash)))
		buf = append(buf, output.TxHash...)
		putU32(output.TxIndex)
		putU64(output.Value)
		putU32(uint32(len(output.ScriptPubKey)))
		buf = append(buf, output.ScriptPubKey...)
		if output.IsCoinbase {
			buf = append(buf, 1)
		} else {
			buf = append(buf, 0)
		}
		putU64(output.Height)
	}
	putU64(state.Outstanding)
	putU64(state.CoinbasePaid)
	sum := sha256.Sum256(buf)
	return sum[:]
}
