package sync

import (
	"errors"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
)

// chainHistory adapts the native chain. Synchronization status uses SyncView,
// not the UTXO diagnostic.
type chainHistory struct {
	node *chain.Chain
}

func newChainHistory(node *chain.Chain) *chainHistory {
	return &chainHistory{node: node}
}

func (a *chainHistory) Network() ([32]byte, error) {
	raw := a.node.NetworkID()
	if len(raw) != 32 {
		return [32]byte{}, ErrMalformed
	}
	var out [32]byte
	copy(out[:], raw)
	return out, nil
}

func (a *chainHistory) Tip() (BlockPoint, error) {
	view, err := a.node.SyncView()
	if err != nil {
		return BlockPoint{}, err
	}
	if len(view.Tip) != 32 {
		return BlockPoint{}, ErrMalformed
	}
	var hash [32]byte
	copy(hash[:], view.Tip)
	return BlockPoint{Height: view.Height, Hash: hash}, nil
}

func (a *chainHistory) HashAt(height uint64) (BlockPoint, bool, error) {
	raw, ok := a.node.CanonicalHash(height)
	if !ok || len(raw) != 32 {
		return BlockPoint{}, false, nil
	}
	var hash [32]byte
	copy(hash[:], raw)
	return BlockPoint{Height: height, Hash: hash}, true, nil
}

func (a *chainHistory) CanonicalSpan(anchor BlockPoint, maxBlocks, maxBytes int) (BlockPoint, []PageBlock, error) {
	anchorHeight, tipRaw, tipHeight, recs, err := a.node.CanonicalRecordsAfter(anchor.Hash[:], maxBlocks, maxBytes)
	if err != nil {
		if errors.Is(err, chain.ErrNotOnCanonical) {
			return BlockPoint{}, nil, ErrNoAncestor
		}
		return BlockPoint{}, nil, err
	}
	if anchorHeight != anchor.Height || len(tipRaw) != 32 {
		return BlockPoint{}, nil, ErrNoAncestor
	}
	var tipHash [32]byte
	copy(tipHash[:], tipRaw)
	blocks := make([]PageBlock, 0, len(recs))
	for _, rec := range recs {
		if len(rec.Hash) != 32 || len(rec.Parent) != 32 {
			return BlockPoint{}, nil, ErrMalformed
		}
		var hash, parent [32]byte
		copy(hash[:], rec.Hash)
		copy(parent[:], rec.Parent)
		blocks = append(blocks, PageBlock{
			Point:  BlockPoint{Height: rec.Height, Hash: hash},
			Parent: parent,
			Raw:    rec.Payload,
		})
	}
	return BlockPoint{Height: tipHeight, Hash: tipHash}, blocks, nil
}

func (a *chainHistory) Has(hash [32]byte) (uint64, bool) {
	height, _, ok := a.node.SyncValidatedBlock(hash[:])
	return height, ok
}

func (a *chainHistory) Accept(raw []byte, expect [32]byte) (bool, error) {
	if len(raw) == 0 || len(raw) > DefaultLimits().MaxFrameBytes {
		return false, ErrMalformed
	}
	var decoded block.Block
	if err := decoded.Deserialize(raw); err != nil {
		return false, err
	}
	sum := decoded.CalculateHash()
	if len(sum) != 32 {
		return false, ErrMalformed
	}
	var got [32]byte
	copy(got[:], sum)
	if got != expect {
		return false, ErrMalformed
	}
	err := a.node.AddBlock(&decoded)
	if err == nil {
		return false, nil
	}
	if benignSyncAdd(err) {
		return true, nil
	}
	return false, err
}
