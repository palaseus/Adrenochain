# Cross-component review

No combined scenario was executed against a new process. The height-9999 generator is the heavy job. The notes below are source traces of interactions that isolated tests do not cover. They are not integrated qualification.

## Native V2 spend, mempool, and miner

`ValidateSpend` authorizes every input with `txauth.Authorize` and charges `countTx`. `BlockBudget` charges `VerificationBudget.Add`. For a well-formed witness, `ParseWitnessScript` consumes the whole script, so `len(ScriptSig)` and `len(body)+2` match. A malformed witness fails both parsers.

The sealed mempool does not use that budget. It admits on `ValidateTransaction`, orders by declared `tx.Fee / size`, and evicts by popping the low-fee heap. The Native V2 miner then measures `GetBlockSize` and `budget.Add`, and stops at the first transaction that does not fit. `insertBlockLocked` uses the same `GetBlockSize`. On the Native V2 path the miner and the validator share the size function and the verification budget. Coinbase value is an 8-byte field, so a larger fee does not change the coinbase size that was reserved.

That does not make the mempool policy correct. A declared fee can outrank an actual fee. Eviction can remove a better resident. Neither path changes the coinbase cap in `checkEconomy`, which uses `CalculateFee`.

Unconfirmed Native V2 parents are not visible at admission time: admission looks up chain UTXOs. Recovery is different. `selectEligible` applies earlier transactions in the batch to a staged set, so a parent and child from a disconnected block can both be reinstalled. The pool index is still the envelope hash, so template order does not wait for the parent. A higher-fee child makes `coinbaseFor` fail, and `createNewBlock` returns nil. That stall was read, not executed. Alternative witnesses of one intent spend the same outpoint, so the second is rejected as already spent in the pool. That conflict rule was not re-executed.

`install` used to keep every recovered transaction. A batch larger than `maxSize` left `currentSize` above the cap, and the next `AddTransaction` wrapped `maxSize-currentSize` and added more. Source fingerprint `95f40ad2` evicts back to the cap. Binary `96d8b1fb` does not.

## Publication, health, and mining

`storeCanonicalMarker` publishes the in-memory generation even when the directory sync reports `ErrReplacementDurabilityUnknown`, then sets `publicationErr`. `AddBlock` and `insertBlockLocked` return that error. The miner checks it before building a template. HTTP submission, relay, and the network handler check it. `Mempool.AddTransaction` does not.

Before this audit, nested health still said `live`. After AUDIT-01, the source report says `degraded` / `reopen_required`. Binary `96d8b1fb…` does not contain that report.

This audit did not interrupt a process during publication.

## Equal work and sync

`worksync.handle` sends a history when local work is greater than or equal to the advertised remote work. `isBetterChain` returns true for a side branch only when total work is strictly greater. Equal work can be stored and validated. It does not become the tip. There is no aggregate budget across repeated pulls. XIII receiver sync was not run. The generator's files are produced history, not a transferred history.

## Restart and genesis

`recheckStoredBlock` at height 0 calls `requireConfiguredGenesis` and does not call `ValidateBlock`. Later heights call `ValidateBlock`, which includes proof of work. `AddBlock` rejects every height-0 block. The preserved standard-4 and adversarial-2 genesis headers miss difficulty 1 because they are that configured block. This was read, not re-executed. The chain package tests were not run.

## Monetary replay versus the node

The Python replay checks ancestry, non-genesis proof of work, coinbase locktime equal to height, and the devnet cap (allocation 5 at height 0, later coinbase at most 1_000_000 plus actual fees). It does not recompute the network digest. It does not verify ML-DSA inside the Python process. Those limits are already in the corruption result. No new mismatch was produced because `check.py` main was not run.

## Scenarios not exercised

- A hybrid transaction evicted, readmitted, confirmed, reorged, and reconfirmed.
- A child of an IntentID that has two valid witnesses.
- A crash while a heavier branch is published.
- A receiver resuming from a saved anchor.
- A near-capacity pool receiving a conflict during sync.
- A transaction that is valid on one branch and contextually invalid after a reorg.

Do not treat component passes as evidence that these compositions work.
