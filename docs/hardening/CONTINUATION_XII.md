# Continuation XII handoff

## A. Assessment

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.** This continuation launched the authorized endurance run, exercised an isolated paging prototype beyond the legacy ceiling using synthetic histories, and prepared version-matched redistribution materials for review.

## B. Endurance

**IN_PROGRESS at handoff.** The lingering systemd user service `adreno-24h-e70825d326bf.service` started November 25, 2026 at 19:24:05 CST. The genuine 86,400-second steady window started at 19:24:07 CST, with expected steady completion November 26 at 19:24:07 CST. The 600-second drain can carry that to about 19:34 CST, followed by audit and cleanup. This is an estimate, subject to actual run outcome. Initial supervisor PID 3737072, guard PID 3737082, harness PID 3737085, nodes 3737158/3737165/3737167, workload 3737303. Scheduled restarts change node PIDs.

The profile SHA is `6e07a66562937e7547431bff5c3328e567329ae2776aac9171748aed856c88f5`. The frozen native starts `4c2170c3`, workload `67306b1f`, and runtime NetworkDigest `f63e8a72`. The prepared harness manifest was verified before launch. The workload floor remains 12,000 steady confirmations, two-second attempts and seed 20261125. [Exact launch log and identities](../../artifacts/hardening/verification/xii/launch.txt)

The owned run is `/tmp/adreno-tx-endurance.sM9lKh`. Supervisor log and eventual supervisor result are under `artifacts/hardening/verification/xi/qualification-24h/`. Compact final evidence is expected under that profile's `harness/artifacts/hardening/verification/endurance/adreno-tx-endurance.sM9lKh/`. The temporary run contains private ephemeral keys. Share selected key-free artifacts only. Inspect evidence and verify process cleanup even if the last log line says PASS. The end-of-run replay below checks independent block/monetary reconstruction across all three stopped stores, live final diagnostic agreement, workload membership and attribution totals. Separately inspect elapsed time, prescribed faults, transaction-specific reconfirmation and rejection causes, binary hashes and cleanup. A missing or unsuccessful result does not meet qualification.

## C. Synchronization

The frozen work protocol stops serving above local height 10,000 and caps a receive stream at 10,000 block frames. Normal gossip and native block adoption are separate. The isolated prototype uses bounded, hash-anchored pages with validated progress. Synthetic joins passed through 10,301, including interruption/reload and different weighted branches. A separately negotiated native protocol, snapshot implementation, durable per-peer continuation, framed transport and resource limits remain outstanding. The prototype made no native chain calls. [Design, limitations and test command](../../research/work-sync/README.md)

## D. Difficulty and timestamps

The longest canonical header gap was 722 seconds and the longest sampled tip update gap 723 seconds, at adjacent heights. Exact solve time and cause remain unknown. A fixed candidate timestamp is observed before mining. Per-candidate monotonic start, solution, attempts and interruption evidence are still needed. [Timing analysis](../../research/consensus-performance/REPORT.md)

These comparisons use eight seeds and the existing creation-clock, clamp-four series. A low tail alone can reflect blocks arriving too quickly after a hash-rate increase.

| Scenario | Comparative result |
|---|---|
| Stable | ASERT-like model median trial mean 9.99 s and median trial p99 45.23 s. Exponent window 32 came close at 10.17 s and 46.22 s. |
| Growth and 100× increase | Window 2016 ran fast at 6.05 s average during growth and took median 5,501 s to recover after the jump. Window 16 recovered in about 89 s after that jump. |
| 100× loss | DigiShield-like model recovered in all eight trials with a median 4,402 s. LWMA-like median recovery was 9,655 s with a slightly lower median p99. Window 2016 had no recovered trials. |
| Dominant loss, burst and prolonged low rate | Window 16 had the lowest tail among these filtered model choices, with median trial p99 near 55 s after dominant loss, 53 s under burst and 59 s under prolonged low rate. |
| Miner disappearance | A complete outage stops block-triggered adjustment. Completed gaps include the scheduled outage itself. |
| Timestamp sensitivity and miner switching | Under the bounded backward-clock proxy, window 2 had a worst completed gap of about 55,487 s, versus 2,289 s with creation timestamps. Under switching, window 2016 had a lower tail but ran faster than target on average. |

Window 16 and the independent per-block and anchored models deserve a measured-clock comparison. Preserve invalid, censored and no-recovery evidence. A median-time floor alone cannot fix miner disappearance. Continuous integer targets require explicit bounds, serialization and work rounding. New timestamp/retarget behavior needs reviewed compatibility, vectors and activation. No consensus prototype was activated. [All trials and aggregates](../../artifacts/hardening/verification/xi/simulation/comparison.json)

## E. Redistribution

Retain MIT through an owner-reviewed, notice-complete candidate. The Yamux source module snapshot matches the Go lock. The notices remain draft and image source delivery is unresolved. Hold redistribution of the sealed binaries and image pending review. Prospective AGPL and a permissive SDK boundary need rights verification and operator obligations review. [Artifact-by-artifact findings and decisions](../governance/REDISTRIBUTION_XII.md)

## F. Independent operation

Prepare two operators for the first short ceremony and add a third validator or miner if available. The frozen candidate is suitable for a short, restricted ceremony below the ceiling after package compliance and owner approval. Verify NetworkDigest, genesis and binary independently. Use unique peer keys and stores, an allowlisted overlay P2P address and loopback controls. Confirm advertised address reachability without public port mapping. Existing Linux or volunteer hosts are suitable candidates for the ceremony. A low-cost amd64 VPS is an alternative. Physical ARM64 still needs its own checksum, sync, signature, state, restart and resource checks. [Portable onboarding, NAT and hardware](CONTINUATION_XI_OPERATIONS.md) · [Exact operator configuration and shared-tip comparison](MULTI_HOST_RUNBOOK.md)

## G–H. Frozen integrity and new candidate evidence

Sealed source and release archive hashes were rechecked, and the running native/workload copies match exactly. No native Go change or new release binary was produced. The Python paging prototype has independent source checksums and retained actual unit-test exit status. Native build, integration/race, adversarial qualification, and end-to-end native sync above 10,000 remain outstanding for a future implementation. [Paging evidence](../../artifacts/hardening/verification/xii/paging-tests.log)

## I. Resource and safety

An early sample showed three synchronized nodes at height 29 and combined RSS 107,940 KiB. It is a point observation and says little about scaling. Benchmark independent fixed datasets at increasing height, UTXOs and side-branch depth. Vary offered transaction load and peer count separately. Repeat fresh sync, cold and warm restart, restart during catch-up, and weighted reorgs under the same recorded CPU, OS, disk and build. Publish sampled RSS, CPU time, disk, transferred bytes, timing and variance. Avoid cross-chain efficiency claims without matched workloads.

Public operation still needs cumulative bandwidth and side-history budgets, isolated authentication boundaries, crash-safe faucet intent/reconciliation, bounded rate/concurrency and explorer output, and verified backup/restore. A process-loss test does not establish power-loss durability. [Existing specific risk boundaries](CONTINUATION_XI_OPERATIONS.md#interfaces-and-durability)

Updates to reviewer and funding scope should prioritize independent delivery, exact work replay, bounded sync, recovery and measured clocks. Possible outreach, subject to later approval, includes independent Bitcoin/Ergo/CKB protocol engineers for chain validation first, libp2p maintainers and distributed systems practitioners second, and reproducible-build/open-source compliance practitioners third. Invitation draft: “Please reproduce a frozen Adrenochain executable, examine our chain-work and monetary replay, and report the smallest discrepancy you can substantiate. The current evidence is local, with separate outstanding work on late-join synchronization.” Existing four-hour/site scope remains historically accurate. No outreach or publication occurred.

## J. Gates

| Family | PASS | PARTIAL | NOT_RUN |
|---|---|---|---|
| Native | A B D E F | C G | |
| Release | R1 R2 R5 | R3 R4 R6 | R7 |
| Independent | D3 | D1 D4 | D2 D5 D6 D7 D8 D9 D10 |
| Public | P5 | P1 P2 P3 P4 P6 P7 P10 | P8 P9 |
| License | L1 L2 L5 L6 L7 L8 | L3 L4 | L9 L10 |
| Consensus research | CP1 CP2 CP3 CP4 CP5 CP6 CP7 CP8 | CP9 | CP10 |

R4 remains PARTIAL while the 24-hour run is in progress. D8 remains NOT_RUN and seven-day eligibility is blocked on native late-join qualification. No gate moved based on synthetic evidence. [Gate details](../../artifacts/hardening/verification/xi/qualification-gates.json)

## K–L. Required decisions and commands

After the run, review evidence before approving any new native qualification window. Owner approval remains necessary for a licensing transition or contributor policy, checkpoint, publication, native consensus activation, any external deployment and subsequent seven-day qualification.

```bash
unit=adreno-24h-e70825d326bf.service
run=/tmp/adreno-tx-endurance.sM9lKh
profile=artifacts/hardening/verification/xi/qualification-24h/profile.json
systemctl --user status "$unit" --no-pager
tail -n 30 "$run/run.log"
watch -n 20 python3 scripts/endurance-status.py "$run"
# If cancellation is necessary:
systemctl --user stop "$unit"
# Only after supervisor completion and verified cleanup:
python3 scripts/replay-stopped-endurance.py "$run" "$profile"
# Review research and redistribution:
(cd research/work-sync && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v)
less docs/governance/REDISTRIBUTION_XII.md
# Validate a reviewed future operator configuration without starting a node:
python3 scripts/private-node.py validate /absolute/path/to/node.json
```

Continue with [the existing independent-operator commands](MULTI_HOST_RUNBOOK.md) only after approving the remote ceremony. Priority after 24-hour reconciliation is the separately identified native paging adapter and standard above-ceiling late join.
