# Codebase integrity audit

Static inspection only. No Go build, no test run, no node, and no opening of the live endurance store. This is not Continuation XXIII.

## 1. Executive summary

The published native path is a real UTXO proof-of-work implementation. `Chain.AddBlock` checks the header, proof of work, integer difficulty, merkle root, coinbase ceiling, signatures, and low-S before it publishes a tip. Equal work keeps the incumbent. Restart rejects a genesis block that does not commit the configured network digest. The live sync path applies remote blocks through `AddBlock`.

No P0 defect was established on that path. The audit did not dynamically replay a chain, so this is not a claim that the native rules are bug-free.

The large research tree does not match its names. The default ZK-rollup constructor installs a verifier that returns true. Quantum-resistant and `pkg/crypto/pqc` verifiers accept stand-in signatures. Range proofs compare an embedded hash. The AMM updates the wrong reserves when the input token is token B. The EVM treats `DELEGATECALL` as `CALL` and `CREATE2` as `CREATE`, while unknown opcodes fail closed. WASM reports success for a module that never runs a function. None of those packages are started by `cmd/gochain`.

`config/production.yaml` turns on AMM, lending, governance, and oracle flags that no Go code reads. Historical guides still say the privacy layer is complete and the EVM is fully compatible, under a banner that says those claims are not current.

Coinbase maturity is not enforced. That matches the unresolved economic-security note. It is an owner decision, not a silent subsidy bug. The subsidy cap itself is checked.

The Native V2 candidate on `continuation-xxii-b` is not in the published tree. Its data outputs are excluded from the UTXO set. Its block signature budget does not sum data outputs, and the candidate spec says so. Independent ML-DSA verification was not run.

The 24-hour unit `adreno-24h-e70825d326bf.service` was active, with an empty exit timestamp, when this audit was written.

## 2. Exact audited source identities

| Tree | Identity | Role |
| --- | --- | --- |
| Published checkout | `main` `e852f5a149fc8a7ea02117cd635eef37454fbf12` | Audited native and research tree |
| Parent of that handoff commit | `158e74b428de100c89c3694cef0e92acf32e901f` | Code parent |
| Native V2 candidate | `continuation-xxii-b` `aabefb4d9b993a135f1635ba13d196045dd66bec` | Inspected only where it differs on validation, coinbase lock, and data outputs |
| XIII worktree | `/tmp/adreno-xiii` at `9ee1cac`, plus an uncommitted diff of 240 insertions and 29 deletions in four files | Not line-reviewed |
| XIV worktree | `/media/genius/INTERNAL SSD/adreno-xiv` at `9ee1cac` | `pkg/storage` had no diff against that HEAD. `txledger` is not in published `main` |
| Frozen native executable | Recorded SHA-256 `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0` | Not re-hashed. The bytes live with the endurance run and were not opened |

Published `go.mod` requires Go 1.26.6, toolchain go1.26.11, btcec v2.3.5, decred secp256k1 v4.4.1, libp2p v0.52.0, and LevelDB. It does not require CIRCL. The V2 candidate adds `github.com/cloudflare/circl v1.6.5`. No vulnerability scan was run.

## 3. Coverage and limitations

About 270 non-test Go files sit under published `pkg` and `cmd`. This pass read the native acceptance, monetary, mempool, miner, work-sync, file-store, control, and wallet signing paths, then sampled the research packages whose names imply cryptography or money.

Not done, because the endurance unit was running:

- `go test`, race detector, fuzzing, and `go build`
- long sync, storage stress, and any node
- a line audit of XIII's uncommitted sync diff or XIV's ledger
- a full read of AI, bridge, governance, oracle, exchange, and cross-chain packages

Keyword hits were not treated as findings. Details are in `AUDIT_COVERAGE.md`.

## 4. Critical findings

None confirmed.

A critical finding would require a reachable native path that issues value, spends without a signature, accepts a bad proof of work, or corrupts the published tip. The paths that were read do not do that. Absence from this static pass is not a proof.

## 5. High-priority findings

None rated P1.

The misleading verifiers in section 7 would be P1 if `cmd/gochain` called them. It does not. They are P2 because a later import would turn them into authentication bypasses, and because their names already claim a result they do not compute.

## 6. Confirmed placeholder implementations

Grouped here. Machine-readable copies are in `FINDINGS.json`. The inventory is `PLACEHOLDER_INVENTORY.md`.

- `NewZKRollup` wires `MockProofVerifier.VerifyProof`, which returns true, and a state manager that returns `mock_state`. `pkg/layer2/rollups/zk_rollup.go`.
- `pkg/security/quantum_resistant.go` verifiers return true after a hash compare and a length check.
- `pkg/crypto/pqc` signs with random bytes, ignores the classical signature beyond its length, and appends plaintext to the hybrid ciphertext.
- `pkg/zk` range proofs and amount encryption are SHA-256. Verification compares the embedded prefix.
- `pkg/contracts/consensus` block validation sleeps and returns success.
- `pkg/mev.NewPrivateTx` is XOR with the nonce stored beside the ciphertext.
- `pkg/ai/strategy_gen` builds trade PnL with `math/rand`.
- `pkg/contracts/wasm` returns success when no start function runs, and its comments say logging is implemented while the log slice is empty.

`pkg/bridge.FraudDetector.IsSuspicious` returns true for a blacklist hit. That is a real check, not a placeholder.

## 7. Misleading success conditions

| Call | Success means | What it does not mean |
| --- | --- | --- |
| `Consensus.ValidateBlock` | Header, PoW, difficulty, merkle, and structural transaction checks passed | Signatures or the subsidy cap. `applyBlock` does those |
| `Wallet.VerifyTransaction` | The script signature matches the embedded key | The key owns the UTXO |
| `pkg/api` wallet routes | The empty API wallet object answered | The node has that balance |
| `config/production.yaml` `defi.enable_*` | The YAML parses | Any module starts |
| `MockProofVerifier.VerifyProof` | The function returned true | A proof was checked |
| `RangeProof.Verify` | The proof prefix equals the commitment | A range was proved |
| WASM `ExecutionResult.Success` | A module parsed and no start function failed | Contract code ran |
| EVM `CALLCODE`, `DELEGATECALL`, `CREATE2` | The simpler `CALL` or `CREATE` path returned | Delegate context or CREATE2 address derivation |
| Historical privacy and smart-contract guides | The file exists | Current qualification |

`Consensus.validateTransaction` returns nil after structure checks and says the transaction is assumed pre-validated. `insertBlockLocked` does not stop there. Startup replay and side-branch indexing call `applyBlock` too.

## 8. Monetary and consensus risks

Native rules that were read and that hold in source:

- Height 0 is created locally. `AddBlock` rejects another genesis. Restart checks the genesis previous-hash against the network digest, then `applyBlock` checks the genesis allocation.
- Later blocks need a real parent, contiguous height, proof of work below `2^(256-difficulty)`, and the integer expected difficulty.
- Work is `2^difficulty` for difficulties 1 through 256. Equal work does not replace the tip.
- The coinbase may pay at most the subsidy plus fees actually present in the block. Overpayment is rejected. Underpayment burns the difference rather than creating it.
- Inputs must exist, must not repeat, must carry a 129-byte script, and must match the 20-byte public-key hash. Low-S is required. The digest is domain-separated `ADRENOCHAIN_SIGHASH_V1` and includes the network id.
- Dust and the 50 percent fee ceiling apply to non-coinbase transactions. Those are policy choices inside validation, not inflation.
- A failed transaction application restores the UTXO entries it touched.
- File-store blocks and chain state use a temp file, `Sync`, rename, and directory `Sync`. That is operating-system durability of those writes, not a power-loss proof for the whole machine.

Risks that remain:

- Coinbase outputs are spendable immediately (`AUD-COINBASE-MATURITY`). Documented as unresolved. A reorganization can undo a spend of a young coinbase. Do not add maturity without an authorized rule change.
- Lock time is enforced only in the mempool, against the wall clock (`AUD-LOCKTIME-SPLIT`). Blocks do not enforce it.
- `Chain.validateBlock` is a helper that checks the canonical UTXO set. The source comment says `AddBlock` does not call it. Tests that call only this helper do not prove side-branch behavior.
- The future-time window uses the local clock. The capability matrix already records that limit.
- XIII's uncommitted sync changes were not reviewed. Published `WorkSync` still stops a pull at height 10,000. That ceiling is a qualification gap, not a validity bug.
- Native V2, on the candidate only, keeps data outputs out of the UTXO set. Spending one is rejected. The candidate is not the published protocol.

The AMM bug (`AUD-AMM-DIRECTION`) is real and is not a native UTXO bug. `enable_amm` is not read.

## 9. Cryptographic integrity findings

Native authorization uses `btcec` parse plus `crypto/ecdsa` over the 32-byte sighash. The script commits to the key. This pass did not re-run the known-answer tests.

Experimental cryptography fails open or simulates:

- `AUD-PQ-VERIFY`, `AUD-PQC-SIM`, `AUD-ZK-RANGE`, `AUD-L2-MOCK`, `AUD-MEV-XOR`.

Wallet encryption and the optional storage encryptor are different. Both use AES-GCM and `crypto/rand` nonces. The wallet key is Argon2id. Storage encryption is off unless configured. Block files used by the node are plaintext JSON. That matches a local node, not a claim of encrypted chain data.

`pkg/crypto/pqc` is not the candidate's ML-DSA. The candidate verifies with CIRCL inside `pkg/pqauth`. This audit did not execute that verification and does not call it independently checked. The published tree has no CIRCL dependency.

No hardcoded production private key was copied into this report. Wallet tests generate keys. Those tests were not treated as a leak.

## 10. Research subsystem maturity inventory

Summary. The full table is `RESEARCH_CAPABILITY_INVENTORY.md`.

Nothing in the research tree is `NATIVE_INTEGRATED` or `DISTRIBUTED_VERIFIED`. Native PoW, UTXO authorization, file store, and work sync are `SUPPORTED_EXPERIMENTAL` at the level already recorded by the capability matrix. This audit did not repeat that qualification.

ZK rollup, quantum-resistant signatures, `pkg/crypto/pqc`, and `pkg/zk` proofs are simulations. EVM and WASM are partial and not enabled. DeFi AMM is partial and incorrect on one direction. AI strategy output is synthetic. Document commitments stay at the earlier LEVEL 1 / anchor-blocked handoff. This pass did not re-test them.

## 11. Test weaknesses

`TEST_INTEGRITY_REVIEW.md` has the detail. The important gaps:

- Consensus unit tests can pass `ValidateBlock` without a signature or a subsidy check.
- `TestMempoolConfig` sets `TestMode`, which skips UTXO validation.
- A ZK-rollup test that accepts the default verifier will accept every proof.
- An AMM test that only swaps token A to token B will not see `AUD-AMM-DIRECTION`.
- Placeholder packages can test that their own hash matches itself and still be wrong.
- No test in this pass was executed. Existing passes were not re-confirmed.

## 12. Documentation discrepancies

`README.md` and `docs/hardening/CAPABILITY_MATRIX.md` match the code that was read. They call the project an experimental release candidate, exclude contracts and DeFi from the native scope, and say confirmations can be reversed.

These do not match the code:

- `docs/PRIVACY_ZK_LAYER.md` says the privacy packages are 100 percent complete.
- `docs/SMART_CONTRACTS.md` says the EVM has full Ethereum compatibility.
- `docs/DEFI_DEVELOPMENT.md` says the project provides a complete DeFi platform.
- `config/production.yaml` enables API and DeFi flags. Only the API flag is read, and the wallet behind it is empty.

Each of those guides starts with a banner that the body is historical. The banner is the accurate part. The body should not be cited as current evidence. It was not rewritten.

A search of `docs/WHITEPAPER.md` for the words quantum, zero-knowledge, EVM, and production-ready found no matches. The whitepaper was not read in full.

## 13. Previously resolved defects

Recorded so they are not reopened as new bugs. See `resolved_observations` in `FINDINGS.json`.

- Signature and subsidy checks run in `applyBlock`, not in `Consensus.validateTransaction`.
- Stored genesis must commit the configured network id.
- Equal work keeps the tip.
- Native scripts require low-S and a key-hash match.
- Control, API, metrics, and health are pulled back to loopback.
- Work sync does not accept a block merely because a peer advertised work.
- On the V2 candidate, data outputs are not coins, and a coinbase lock-script error aborts block construction.
- Hybrid and proof-of-stake validation returns an error instead of accepting a block.

## 14. Recommended remediation sequence

Do not apply these while the endurance unit is running. Do not change consensus, monetary policy, or Native V2 encoding as part of cleanup. The ordered list is `REMEDIATION_QUEUE.md`.

1. Keep the native path unchanged.
2. Make fail-open research verifiers return errors, without writing replacement cryptography. Start with `NewZKRollup`, `quantum_resistant.Verify`, and `pqc.Verify`.
3. Reject the three mis-implemented EVM opcodes and the WASM no-start success.
4. Fix the AMM reserve direction only inside the research package, with a regression, and keep it unwired.
5. Stop `config/production.yaml` from advertising unread DeFi switches.
6. Leave coinbase maturity, lock time, and the V2 data budget for an authorized rule decision.
7. After endurance, follow `POST_ENDURANCE_QUEUE.md` on the candidate. Do not start XXIII.

## 15. Dynamic verification requirements

Still required before any stronger claim:

- The existing post-endurance closeout. Elapsed time is not a result.
- Native tests and the race detector on a quiet machine, after the unit exits.
- A Token B AMM swap, an EVM `DELEGATECALL`, and a start-less WASM module, if those packages are kept.
- XIII long-history receiver evidence before calling XIII qualified.
- Independent ML-DSA verification before calling the candidate post-quantum.
- No new claim of encrypted chain storage, power-loss durability, or public API authentication.

## 16. Integration implications

Published `main` can stay the frozen experimental native line. The research tree must not be described as part of that line and must not be merged in order to "complete" it.

`continuation-xxii-b` remains an unfrozen candidate. Its extra packages (`nativev2`, `pqauth`, `txauth`, `txv2`) are not in `e852f5a`. Integrating it is a merge, not a fast-forward. XIII and XIV are further behind, at `9ee1cac`, with XIII carrying a local sync diff that this audit did not review. The consolidation note on the candidate already says that merge is not authorized.

A passing research test, a mock verifier, or a YAML flag is not a capability. Unsupported operations in the packages above currently return success. That is the main integrity gap outside the native node.
