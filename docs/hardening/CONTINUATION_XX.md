# Continuation XX

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

Native V2 consensus integration on an isolated experimental network. The specification in `NATIVE_V2_SPEC.md` is not frozen. The frozen Native V1 executable is unchanged. `cmd/gochain` is unchanged. Adrenochain is not quantum-resistant. No external review exists.

## 1. Candidate identity

| Item | Value |
| --- | --- |
| Workspace | `/media/genius/INTERNAL SSD/adreno-xx` |
| Git | Detached, uncommitted |
| Parent | `158e74b428de100c89c3694cef0e92acf32e901f` |
| Checkpoint ancestor | `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` |
| Go | `go 1.26.6`, `toolchain go1.26.11` |
| Direct crypto modules | `btcec/v2 v2.3.5`, `circl v1.6.5`, `golang.org/x/crypto v0.59.0` |
| Not taken | gnark, `go 1.26.8`, unrelated dependency upgrades |
| Policy name | `native-v2` |
| Protocol identifier | `adrenochain-native-v2` |
| Frozen devnet digest | `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4` |
| Frozen native SHA-256 | `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0` |
| XVIII sample txid | `6fc31b624869c3870d3a214d2b1a76daf2d4e9dfb1abf39e68df9c678737286e` |
| Intent identifier, sample vector | `9a438f58bdced518149f2703e746560e4c746c685a0980f1a8fc000e62117313` |

The parent of this worktree is XV, `158e74b`. XVIII and XIX remain separate uncommitted worktrees at that same parent. This tree contains the XIX sources it integrates: `pkg/txv2`, `pkg/txauth`, `pkg/pqauth`, and the XVII fail-closed packages. It does not contain a second ML-DSA implementation.

`ErrPlaceholder` remains the single sentinel in `pkg/security/quantum_resistant.go`.

## 2. Endurance

Evidence class: process inspection. The store was not opened.

On 2026-11-26 the user service `adreno-24h-e70825d326bf.service` was `active` / `running`, `Result=success`, `NRestarts=0`, `ExecMainStartTimestamp=Wed 2026-11-25 19:24:05 CST`. There is no formal exit record. Completion is not established. Qualification success is not established. The binary, the database, and the network configuration were not touched.

Checks in this continuation used `nice -n 19`, `GOMAXPROCS=2`, and bounded `go test` timeouts. Histories at 9999 blocks and above were not started.

## 3. Malleability decision

Evidence class: source plus the tests named in section 5. Full write-up: `NATIVE_V2_SPEC.md` section 1.

Design B is implemented. `txv2.ID` still commits witnesses and is not redefined. `IntentID` excludes witnesses and is the native outpoint. The Merkle leaf is SHA-256 of the envelope canonical bytes, so a witness change changes the block commitment and the block hash.

Signer-controlled hedged ML-DSA-65 witnesses share an outpoint and differ in the envelope hash. `TestNativeV2HedgedWitnessConflictsInMempool` admits the first and rejects the second. That is input conflict detection. It is not feerate replacement. Third-party signature substitution fails authorization.

Dependent transactions may name `IntentID` before the witness is final. Two witnesses are one outpoint.

## 4. Protocol and isolation

Evidence class: `TestNativeV2DevnetDigestStaysFrozen` and `TestNativeV2RejectsTheOtherProfile`, both included in the light run below.

The profile is selected by the policy name `native-v2`. The network digest domain string remains `ADRENOCHAIN_NETWORK_V1`. The policy name is inside the digest, so this genesis previous-hash differs from devnet. Header version and envelope transaction version stay 1. Logical version 2 is inside `IntentID` and `AuthDigest`.

Handshake bytes were not changed. `NewChain` refuses a stored genesis whose previous hash is not the configured digest and does not modify the files. V1 rejects a V2 witness because the classical wire length is 131 bytes. V2 rejects a `COINBASE_%d` coinbase. Signatures bind the network digest inside `AuthDigest`, so they do not cross-authorize.

Wallet identity is that digest. No new wallet format was added. No `cmd/gochain` flag was added.

## 5. Native acceptance evidence

Evidence class: local `go test` in this worktree. One process. Not a separate-host run. Not external review.

Command:

```bash
bash "/media/genius/INTERNAL SSD/adreno-xx/scripts/qualify-native-v2.sh" light
```

Run on 2026-11-26 with `endurance_active=1`, source `158e74b`, exit 0. Package lines: `pkg/txv2` 0.005s, `pkg/nativev2` 0.005s, `pkg/txauth` 0.027s, `pkg/doccommit` 0.079s, `pkg/pqauth` 0.037s with `TestBoundedCost` skipped, `pkg/chain` 0.812s, `pkg/block` 0.008s, `pkg/utxo` 0.007s, `pkg/mempool` 0.085s. Python printed `VECTOR_OK`, `ENCODING_AGREEMENT_NOT_CRYPTO_VERIFY`, `INTENT_ID_EXCLUDES_WITNESS`, and `NATIVE_V2_NOT_ACTIVATED`. The script then printed `LIGHT_OK`. The Python line is the XVIII reference tool's status string. It does not verify ML-DSA and it does not cancel the Go `AddBlock` results.

The chain filter includes these tests:

| Test | What the passing run establishes |
| --- | --- |
| `TestNativeV2DevnetDigestStaysFrozen` | Default config keeps the frozen digest and `COINBASE_0`. Native V2 is off. |
| `TestNativeV2IntraBlockMoneyAndRestart` | Classical intra-block spend, double-spend rejection with tip and statistics unchanged, supply after the implicit burn, restart through `applyBlock` restores tip, supply, and the remaining coin. |
| `TestNativeV2SpendsDocumentMLDSAAndHybrid` | One block creates classical, ML-DSA-65, hybrid, and a zero-value data output. Data index is absent from the UTXO set. Flipped ML-DSA signature, algorithm substitution, data spend, wrong-network signature, dust-invalid money, and swapped mixed witnesses are rejected with no tip change. A mixed spend of all three coins is then accepted. Document binding is `valid` for the real document and fails for a modified document, a modified commitment, a bad Merkle step, and a wrong network. |
| `TestNativeV2ReorgRestoresAndDisplaces` | A lighter sibling does not replace the tip. An equal-work extension leaves the incumbent. A shorter heavier branch replaces it. The spent coinbase output returns. Outputs that existed only on the losing branch are gone. The document proof stays valid and membership becomes `displaced`. Finality stays `not_claimed`. |
| `TestNativeV2RejectsTheOtherProfile` | V1 rejects the V2 spend and then accepts a V1 spend. V2 rejects a V1 coinbase. Each `NewChain` on the other directory errors and does not modify the files. |
| `TestNativeV2HedgedWitnessConflictsInMempool` | Two hedged ML-DSA witnesses of one intent: equal `IntentID`, unequal envelope hash, second admission rejected, coin remains. |
| `TestForkChoiceReorganizesToGreaterWork`, `TestEqualWorkKeepsFirstCanonicalChain` | Existing V1 fork-choice tests still pass under the same filter. |
| `TestValidateTransactionComprehensive` | The V1 zero-value output that is not an `ADNV2` data carrier is still rejected. |
| `pkg/doccommit` package | Existing proofs without a data carrier stay `not_anchored`. |
| `pkg/pqauth` except `TestBoundedCost` | NIST ML-DSA-65 subset and the primitive rejections pass through CIRCL. This is not a second implementation. |

`AnchorBlocked()` is unchanged on the V1 path.

Monetary conservation in the intra-block test uses the V1 rule: `actual` must be at least the declared fee and at most half the input sum. Data outputs add zero. The uncollected fee is the existing implicit burn. Coinbase maturity is not enforced.

Restart replays through `applyBlock`, which calls signature validation. Side-branch persistence across a process restart was not asserted.

## 6. Resource accounting

Evidence class: `pkg/nativev2/limits.go` and `TestVerificationBudgetBoundaries`, included in the `pkg/nativev2` package pass.

Consensus budgets are integer counts: 4 ML-DSA and 64 classical verifications per transaction, 8 ML-DSA and 256 classical per block, 8 data outputs per transaction, 60000 witness bytes per transaction. A hybrid input counts as one of each. `BlockBudget` runs before signature verification. It does not accumulate data outputs across the block. A transaction with too many data outputs fails in `ValidateSpend`. Elapsed time is not a consensus rule. `pkg/txauth/weight.go` is not activated. Mempool fee rate remains relay policy. The configured block byte cap remains `1048576`.

## 7. XIII smoke

Evidence class: script stdout. Not a V2 sync, and not a 10000-block sync.

```bash
bash "/media/genius/INTERNAL SSD/adreno-xx/scripts/qualify-sync-xiii.sh" smoke
```

Run `xiii-20261126T162659Z-1626121`, source `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea`, workspace `/tmp/adreno-xiii`, `endurance_active=1`, exit 0. `pkg/sync` 0.780s. History runner SHA-256 `de9a28c550157d2765322c569d0147761ce8545d36cdc2ad9959d5bae00707de`. The script printed `SMOKE_PASS`.

`TestNativePaginationPeerAndFork` uses real `chain.AddBlock` histories on the V1 development profile. It covers a bounded `ServePage`, wrong network, missing ancestor, a one-byte page rejection, a one-block page cap, a byte budget, a malformed parent, restart from the last validated height, continuation from a second peer, equal-work incumbent retention, and a shorter heavier branch. An isolated verbose run of that test passed in 0.85s before the script run. The script run includes it.

The history runner was not modified. It still mines with `AddBlock`. It does not paginate, substitute a peer, or choose a fork. Histories 9999, 10000, 10001, 10301, 25000, and 100000 are `PREPARED_NOT_RUN`. XIII is not merged into this tree. The new test file is `/tmp/adreno-xiii/pkg/sync/native_page_test.go`. The XVIII preservation tarball was not rewritten.

## 8. Storage

Evidence class: source inspection of schema 1. Requirements: `STORAGE_V2_REQUIREMENTS.md`.

XIV was not merged. Schema 1 cannot name `IntentID` as distinct from an envelope hash and cannot exclude data outputs by type. File-store V2 persistence is the path this candidate uses. No schema migration was written.

## 9. Distributed operation

Evidence class: the script's own refusal.

```bash
bash "/media/genius/INTERNAL SSD/adreno-xx/scripts/qualify-native-v2.sh" distributed
```

Exit 2. Output: `NOT_IMPLEMENTED` for separate processes, separate data directories, P2P connections, relay, and convergence. In-process objects are not LEVEL 3 evidence. No distributed runner was written.

## 10. Candidate capability matrix

The frozen matrix was not edited. Grades below are for this candidate only.

LEVEL 2 here means a local `AddBlock` acceptance test on policy `native-v2` passed. It does not mean external review, a release, or LEVEL 4. LEVEL 3 is not granted.

| Capability | Grade | Evidence class and limit |
| --- | --- | --- |
| Document commitments, V1 | LEVEL 1 | Unchanged. `AnchorBlocked()` remains. |
| Native document anchoring | LEVEL 2 | `TestNativeV2SpendsDocumentMLDSAAndHybrid`. No authorship, finality, or trusted time claim. |
| Portable inclusion proof bound to a data carrier | LEVEL 2 | Same test, plus the `pkg/doccommit` package. A displaced proof stays cryptographically valid. |
| ML-DSA-65 primitive | LEVEL 1 | `pkg/pqauth` NIST subset through CIRCL. Not a second implementation. `TestBoundedCost` was skipped. |
| Native ML-DSA authorization | LEVEL 2 | Spend accepted in a native block. Unauthorized spend rejected. |
| Native hybrid authorization | LEVEL 2 | Both signatures required. Classical-only, ML-DSA-only, and bad signatures rejected in that test. |
| Versioned transaction encoding | LEVEL 1 codec, used natively | XVIII txid preserved. `IntentID` is additional. |
| Native typed outputs | LEVEL 2 | Types 1–4 accepted under the rules in the spec. Type 5 and unknown types rejected by the codec tests. |
| Native monetary conservation | LEVEL 2 | Intra-block test. Same implicit burn as V1. |
| Native V2 block acceptance | LEVEL 2 | The chain package filter above. |
| Native V2 historical replay | LEVEL 2 for this node's restart | Signatures are checked again. Independent ML-DSA verification is unavailable. |
| Native V2 reorganization | LEVEL 2 | Equal work keeps the incumbent. Greater work wins, including a shorter branch. |
| Persistent restart | LEVEL 2 for canonical tip, supply, and UTXO | Side-branch restart was not asserted. |
| Incremental synchronization | PARTIAL | V1 smoke in `/tmp/adreno-xiii` passed. Long histories `PREPARED_NOT_RUN`. Not the V2 policy. Not merged. |
| Transactional persistence | NOT_IMPLEMENTED for V2 | Requirements written. Schema 1 stays V1. |
| Distributed Native V2 | NOT_IMPLEMENTED | Script exits 2. |

## 11. Deferred qualification queue

Do not run the next item while `adreno-24h-e70825d326bf.service` is active. Do not advance past a failed mandatory gate. Do not open `/tmp/adreno-tx-endurance.sM9lKh` from this tree. A passing stage does not authorize a public network or a V1 upgrade.

1. Formal exit record and workload reconciliation for the endurance service. Success: a recorded stop, unchanged frozen binary hash, reconciled tip and supply. Failure: stop. Evidence class required: the service's own exit record. Inactive status alone is not a pass.
2. Independent replay of stopped stores with the frozen executable, on isolated copies. Workspace: main checkout at `158e74b`. Success: replay matches the exit tip and supply. The original store stays unmodified.
3. XIII histories 9999, 10000, 10001, 10301, and 25000 through `qualify-sync-xiii.sh history`. Optional 100000. Success: the runner's own pass line and a second node's agreement. The current `SMOKE_PASS` is not this result. The history runner still does not paginate; a pass of `history N` is generation plus `AddBlock`, and the pagination test remains a separate gate.
4. XIV `scale` for 1000, 10000, and 25000. Success: the XIV tool's pass line. Power loss stays unclaimed until a physical power-loss record exists.
5. XX comprehensive pass beyond `qualify-native-v2.sh light`: race on `pkg/txv2`, `pkg/txauth`, `pkg/pqauth`, and `pkg/nativev2` with `GOMAXPROCS=2`; `go test -fuzz=FuzzParse -fuzztime=30s ./pkg/txv2`; `govulncheck` on those packages. Success: exit 0 and a reviewed vulnerability report. A finding is not an automatic upgrade. A 30-second fuzz is not a campaign.
6. Reproducible build of this candidate. Success: two builds with the same toolchain and the recorded hashes. Not started.
7. Distributed V2 qualification. Blocked: the runner is `NOT_IMPLEMENTED`. Success requires separate processes, separate directories, real P2P, relay of classical, ML-DSA, hybrid, and data transactions, convergence, wrong-network rejection, interruption, competing branches, restart, and monetary reconciliation. In-process tests do not satisfy this gate.
8. Integrate XIII and XIV into a later candidate only after gates 3 and 4 pass and the schema requirements in `STORAGE_V2_REQUIREMENTS.md` are implemented as a new schema. Success is a recorded schema version and a comparison across the four profiles. Silent migration is a failure.
9. Extended unified endurance of that later candidate. Success: a completed window with an exit record. This candidate does not enter that run.

`scripts/qualify-txauth.sh` still points at the XIX workspace and still prints its own `NATIVE_V2_NOT_ACTIVATED` line. It was not retargeted.

## 12. Residuals

- The specification is implemented and documented. It is not frozen and it is not released.
- `createCoinbaseTransaction` ignores a `LockScript` error and would leave a `COINBASE_%d` script. `NewChain` already requires a 20-byte program before that call. V2 acceptance rejects the V1 coinbase script. The ignore is still a poor failure mode.
- `BlockBudget` does not count data outputs. The per-transaction check does.
- Independent historical verification covers encoding, `IntentID`, Merkle structure, and V1 monetary replay. It does not independently verify ML-DSA-65 or hybrid signatures.
- Previously recorded defect identifiers were not re-audited and are not reclassified here.
- Public CI remains billing-blocked.
- Seven-day qualification stays blocked until native sync above height 10000 is demonstrated. This continuation did not demonstrate that.

## 13. Authorization boundary observed

No commit, push, publication, or deployment. The endurance process was not stopped or inspected internally. Previous worktrees were not deleted. Licensing and the monetary schedule numbers were not changed. Groth16 was not used as monetary authorization. Confidential transfers were not activated. Private keys in the tests are disposable development keys. Production readiness is not claimed.
