# Mempool reconciliation

Status: implemented for the native node. Defect M5 is closed for this behavior. M14, peer relay of a recovered transaction, is closed by experiment E.

`Mempool.CanonicalCommitted` runs from `Chain.AddBlock` after `mutationMu` is released, and only when the canonical tip changed. The chain commit is not rolled back if the observer returns an error.

The replacement is installed in one step. A failure before that step leaves the previous pool. Confirmed transactions are removed. Transactions that spend an outpoint spent by the new canonical branch are removed. A disconnected non-coinbase transaction is admitted only when it validates against the committed UTXO set, or against an output created earlier in the same recovery batch. Coinbases are not admitted. A transaction that was already confirmed is not given a bypass.

`cmd/gochain` wraps the pool in `relayPool`. After reconciliation it JSON-encodes and publishes only hashes that were absent before the call, and it skips coinbases. The receiver on `/adrenochain/tx/1.0.0` admits the transaction and does not announce it again. Gossip publication is separate. `POST /v1/transaction` also announces.

Experiment E, isolated non-race run `/tmp/adreno-iv/dist-iv.log` (3.02s) and race-built children `/tmp/adreno-iv/dist-race2.log` (5.36s): a spend confirmed only on the losing branch returned to the reorganized node's mempool, the peer's mempool then contained the same hash, and a later block on the peer confirmed it on both nodes. Experiment D kept the conflicting disconnected spend out of both mempools.

In-process coverage: `TestMempoolReconcilesCanonicalChanges`, `TestReorgRecoversEligibleSpendAndDropsConflict`, `TestFailedReorgLeavesMempoolUntouched`, `TestConcurrentAdmissionAndReconcile`.

Not shown: a long dependency chain through a reorganization, and a full-module `-race` run of `./...` after these edits.
