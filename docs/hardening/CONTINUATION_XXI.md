# Continuation XXI

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

This worktree turns the Continuation XX native-v2 candidate into one operational loopback node. The specification in `NATIVE_V2_SPEC.md` is not frozen. The frozen Native V1 executable was not modified. Adrenochain is not quantum-resistant. No external review exists. This tree is not a public network and not a V1-network upgrade.

## 1. Candidate identity

| Item | Value |
| --- | --- |
| Workspace | `/media/genius/INTERNAL SSD/adreno-xxi` |
| Git | Detached, uncommitted |
| Parent | `158e74b428de100c89c3694cef0e92acf32e901f` |
| Checkpoint ancestor | `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` |
| Go | `go 1.26.6`, toolchain `go1.26.11` |
| Direct modules read from `go.mod` | `btcec/v2 v2.3.5`, `circl v1.6.5`, `decred secp256k1 v4.4.1`, `libp2p v0.52.0`, `testify v1.12.1` |
| Not present in `go.mod` | gnark |
| Policy name | `native-v2` |
| Protocol identifier | `adrenochain-native-v2` |
| `version.Protocol` field | `native-v1` |
| Diagnostic field | `consensus_profile=native-v2` |
| Native-v2 network digest from the smoke | `cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c` |
| Frozen devnet digest | `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4` |
| Frozen native SHA-256 | `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0` |
| Binary SHA-256, two local builds | `b2161d55d27f5189a5cac9495ddfdd7c28f44f88d12e94b8bcd7f1e107d315ce` |

XX is preserved under `preservation/xx`. That archive was not regenerated. XVIII, XIX, XIII, and XIV were not merged. `DraftNetworkID` `483b999d911bed320c996b19e68195edb42ca361c6f8366388a13912fae4834c` is not this network digest.

## 2. Endurance and disk

Evidence class: `systemctl --user show` and `df`. The endurance store was not opened.

On 2026-11-26, after the user reported freed space, `adreno-24h-e70825d326bf.service` was `active` / `running`, `NRestarts=0`, `ExecMainStartTimestamp=Wed 2026-11-25 19:24:05 CST`, with an empty exit timestamp. Three `adrenochain` processes were still the endurance nodes. Completion is not established.

`df` reported 84G free of 932G on `/media/genius/INTERNAL SSD` and 53G free of 137G on `/`. Builds, the smoke data directory, and the module cache stayed on `/tmp`.

Checks used `nice -n 19` and `GOMAXPROCS=2`. The smoke script exports `GOMAXPROCS=2`. Histories at 9999 blocks and above were not started. `-race` and `./...` were not run.

## 3. What this tree runs

Evidence class: source in this worktree, plus the package run and the smoke below.

`adrenochain --network native-v2` selects policy `native-v2` and requires a 40-hex-character coinbase program. The default network remains devnet. `network-profile.txt` is written after `NewChain` succeeds. Opening that directory with `--network devnet` fails before a new genesis is written.

Lookup keeps `hash` as the envelope. `intent` is the native-v2 outpoint. A query that names both an envelope and a different intent returns 409. `v2dev` is a disposable development workflow. `v2dev prove` calls `doccommit` in this module. Its JSON sets `independent_verifier` to false.

Duplicate `IntentID` values in one native-v2 block are rejected before fee accounting with `duplicate intent identifier`. The mempool key remains the envelope hash. An unconfirmed child of an unconfirmed parent is rejected with `missing output`. That package admission path stays unimplemented.

## 4. Package evidence

Evidence class: one `go test` process, 2026-11-26. Not `-v`, so individual PASS lines were not printed. Not a second machine.

```text
ok  github.com/palaseus/adrenochain/pkg/chain      0.593s
ok  github.com/palaseus/adrenochain/pkg/mempool    0.193s
ok  github.com/palaseus/adrenochain/cmd/gochain    0.142s
```

The filter covered the dependent-intent test, the state-digest test, the frozen devnet digest test, the two V1 fork-choice tests, both native-v2 mempool admission tests, the read-only lookup test, the intent/envelope lookup test, the foreign-profile refusal test, and the v2dev key-file test. Exit 0.

## 5. Single-node smoke

Evidence class: separate `adrenochain` process, loopback control, one data directory, then a Python replay that does not import Go.

The first run, `/tmp/adreno-xxi-smoke-1`, reached `ADRENO_READY` and the node accepted the anchor, the split, and the ML-DSA spend. `prove` reported `canonical_membership=member`, `finality=not_claimed`, `independent_verifier=false`, and `proof_library=doccommit`. The script then exited 1 because hybrid keygen wrote the secret to `keys/hybrid.pub.json` while the spend opened `keys/hybrid.json`. That run did not restart and did not replay. It is not a pass.

The key path was corrected. `/tmp/adreno-xxi-smoke-2` printed `SMOKE_OK`.

| Observation | Value |
| --- | --- |
| Control | `http://127.0.0.1:33017` |
| Network | `cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c` |
| Tip | `49ea2847ab0b589092dc5571055e897f9f37dc02cafbb8ec15720bd1e8558bfa` |
| Height | 4 |
| Difficulty of the included blocks | 1 |
| `consensus_profile` | `native-v2` |
| `protocol` | `native-v1` |
| State digest | `035d5f02932551665f8035e9e45e7498106d8efca5328be02072f3cacebc3d24` |
| Outstanding | 4000005 |
| Coinbase paid | 4054005 |
| Work | 10 |
| UTXO count | 7 |

Anchor envelope `8af1a091cef8eccbb4e6a5e7a1abb49f34f0e3b3ccf6a9151c278b229df16c45` is in height 2. Split envelope `22092e44308cf0fc9b928f9b4009a99d64f516824f113294b6de4d2aa88cdca3` is in height 3. ML-DSA envelope `f7654bd1adeaa76720db5ca9bb4c004c038610937e51311414f983e79a4cf875` and hybrid envelope `cb371dd618b1b5dc9c4f7d71d21b3b38b519c6c4f89fb79f2c4a0f67cd18a769` are both in height 4. Each submission returned HTTP 200 and `accepted=true`.

Restart of the same data directory printed the same tip and `consensus_profile=native-v2`. Opening that directory with `--network devnet` exited nonzero. The log contains `refusing to open it as devnet`.

`tools/protocolref/v2hist.py` printed:

```text
ENCODING_OK
INTENT_RECOMPUTED
POW_OK
DIFFICULTY_RETARGET_NOT_EXERCISED
MONETARY_REPLAY_OK
CLASSICAL_NOT_VERIFIED
PQ_NOT_VERIFIED
HYBRID_NOT_VERIFIED
STATE_DIGEST 035d5f02932551665f8035e9e45e7498106d8efca5328be02072f3cacebc3d24
OUTSTANDING 4000005
COINBASE_PAID 4054005
WORK 10
NODE_AGREEMENT_OK
```

It did not print a complete-verification status. The state-digest domain length in that script is a uint32, matching `encodeDiagnosticState`. Header and transaction domains stay uint64 length prefixes. The script checks header hash, proof of work, envelope hash, recomputed `IntentID`, Merkle root, subsidy, data-output exclusion, and the diagnostic digest. It does not verify secp256k1 or ML-DSA-65 signatures, and it does not apply the retarget formula.

Outstanding 4000005 is genesis allocation 5 plus four subsidies of 1000000. Coinbase paid 4054005 is that sum plus the declared fees 10000, 4000, 20000, and 20000. The node and the replay agreed on both totals.

Private key files stayed under `/tmp/adreno-xxi-smoke-2/keys` at mode 0600. They were not copied into this worktree.

## 6. Two local builds

Evidence class: two `go build` invocations. Flags: `-trimpath -buildvcs=false -ldflags '-buildid='`. Toolchain `go1.26.11`. `CGO_ENABLED=0`. `GOMAXPROCS=2`. Cache `/tmp/adreno-go`.

Both outputs are SHA-256 `b2161d55d27f5189a5cac9495ddfdd7c28f44f88d12e94b8bcd7f1e107d315ce`. The second invocation finished in 2.71s on a warm cache. The cache was not cleared. This is two matching local builds, not a clean-room rebuild on a second machine.

## 7. Independent ML-DSA-65

Evidence class: local tool inspection on 2026-11-26. Nothing was downloaded.

OpenSSL is `3.0.13 30 Jan 2024`. Python modules `oqs`, `pqcrypto`, and `dilithium` are absent. `cryptography` 41.0.7 is installed and has no `hazmat.primitives.asymmetric.mldsa` or `dilithium` module. `ldconfig` lists `libcrypto` and does not list a liboqs or ML-DSA library. CIRCL v1.6.5 inside this module is the only ML-DSA-65 implementation used here. `v2dev prove` is not an ML-DSA verifier.

## 8. Groth16

Evidence class: `go.mod` has no gnark match. No setup was run and no verifier was added. Native proof verification stays blocked. Groth16 is not a monetary authorization.

## 9. Synchronization and storage

Evidence class: source inspection this segment. XIII and XIV were not re-run here.

`pkg/sync` in this tree does not contain the XIII incremental sync candidate. Histories 9999 and above were not generated. Schema 2 was not written. `pkg/storage/txledger` was not integrated. `STORAGE_V2_REQUIREMENTS.md` still describes the gap: schema 1 cannot mark `IntentID` as distinct from an envelope hash. The smoke restarted the file store for one canonical chain at height 4. Side-branch restart was not asserted. `power_loss` stays unclaimed.

## 10. Distributed operation

Evidence class: the script's own refusal.

```bash
bash "/media/genius/INTERNAL SSD/adreno-xxi/scripts/distributed-native-v2-xxi.sh"
```

Exit 2. Output: `PREPARED_NOT_RUN`. Three processes, separate data directories, `ADRENO_PEER`, `POST /v1/connect`, relay, and tip comparison were not started. The single-node smoke is not that result.

## 11. Candidate capability matrix

The frozen matrix was not edited. Grades below are for this candidate only.

LEVEL 2 means a native-v2 acceptance test in this worktree. LEVEL 3 below is limited to the one loopback process in section 5. LEVEL 4 is not granted.

| Capability | Grade | Evidence class and limit |
| --- | --- | --- |
| Document commitments, V1 | LEVEL 1 | Unchanged. `AnchorBlocked()` remains on the V1 profile. |
| Native document anchoring | LEVEL 3 for one loopback node at height 4 | Inclusion and same-library `doccommit` proof. `independent_verifier=false`. Finality `not_claimed`. No authorship claim. |
| Portable inclusion proof | LEVEL 2 | Same-library proof. A second implementation was not used. |
| ML-DSA-65 primitive | LEVEL 1 | CIRCL only. Section 7. `TestBoundedCost` was not run. |
| Native ML-DSA authorization | LEVEL 2, included by the smoke node | Replay printed `PQ_NOT_VERIFIED`. |
| Native hybrid authorization | LEVEL 2, included by the smoke node | Replay printed `HYBRID_NOT_VERIFIED`. |
| Single-node lifecycle and restart | LEVEL 3 for this one directory | `SMOKE_OK`, same tip after restart, devnet open refused. |
| Native monetary conservation | LEVEL 3 for this height-4 chain | Replay `MONETARY_REPLAY_OK` and `NODE_AGREEMENT_OK`. Retarget not exercised. Signatures not checked by Python. |
| Native V2 reorganization | LEVEL 2 | In-process package. The smoke did not reorganize. |
| Identifier separation | LEVEL 2 | Package lookup test. Dependent-intent test. Mempool still keys by envelope. |
| Incremental synchronization | PARTIAL | XIII was not merged and was not re-run. Long histories `NOT_RUN`. |
| Transactional persistence | NOT_IMPLEMENTED for V2 | Requirements file unchanged. Schema 1 stays V1. |
| Distributed Native V2 | PREPARED_NOT_RUN | Section 10. Exit 2. |

## 12. Freeze gates

The specification stays **UNFROZEN**. Open gates are not averaged into a pass.

| Gate | Result |
| --- | --- |
| One loopback lifecycle, restart, profile refusal | PASS for `/tmp/adreno-xxi-smoke-2` |
| Encoding, PoW, subsidy, and state-digest replay | PASS for that chain |
| Independent ML-DSA-65 verification | FAIL, unavailable |
| Signature checks inside the Python replay | NOT_VERIFIED |
| Difficulty retarget | NOT_EXERCISED |
| Distributed nodes | PREPARED_NOT_RUN |
| Histories above 9999 | NOT_RUN |
| Schema 2 | NOT_IMPLEMENTED |
| Two local builds | PASS, warm cache on the second |
| Full V1 suite, race, fuzz, govulncheck | NOT_RUN |
| Endurance exit record | Absent |
| External review and release inclusion | Absent |

## 13. Residuals

- `createCoinbaseTransaction` still ignores a `LockScript` error. `NewChain` requires the 20-byte program before mining starts. V2 acceptance rejects a V1 coinbase script.
- `BlockBudget` still does not count data outputs across a block.
- `scripts/qualify-txauth.sh` still points at XIX.
- Unconfirmed parent-child package admission remains unimplemented. The mempool key was not changed to `IntentID`.
- Defect identifiers M7, M8, M9, M15, M22, M23, M24, and M25 were not re-audited and are not reclassified.
- Public CI remains billing-blocked.
- No commit and no push were made.
