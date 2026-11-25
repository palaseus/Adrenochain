# State transitions

## Accepting a block that extends the tip

`Chain.insertBlockLocked` then `commitExtension`:

1. Reject a nil block, a nil header, a second genesis, or an oversized block.
2. If the parent is not in memory or storage, hold the block in an in-memory orphan set (at most 64) and return `parent block unknown`. When the parent is later inserted, one connection attempt is made. Orphans are not persisted.
3. Require `height = parent.height + 1`.
4. Run `Consensus.ValidateBlock` against that parent: header validity, exclusive proof of work, Unix-second timestamp not before the parent and not more than two hours ahead of the local clock, difficulty equal to `ExpectedDifficulty(parent)`, Merkle root, and a structural transaction check. That structural check does not verify signatures. The parent is the block named by `PrevBlockHash`, including when that block is not the canonical tip.
5. Clone the UTXO set. `ValidateBlockTransactions` and `ProcessBlock` run on the clone. Failure discards the clone.
6. `StoreBlock`, then `StoreChainState` with the new tip hash and height. If either write fails, the live UTXO set and the canonical indexes stay as they were. A block file may already exist. A retry is allowed because the in-memory index records the block only after the marker write.
7. Replace the live UTXO set with the clone and publish the tip, height, canonical height index, and chain work.

## Accepting a side branch

If the block's chain work is less than or equal to the tip, the block is stored and indexed with its chain work. The canonical tip and the UTXO set do not change. A later child can make the branch heavier.

## Reorganization

If the block's chain work is strictly greater than the tip and the block does not extend the tip:

1. Walk parents to the common ancestor with the canonical chain. The walk must reach a canonical block.
2. Replay from genesis through the ancestor, then the new branch, on a fresh UTXO set. Each block is validated and applied. Any error leaves the live set untouched.
3. Store every block on the new branch, then write the chain-state marker.
4. Only after that write: install the fresh UTXO set, drop canonical height entries above the ancestor, and publish the new tip and chain work.

Disconnected coinbase outputs disappear because they are not part of the replay. `pkg/chain` does not insert them into a mempool. After the chain-state marker is stored and the mutation lock is released, `CanonicalObserver.CanonicalCommitted` runs synchronously. The node mempool removes confirmed transactions and conflicts, then admits a disconnected ordinary transaction only when it validates against the new UTXO set. Coinbase transactions are never admitted. An observer error is logged and does not roll the chain commit back. A failed reorganization does not notify the observer.

Equal work does not enter this path.

## Restart

`NewChain` trusts the chain-state marker as the canonical tip. It replays that parent walk, rechecks Merkle roots, and rechecks stateless consensus from height 1. It then lists persisted block files. A side branch is indexed when its parent is indexed and validation succeeds. It is not adopted during startup. A heavier candidate becomes canonical only on a later `AddBlock` that carries greater valid work. Invalid and corrupt files stay on disk and stay unindexed. `GetBlock` can still return a raw file. That read is not acceptance.

## Failure atomicity

The observable committed state is the pair `(chain state marker, replay of that chain)`. An in-memory UTXO set that diverges from that replay is not written back as a second source of truth. Process crash after the marker and before the in-memory publish is recovered by the next `NewChain` replay. Process crash before the marker keeps the previous tip. A block file written before the marker can remain as a non-canonical candidate.

`TestProcessCrashAtPersistenceBoundaries` starts a child process and sends `SIGKILL` at four extension stages. The child is selected only by `ADRENOCHAIN_CRASH_CHILD=1` inside that test. Production `NewChain` does not read those variables. A separate test installs the same probe with `InstallPendingCommitProbe` before `NewChain` for startup stages, and `SetCommitProbe` for reorganization stages. Before the block file, restart stayed on the previous tip and the block was absent. After the block file and before the chain-state marker, restart stayed on the previous tip and the extra file remained a non-canonical record. Before in-memory publication, the marker was already stored, so restart loaded the new tip. After publication, restart loaded that same committed tip. Startup stages `startup-history`, `startup`, `startup-branches`, and `startup-integrity` were killed and the following `NewChain` reproduced the committed tip, digest, and coinbase output. Reorganization stages were killed on a fresh directory each time: uncommitted stages kept the lighter height-4 tip; `before-publish` and `after-publish` loaded the shorter heavier tip. This is abrupt process death of a user-space process. It is not an operating-system crash and it is not power-loss durability. The file store writes a temporary file, syncs it, renames it, and syncs the directory. That is the implemented durability boundary.
