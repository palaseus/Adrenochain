# Crash recovery

Status: storage-fault injection only. Process termination was not exercised. Physical power-loss durability is not claimed.

The commit order is documented in `CRASH_CONSISTENCY.md`. `StoreChainState` is the tip marker. Block bodies are written first. The live UTXO set is published only after the marker returns. `TestFailedTipPersistenceDoesNotPublishBlock` and `TestReorgPersistenceFailureKeepsPriorState` inject `MockFailingStorage` errors. They do not send `SIGKILL`.

`writeJSONAtomic` returning nil means the method returned. It does not by itself prove that a power loss after the call would still show the new file. There is no multi-key storage transaction. A crash between the block write and the marker leaves the new body unreferenced by the tip. `NewChain` does not scan the directory for it. A later `AddBlock` of the same block can still adopt it, because the duplicate check requires both the memory index and chain work.

Restart replay of a committed tip is covered by `TestRestartRestoresCanonicalHistoryAndBalances`, the restart half of the reorg test, and `TestCoinbaseRulesAndSupply`. Those are in-process `NewChain` calls. They check height, tip, and balances for the cases they build. They do not kill a child process, and they do not report a separate UTXO state digest beyond `TotalValue`.

Side branches are not reindexed after restart (M6). Orphans are memory-only and capped at 64. A node that stored a competing branch, exited, and then received more work on that branch cannot adopt it from the stored body alone, because startup walks only the canonical tip.

No subprocess harness was added in this session.
