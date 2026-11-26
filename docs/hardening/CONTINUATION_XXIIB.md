# Continuation XXII-B

**EXPERIMENTAL. Production readiness NOT_ESTABLISHED. Native V2 specification UNFROZEN. Do not begin XXIII.**

XXII-B closed the qualification gaps that could be closed while `adreno-24h-e70825d326bf.service` was still running. It did not start a comprehensive workload. Smoke-1 remains FAIL. Smoke-2 remains the bounded LEVEL 3 run of binary `b2161d55…` and is not evidence for the new binary.

## Identity

| Item | Value |
| --- | --- |
| XXII baseline | `/media/genius/INTERNAL SSD/adreno-xxii` |
| XXII snapshot | `adreno-xxii/preservation/xxii`, verify line `RECONSTRUCTED xxii` |
| Parent | `158e74b428de100c89c3694cef0e92acf32e901f` |
| Snapshot source fingerprint | `42e5aaad89a956d66eb37407ba7dc65af1e301b61d1c9fc045db7448e9fecc2c` |
| XXII-B workspace | `/media/genius/INTERNAL SSD/adreno-xxii-b` |
| Old executable | `/tmp/adreno-xxi-bin/adrenochain` `b2161d55d27f5189a5cac9495ddfdd7c28f44f88d12e94b8bcd7f1e107d315ce` |
| New executable | `/tmp/adreno-xxii-b-bin/adrenochain` `91be2e1fa04b4e6be674f681fd0fa33fbc6d082ca64716c2159b9c668c2337e5` |
| Frozen V1 executable | `/tmp/adreno-tx-endurance.sM9lKh/adrenochain` `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0` |
| `go.mod` | unchanged `7a62242f4ff24ae93bb2ae852a7b3a51691bcecdfa50c3727cf5ddc00461a347` |
| Earlier tooling fingerprint | `3572c1803328576998fdd93e3b6aaed5707b166577ac6318d94ea96e6d8f2f52` |
| Previous harness SHA-256 | `7927d79764987cb4ce43078ee06c9807747aa29b9bb55ac918a81ac8b54167b3` |
| Current harness SHA-256 | `a9c9d4cf32ede9d7e5b643a4b3633b804cee1d6ad8b21bb5732a8c16c3757496` |

The new executable contains the genesis-identity check. Smoke-2 was not rerun on it. Do not attribute smoke-2 to `91be2e1f…`.

## Requirement status

| # | Requirement | Status |
| --- | --- | --- |
| 1 | Preserve XXII evidence | PASS. Smoke-1 stays FAIL. Smoke-2 stays SMOKE_OK for `b2161d55…`. |
| 2 | Genesis exemption audit | PASS for `91be2e1f…` unit tests and for the Python reference on the smoke-2 dumps. The old reload path exempted every stored height 0 after the network-parent check. |
| 3 | Original endurance reconciliation | IN_PROGRESS. Closeout tool IMPLEMENTED. `guard` exited 3, store not opened. Reconciliation NOT_RUN. |
| 4 | Genesis regression | PASS. `TestGenesisIdentity`, `TestGenesisIdentityNativeV2Program`. |
| 5 | XXII snapshot and XXII-B identity | PASS. |
| 6 | Host budget | PASS as a preflight. Comprehensive runs were not started. |
| 7 | Standard harness | IMPLEMENTED. Mining stop, process groups, binary labels, and rejection reasons were added. Execution BLOCKED on harness `a9c9d4cf…`, exit 3, `nodes_started` false. Not a profile PASS. `extended` is NOT_IMPLEMENTED. |
| 8 | Comprehensive distributed Native V2 | NOT_RUN. |
| 9 | Distributed competing branches | IMPLEMENTED, NOT_RUN. The body settles both miners and observes equal work for 3 seconds. Shorter-heavier remains an in-process PASS only. |
| 10 | Distributed alternative witnesses | IMPLEMENTED, NOT_RUN. A spent outpoint is no longer labeled as an intent rejection. In-process tests passed earlier. No nodes were started. |
| 11 | Independent classical authorization | PASS on the smoke-2 dumps. See limits below. |
| 12 | Independent ML-DSA | BLOCKED. `mldsa-native` v2.1.0 is pinned and not compiled. Message extraction PASS. `PQ_AUTH_NOT_VERIFIED`. |
| 13 | Independent historical replay | PARTIAL. |
| 14 | Independent document proof | PASS for inclusion checks on the smoke-2 anchor. Signatures not verified. Live reorg not run. |
| 15 | XIII long-history sync | Harness IMPLEMENTED. `guard` exited 3. `run` was not invoked. Gate B NOT_RUN. |
| 16 | XIV differential persistence | NOT_RUN. |
| 17 | XIV crash qualification | NOT_RUN. |
| 18 | Schema 2 specification | Interface layouts specified. Vector script PASS for both digests. Storage NOT_IMPLEMENTED and STORAGE_NOT_EXECUTED. |
| 19 | Independent Groth16 | NOT_RUN. No gnark and no proof artifact in this tree. |
| 20 | Race, fuzz, vulnerability scans | NOT_RUN. |
| 21 | Frozen V1 regression | PARTIAL. Genesis cases passed. Full suite not run. Frozen binary was not modified. |
| 22 | Qualification accounting | PASS for the runs in this file. |
| 23 | Capability matrix | Updated below. No LEVEL 4. |
| 24 | Protocol freeze | UNFROZEN. |
| 25 | Integration gates | A NOT_READY. B NOT_READY. C NOT_READY. |
| 26 | Staged plan | Written. Not authorized to execute. |
| 27 | Handoff | This file. |

## Endurance

Read-only `systemctl --user show` at 2026-11-26 15:48 CST and again at 16:12 CST. Both times: `ActiveState=active`, `SubState=running`, `Result=success`, `NRestarts=0`, `ExecMainStatus=0`, start `Wed 2026-11-25 19:24:05 CST`, `ExecMainExitTimestamp` empty, main PID 3737072. At 16:12 the unit memory was about 836Mi and the host load was 9.15. The store `/tmp/adreno-tx-endurance.sM9lKh` was not opened. No accepted-transaction accounting, no drain measurement, and no independent replay were performed. Elapsed time is not a pass. This experiment is frozen Native V1, not Native V2. A later read in the same session still showed an empty exit timestamp.

Frozen binary hash matched `4c2170c3…`. Workload process `devnet-txwork` hash `67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120`. Profile flags observed on the live processes: custom network, difficulty factor 4, retarget interval 2, target 10s, mine interval 200ms, txwork `--seconds 86360 --every 2s --amount 1000 --fee 546 --seed 20261125`. Those observations are not a qualification result.

## Resources

`/` and `/tmp` are both `/dev/nvme1n1p2`, 52G free of 137G. The SSD had 84G free of 932G. RAM available about 43Gi of 62Gi. Load was 9.08 on 8 CPUs, with endurance node n0 near two cores. `/tmp/adreno-go` is 5.5G and was not deleted. Start reserve remains 2GiB free. Stop reserve remains 1GiB. Expensive profiles ran sequentially in the sense that they did not run. A resource-limit result is not a consensus failure.

## Genesis

`createGenesisBlock` stores nonce 0, difficulty 1, previous hash equal to the network digest, Unix time 1231006505, and the configured coinbase. `ValidateBlock` still requires proof of work for every block it sees. `AddBlock` rejects a later height-0 header before proof of work. The defect was reload: `recheckStoredBlock` skipped proof of work for whatever record the chain-state walk called height 0.

`91be2e1f…` exempts proof of work only when that record's header hash equals `expectedGenesisBlock`. Tests rejected a changed nonce, a changed allocation, a changed coinbase script, a V2 program mismatch, and a parent that is not the network digest. A height-1 header that misses its target was rejected for proof of work. An unmodified V1 and V2 genesis still reloaded. `TestShorterHeavierBranchWins` passed in process: a height-2 branch of greater work replaced a height-3 branch, outstanding supply followed the winner.

The Python reference now applies the same rule. A height field of 0 is not enough. Replaying `/tmp/adreno-xxii-smoke-2/{n0,n1,n2}/chain` with the configured coinbase script printed `GENESIS_IDENTITY_OK`, `POW_OK`, and `GENESIS_POW_EXEMPT_CONFIGURED`. A copied genesis with nonce 9 printed `GENESIS_IDENTITY_FAIL`, `POW_FAIL`, and `GENESIS_POW_EXEMPTION_WITHHELD`. The original smoke-2 files were not modified.

## Distributed harness

`standard`, `adversarial`, and `witness` refuse to start while the endurance unit has no exit timestamp. Invoked after the harness revision they printed `BLOCKED`, wrote `nodes_started: false`, and exited 3. No node process was created. `extended` prints `NOT_IMPLEMENTED` and exits 2. Evidence: `docs/hardening/evidence/xxii-b/standard-blocked-2.json`, `adversarial-blocked-2.json`, and `witness-blocked.json`. The earlier blocked files remain the record of the previous harness revision.

The standard body, still unexecuted, now relays at least 12 transactions, rejects a flipped ML-DSA witness before mining, partitions one node and resumes it, restarts that store, checks the document proof, and runs the partial historical replay. The required rejection text is `unauthorized` or `txv2: authorization`, and `already spent in mempool` is forbidden for that case. A later blocked run of this revision is `docs/hardening/evidence/xxii-b/standard-blocked-3.json`. The adversarial body, still unexecuted, builds two branches after a shared coinbase. One branch carries the anchor, an ML-DSA spend, and a hybrid spend. The other spends the same coinbase. Equal height must keep both incumbents. One extra block on the documented branch must become canonical everywhere, and a later spend of the losing output must be rejected. Shorter-heavier work cannot be produced by the operational `native-v2` profile because that profile rejects retarget overrides.

The witness body, still unexecuted, signs one ML-DSA parent twice, gives each witness to a partitioned node, rejects the second witness and a mutated witness and a changed intent on the first node, admits a child of the IntentID on both sides only after the local parent is canonical, requires equal work not to switch tips, then mines the child onto the second branch and requires every node to adopt it. Same-block parent and child is not in this profile. The mempool does not admit a child of an unconfirmed parent. That case remains `TestNativeV2DependentIntentSurvivesWitnessChange`.

## Independent verification of smoke-2

Tooling only. Histories are from `b2161d55…`. State digest on all three dumps: `58378599cef88e54ee27a4574a59b534ab8dad158afc6fe90c0790e62819a86f`. Outstanding 5000005. Coinbase paid 5054005. Work 12. Tip `4ff9b97b78b5df798b4e932d3deece61d644175ada805280a5df7278ff92c9d7`.

| Check | Result |
| --- | --- |
| ENCODING_OK | PASS |
| GENESIS_IDENTITY_OK | PASS |
| BLOCK_HASH_OK | PASS |
| POW_OK | PASS |
| DIFFICULTY_OK | PASS, retarget not exercised |
| CLASSICAL_AUTH_OK | PASS, including the secp256k1 half of the hybrid witness |
| PQ_AUTH_OK | NOT_VERIFIED |
| HYBRID_AUTH_OK | NOT_VERIFIED. `HYBRID_SECP_OK` only |
| MONETARY_REPLAY_OK | PASS |
| STATE_DIGEST_OK | PASS |
| NODE_AGREEMENT_OK | PASS |

Classical verification uses Python `cryptography` 41.0.7 on secp256k1. The message is the 32-byte `ADRENOCHAIN_AUTH_V2` digest and is not hashed again. Low-S is required. Negatives rejected a flipped signature, an altered digest, a different public key, a different amount, a different network byte, a different input index, and a high-S encoding. This is not the Go dispatcher. It does not verify ML-DSA.

ML-DSA blocker: system OpenSSL is 3.0.13 and has no ML-DSA. `cryptography` is linked to that OpenSSL. No liboqs and no second FIPS 204 module is installed. `/tmp/mldsa-check` imports CIRCL v1.6.5, the same library as the node. No source was downloaded and the system library was not replaced. A compile of OpenSSL 3.5 or liboqs was not started while endurance was saturating the machine. `PQ_AUTH_NOT_VERIFIED` stands. Complete independent consensus verification is PARTIAL.

Document proof on the smoke-2 anchor printed `DOC_COMMIT_OK`, `OUTPUT_INDEX_OK`, `MERKLE_INCLUSION_OK`, `BLOCK_HASH_OK`, `CANONICAL_MEMBER_OK`, and rejected a changed document, a changed transaction, a wrong output index, a wrong network, and a reversed sibling. Commitment `653ccf5da3176de7013493ceb6c59acd25337f75a458ef56feaabb3360555ae8`. Omitting that block from the compared canonical set kept the inclusion proof valid and rejected canonical membership. That omission is a verifier demonstration, not a live reorganization. Signatures, authorship, wall-clock time, and finality are not claimed.

## In-process identity evidence

These runs did not start a node and did not open the endurance store. They are not distributed qualification.

`go test -count=1 -timeout 180s -p 1 -run 'TestNativeV2DependentIntentSurvivesWitnessChange$' ./pkg/chain/` PASS, 0.31s. `go test -count=1 -timeout 180s -p 1 -run 'TestNativeV2HedgedWitnessConflictsInMempool$' ./pkg/mempool/` PASS, 0.28s. Log: `docs/hardening/evidence/xxii-b/witness-unit.txt`. The operational executable was not the test binary. Its SHA-256 remained `91be2e1fa04b4e6be674f681fd0fa33fbc6d082ca64716c2159b9c668c2337e5`.

`v2dev spend` on that executable, twice, with no control URL, produced one IntentID `6e8f79e394575f5b258e6db4e07ac72a08f889d8dec5f2bd3870a5db6e0098b0`, two signed identifiers, and two envelopes. Nothing was submitted. Summary: `docs/hardening/evidence/xxii-b/witness-local-summary.json`. Private key files from that check were deleted. This does not show that two nodes will accept the two witnesses.

## Not run

The old XIII stub `qualify-long-sync.sh` still prints `PREPARED_NOT_RUN` and exits 2. The new receiver harness is `tools/qualify/xiii_receiver.py`. Its `guard` exited 3 with `nodes_started` false, `history_generated` false, and `gate_b` NOT_RUN. `plan` printed the height list and `execution NOT_RUN`. `run` was not invoked. `v1store.py self-test` passed on a synthetic height-1 chain, printed `GO_VALIDATION_NOT_CALLED`, and deleted its directory. That is not agreement with a Go-generated store and not Gate B.

XIV `qualify-txledger.sh` was not started. Its crash and scale modes refuse an active endurance service. Schema 2 has no storage implementation and no migration.

Race, fuzz, dependency scans, and binary scans were not started.

Groth16 was not verified. This tree has no gnark module and no independent verifier. The incomplete classification stands. No confidential monetary state was added.

## Gates

| Capability | Classification |
| --- | --- |
| Frozen Native V1 endurance | IN_PROGRESS. No exit record. |
| Native V2 operational executable | Bounded LEVEL 3 smoke on `b2161d55…` only. `91be2e1f…` has not been started as a node. |
| Native classical, ML-DSA, hybrid, and document admission | Bounded LEVEL 3 on the smoke-2 binary. |
| Portable document proof | Inclusion checks PASS on the smoke-2 anchor. Signatures are not verified. |
| IntentID and alternative witnesses | In-process PASS. Local signer PASS. Distributed NOT_RUN. |
| Distributed competing branches | NOT_RUN. In-process shorter-heavier PASS under the test consensus config only. |
| Independent classical authorization | PASS on the smoke-2 dumps. |
| Independent ML-DSA authorization | BLOCKED. `PQ_AUTH_NOT_VERIFIED`. |
| Complete independent historical verification | PARTIAL. |
| Receiver synchronization above height 10000 | NOT_RUN. Harness IMPLEMENTED and BLOCKED. |
| Transactional persistence and crash recovery | NOT_RUN. |
| Groth16 | NOT_RUN. Incomplete. No confidential monetary state. |

No LEVEL 4 graduation.

Gate A, Native V2 consensus: **NOT_READY**. Distributed smoke-2 is bounded LEVEL 3 for the old binary. The new binary has genesis-identity tests and no distributed run. Competing-branch and alternative-witness profiles exist and were not executed. ML-DSA has no independent verifier.

Gate B, incremental synchronization: **NOT_READY**. The receiver harness exists and was not executed. No receiver synchronized past height 10000.

Gate C, transactional persistence: **NOT_READY**. No file-store differential, no crash campaign, and schema 2 is a specification with vectors only.

No gate is READY or CONDITIONALLY_READY. Nothing is merged.

## Freeze

UNFROZEN. The open security-critical gates include distributed dependent-witness stability, distributed competing-branch reorganization, and independent ML-DSA verification. Long-history synchronization and the endurance exit are also open. Passing gates are not averaged with them.

| Gate | Status |
| --- | --- |
| 1 Configured genesis exemption | PASS for `91be2e1f…` unit tests and the Python reference on smoke-2. The old executable does not enforce it on reload. |
| 2 Stable IntentID | PARTIAL. In-process and local signer only. |
| 3 Witness commitment | PARTIAL. Carried by existing in-process tests. Not re-proven on a distributed history of the new executable. |
| 4 Duplicate identity protection | PARTIAL. Mempool unit test PASS. Distributed submission NOT_RUN. |
| 5 Distributed dependent transactions | NOT_RUN. |
| 6 Genuine classical authorization | PASS on the smoke-2 history, including the independent verifier. |
| 7 Genuine ML-DSA authorization | PASS as bounded native acceptance on smoke-2. Not an independent verification. |
| 8 Genuine hybrid AND authorization | PASS as bounded native acceptance on smoke-2. Independent check is the secp256k1 half only. |
| 9 Monetary conservation | PASS on the smoke-2 replay. |
| 10 Data-carrier exclusion | PASS on the smoke-2 replay and document check. |
| 11 Deterministic resource limits | PARTIAL. Reserves are configured. The comprehensive profiles did not run. |
| 12 Network and store isolation | PARTIAL. Smoke-2 refused a devnet open of its store. Not repeated on the new executable. |
| 13 Authoritative validation consistency | PARTIAL. Reload now matches genesis creation in unit tests. |
| 14 Operational native executable | PASS for smoke-2 on `b2161d55…`. `91be2e1f…` is built and has not served a node. |
| 15 Persistent restart | PASS for smoke-2. Not repeated on the new executable. |
| 16 Distributed transaction relay | PASS for the smoke-2 population only. |
| 17 Distributed block acceptance | PASS for the smoke-2 chain only. |
| 18 Distributed canonical convergence | PASS for the smoke-2 partition recovery. That was not a competing branch. |
| 19 Competing-branch reorganization | NOT_RUN on the network. In-process PASS, including shorter-heavier under the test config. |
| 20 Independent encoding | PASS on smoke-2. |
| 21 Independent monetary replay | PASS on smoke-2. |
| 22 Independent classical authorization | PASS on smoke-2. |
| 23 Independent ML-DSA authorization | BLOCKED. |
| 24 Native V1 regression | PARTIAL. Genesis cases on the new source passed earlier. The full frozen suite was not run. The frozen executable was not modified. |

## Staged plan, not authorized

Do not start these stages while any integration gate is NOT_READY or while the endurance service has no exit record.

1. Preserve the qualified Native V2 baseline, including `b2161d55…` smoke-2 and `91be2e1f…` genesis tests, as separate identities.
2. Implement and run real XIII receiver synchronization above height 10000 on the V1 baseline. Requalify before any V2 port.
3. Requalify native consensus, historical validation, distributed convergence, and synchronization on one named binary.
4. Implement schema 2 behind an explicit candidate selector. Do not open schema 1 or the endurance store as schema 2.
5. Integrate that selector only after the implementation has its own tests.
6. Differential-test it against the qualified V2 file store.
7. Requalify crash recovery, reorganization, and persistent monetary state. SIGKILL is not power loss.
8. Run unified distributed adversarial verification, including equal work and strictly greater work.
9. Prepare, and do not silently start, an extended Native V2 endurance profile.

Each stage needs its own source identity, evidence directory, rollback point, and pass criteria.

## Preparatory handoff

Safe preparation for this window is complete. The endurance unit was still `active`/`running` with an empty `ExecMainExitTimestamp`, so no further workload was started.

`scripts/closeout-endurance-24h.py self-check` printed `CLOSEOUT_SELF_CHECK_OK`. `guard` exited 3, `store_opened` false. Reconcile of the live path exited 2, `REFUSED`. Reconcile of an empty disposable directory exited 3, `BLOCKED`, before any chain file was read. No history was reconciled.

`dist_native_v2.py self-check` printed `HARNESS_SELF_CHECK_OK`. `standard` into `/tmp/adreno-xxii-b-standard-blocked-3` exited 3 with `nodes_started` false. Adversarial and witness were edited and not started. The mining-stop change is IMPLEMENTED and NOT_RUN.

The executable queue is `docs/hardening/POST_ENDURANCE_QUEUE.md`. Run that, not an earlier command list, after the exit timestamp is non-empty. Do not begin XXIII.
