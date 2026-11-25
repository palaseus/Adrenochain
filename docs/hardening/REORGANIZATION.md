# Reorganization

`Chain.reorganizeTo`:

1. Find the ancestor that is already canonical.
2. Replay genesis through that ancestor and then the new branch on a new UTXO set. Validation failure returns before any live state changes.
3. Store the new branch's blocks.
4. Store the chain-state marker.
5. Install the replayed UTXO set and the new canonical indexes.

Coinbase outputs that existed only on the disconnected branch are absent after the replay. `TestForkChoiceReorganizesToGreaterWork` checks `light-4` balance 0 and `heavy-2` balance `1000000`, including after `NewChain` on the same store.

There is no mempool in `Chain`. Disconnected transactions are not reinserted. Coinbases are not converted into ordinary mempool transactions because they are not reinserted at all.

A reorganization that fails UTXO validation does not move the tip. The invalid-branch test corrupts difficulty after mining and checks that the tip hash and UTXO stats stay put.

Orphans: a child received before its parent returns `parent block unknown` and is kept in memory. `TestOrphanConnectsWhenParentArrives` adds the parent second and expects the child to become the tip. The orphan set is capped at 64 and is not written to storage.
