# Storage requirements for a future Native V2 ledger

**Requirements only.** Continuation XIV is not merged into `/media/genius/INTERNAL SSD/adreno-xx`. Schema 1 stays a V1 encoding. The Native V2 candidate persists blocks in the existing file store.

Four profiles stay separable:

| Profile | Location | Status |
| --- | --- | --- |
| A. Native V1 file store | Frozen node and this tree's V1 profile | Qualified experimental baseline. |
| B. Native V1 transactional ledger | `/media/genius/INTERNAL SSD/adreno-xiv`, `pkg/storage/txledger`, schema 1 | Candidate. Not selected by the node. |
| C. Native V2 file store | This tree, policy name `native-v2` | Experimental consensus candidate. |
| D. Native V2 transactional ledger | Not created | Blocked on the requirements below. |

Comparing A with B isolates storage defects on V1. Comparing A with C isolates consensus defects. Comparing C with D, once D exists, isolates storage defects on V2. Merging B into C would mix those faults.

## What schema 1 already stores

`UTXORec` is `TxHash`, `Index`, `Value`, `Height`, `Coinbase`, and `Script`. `Step` stores the block body, spent and created records, supply, coinbase paid, and cumulative work. `undoRec` stores the parent, prior supply, prior work, and the spent and created sets. The journal stores disconnect and connect identities. The schema key binds schema version 1 and the network digest. A different schema or network fails closed.

## What V2 needs from a later schema

A V2 schema has to represent the following without reinterpreting V1 scripts.

- Typed locks. `Script` can hold the `ADNV2` bytes, and the outpoint hash has to be `IntentID`, not the witness-committing envelope hash. Schema 1's `TxHash` field has no marker that says which identifier it is. A V2 schema needs an explicit identifier class so a V1 file cannot be read as V2.
- Authorization descriptors. The 32-byte commitment is inside the lock. The descriptor itself is not a UTXO field. Verifiers recompute the commitment from the witness. The schema must not store a descriptor as a substitute for the witness.
- Variable witnesses. Classical witnesses are 131 bytes on the wire. ML-DSA-65 and hybrid witnesses are several kilobytes. The block body has to keep the canonical envelope bytes. A UTXO record does not need the spending witness. An undo record needs the spent coin, including its typed lock, so a reorganization can restore it.
- Data-carrier exclusion. Type 2 outputs stay in the block body and out of `Created`. Their indexes still exist in the transaction. A created-record list that renumbers outputs would break later spends.
- Canonical transaction identity. The ledger should commit the envelope bytes that produce the Merkle leaf. Storing only `IntentID` would drop the witness the block committed.
- Undo records. Restoring a classical, ML-DSA, or hybrid coin has to restore value, height, coinbase flag, and the typed lock. Removing a data output is a no-op on the UTXO set.
- Persistent UTXO state keyed by `IntentID` and index.
- Monetary digests. Supply and coinbase-paid totals follow the same conservation rule, including the implicit burn when `actual` exceeds the declared fee. Data outputs add nothing.
- Reorganization journals. Disconnect and connect lists have to name block hashes. Equal work must not flip the recorded tip. A shorter heavier branch must.

Network identity is already a 32-byte digest in the schema record. V2's digest differs because the policy name differs. That is necessary and not sufficient: the identifier class and the data-output rule are additional.

## What this continuation did not do

No schema 2 was written. No XIV package was copied. File-store restart of a V2 chain is covered by `TestNativeV2IntraBlockMoneyAndRestart` and by the reorganization test's in-process restore. Restart persistence of a non-canonical side branch was not asserted. Crash injection and power loss stay XIV work. `power_loss` remains NOT_CLAIMED.
