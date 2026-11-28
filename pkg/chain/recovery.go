package chain

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
)

// blockInventory is an optional storage capability. Mocks of StorageInterface
// do not need it. File and LevelDB stores implement it. A missing method means
// restart cannot see side branches; the canonical chain state is still loaded.
type blockInventory interface {
	ListBlocks() ([]*block.Block, error)
}

// recheckStoredBlock rejects a committed record whose transactions do not
// match its Merkle root. Proof of work is skipped only for the exact
// configured genesis. Every later block must pass the stateless consensus
// checks, including proof of work and difficulty.
func (c *Chain) recheckStoredBlock(height uint64, current *block.Block) error {
	if current == nil || current.Header == nil {
		return fmt.Errorf("stored block at height %d is missing", height)
	}
	root, err := block.MerkleRoot(current.Transactions)
	if err != nil || !bytes.Equal(root, current.Header.MerkleRoot) {
		return fmt.Errorf("stored block at height %d has a merkle root that does not match its transactions", height)
	}
	if height == 0 {
		if err := c.requireConfiguredGenesis(current); err != nil {
			return err
		}
		return nil
	}
	if err := c.consensus.ValidateBlock(current, c.blockByHeight[height-1]); err != nil {
		return fmt.Errorf("stored block at height %d failed stateless validation: %w", height, err)
	}
	return nil
}

// requireConfiguredGenesis rejects a height-0 record that is not the block
// this process would create for its network and monetary configuration.
// The comparison is the header hash, which covers the network parent, the
// timestamp, the difficulty, the nonce, and the coinbase commitment.
func (c *Chain) requireConfiguredGenesis(current *block.Block) error {
	expected := c.expectedGenesisBlock()
	if current == nil || !bytes.Equal(current.CalculateHash(), expected.CalculateHash()) {
		return fmt.Errorf("stored genesis is not the configured genesis for %s", c.policy.Name)
	}
	return nil
}

// indexSideBranches loads persisted blocks that are not on the committed
// canonical chain. A record is indexed only after its parent is indexed, its
// height is contiguous, stateless consensus checks pass, and applyBlock accepts
// it against that parent. Indexed blocks are candidates. This does not change
// the chain-state tip, height, or blockByHeight. Invalid and corrupt records
// are left on disk and are not indexed. Missing parents stay unindexed.
func (c *Chain) indexSideBranches() error {
	if err := c.hitCommitProbe(CommitStartupBranches); err != nil {
		return err
	}
	lister, ok := c.storage.(blockInventory)
	if !ok {
		return nil
	}
	records, err := lister.ListBlocks()
	if err != nil {
		return fmt.Errorf("list persisted blocks: %w", err)
	}
	pending := make(map[string]*block.Block, len(records))
	for _, candidate := range records {
		if candidate == nil || candidate.Header == nil {
			continue
		}
		hash := candidate.CalculateHash()
		key := string(hash)
		if _, exists := c.blocks[key]; exists {
			continue
		}
		pending[key] = candidate
	}
	for len(pending) > 0 {
		progressed := false
		for key, candidate := range pending {
			parent := c.blocks[string(candidate.Header.PrevBlockHash)]
			if parent == nil || parent.Header == nil {
				continue
			}
			reject := false
			if parent.Header.Height+1 != candidate.Header.Height {
				reject = true
			} else if err := c.consensus.ValidateBlock(candidate, parent); err != nil {
				reject = true
			} else if parentState, err := c.utxoThrough(parent); err != nil {
				reject = true
			} else if err := c.applyBlock(parentState, candidate); err != nil {
				reject = true
			} else {
				parentWork := c.chainWork[string(parent.CalculateHash())]
				if parentWork == nil {
					parentWork = big.NewInt(0)
				}
				total := new(big.Int).Add(parentWork, consensus.BlockWork(candidate.Header.Difficulty))
				c.blocks[key] = candidate
				c.chainWork[key] = total
				delete(pending, key)
				progressed = true
				continue
			}
			if reject {
				delete(pending, key)
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}
	c.evictSideBlocks()
	return nil
}
