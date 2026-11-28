# Focused correctness and invariant qualification I

The published RC I executable remains `ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64`. The implementation base is commit `207b9d92260ba77eb228539a83e70e5a9c22fe21`, tree `0995ac3712a447d6c56bd879aca82b10f1d2b426`. The review-only base is commit `8622fe2696cf580bb8243cbb89b094a261359307`. Rebuilding that committed review branch matched RC I byte for byte. The remediation lives in an unstaged detached worktree based on that branch.

| Artifact | Identity |
| --- | --- |
| Remediation executable | `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9` |
| Toolchain and flags | Go 1.26.11, Linux amd64, GOAMD64=v1, CGO disabled, `-mod=readonly -trimpath -buildvcs=false` |
| Remediation source | See the private `remediation.patch`, `remediation-patch.sha256` and `native-source.sha256` records |
| Historical candidate evidence | [RC I evidence](../release-candidate-i/EVIDENCE.md) and [frozen release gates](../release-candidate-i/INTEGRATION.md) |

## What changed and what the controls demonstrate

- **Admission and reorganization recovery — FAIL on RC I, focused remediation PASS.** With a common funded output, ordinary admission kept the first 17 transactions in a signed 18-transaction chain. A block containing all 18 was valid. When a heavier branch displaced that block, RC I recovered all 18 into its pending pool. This reproduces the policy divergence through the canonical observer and leaves block validity intact. No source contract establishing an intentional recovery exemption was found. The remediation applies the same 16-ancestor and 96 KiB pending package limits against the new canonical state and the recovery batch's accepted producers. The test covers the count through a real reorganization and the byte boundary at 98,303, 98,304, and 98,305 policy bytes. Signed fixtures first passed through ordinary admission and then through confirmation and an actual reorganization. Admission and recovery both preserved the child at or below the boundary and excluded it above the boundary. The parent alone remained eligible, and both transactions fit below the separate 100,000-byte pool capacity.
- **Explicit removal and expiration — FAIL on RC I, focused remediation PASS.** Removing or expiring only the parent left its dependent resident. An RC I control retained 225 resident bytes and returned the unresolved child in its mining template. After the producer was readmitted, the stale spend reservation rejected a different valid child. The remediation control cleared the occupied bytes, omitted the unresolved child from the template, and admitted the replacement spend. Capacity eviction uses leaf-first dependency planning, while canonical confirmation and conflict handling use the reconciliation pass. Native RPC, relay and miner callers reach reconciliation and ordinary admission. Explicit removal and expiration have no native production callers identified. The remediation prunes affected descendants only where a required output has no canonical replacement. Tests retain a child when its parent confirms and rebuild the reservation, fee and heap state after each mutation. Surviving residents retain their first admission timestamp across a rebuild. No native capacity exhaustion or wrong fee payout was reproduced.
- **Transaction ownership — FAIL on RC I, focused remediation PASS.** A controlled library caller changed an already admitted transaction's envelope, input references, scripts, witness, amounts and slice members. The pool previously retained the caller's pointer and returned it to lookup and mining. The stale envelope/map relationship was demonstrable in the original control. The change takes a private copy when storing accepted transactions and when taking ownership of recovered transactions, and returns detached lookup and template copies. The lifecycle callback passes scalar/string observations. Native ingress decodes into its own object, and no remotely controllable post-admission alias mutation was established. Callers own the input and must avoid concurrent mutation during the call.
- **Indexes and lifecycle — focused PASS.** The test auditor independently rebuilds producer and spend mappings, computes policy byte use, checks fee and time heap positions and ordering, and replays pending spends through a full UTXO clone. A fixed-seed sequence applies 100 operations, including canonical state replacement and recovery, and checks every step. The capacity and conflict tests apply the same checks after rejected admission and leaf eviction. Deliberately corrupted byte and spend indexes fail the auditor. The tests also check parent-first template ordering, monotonically sequenced lifecycle observations, canonical conflicts, and a real reorg. Startup is the native use of `SetUTXOSet`. Arbitrarily rebinding a live library pool to another chain remains outside the verified contract.
- **Resource isolation — PARTIAL.** A bounded local test runs four callers submitting distinct signed competing spends around a legitimate block commit. It verifies canonical progress, reclaimed pool capacity and indexes, then admits and templates a fresh valid spend after the callers stop. The focused race suite passed. The test uses local API calls and makes no transport, whole-node fairness, or sustained ingress claim. The [prior limiter inventory](../release-candidate-i/REVIEW.md) still applies.

## Performance and remaining architecture

Three 8-iteration Go benchmark samples with two logical workers compared the same 100,000 synthetic UTXO fixture. Median empty reconciliation went from about **88.5 ms and 21.39 MB allocated** on RC I to **1.20 µs and 216 B** on the remediation. The change skips the UTXO clone only after candidate filtering and lifecycle events leave no candidates. Populated reconciliation still stages a full snapshot and can revisit deferred transactions. Ownership copying a small classical transaction cost about **0.86 µs and 440 B** in the bounded microbenchmark. Larger witnesses require additional copy bytes.

Canonical publication still clones the full state before applying a block and copies the staged state back at publication. The previous one-coinbase measurement at 100,000 synthetic UTXOs remains about **164 ms and 39 MB allocated**. Substantial improvement there requires separate work on state isolation and publication. No persistence-engine or consensus change is included here.

## Verification

| Check | Disposition |
| --- | --- |
| Original control reproductions for removal, ownership and recovery | **FAIL**, expected and retained |
| Focused invariant tests and bounded concurrency, final suite under race detection, three runs | **PASS** |
| Full regression across mempool, miner, chain, sync, txauth, txv2, nativev2, UTXO and native command | **PASS** |
| Race across mempool, miner, chain, sync, txauth, nativev2 and native command | **PASS** |
| 1,000-block retained fixture on remediation bytes | **PASS** |
| Native dependency recovery, forced process loss and operator retransmission | **PASS** |
| Independent ledger and ML-DSA verification for native dependency recovery | **PASS** |
| Independent clean checkout plus remediation patch rebuild | **PASS** |
| Four-hour and 24-hour endurance on either current candidate | **NOT RUN** |
| Independently administered private deployment | **BLOCKED** |

The 1,000-block rerun used the retained history on a new disposable copy, separate loopback node stores, the original driver, and the pinned independent ML-DSA verifier. In 103.98 seconds it resumed from a validated height-64 anchor through a substitute peer, applied 16 pages and reached the required height-1,000 tip and state digest. The export contained 5,995 ordinary transactions and the independent C verifier checked 1,998 committed ML-DSA inputs across 9,990 positive and negative cases. All four owned processes exited zero. The separate Native V2 recovery run exercised reorganization, pending-parent recovery, deliberate process loss, operator retransmission, final convergence, and independent replay. An initial dependency-recovery preflight lacked the retained driver’s host-guard module and started no node. Its failure was preserved and the retry used the same acceptance predicates with the missing module restored.

## Reproduction

From the focused worktree, with Go 1.26.11 selected:

```bash
go test -mod=readonly -race -count=3 -timeout 90s ./pkg/mempool -run '^TestFocused'
go test -mod=readonly -p 2 -count=1 -timeout 150s ./pkg/{mempool,miner,chain,sync,txauth,txv2,nativev2,utxo} ./cmd/gochain
go test -mod=readonly -p 2 -race -count=1 -timeout 150s ./pkg/{mempool,miner,chain,sync,txauth,nativev2} ./cmd/gochain
GOMAXPROCS=2 go test -mod=readonly ./pkg/mempool -run '^$' -bench '^(BenchmarkIndependentEmptyReconcile|BenchmarkFocusedOwnershipCopy)$' -benchtime=8x -count=3 -benchmem
env GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=go1.26.11 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build -mod=readonly -trimpath -buildvcs=false -o /path/to/disposable/gochain ./cmd/gochain
```

The private sibling directory `adreno-focused-correctness-i-evidence` contains baseline failures, test output, measurement logs, patch, binary, driver and fixture checksums. The canonical stores and disposable keys remain in the owner-private run directory. The sibling evidence directory’s `followup/` contains the expanded test patch, RC I removal control, three-run race result, and clean reconstruction result. The original patch and qualification records remain intact. The expanded tests and report leave the qualified remediation executable and native source fingerprint unchanged. Re-run the original driver with the preserved inputs and new scratch stores. The exact historic driver invocation and its prior failed and successful runs remain in the historical evidence tree.

## Disposition

No demonstrated consensus or monetary integrity defect emerged in scope. Accepted blocks and canonical rules stay compatible, while residency and library ownership behavior change. RC I remains appropriate for the restricted controlled lab category with its documented limits. The evidence does not establish a revised binary as mandatory for independent private deployment. Owner approval of the chosen identity and policy, three independently administered participants, a gateway-isolated topology and the operator acceptance matrix remain separate gates.
