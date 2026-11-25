package main

import (
	"encoding/json"
	"fmt"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/mempool"
)

// acceptNetworkBlock is the P2P block acceptance path after transport
// authentication. JSON decoding failures and chain rejection both return an
// error. A non-nil block with an error means the payload decoded and the
// chain refused it. A nil block means the payload was not a block.
func acceptNetworkBlock(node *chain.Chain, payload []byte) (*block.Block, error) {
	if node == nil {
		return nil, fmt.Errorf("chain is nil")
	}
	var decoded block.Block
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return nil, fmt.Errorf("unmarshal block: %w", err)
	}
	if err := node.AddBlock(&decoded); err != nil {
		return &decoded, err
	}
	return &decoded, nil
}

// acceptNetworkTransaction is the P2P transaction acceptance path after
// transport authentication. Admission uses the mempool's contextual checks.
func acceptNetworkTransaction(pool *mempool.Mempool, payload []byte) (*block.Transaction, error) {
	if pool == nil {
		return nil, fmt.Errorf("mempool is nil")
	}
	var tx block.Transaction
	if err := json.Unmarshal(payload, &tx); err != nil {
		return nil, fmt.Errorf("unmarshal transaction: %w", err)
	}
	if err := pool.AddTransaction(&tx); err != nil {
		return &tx, err
	}
	return &tx, nil
}
