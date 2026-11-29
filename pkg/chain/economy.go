
package chain

import (
	"bytes"
	"fmt"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/utxo"
)

// MonetaryPolicy returns the issuance schedule bound to this chain.
func (c *Chain) MonetaryPolicy() consensus.MonetaryPolicy {
	return c.policy
}

// BlockSubsidy is the new value a block at height is allowed to create.
func (c *Chain) BlockSubsidy(height uint64) (uint64, error) {
	return c.policy.AuthorizedSubsidy(height)
}

// TotalValue is the sum of unspent outputs.
func (c *Chain) TotalValue() (uint64, error) {
	return c.UTXOSet.TotalValue()
}

func resolveMonetaryPolicy(config *ChainConfig) (consensus.MonetaryPolicy, error) {
	policy := config.MonetaryPolicy
	if policy.Name == "" {
		policy = consensus.DevNetMonetaryPolicy()
	}
	if config.GenesisBlockReward != 0 && config.GenesisBlockReward != policy.GenesisAllocation {
		return consensus.MonetaryPolicy{}, fmt.Errorf("GenesisBlockReward %d is not the monetary policy allocation %d", config.GenesisBlockReward, policy.GenesisAllocation)
	}
	if _, err := policy.AuthorizedSubsidy(0); err != nil {
		return consensus.MonetaryPolicy{}, err
	}
	return policy, nil
}

// applyBlock checks issuance and authorization, then applies the block to state.
// state must be the UTXO set of the parent, or empty for genesis.
func (c *Chain) applyBlock(state *utxo.UTXOSet, b *block.Block) error {
	if err := c.checkEconomy(state, b); err != nil {
		return err
	}
	// ProcessBlock validates contextual authorization before checked mutation.
	return state.ProcessBlock(b)
}

func (c *Chain) utxoThrough(tip *block.Block) (*utxo.UTXOSet, error) {
	var reversed []*block.Block
	for current := tip; current != nil; {
		reversed = append(reversed, current)
		if current.Header == nil {
			return nil, fmt.Errorf("block header is nil")
		}
		if current.Header.Height == 0 {
			break
		}
		next := c.indexedBlock(current.Header.PrevBlockHash)
		if next == nil {
			return nil, fmt.Errorf("missing ancestor while checking monetary state")
		}
		current = next
	}
	fresh := c.newUTXOSet()
	for i := len(reversed) - 1; i >= 0; i-- {
		if err := c.applyBlock(fresh, reversed[i]); err != nil {
			return nil, err
		}
	}
	return fresh, nil
}

func (c *Chain) checkEconomy(state *utxo.UTXOSet, b *block.Block) error {
	if b == nil || b.Header == nil {
		return fmt.Errorf("block or header is nil")
	}
	if len(b.Transactions) == 0 || b.Transactions[0] == nil {
		return fmt.Errorf("block is missing its coinbase transaction")
	}
	coinbase := b.Transactions[0]
	if len(coinbase.Inputs) != 0 {
		return fmt.Errorf("coinbase transaction must have no inputs")
	}
	if len(coinbase.Outputs) == 0 {
		return fmt.Errorf("coinbase transaction must have at least one output")
	}
	if coinbase.LockTime != b.Header.Height {
		return fmt.Errorf("coinbase lock time %d must equal block height %d", coinbase.LockTime, b.Header.Height)
	}
	if !bytes.Equal(coinbase.Hash, coinbase.CalculateHash()) {
		return fmt.Errorf("coinbase hash does not commit its height")
	}
	for i, tx := range b.Transactions {
		if i == 0 {
			continue
		}
		if tx == nil || len(tx.Inputs) == 0 {
			return fmt.Errorf("multiple coinbase transactions")
		}
		if !bytes.Equal(tx.Hash, tx.CalculateHash()) {
			return fmt.Errorf("transaction %d hash is not canonical", i)
		}
	}
	for i, output := range coinbase.Outputs {
		if output == nil || len(output.ScriptPubKey) == 0 {
			return fmt.Errorf("coinbase output %d has an empty script", i)
		}
	}
	if err := state.RejectDuplicateIntents(b.Transactions); err != nil {
		return err
	}
	fees, err := c.blockFees(state, b)
	if err != nil {
		return err
	}
	subsidy, err := c.policy.AuthorizedSubsidy(b.Header.Height)
	if err != nil {
		return err
	}
	authorized, err := consensus.AddUint64(subsidy, fees)
	if err != nil {
		return fmt.Errorf("authorized coinbase overflow: %w", err)
	}
	paid, err := outputSum(coinbase)
	if err != nil {
		return err
	}
	if b.Header.Height == 0 {
		if fees != 0 {
			return fmt.Errorf("genesis block cannot collect fees")
		}
		if paid != subsidy {
			return fmt.Errorf("genesis allocation %d, coinbase paid %d", subsidy, paid)
		}
		return nil
	}
	if paid > authorized {
		return fmt.Errorf("coinbase outputs %d exceed authorized subsidy %d", paid, authorized)
	}
	return nil
}

func (c *Chain) blockFees(state *utxo.UTXOSet, b *block.Block) (uint64, error) {
	if len(b.Transactions) <= 1 {
		return 0, nil
	}
	// Sparse existing authoritative view; no full-state clone. CalculateFee +
	// checked AddUint64 + ordered ApplyBlock + contextual authorization unchanged.
	snap, err := state.AdmissionView(b.Transactions)
	if err != nil {
		return 0, err
	}
	var fees uint64
	for i, tx := range b.Transactions {
		if i == 0 {
			continue
		}
		fee, err := snap.CalculateFee(tx)
		if err != nil {
			return 0, err
		}
		// The declared Fee field is not an input to the subsidy cap.
		fees, err = consensus.AddUint64(fees, fee)
		if err != nil {
			return 0, fmt.Errorf("fee accumulation overflow: %w", err)
		}
		one := &block.Block{Header: b.Header, Transactions: []*block.Transaction{tx}}
		// The sparse view is discarded after the fee sum. Authorization runs on the real block.
		if err := snap.ApplyBlock(one); err != nil {
			return 0, err
		}
	}
	return fees, nil
}

func outputSum(tx *block.Transaction) (uint64, error) {
	var total uint64
	for i, output := range tx.Outputs {
		if output == nil {
			return 0, fmt.Errorf("coinbase output %d is nil", i)
		}
		next, err := consensus.AddUint64(total, output.Value)
		if err != nil {
			return 0, fmt.Errorf("coinbase output accumulation overflow: %w", err)
		}
		total = next
	}
	return total, nil
}
