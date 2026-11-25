# Authoritative validation matrix

`Consensus.ValidateBlock` is a stateless header and transaction-structure check. It checks the header, proof-of-work, timestamp window, expected difficulty, Merkle root, canonical transaction hashes, and local checkpoints. It does not check signatures, the network sighash binding, input existence, or the coinbase subsidy cap.

`applyBlock` is the contextual boundary for financial state. It checks issuance and authorization, then calls `UTXOSet.ProcessBlock`. `AddBlock` uses it for a tip extension, a reorganization, and a side-branch candidate. Startup replays the committed canonical chain through the same function. A sealed live UTXO set rejects `ApplyBlock`, so a direct call cannot bypass that boundary.

No known native path treats a block as canonical, or changes the live UTXO set, without that contextual check. `GetBlock` can still return a raw file. That read does not index the file and does not make it a parent.

The only accepted header version is 1. `Header.IsValid` rejects every other version before proof-of-work. There is no version-bit upgrade. A rejected version does not change the tip, and startup does not delete the stored file.

## Lock and notification

Chain mutation takes `mutationMu`, then `chain.mu`, then the UTXO lock. The mempool lock is taken only after `mutationMu` is released, inside the canonical observer. The observer runs synchronously before `AddBlock` returns. An observer error is logged and does not roll the commit back. A side-branch store does not notify the observer. A failed store before the chain-state record does not publish a new tip and does not notify.

## Paths

### Chain.AddBlock

- Entry: `pkg/chain/forkchoice.go` `AddBlock`.
- Stateless: `Consensus.ValidateBlock`.
- Contextual: `applyBlock` on the parent state for an extension, a reorganization, and a side branch.
- Network: sighash uses the chain `NetworkDigest`. An empty digest is not a default.
- Signature: `ValidateBlockTransactions` inside `ProcessBlock`.
- Monetary: `checkEconomy` caps coinbase outputs at the subsidy plus collected fees.
- Merkle: `ValidateBlock` recomputes the root from `CalculateHash` leaves.
- Difficulty: `ValidateBlock` checks `ExpectedDifficulty` against the indexed parent. Fork choice uses cumulative `2^D` work. The timestamp check compares `Timestamp.Unix()` seconds against that same parent, not against the canonical block at the same height and not against nanoseconds.
- Mutation: UTXO replacement and tip publication happen only after the chain-state record is stored. A missing parent becomes an in-memory orphan and does not change the UTXO set.
- Errors: returned to the caller. The previous tip remains.
- Tests: `TestAddBlockRejectsInvalidStateTransitions` covers a bad signature, wrong network, altered recipient, altered value, declared fee above the actual fee, missing input, duplicate spend, excessive coinbase, non-canonical txid, bad Merkle root, bad proof-of-work, bad branch difficulty, and version 0. `TestUnsupportedHeaderVersionFailsClosed` covers version 2 on `AddBlock` and on startup replay. `TestDirectLiveMutationFailsClosed` covers a sealed `ApplyBlock`.
- Gap: none for header version. Gossip still uses `acceptNetworkBlock`, the same function as loopback `POST /v1/block`. The libp2p negative suite drives `/adrenochain/work/1.0.0`, not a separately signed gossip protobuf.

### Startup replay

- Entry: `NewChain` walks the stored canonical tip and calls `applyBlock` on the live sealed set.
- Stateless: Merkle root is recomputed for every canonical height. From height 1, `Consensus.ValidateBlock` runs again (proof of work, difficulty, Merkle, structure). Genesis is not mined, so it does not take that proof-of-work check.
- Contextual: `applyBlock`.
- Network: genesis `PrevBlockHash` must equal the current `NetworkDigest`. A mismatch returns before any delete.
- Signature and monetary: same `applyBlock` path.
- Mutation: builds the live UTXO set and cumulative work for the committed tip only. `indexSideBranches` then adds validated non-canonical candidates and does not change the tip.
- Errors: `NewChain` fails and leaves the files in place.
- Tests: `TestPersistedSideBranchCanWinAfterRestart`, `TestStateDigestTracksCanonicalChanges`, `TestProcessCrashAtPersistenceBoundaries`, and `TestTamperedCanonicalBodyFailsStartup`.
- Gap: a genesis body is checked against its Merkle root and its network binding. Its nonce-0 header is not required to satisfy proof of work.

### Side-branch index

- Entry: `indexSideBranches` after canonical replay.
- Stateless: `Consensus.ValidateBlock` against the indexed parent.
- Contextual: `utxoThrough` plus `applyBlock`.
- Mutation: sets `blocks` and `chainWork` only. It does not set the tip, height, or `blockByHeight`.
- Errors: a failed record stays on disk and is not indexed. A missing parent stays unindexed.
- Tests: `TestInvalidPersistedRecordsStayNonAuthoritative`, `TestRestartDoesNotAdoptUncommittedHeavierBlock`.
- Gap: `GetBlock` still returns the raw file. Callers must not treat that as acceptance. `AddBlock` will not.

### P2P blocks

- Entry: `cmd/gochain` block subscription, then `acceptNetworkBlock`, then `Chain.AddBlock`.
- Stateless, contextual, network, signature, monetary, Merkle, and difficulty: `AddBlock`.
- Mutation: `AddBlock`.
- Errors: logged. The tip does not move. A decode failure and a validation failure are counted separately when monitoring is enabled.
- Tests: `TestNetworkAcceptanceRejectsBadPayloads` calls `acceptNetworkBlock` with malformed JSON and an over-subsidy block. `tests/dist` experiment G posts a block through the loopback control, which calls the same function.
- Gap: the package test does not open a libp2p stream. The distributed run is the process-level check.

### P2P transactions

- Entry: transaction subscription, then `acceptNetworkTransaction`, then `Mempool.AddTransaction`.
- Stateless: `Transaction.IsValid` and the canonical hash.
- Contextual: `UTXOSet.ValidateTransaction` when the mempool is not in test mode, including the signature and network binding.
- Network: the mempool uses the chain UTXO set's bound digest.
- Signature: `verifyInputAuthorization`.
- Monetary: fee, dust, and input-sum checks in the mempool. This does not mint value.
- Merkle and difficulty: not applicable to a loose transaction.
- Mutation: mempool maps only. The chain UTXO set is not spent until a block is committed.
- Errors: returned. The pool count is unchanged on rejection.
- Tests: `TestNetworkAcceptanceRejectsBadPayloads` rejects a coinbase through the mempool. Experiment G posts a bad signature and malformed JSON.
- Gap: mempool dust and fee checks are policy, not the consensus subsidy rule.

### Loopback control

- Entry: `127.0.0.1` `POST /v1/block` and `POST /v1/transaction` in `cmd/gochain/control.go`.
- Validation: the same `acceptNetworkBlock` and `acceptNetworkTransaction` functions as P2P.
- Mutation: no direct UTXO write. Mining control starts or stops the miner, which submits through `AddBlock`.
- Read interface: `GET /v1/diagnostic` returns the network digest, tip, height, cumulative work, state digest, outstanding value, coinbase paid, UTXO records, and mempool hashes. It does not return private keys and it does not mutate state.
- Tests: `tests/dist` experiments A–H.
- Gap: the control server is loopback-only. The public `pkg/api` server does not expose this route.

### Public HTTP API

- Entry: `pkg/api` `GET` routes for height, blocks, balances, and peers.
- Validation: none. The routes do not submit blocks or transactions.
- Mutation: none.
- Tests: existing API handler tests.
- Gap: `GET /api/v1/chain/info` does not yet include the diagnostic digest. The node control server does.

### Miner

- Entry: `Miner.mineNextBlockWithStop` builds a candidate and calls `Chain.AddBlock`.
- Stateless and contextual: `AddBlock`.
- Monetary: the coinbase value is the schedule subsidy plus `CalculateFee` of the selected transactions. `AddBlock` checks that cap again.
- Mutation: only if `AddBlock` commits. `StopMining` joins the worker before it returns.
- Tests: `TestMinedBlockWithBadAuthorizationDoesNotMoveTheTip`. Distributed experiments mine through the node process.
- Gap: the miner removes included transactions itself, and the canonical observer removes them again. The second removal is a no-op.

### Mempool admission and reconciliation

- Entry: `Mempool.AddTransaction` and `CanonicalCommitted`.
- Contextual: admission validates against the current UTXO set. Reconciliation rebuilds the pool against the committed set, drops confirmed and conflicting transactions, and admits a disconnected ordinary transaction only if it validates. Coinbases are never admitted.
- Mutation: mempool contents. Installed in one replacement after selection.
- Tests: `TestMempoolReconcilesCanonicalChanges`, `TestReorgRecoversEligibleSpendAndDropsConflict`, `TestFailedReorgLeavesMempoolUntouched`.
- Gap: a full-module `-race` run of `./...` has not been repeated after these edits. Experiment E with race-built node binaries passed in `/tmp/adreno-iv/dist-race2.log` (5.36s): both mempools held the recovered spend, and a later block confirmed it.

### Work sync

- Entry: `/adrenochain/work/1.0.0` in `pkg/sync/worksync.go`, registered by the node before bootstrap dials.
- Stateless and contextual: received blocks go through `Chain.AddBlock` in height order.
- Network: a different `NetworkDigest` returns `ErrIncompatibleNetwork` and applies nothing.
- Mutation: only `AddBlock`. The server sends its canonical chain only when its cumulative work is strictly greater.
- Tests: distributed experiments A–J. `TestAdversarialWorkSync` is a local libp2p peer that answers the node's pull on `/adrenochain/work/1.0.0`. It is not the loopback HTTP server. After each rejection the tip, height, work, state digest, outstanding value, and UTXO count were unchanged. A later ordered pull of a valid parent and child advanced the tip. A second pull of those same blocks left the tip in place.
- Gap: the older `SyncProtocol.syncWithPeer` still simulates sync and is not called by `cmd/gochain`. The client applies block frames even when the server's advertised work is not greater; invalid frames still fail in `AddBlock`. Peer work claims are not proof. `Pull` does not dial. Before that change, `/tmp/adreno-iv/dist-race3-full.log` failed C-partition because a peer count returned within two seconds of disconnect. After it, C passed three race repeats in `/tmp/adreno-iv/dist-race-c3.log`.

### Wallet and experimental modules

- Wallet CLI commands construct transactions against a dummy UTXO set. They do not call `AddBlock`.
- `pkg/api` wallet routes are read-only.
- Experimental EVM, PDF, bridge, and hybrid-consensus types are not the `cmd/gochain` chain. They are not native acceptance paths.

## Negative coverage

| Rejection | Exercised through |
| --- | --- |
| Invalid signature | `AddBlock`, miner, mempool, loopback transaction, work-sync stream |
| Wrong-network signature | `AddBlock`, loopback transaction, work-sync stream |
| Altered recipient or value | `AddBlock`, work-sync stream |
| Bad declared fee | `AddBlock` |
| Missing input, duplicate spend | `AddBlock`, mempool conflict, work-sync duplicate transaction id |
| Excessive coinbase | `AddBlock`, `acceptNetworkBlock`, sync adapter, loopback block, work-sync stream |
| Bad txid, Merkle, proof-of-work, difficulty, version other than 1 | `AddBlock` and work-sync stream. Version 2 is also rejected on startup replay |
| Malformed encoding | `acceptNetworkBlock`, `acceptNetworkTransaction`, loopback, work-sync frame |
| Unsupported work-sync frame | work-sync stream (`unknown work sync frame`) |
| Incompatible `NetworkDigest` | work sync and distributed experiment H |
| Shorter heavier branch | distributed experiment I on `--network custom` |
| Equal work | distributed experiment J. Equal advertised work did not move either tip. A scripted pull stored the sibling without changing the tip, then a heavier child was adopted by both nodes |
| Recovered transaction relay | distributed experiment E. Both mempools held the spend, then a later block confirmed it |
