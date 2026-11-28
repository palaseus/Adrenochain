package chain

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/big"

	"github.com/palaseus/adrenochain/pkg/utxo"
)

// StateDigestDomain separates this diagnostic commitment from transaction,
// block, and network digests. It is not a consensus-enforced state root.
// Nodes compare it after independent execution. Headers do not commit to it.
const StateDigestDomain = "ADRENOCHAIN_STATE_V1"

// StateDigestVersion is the encoding version covered by StateDigest.
const StateDigestVersion = uint32(1)

// DiagnosticState is the canonical state used to compute StateDigest.
// UTXOs must already be in the documented order, or DiagnosticDigest sorts nothing:
// callers pass Entries(), which sorts by transaction hash then output index.
type DiagnosticState struct {
	NetworkID    []byte
	Tip          []byte
	Height       uint64
	Difficulty   uint64 // Tip header field, already committed by Tip.
	Work         *big.Int
	UTXOs        []*utxo.UTXO
	Outstanding  uint64
	CoinbasePaid uint64
}

// StateDigest is the diagnostic commitment of the committed canonical chain.
// It is read-only. It does not include mempool contents, private keys, or
// side-branch blocks that are not canonical.
func (c *Chain) StateDigest() ([]byte, error) {
	_, digest, err := c.DiagnosticView()
	return digest, err
}

// DiagnosticView returns the canonical state and its digest. It does not mutate
// the chain and does not include mempool contents or private keys.
func (c *Chain) DiagnosticView() (DiagnosticState, []byte, error) {
	if c == nil {
		return DiagnosticState{}, nil, fmt.Errorf("chain is nil")
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	state, err := c.diagnosticStateLocked()
	if err != nil {
		return DiagnosticState{}, nil, err
	}
	digest, err := DiagnosticDigest(state)
	if err != nil {
		return DiagnosticState{}, nil, err
	}
	return state, digest, nil
}

func (c *Chain) diagnosticStateLocked() (DiagnosticState, error) {
	if c.bestBlock == nil || c.bestBlock.Header == nil {
		return DiagnosticState{}, fmt.Errorf("canonical tip header is missing")
	}
	outstanding, err := c.UTXOSet.TotalValue()
	if err != nil {
		return DiagnosticState{}, err
	}
	var paid uint64
	for height := uint64(0); height <= c.height; height++ {
		current := c.blockByHeight[height]
		if current == nil || len(current.Transactions) == 0 || current.Transactions[0] == nil {
			return DiagnosticState{}, fmt.Errorf("canonical block missing at height %d", height)
		}
		for _, output := range current.Transactions[0].Outputs {
			if output == nil {
				return DiagnosticState{}, fmt.Errorf("nil coinbase output at height %d", height)
			}
			next, addErr := addUint(paid, output.Value)
			if addErr != nil {
				return DiagnosticState{}, addErr
			}
			paid = next
		}
	}
	work := c.chainWork[string(c.tipHash)]
	if work != nil {
		work = new(big.Int).Set(work)
	}
	return DiagnosticState{
		NetworkID:    append([]byte(nil), c.networkID...),
		Tip:          append([]byte(nil), c.tipHash...),
		Height:       c.height,
		Difficulty:   c.bestBlock.Header.Difficulty,
		Work:         work,
		UTXOs:        c.UTXOSet.Entries(),
		Outstanding:  outstanding,
		CoinbasePaid: paid,
	}, nil
}

// DiagnosticDigest hashes the canonical encoding of state.
// The encoding is big-endian and length-prefixes every variable field.
func DiagnosticDigest(state DiagnosticState) ([]byte, error) {
	payload, err := encodeDiagnosticState(state)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	return append([]byte(nil), sum[:]...), nil
}

func encodeDiagnosticState(state DiagnosticState) ([]byte, error) {
	if len(state.NetworkID) != 32 {
		return nil, fmt.Errorf("network digest must be 32 bytes")
	}
	if len(state.Tip) != 32 {
		return nil, fmt.Errorf("tip must be 32 bytes")
	}
	buf := appendU32(nil, uint32(len(StateDigestDomain)))
	buf = append(buf, StateDigestDomain...)
	buf = appendU32(buf, StateDigestVersion)
	buf = append(buf, state.NetworkID...)
	buf = append(buf, state.Tip...)
	buf = appendU64(buf, state.Height)
	work := state.Work
	if work == nil {
		work = big.NewInt(0)
	}
	if work.Sign() < 0 {
		return nil, fmt.Errorf("chain work is negative")
	}
	workBytes := work.Bytes()
	buf = appendU32(buf, uint32(len(workBytes)))
	buf = append(buf, workBytes...)
	buf = appendU64(buf, uint64(len(state.UTXOs)))
	var prevHash []byte
	var prevIndex uint32
	var havePrev bool
	for _, output := range state.UTXOs {
		if output == nil {
			return nil, fmt.Errorf("nil utxo")
		}
		if havePrev {
			cmp := bytesCompare(prevHash, output.TxHash)
			if cmp > 0 || (cmp == 0 && prevIndex >= output.TxIndex) {
				return nil, fmt.Errorf("utxo list is not strictly ordered")
			}
		}
		prevHash = output.TxHash
		prevIndex = output.TxIndex
		havePrev = true
		buf = appendU32(buf, uint32(len(output.TxHash)))
		buf = append(buf, output.TxHash...)
		buf = appendU32(buf, output.TxIndex)
		buf = appendU64(buf, output.Value)
		buf = appendU32(buf, uint32(len(output.ScriptPubKey)))
		buf = append(buf, output.ScriptPubKey...)
		if output.IsCoinbase {
			buf = append(buf, 1)
		} else {
			buf = append(buf, 0)
		}
		buf = appendU64(buf, output.Height)
	}
	buf = appendU64(buf, state.Outstanding)
	buf = appendU64(buf, state.CoinbasePaid)
	return buf, nil
}

func bytesCompare(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	default:
		return 0
	}
}

func appendU32(buf []byte, value uint32) []byte {
	var raw [4]byte
	binary.BigEndian.PutUint32(raw[:], value)
	return append(buf, raw[:]...)
}

func appendU64(buf []byte, value uint64) []byte {
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], value)
	return append(buf, raw[:]...)
}

func addUint(a, b uint64) (uint64, error) {
	if a > ^uint64(0)-b {
		return 0, fmt.Errorf("coinbase sum overflow")
	}
	return a + b, nil
}
