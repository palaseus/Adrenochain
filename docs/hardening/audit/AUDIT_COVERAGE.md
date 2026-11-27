# Audit coverage

Date: 2026-11-26. Method: static reading and targeted search. Endurance unit `adreno-24h-e70825d326bf.service` was `active` / `running` with an empty `ExecMainExitTimestamp` at the start and again before these files were written. The live store was not opened. No Go toolchain command was run.

## Identities

- Published: `/media/genius/INTERNAL SSD/Adrenochain`, `main`, `e852f5a149fc8a7ea02117cd635eef37454fbf12`.
- Candidate: `/media/genius/INTERNAL SSD/adreno-xxii-b`, `continuation-xxii-b`, `aabefb4d9b993a135f1635ba13d196045dd66bec`.
- XIII: `/tmp/adreno-xiii` at `9ee1cac` with a local diff. Diff stat only.
- XIV: `/media/genius/INTERNAL SSD/adreno-xiv` at `9ee1cac`. `pkg/storage` matched that HEAD. Not line-reviewed.
- Frozen executable SHA-256 was not recomputed.

Published non-test Go files under `pkg` and `cmd`: 270. Test files: 224. Those counts are inventory, not coverage.

## Packages inspected

Native and operational, function bodies read for the acceptance path:

- `pkg/consensus/consensus.go` validation, proof of work, and the unused `hash256` helper.
- `pkg/consensus/difficulty.go` integer retarget and `BlockWork`.
- `pkg/consensus/hybrid_consensus.go` fail-closed switch and float retarget.
- `pkg/chain/chain.go` genesis, restart network check, `isBetterChain`.
- `pkg/chain/forkchoice.go` `AddBlock` and `insertBlockLocked`.
- `pkg/chain/economy.go` `applyBlock` and `checkEconomy`.
- `pkg/chain/recovery.go` stored-block recheck.
- `pkg/utxo/utxo.go` validation, signatures, maturity comments, block application.
- `pkg/mempool/mempool.go` admission, test mode, lock time.
- `pkg/miner/miner.go` coinbase and the nil-block check.
- `pkg/block/sighash.go` digest domain.
- `pkg/sync/worksync.go` pull, serve, `AddBlock`, 8 MiB frame, height 10,000.
- `pkg/sync/protocol.go` legacy header cache. Confirmed unused by `cmd/gochain`.
- `pkg/storage/storage.go` atomic JSON write, AES-GCM, `Write` permissions.
- `cmd/gochain/control.go` and `main.go` loopback, API startup, work sync construction.
- `pkg/api/server.go` routes and bind.
- `pkg/wallet/wallet.go` sign, verify, save, Argon2id. `pkg/wallet/hd/bip39.go` entropy source.

Candidate-only, read for the named question and not re-audited as a whole:

- `pkg/nativev2/validate.go` `BlockBudget` and `ValidateSpend` outline.
- `pkg/nativev2/limits.go`.
- `pkg/utxo/utxo.go` data-output skip and intent-id duplicate check.
- `pkg/miner/miner.go` coinbase lock-script error.
- `docs/hardening/NATIVE_V2_SPEC.md` data-budget sentence.

Research samples, bodies read:

- `pkg/zk/zk.go` commitment, range proof, confidential verify.
- `pkg/crypto/pqc/pqc.go` sign, verify, hybrid encrypt.
- `pkg/security/quantum_resistant.go` sign and all five verifiers.
- `pkg/contracts/evm/evm_engine.go` opcode switch, including the default.
- `pkg/contracts/wasm/wasm_engine.go` execute and no-start success.
- `pkg/contracts/consensus/consensus_integration.go` `performValidation`.
- `pkg/defi/amm/amm.go` `Swap` and `calculateSwapOutput`.
- `pkg/layer2/rollups/zk_rollup.go` constructor and mock verifier.
- `pkg/mev/mev.go` `NewPrivateTx`.
- `pkg/ai/strategy_gen/automated_strategy_generator.go` random trades and one `return true`.
- `pkg/bridge/security.go` `IsSuspicious`.
- `pkg/privacy/pools/privacy_pools.go` `generateCommitment` only.

Documents read or searched:

- `AGENTS.md`, `docs/hardening/HANDOFF.md`, `docs/hardening/CAPABILITY_MATRIX.md`, `README.md`.
- `docs/hardening/ECONOMIC_SECURITY.md` maturity row, via search.
- First screens of `docs/SMART_CONTRACTS.md`, `docs/DEFI_DEVELOPMENT.md`, `docs/PRIVACY_ZK_LAYER.md`.
- `config/production.yaml` API and DeFi block.
- `go.mod` direct requires.
- Keyword search of `docs/WHITEPAPER.md`. The file was not read through.

## Packages partially inspected

`pkg/net` was not read beyond confirming the node starts `WorkSync`. Peer-cap and gossip code were not reviewed.

`pkg/storage/leveldb_storage.go` was not read. The capability matrix already excludes it from the supported node.

`pkg/governance`, `pkg/defi/lending`, `pkg/oracle`, `pkg/exchange`, `pkg/crosschain`, `pkg/ai` outside the strategy generator, `pkg/privacy` outside one helper, and `pkg/layer2` outside the rollup constructor were not read. Placeholder-keyword counts exist for several of them and were not turned into findings.

`pkg/doccommit` was not re-read. The handoff's previous LEVEL 1 statement stands as prior evidence, not as a new result.

Tests were sampled by call site (`ValidateBlock` tests, `TestMempoolConfig`, rollup test verifiers). Their assertions were not executed.

## Packages excluded

- The live endurance store and its executable. Reason: the unit is running. The assignment forbids opening it.
- Vendor and module cache. Reason: not the project source. No `go mod` command was run.
- XIII and XIV bodies. Reason: not the published tree, and a line review would duplicate later integration work. The diff stat is recorded so they are not invisible.
- Generated evidence under `artifacts/hardening/verification/`. Reason: not source, and some of it belongs to the running experiment.

## Critical functions inspected

`AddBlock`, `insertBlockLocked`, `applyBlock`, `checkEconomy`, `ValidateBlock`, `ValidateProofOfWork`, `ExpectedDifficulty`, `BlockWork`, `ValidateTransactionInBlock`, `verifyInputAuthorization`, `ProcessBlock`, `Mempool.AddTransaction`, `WorkSync.Pull`, `writeJSONAtomic`, `SigningDigest`, `createNewBlock`.

On the candidate: `BlockBudget`, `ValidateSpend`, native data-output handling in `processTransaction`.

## Unreviewed execution paths

- Transaction relay implementation in `pkg/sync` beyond the constructor call in `main.go`.
- Reorg details below `reorganizeTo`'s call into `applyBlock`.
- Mempool eviction and fee-rate heap behavior.
- Networking discovery, peer scoring, and eclipse assumptions.
- LevelDB recovery.
- EVM opcode bodies other than the dispatch aliases. Stack and gas correctness inside `executeADD` and the rest were not checked.
- WASM function interpreter beyond the no-start success path.
- Lending liquidation, oracle trust, governance tallying, and bridge transfer custody.
- XIII paging and XIV ledger durability.
- Every test file.

## Existing findings reused

The capability matrix, the economic-security maturity row, the handoff's Native V2 status, and the candidate spec sentence on `BlockBudget` were reused as prior classification. Each was checked against the current function where this report depends on it.

`AUD-RES-*` entries are prior behavior confirmed still present, not new defects.

## New findings

`AUD-L2-MOCK`, `AUD-PQ-VERIFY`, `AUD-PQC-SIM`, `AUD-ZK-RANGE`, `AUD-AMM-DIRECTION`, `AUD-EVM-CALLS`, `AUD-WASM-SUCCESS`, `AUD-CONTRACT-SLEEP`, `AUD-MEV-XOR`, `AUD-CONFIG-DEFI`, `AUD-DOCS-HISTORICAL`, `AUD-LOCKTIME-SPLIT`, `AUD-CONSENSUS-SIGSKIP`, `AUD-WALLET-DURABILITY`, `AUD-API-DUMMY`, `AUD-SYNC-LEGACY`, `AUD-AI-SIM`, `AUD-HYBRID-FLOAT`, `AUD-WALLET-VERIFY-SCOPE`, `AUD-V2-DATA-BUDGET`, `AUD-HASH256-COMMENT`, `AUD-COINBASE-MATURITY`.

## What this coverage does not support

It does not support "the repository is free of bugs", "Native V2 is qualified", "XIII is qualified", or "the research packages are harmless if imported later".
