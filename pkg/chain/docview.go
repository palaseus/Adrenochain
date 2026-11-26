package chain

import (
	"bytes"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/doccommit"
)

// docHistory adapts a validated chain to document-proof checks.
// GetBlock is not used. A raw storage hit is not treated as a known block.
type docHistory struct {
	c *Chain
}

// DocumentHistory returns the local validated view used for canonical checks.
// It does not follow a peer tip. A nil chain is unavailable.
func DocumentHistory(c *Chain) doccommit.History {
	if c == nil {
		return docHistory{}
	}
	return docHistory{c: c}
}

func (h docHistory) Network() [32]byte {
	var out [32]byte
	if h.c == nil {
		return out
	}
	id := h.c.NetworkID()
	if len(id) == 32 {
		copy(out[:], id)
	}
	return out
}

func (h docHistory) Available() bool {
	if h.c == nil || h.c.GetBestBlock() == nil {
		return false
	}
	return len(h.c.NetworkID()) == 32
}

func (h docHistory) TipHeight() uint64 {
	if h.c == nil {
		return 0
	}
	return h.c.GetHeight()
}

func (h docHistory) Block(hash [32]byte) doccommit.BlockInfo {
	if h.c == nil {
		return doccommit.BlockInfo{}
	}
	b := h.c.indexedBlock(hash[:])
	if b == nil || b.Header == nil {
		return doccommit.BlockInfo{}
	}
	at := h.c.GetBlockByHeight(b.Header.Height)
	canonical := at != nil && bytes.Equal(at.CalculateHash(), hash[:])
	return doccommit.BlockInfo{Height: b.Header.Height, Canonical: canonical, Known: true}
}

// ValidatedBlock returns a block in the validated tree.
// A block that exists only as a storage record is not returned.
func (c *Chain) ValidatedBlock(hash []byte) *block.Block {
	if c == nil {
		return nil
	}
	return c.indexedBlock(hash)
}
