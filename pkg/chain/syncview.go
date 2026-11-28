package chain

import (
	"bytes"
	"errors"
	"github.com/palaseus/adrenochain/pkg/block"
	"math/big"
)

// ErrNotOnCanonical means the requested hash is absent from the canonical
// height index. A validated side block can still exist in the block tree.
var ErrNotOnCanonical = errors.New("anchor is not on the canonical chain")

// SyncView is the canonical tip identity used by synchronization.
// It does not copy the UTXO set and it does not walk coinbase outputs.
type SyncView struct {
	NetworkID []byte
	Tip       []byte
	Height    uint64
	Work      *big.Int
}

// CanonicalRecord is one canonical block prepared for a bounded history page.
// Payload is the native block encoding. Work is not included. A peer must
// recompute cumulative work from validated headers.
type CanonicalRecord struct {
	Height  uint64
	Hash    []byte
	Parent  []byte
	Payload []byte
}

// SyncView returns tip identity under the chain lock. Remote work claims are
// not an input.
func (c *Chain) SyncView() (SyncView, error) {
	if c == nil {
		return SyncView{}, errors.New("chain is nil")
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	work := c.chainWork[string(c.tipHash)]
	if work == nil {
		work = big.NewInt(0)
	}
	return SyncView{
		NetworkID: append([]byte(nil), c.networkID...),
		Tip:       append([]byte(nil), c.tipHash...),
		Height:    c.height,
		Work:      new(big.Int).Set(work),
	}, nil
}

// CanonicalHash returns the canonical block hash at height.
func (c *Chain) CanonicalHash(height uint64) ([]byte, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	b := c.getBlockByHeightLocked(height)
	if b == nil {
		return nil, false
	}
	return append([]byte(nil), b.CalculateHash()...), true
}

// SyncValidatedBlock reports a block that has local cumulative work.
// Canonical is false for a validated block that is not on the current tip path.
// Neither result is a claim about a remote peer.
func (c *Chain) SyncValidatedBlock(hash []byte) (height uint64, canonical bool, ok bool) {
	if c == nil || len(hash) != 32 {
		return 0, false, false
	}
	b := c.indexedBlock(hash)
	if b == nil || b.Header == nil {
		return 0, false, false
	}
	got, exists := c.CanonicalHash(b.Header.Height)
	return b.Header.Height, exists && bytes.Equal(got, hash), true
}

// CanonicalRecordsAfter copies a stable canonical span after anchor.
// The span stops at maxBlocks or maxBytes. The snapshot tip is the tip
// observed while the chain lock is held, so a page does not mix branches.
// A broken height link is rebuilt once from the tip and then read again.
func (c *Chain) CanonicalRecordsAfter(anchor []byte, maxBlocks, maxBytes int) (uint64, []byte, uint64, []CanonicalRecord, error) {
	if c == nil {
		return 0, nil, 0, nil, errors.New("chain is nil")
	}
	if len(anchor) != 32 || maxBlocks < 1 || maxBytes < 1 {
		return 0, nil, 0, nil, errors.New("canonical page bounds")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	anchorHeight, err := c.canonicalHeightLocked(anchor)
	if err != nil {
		return 0, nil, 0, nil, err
	}
	recs, err := c.collectCanonicalLocked(anchor, anchorHeight, maxBlocks, maxBytes)
	if err != nil {
		c.rebuildCanonicalIndexLocked()
		anchorHeight, err = c.canonicalHeightLocked(anchor)
		if err != nil {
			return 0, nil, 0, nil, err
		}
		recs, err = c.collectCanonicalLocked(anchor, anchorHeight, maxBlocks, maxBytes)
		if err != nil {
			return 0, nil, 0, nil, err
		}
	}
	return anchorHeight, append([]byte(nil), c.tipHash...), c.height, recs, nil
}

func (c *Chain) canonicalHeightLocked(anchor []byte) (uint64, error) {
	b := c.blocks[string(anchor)]
	if b == nil || b.Header == nil || c.chainWork[string(anchor)] == nil {
		return 0, ErrNotOnCanonical
	}
	canon := c.getBlockByHeightLocked(b.Header.Height)
	if canon == nil || !bytes.Equal(canon.CalculateHash(), anchor) {
		return 0, ErrNotOnCanonical
	}
	return b.Header.Height, nil
}

func (c *Chain) collectCanonicalLocked(anchor []byte, anchorHeight uint64, maxBlocks, maxBytes int) ([]CanonicalRecord, error) {
	previous := append([]byte(nil), anchor...)
	out := make([]CanonicalRecord, 0, maxBlocks)
	used := 0
	for height := anchorHeight + 1; height <= c.height && len(out) < maxBlocks; height++ {
		current := c.getBlockByHeightLocked(height)
		if current == nil || current.Header == nil || current.Header.Height != height {
			return nil, errors.New("canonical index is missing a height")
		}
		hash := current.CalculateHash()
		parent := append([]byte(nil), current.Header.PrevBlockHash...)
		if !bytes.Equal(parent, previous) {
			return nil, errors.New("canonical index link is broken")
		}
		payload, err := current.Serialize()
		if err != nil {
			return nil, err
		}
		if len(payload) == 0 || used > maxBytes-len(payload) {
			break
		}
		used += len(payload)
		out = append(out, CanonicalRecord{
			Height:  height,
			Hash:    append([]byte(nil), hash...),
			Parent:  parent,
			Payload: payload,
		})
		previous = hash
	}
	return out, nil
}

func (c *Chain) rebuildCanonicalIndexLocked() {
	next := make(map[uint64]*block.Block, len(c.blockByHeight))
	current := c.bestBlock
	for current != nil && current.Header != nil {
		height := current.Header.Height
		if _, duplicate := next[height]; duplicate {
			break
		}
		next[height] = current
		if height == 0 {
			break
		}
		parent := c.getBlockLocked(current.Header.PrevBlockHash)
		if parent == nil || parent.Header == nil || parent.Header.Height != height-1 {
			break
		}
		current = parent
	}
	c.blockByHeight = next
}
