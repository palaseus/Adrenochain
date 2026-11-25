# Crash consistency

## Commit point

`storage.StorageInterface` does not expose a multi-key transaction. The chain treats `StoreChainState` as the commit marker.

Order in `commitExtension` and `reorganizeTo`:

1. Build the next UTXO set on a clone or on a fresh replay.
2. Write block bodies.
3. Write the chain-state marker.
4. Publish the UTXO set and indexes in memory.

If step 3 fails, step 4 does not run. `TestFailedTipPersistenceDoesNotPublishBlock` (pre-existing) and `TestReorgPersistenceFailureKeepsPriorState` both set `MockFailingStorage.failOnStoreChainState` and require the previous height, tip, and UTXO stats.

If the process stops after step 3 and before step 4, the next `NewChain` replays the marker's chain and rebuilds the UTXO set. That recovery path is the same one used by `TestRestartRestoresCanonicalHistoryAndBalances` and by the restart half of the reorg test. It was not produced by killing a child process.

Block bodies written in step 2 without a marker are ignored on startup. `NewChain` does not scan for them. A retry of `AddBlock` is possible because the memory index is updated only in step 4. `GetBlock` can still load the body from storage into the cache. The duplicate check requires both the cache entry and chain work, so a cached but uncommitted block can be adopted later.

## What this does not prove

- Torn writes inside `writeJSONAtomic`.
- LevelDB batch behavior. The chain uses the interface, and the tests use file storage.
- Crash during `NewChain`'s replay.
- Reindexing of non-canonical files after restart (open M6).
