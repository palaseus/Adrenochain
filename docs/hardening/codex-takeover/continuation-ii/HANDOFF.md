# Continuation II checkpoint

This checkpoint predates distributed execution. The recorded host evidence, current candidate identities, exact driver commands and actual qualification dispositions now live in [the qualification record](qualification/RECOVERY.md) and [run ledger](qualification/QUALIFICATION_LEDGER.json). The supervisor blocker below was cleared by the owner's host-terminal record. The startup and SSD measurements here retain their original scope.

Stage 1 was reconstructed from the saved Git parent and persistent overlay. Every recorded source file hash matched. The originals, historical test results and sealed executables were preserved. The two revisions are independently recoverable from [MANIFEST.json](MANIFEST.json).

## Startup scalability

The XIII baseline constructs a growing UTXO set in NewChain. For each coinbase-only block, its fee calculation cloned the whole set even with no fees, and contextual validation duplicated full snapshots. The live set’s monetary guard adds another fee calculation on startup. The before profile at 5,000 blocks attributes 26.68 of 27.79 sampled CPU seconds to snapshot. This is direct evidence of quadratic copy volume for these fixtures.

The revised V1 validator projects existing collision keys and output balances into a private view for a single no-input transaction. The same validator checks structure, duplicate live outpoints and balance overflow, and the same checked mutation applies it. Blocks containing spends keep the ordinary full validation snapshot and ordered spend checks. Startup avoids a redundant validation call and the fee snapshot for coinbase-only blocks. Normal extension commits still stage state until persistence and publication succeed. The change neither alters the tested consensus rules nor publishes a partially reconstructed chain.

| Retained prefix | Before NewChain | After NewChain | Before allocations | After allocations |
| --- | ---: | ---: | ---: | ---: |
| 100 | 16.1 ms | 8.7 ms | 6.2 MB | 1.4 MB |
| 1,000 | 896.2 ms | 91.4 ms | 477.1 MB | 12.0 MB |
| 5,000 | 27.82 s | 436.8 ms | 11.82 GB | 60.2 MB |
| 9,999 | 45-second probe deadline, exit 124 | 858.0 ms | Unmeasured | 120.6 MB |

One instrumented process per prefix, on disposable copies under /tmp, GOMAXPROCS=1. At 9,999 after the change, CPU was 0.864 seconds and process peak RSS 44,824 KiB. The marker read took 0.098 ms, 10,000 GetBlock calls took 296 ms, and side inventory took 328 ms. Remaining elapsed time includes historical and UTXO validation, chainwork, and checks. CPU profile samples expose expensive phases but do not independently time every validation subroutine. The 100–5,000 paired runs matched tip, work, outstanding value and diagnostic digest. The 9,999 revision matched independently retained sender tip, work and value. This measures NewChain, not network readiness. Optional tooling is unnecessary for this measurement. The revised node itself emits timed configuration, store-open, chain reconstruction, node setup, network initialization and readiness stages for the live smoke.

Package tests uncovered a stale complete-page fixture missing its TipReached flag and a legacy cached-height difficulty sum that lost an already visited height when the canonical cache was rebuilt across a gap. The fixture now states its advertised terminal point consistently, and the legacy diagnostic cache uses a running sum. Authoritative chainwork is unchanged. Final XIII UTXO, chain, sync and gochain packages passed. Projection tests compare against full validation for valid, duplicate, overflow and malformed cases. Historical receiver, shorter-network harness and later boundary claims remain distinct from these package tests.

## SSD accounting

Eight disposable replacement measurements per directory size on the actual project filesystem. Median enumeration plus stat took 6.8 ms at 100 entries, 72.0 ms at 1,000 and 377.5 ms at 5,000. A 512-byte write including open took approximately 0.3–0.4 ms, file sync took 59–76 ms and directory sync took 49–63 ms. Rename took approximately 0.5–0.8 ms. Enumeration dominates at the high population and fsync dominates at the small one. This is a component measurement with warm repeated scans, not native block throughput. The original 32-write benchmark remains preserved. Durable receiver admission, total transfers and costs at the historical boundaries remain unmeasured.

The earlier 25-second full storage diagnostic timed out with write workers in fsync. That log alone did not establish a LevelDB race or deadlock. A dedicated LevelDB concurrent test with CGO_ENABLED=1 and -race passed. The full storage package passed in 74.953 seconds with a 150-second budget. No reproducible LevelDB concurrency failure was observed.

## Native V2 operational policy

Stage 2 plans evictions on a dependency graph before mutation. It removes eligible leaves before their parents and retains a lower-fee parent if its child cannot be displaced. Dependencies use IntentID on V2. Stronger incoming transactions still require sufficient eligible bytes before any removal. Recovery cap cleanup uses the same graph. Lifecycle events retain the envelope as tx and append intent_id and signed_id when valid V2 material is available. The regression exercises a signed recovered parent and child, an atomic rejected plan, eviction ordering, and all three identities. The mempool, miner and gochain package run and focused V2 policy race tests passed. Multi-process capacity pressure and zero unexplained accepted outcomes are not established. Existing profile harnesses still need the new executable/harness identity; no dedicated capacity profile was exercised.

The independent ML-DSA result stays scoped to five retained V2 inputs and their 20 negative cases from the prior takeover. Continuation II did not generate new authenticated distributed histories.

## Supervisor blocker and next host action

The authorized in-sandbox query failed with a session-bus permission error. The XIII guard exited 3. Current service status and host experiment ownership remain unknown. Run these lightweight read-only commands from the host terminal as the service owner:

```bash
systemctl --user show adreno-24h-e70825d326bf.service \
  -p ActiveState -p SubState -p ExecMainPID -p ExecMainExitTimestamp -p ExecMainStatus -p ControlGroup
ps -u "$(id -u)" -o pid,ppid,etime,stat,args | grep -E '[a]dreno-24h|[s]yncqualify|[x]iii_receiver.py|[g]ochain|[a]drenochain'
```

Require a recorded exit and inspect process ownership rather than relying on historical PIDs. The existing guard must also be able to see the supervisor from the execution environment. No startup smoke, height-9999 receiver, 10000/10001/10301 boundary, or new V2 distributed run was started. No height-9999 fixture was regenerated. After host verification, use [the verified 130-block prefix](smoke-130-verified-senders.tar.gz), derived without mining, for the smoke. Extract it into a disposable parent, then run `ADRENO_XIII_SOURCE=PATH_TO_RECONSTRUCTED_XIII_WORKTREE python3 tools/qualify/xiii_receiver.py run 130 NEW_RUNDIR --reuse-senders PATH_TO_PREFIX/smoke-130` from the restored Stage 2 checkout. Inspect startup and receiver timings, then use `--reuse-senders` against the retained h9999 evidence and a fresh destination. The driver expects a real XIII worktree for its Git source-manifest check. Continue 10000, 10001 and 10301 only after 9999 passes. Gate 25000 and keep 100000 prohibited.

## Recovery and owner decisions

For Stage 2 extract the base commit d94fff4 and the original stage1-overlay.tar.gz, then apply stage2-delta.tar.gz as an overlay. For XIII use base 9ee1cac, apply xiii-original.patch, extract xiii-original-untracked.tar, then extract xiii-replay-delta.tar.gz. Check manifest hashes. Builds used Go 1.26.11, CGO_ENABLED=0, -buildvcs=false and -trimpath for the node. Nothing was committed, pushed, or merged into main.

- **P02 asks who owns a persistent transition.** XIV currently accepts a caller-provided delta and checks structural consistency. Prefer a transition produced by the authoritative validator and bound to the validated block, branch and generation. Independent reconstruction should compare complete state, including locks and outpoint identities. Continuing with trusted caller deltas is suitable only for the isolated prototype. Schema 1 cannot be promoted to authoritative Native V2 storage under either assumption without an explicit Schema 2 contract.
- **P03 asks how a reorganization persists and resumes.** XIV replays prefixes and rewrites its plan during progress. Prefer independently identified immutable plan records and a durable bounded cursor or batch progression, with replay/rollback tested across each fault boundary. Keeping the current journal is compatible with existing component evidence but retains superlinear cost and remains inappropriate for integrated long reorganizations. Any format change requires versioned compatibility and no implicit migration.
- These decisions block XIV integration, while isolated V1 replay and V2 policy can continue. The previously consolidated genesis/identity, locktime, maturity, carrier-budget, retention and monetary decisions remain open for changes to those rules. No owner rule was activated.
