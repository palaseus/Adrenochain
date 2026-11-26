# Continuation XXII

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

Phase A only. The endurance service was still active. The Native V2 specification stays **UNFROZEN**. Adrenochain is not quantum-resistant. Nothing was committed.

## 1. Identity

| Item | Value |
| --- | --- |
| Workspace | `/media/genius/INTERNAL SSD/adreno-xxii` |
| Parent | `158e74b428de100c89c3694cef0e92acf32e901f` |
| Baseline | XXI sources, copied after `git worktree add --detach` |
| XXI snapshot | `preservation/xxi`, `RECONSTRUCTED xxi`, 129 untracked files including `AGENTS.md` |
| XX archive check | `preservation/xxi/xx-verify.txt` records `sha256sum -c` PASS |
| `go.mod` SHA-256 | `7a62242f4ff24ae93bb2ae852a7b3a51691bcecdfa50c3727cf5ddc00461a347` |
| `go.sum` SHA-256 | `c52b8f76f9f47bd437c221979d22dd0c7af9b13e2a7d61e3a7c456fb0b01d335` |
| Binary SHA-256 | `b2161d55d27f5189a5cac9495ddfdd7c28f44f88d12e94b8bcd7f1e107d315ce` |
| Toolchain | `go 1.26.6`, `toolchain go1.26.11`, CIRCL `v1.6.5` |
| Network digest | `cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c` |

Go sources were not changed, so the XXI binary was reused. XIII–XVII archives stay in `adreno-xxi/preservation` and were not copied again. Original worktrees were not deleted.

## 2. Endurance

Evidence class: read-only `systemctl --user show`. The store was not opened.

`adreno-24h-e70825d326bf.service` was `active` / `running` with an empty `ExecMainExitTimestamp`. Started `Wed 2026-11-25 19:24:05 CST`. No formal exit record. No reconciliation. No independent replay of its stores. The 24-hour result remains NOT_ESTABLISHED and belongs to frozen Native V1, not to this candidate.

## 3. Host resources

Evidence class: `df`, `free`, `nproc`, and the harness disk checks.

`/` and `/tmp` are the same ext4 filesystem, about 52G free of 137G. The internal SSD had 84G free of 932G. RAM available was about 44Gi of 62Gi. The machine has 8 CPUs. Load average was 13.81 while endurance node n0 used about two cores. `/tmp/adreno-go` was 5.5G. It was not deleted.

The smoke refuses to start below 2GiB free and stops below 1GiB. Both runs stayed above that reserve. Concurrency was one harness, `GOMAXPROCS=1`, `nice -n 19`.

## 4. Distributed smoke

Evidence class: three separate `adrenochain` processes, loopback libp2p, then Python replay. Not an external host.

`/tmp/adreno-xxii-smoke-1` completed peer connection, a partition, relay, inclusion, rejection, restart, devnet refusal, and the document checks. The harness then exited 1 because `v2hist.py` treated the unmined genesis as a proof-of-work failure. `recheckStoredBlock` does not require proof of work at height 0. That run is not a harness pass. Its public files are `docs/hardening/evidence/xxii-smoke-1/`.

`/tmp/adreno-xxii-smoke-2` printed `SMOKE_OK`.

| Check | Result |
| --- | --- |
| Three peers, one network digest | PASS |
| Coinbase sync to the same tip | PASS, height 1 |
| n2 partitioned, miner advanced, n2 stayed behind, then resynced | PASS |
| Anchor relay into n1 and n2 mempools before mining | PASS |
| Split relay | PASS |
| ML-DSA and hybrid relay before mining | PASS |
| Same canonical tip, work, outstanding, and state digest on all three | PASS |
| Flipped ML-DSA witness | HTTP 400, `accepted=false`, not in any mempool |
| n2 restart | PASS, same tip |
| Devnet open of the n2 directory | PASS, log contains `refusing` |
| Independent document checks | PASS, `INDEPENDENT_OF_GO_DOCCOMMIT`, finality not claimed |
| Python replay on n0, n1, and n2 | PASS |

Final tip `4ff9b97b78b5df798b4e932d3deece61d644175ada805280a5df7278ff92c9d7`, height 5, work 12, outstanding 5000005, coinbase paid 5054005, state digest `58378599cef88e54ee27a4574a59b534ab8dad158afc6fe90c0790e62819a86f`, UTXO count 8. `v2dev prove` on two nodes still reports `independent_verifier=false`. The Python proof does not call that library.

`standard`, `adversarial`, and `extended` print `PREPARED_NOT_RUN` and exit 2. They were not started.

## 5. Independent cryptography

Evidence class: local tool inspection. Nothing was downloaded or installed.

OpenSSL remains `3.0.13 30 Jan 2024`. It cannot verify ML-DSA-65. No second FIPS 204 implementation was added. Replay status is `PQ_AUTH_NOT_VERIFIED` and `HYBRID_AUTH_NOT_VERIFIED`. Classical authorization inside the replay is `CLASSICAL_AUTH_NOT_VERIFIED`. `go.mod` has no gnark. Groth16 verification stays incomplete. No proof setup was run.

## 6. Synchronization, storage, and schema

Evidence class: source inspection. Not a long run.

`/tmp/adreno-xiii/scripts/qualify-long-sync.sh` prints `PREPARED_NOT_RUN` and does not sync. Heights 9999 and above were NOT_RUN. No receiver passed height 10000.

XIV `qualify-txledger.sh` was NOT_RUN. Its header refuses scale and crash while endurance is active. Schema 2 is specified in `SCHEMA_V2.md` and is NOT_IMPLEMENTED.

Race, fuzz, and vulnerability scans were NOT_RUN.

## 7. Freeze gates

UNFROZEN. These are not averaged.

| Gate | Result |
| --- | --- |
| Distributed relay, inclusion, and three-node agreement | PASS for smoke-2 |
| Partition, resync, restart, wrong-profile refusal | PASS for smoke-2 |
| Encoding, mined-block PoW, monetary replay, state digest | PASS for smoke-2 |
| Independent document commitment and Merkle path | PASS for the dumped anchor |
| Independent ML-DSA and hybrid verification | FAIL, unavailable |
| Independent classical verification | NOT_VERIFIED |
| Difficulty retarget | NOT_EXERCISED |
| Standard and adversarial distributed profiles | PREPARED_NOT_RUN |
| Sync above height 10000 | NOT_RUN |
| XIV differential and crash profiles | NOT_RUN |
| Schema 2 implementation | NOT_IMPLEMENTED |
| Endurance exit and V1 reconciliation | Absent |
| Release inclusion | Absent |

## 8. Graduation

The frozen matrix was not edited.

| Capability | Grade | Limit |
| --- | --- | --- |
| Native V2 three-node smoke | LEVEL 3 for this loopback run | Not a second host. Not the standard profile. |
| Classical, ML-DSA, and hybrid inclusion | LEVEL 3 for relay and inclusion on these three nodes | Signatures were checked by the nodes through CIRCL and btcec. Python did not verify them. |
| Document anchoring | LEVEL 3 for inclusion and the Python commitment check | No authorship or finality claim. |
| IntentID across nodes | LEVEL 3 for the spends in this run | Competing witnesses and a reorg were not part of the smoke. |
| Reorganization | LEVEL 2 | In-process tests from XXI. The smoke partitioned and resynced one chain. It did not build competing branches. |
| Independent ML-DSA | LEVEL 1 | CIRCL only. |
| Incremental sync above 10000 | NOT_RUN | |
| Transactional persistence and crash recovery | NOT_RUN | |
| Groth16 | Incomplete | No independent verifier. |

XIII and XIV integration gates are not met. No XXIII integration was started.

## 9. Phase B commands

Run these only after the endurance service has a real exit record, its evidence is preserved, and its stores are not opened in place.

```bash
systemctl --user show adreno-24h-e70825d326bf.service -p ActiveState -p SubState -p ExecMainExitTimestamp
bash /tmp/adreno-xiii/scripts/qualify-long-sync.sh
bash "/media/genius/INTERNAL SSD/adreno-xiv/scripts/qualify-txledger.sh"
bash "/media/genius/INTERNAL SSD/adreno-xxii/scripts/distributed-native-v2.sh" standard /tmp/adreno-xxi-bin/adrenochain /tmp/adreno-xxii-standard-1
```

The first two commands currently print `PREPARED_NOT_RUN` or refuse heavy modes while the service is active. Do not treat that output as a sync or storage pass.
