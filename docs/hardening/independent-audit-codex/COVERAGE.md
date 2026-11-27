# Audit coverage and source identity

## Source identities

| Finding alias | Audited checkout | HEAD | State at inspection |
| --- | --- | --- | --- |
| main | `Adrenochain`, branch `main` | `e852f5a149fc8a7ea02117cd635eef37454fbf12` | GitHub comparison returned identical to published main. Tracked local change was the handoff. Prior audit directory was untracked. |
| XXII-B | sibling `adreno-xxii-b`, branch `continuation-xxii-b` | `aabefb4d9b993a135f1635ba13d196045dd66bec` | Clean. GitHub comparison returned identical to the published candidate branch. |
| XIII | `/tmp/adreno-xiii`, detached | `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` | Dirty. Incremental sync is partly untracked. |
| XIV | sibling `adreno-xiv`, detached | `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` | Dirty. The transactional ledger and qualification entry points are untracked. |
| remediation | sibling `adreno-integrity-remediation`, branch `integrity-remediation` | `e852f5a149fc8a7ea02117cd635eef37454fbf12` | Dirty. Separate from main and XXII-B. |

Executable identities below are documentary associations, with binary verification NOT_RUN.

- Frozen endurance V1 is associated with checkpoint `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` and node SHA-256 `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`. The closeout code pins workload SHA-256 `67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120`.
- XXII-B identifies candidate node SHA-256 `91be2e1fa04b4e6be674f681fd0fa33fbc6d082ca64716c2159b9c668c2337e5`. Smoke-2 belongs to a different binary identified by the harness. Neither evidence identity transfers to XIII, XIV, current main, or the remediation tree.

## Static inspection

| Area | Inspected | Remaining |
| --- | --- | --- |
| Main native consensus and money | Acceptance, work comparison, startup reconstruction, genesis recheck, canonical publication and reorg in `pkg/chain/{chain,forkchoice,economy,recovery}.go`. Targeted `pkg/consensus`, `pkg/block`, `pkg/utxo` and consensus rules. | Complete codec edge-case review, independent mathematical vectors and retarget stress. Full orphan, eviction, network clock and crash interleaving review. |
| XXII-B | Intent projection and identity, UTXO intent lookup and block budget, authorization and preimage, CIRCL wrapper, envelope Merkle leaves, coinbase policy, mempool admission and reconciliation, relay entry points, configured genesis recovery. | Complete malformed-input and differential review of codecs, secp and ML-DSA dependency internals, whole-node budget, relay backpressure and restart matrix. |
| XIII | `pkg/sync/{incremental,paging,budget,progress,chainhist}.go`, `pkg/chain/syncview.go` and native pull dispatch. | Complete legacy negotiation and P2P resource-manager review, full adapter/orphan discrepancy handling and retarget integration. |
| XIV | `pkg/storage/txledger/{doc,store,journal,delta,codec}.go` publication, recovery, overlay and shape-validation paths. | Exhaustive malformed records, all rollback idempotence cases, LevelDB implementation and OS-specific failure semantics. |
| Qualification | `scripts/{closeout-endurance-24h,replay-stopped-endurance}.py`, distributed wrapper, selected standard/adversarial/witness checks and cleanup sites in `tools/qualify/dist_native_v2.py`, `xiii_receiver.py`, and `tools/protocolref/{v2hist,v2auth,v1store}.py` reference boundaries. | Full process-group cleanup under all interruption types, exhaustive historical replay coverage and endorsement of previously retained execution results. |
| Wallet and API | Wallet save and storage overwrite, remediation atomic save, API route and middleware inventory, startup wiring by targeted search. | Wallet HD and KDF lifecycle, API handler and auth matrix, hosted and deployment configurations. |
| Research | Rollup constructor and proof acceptance, legacy PQ signatures and round-trip test, WASM execution/parser, AMM direction, targeted lookup of EVM, ZK, privacy and security placeholders. | Broad review of bridge, cross-chain, contracts, DeFi, privacy, oracle, governance, AI, MEV, SDK and other research code. Imports and packages were inventoried selectively. |
| Remediation | Native genesis and storage diffs, fail-closed rollup, reserve direction and wallet publication code, disposition documents. | Remaining changed research and API paths, test quality of the full delta and candidate integration. |

This is a system-wide risk survey with deeper inspection of native acceptance, the V2 profile, synchronization, persistence and sampled harnesses. It is not exhaustive line coverage. Vulnerability runtime consequences and stress thresholds were not reproduced. Confidence ratings describe the observed code and its stated prerequisites.

## Operational boundary

The user-session service query was blocked by the local session bus. Live status remains unverified by this audit. No endurance data store was opened. No service, process, implementation, binaries, dependencies, Git index or external deployment was modified. No Go tests, builds, nodes, qualification harnesses or post-endurance jobs were run. Only these five audit documents were written in the repository. The handoff is outside the authorized output directory.

## Working-tree inventory

Status paths are recorded below. Dirty snapshot fingerprints cover changed code, configuration and scripts listed by Git, including untracked source. They exclude documentation, audit output and ignored files. Fingerprints are source evidence only.

### main

```text
 M docs/hardening/HANDOFF.md
?? docs/hardening/audit/
```

### XXII-B

```text
(clean)
```

### XIII

Changed-source fingerprint SHA-256 `bbdd9a509d3c4d72f4e80aa83f3646e6a4b5e48521b3021a85b22c0428a090f6` across 18 paths. The digest is over path, NUL, lowercase file SHA-256, newline, sorted by path.

```text
 M .gitignore
 M cmd/gochain/main.go
 M docs/hardening/HANDOFF.md
 M pkg/chain/chain.go
 M pkg/consensus/consensus.go
 M pkg/sync/worksync.go
 M research/work-sync/README.md
?? cmd/syncqualify/main.go
?? docs/governance/REDISTRIBUTION_XIII.md
?? docs/hardening/CONTINUATION_XIII.md
?? docs/hardening/DIFFICULTY_COMPARISON.md
?? docs/hardening/LONG_HISTORY_SYNC.md
?? docs/hardening/STORAGE_SYNC.md
?? docs/protocol/SYNC_V2.md
?? pkg/chain/syncview.go
?? pkg/chain/syncview_test.go
?? pkg/sync/budget.go
?? pkg/sync/chainhist.go
?? pkg/sync/incremental.go
?? pkg/sync/incremental_test.go
?? pkg/sync/native_apply_test.go
?? pkg/sync/native_page_test.go
?? pkg/sync/paging.go
?? pkg/sync/progress.go
?? research/work-sync/syncv2.py
?? scripts/qualify-long-sync.sh
```

### XIV

Changed-source fingerprint SHA-256 `ac1a5f55f28ceb6b340a80e0fadc6313e545bb6b224204cf4ab167cd3e95e806` across 9 paths. The digest is over path, NUL, lowercase file SHA-256, newline, sorted by path.

```text
 M .gitignore
 M docs/hardening/HANDOFF.md
?? cmd/txledger-qualify/main.go
?? docs/hardening/CONTINUATION_XIV.md
?? pkg/chain/txledger_equiv_test.go
?? pkg/storage/txledger/codec.go
?? pkg/storage/txledger/delta.go
?? pkg/storage/txledger/doc.go
?? pkg/storage/txledger/journal.go
?? pkg/storage/txledger/store.go
?? pkg/storage/txledger/store_test.go
?? scripts/qualify-txledger.sh
```

### remediation

Changed-source fingerprint SHA-256 `c33d96a9a1b503268025b3fb35117ab2c0d6aa8d13f9becd99d2faa148efb13c` across 47 paths. The digest is over path, NUL, lowercase file SHA-256, newline, sorted by path.

```text
 M QUICKSTART.md
 M README.md
 M cmd/gochain/main.go
 M config/config.yaml
 M config/production.yaml
 M docs/DEFI_DEVELOPMENT.md
 M docs/PRIVACY_ZK_LAYER.md
 M docs/SMART_CONTRACTS.md
 M docs/hardening/CAPABILITY_MATRIX.md
 M pkg/ai/strategy_gen/automated_strategy_generator.go
 M pkg/ai/strategy_gen/automated_strategy_generator_test.go
 M pkg/api/server.go
 M pkg/api/server_test.go
 M pkg/consensus/consensus.go
 M pkg/consensus/consensus_test.go
 M pkg/consensus/hybrid_consensus.go
 M pkg/contracts/consensus/consensus_integration.go
 M pkg/contracts/consensus/consensus_test.go
 M pkg/contracts/evm/evm_engine.go
 M pkg/contracts/wasm/errors.go
 M pkg/contracts/wasm/wasm_engine.go
 M pkg/contracts/wasm/wasm_engine_test.go
 M pkg/crypto/pqc/README.md
 M pkg/crypto/pqc/pqc.go
 M pkg/crypto/pqc/pqc_test.go
 M pkg/defi/amm/amm.go
 M pkg/layer2/rollups/zk_rollup.go
 M pkg/layer2/rollups/zk_rollup_test.go
 M pkg/mev/mev.go
 M pkg/mev/mev_test.go
 M pkg/privacy/defi/private_defi.go
 M pkg/privacy/defi/private_defi_test.go
 M pkg/privacy/pools/privacy_pools.go
 M pkg/privacy/pools/privacy_pools_test.go
 M pkg/security/quantum_resistant.go
 M pkg/security/quantum_resistant_test.go
 M pkg/security/zk_proofs.go
 M pkg/security/zk_proofs_test.go
 M pkg/storage/storage.go
 M pkg/sync/protocol.go
 M pkg/wallet/wallet.go
 M pkg/wallet/wallet_test.go
 M pkg/zk/README.md
 M pkg/zk/zk.go
 M pkg/zk/zk_test.go
 M scripts/deployment/k8s/configmap.yaml
?? config/experimental.yaml
?? docs/hardening/remediation/
?? pkg/contracts/evm/opcode_reject_test.go
?? pkg/contracts/wasm/invocation_test.go
?? pkg/defi/amm/direction_test.go
?? pkg/storage/atomic_test.go
?? pkg/wallet/durability_test.go
?? scripts/check-research-imports.py
```
