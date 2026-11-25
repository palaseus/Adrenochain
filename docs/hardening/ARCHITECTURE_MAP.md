# Architecture map

What follows is the native execution path, not an inventory of every package under `pkg/`.

## Node

`cmd/gochain/main.go` `runNode`:

1. `storage.NewStorageFactory` — file storage unless `storage.db_type` is `leveldb`.
2. `chain.NewChain(DefaultChainConfig(), consensus.DefaultConsensusConfig(), storage)`.
3. `mempool.NewMempool` — not passed into `Chain`.
4. `miner.NewMiner` — reads `Chain.CalculateNextDifficulty` and calls `Chain.AddBlock`.
5. `net.NewNetwork(config, chain, mempool)` — libp2p. Received blocks are unmarshalled and passed to `Chain.AddBlock` (`cmd/gochain/main.go` around the block-message handler).

Consensus-critical boundary: a block or transaction affects authoritative state only if `Chain.AddBlock` commits it. Mempool admission, RPC, and miner assembly do not.

## Block tree

`Chain` keeps:

- `blocks`: hash to block, including side branches accepted in this process
- `blockByHeight`: canonical chain only
- `chainWork`: hash to cumulative `2^difficulty`, including side branches accepted in this process
- `accumulatedDifficulty`: canonical sum of the raw difficulty field. Not used for fork choice
- `UTXOSet`: canonical UTXO set, derived from the committed chain
- `orphans`: parent-hash to blocks whose parent was unknown, memory only

`storage.StorageInterface` stores block bodies and one chain-state record (`BestBlockHash`, `Height`). It has no batch primitive. File storage writes one JSON file per block via `writeJSONAtomic`. The chain-state file is the commit marker.

## Packages that do not decide the native canonical chain

Confirmed by absence from `cmd/gochain` construction, not by a proof that no test helper calls them:

- `pkg/consensus/hybrid_consensus.go` and `hybrid_consensus_optimized.go`
- `pkg/contracts/evm`, `pkg/contracts` WASM
- `pkg/defi`, `pkg/bridge`, `pkg/crosschain`, `pkg/governance`, `pkg/layer2`, `pkg/zk`, `pkg/privacy`
- `pkg/pdf`
- `pkg/ai`, `pkg/mev`, `pkg/lending` material, `pkg/exchange`

`pkg/utxo` does decide spend validity once `Chain` calls it. `pkg/block` decides identifiers. `pkg/consensus.Consensus` decides proof of work and retarget.

## Duplicated consensus math

`HybridConsensus.calculateExpectedDifficulty` still multiplies by `actual/expected` and still clamps with floating point. The native node does not call it. `Consensus.ValidateBlock` for a nil parent still falls back to the canonical height index. `Chain.insertBlockLocked` passes the real parent whenever it has one.
