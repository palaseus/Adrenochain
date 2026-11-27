# Engineering handoff

Date 2026-11-27. Resume from this file. Do not trust older file counts in `docs/NEXT_ENGINEERING_HANDOFF.md` item 1. Published `docs/hardening/HANDOFF.md` is an older note. Do not edit it to look current.

## Do not do

- Do not amend `158e74b`, `e852f5a`, `aabefb4`, or `715fc25`.
- Do not commit evidence stores, qualified binaries, or a further consensus, encoding, schema, or license change without an owner decision.
- Do not change `RetargetDifficulty`, Native V2 encoding, `NetworkDigest`, or the monetary schedule.
- Do not activate schema 2 or migrate a store.
- Do not kill the XIII generator, replace `evidence/xiii/h9999/syncqualify`, or write into `evidence/xiii/h9999/server-a`.
- Do not overwrite `evidence/v2/gochain` (`96d8b1fb…`).
- Do not rerun `opt/v2ref/check.py` as a program. `main` rewrites `evidence/v2ref/RESULT.json`.
- Do not open `/tmp/adreno-tx-endurance.sM9lKh`.
- Do not start a 4-hour, 24-hour, 7-day, or 100000-block run.
- Do not start a second heavy job while PID 3666167, or its successor, is running.

## Identities

| Item | Value |
| --- | --- |
| Published main | `e852f5a149fc8a7ea02117cd635eef37454fbf12`, dirty, not this audit's worktree |
| Sealed tree | `adreno-post-endurance/candidates/xxii-b` |
| Parent commit, not amended | `aabefb4d9b993a135f1635ba13d196045dd66bec` |
| Candidate commit | `715fc25eeabcbe6de9d398893be36f0ae3892646` on `continuation-xxii-b-post-audit` |
| Source fingerprint before this audit | `b0fc412848986252e936affc8771568de4851eec9267fa0471d8f120f628e364` |
| Pre-commit tracked diff | `95f40ad2e1c137a82d5adff152ff711ec4031cbe314918e42416ba4bd9b47449` |
| Qualified Native V2 binary | `evidence/v2/gochain` = `96d8b1fb0fdea72054cec02efd13c8208dcf03e5d78ddee2b4612f47d3a6a9a7` |
| Worktree binary, not qualified | `candidates/xxii-b/gochain` = `5803c108205f4747b86a7f319ffaeedd6a71a46fe353a46f860e65a389617154` |
| XIII executable | `evidence/xiii/h9999/syncqualify` = `6b1b0d496bd1843122e01033f19c0dc42fe6fa7797bcc22d896303935eabca88` |
| XIII harness | `tools/qualify/xiii_receiver.py` = `ef840465fdc350908b935b4b24a294d93eb269bf4078338662b8a0e1342707c4` |
| Checker | `opt/v2ref/check.py` = `d0535548…` |
| verify65 | `opt/mldsa-verify/verify65` = `74b9208f…` |

`95f40ad2` is `git diff HEAD | sha256sum` of the tracked edits immediately before commit `715fc25`. That hash does not include `pkg/mempool/cap_test.go` or `pkg/sync/worksync_equal_test.go`. After `715fc25`, a clean tree has an empty diff. Recompute `git diff HEAD` before attributing any newer edit. The health report and the mempool cap are why `95f40ad2` differs from `b0fc4128`.

## What the health fix changed

`operationalHealth` and `ChainHealthChecker.Check` report a degraded reopen state when `PublicationError` is set. `SetPublicationErrorForTest` exists so the test can install that fence without a disk fault. Focused test: `TestLocalHealthStartupIsolationCapacityAndRecovery`. Mutation log: `evidence/health-mutation-fail.log`.

`install` evicts after a recovery that exceeds `maxSize`. `AddTransaction` uses `bytesToFree`, so a pool that is already over the cap does not wrap the free-space subtraction and admit more. Tests: `TestBytesToFreeDoesNotWrap` and `TestInstallRestoresCapAndLaterAdmitStaysInside`. Mutation log: `evidence/mempool-cap-mutation-fail.log` (170 bytes left in an 85-byte pool when the install eviction was removed). Fee-priority eviction is still the old pop-lowest behavior.

## Generator

Command, still the protected experiment:

`python3 tools/qualify/xiii_receiver.py run 9999 evidence/xiii/h9999`

At 2026-11-27T07:33:48-06:00, PID 3666167 was alive, about 35% of one core, about 8214 files, no `result.json`. A later recount at 2026-11-27T07:51:10-06:00 still had PID 3666167 (parent 3665564), elapsed 02:38:47, about 35.7% of one core, 8724 files under `server-a`, and no `result.json`. Recount before acting. Progress is real.

On exit, read `evidence/xiii/h9999/result.json` before any other heavy command.

- Exit 1: stop the XIII track.
- Exit 2 with `HARNESS_SMOKE` and reconciliation: run 10000, then 10001, then 10301, one at a time.
- Every receiver starts empty and syncs. Do not copy `server-a` onto a receiver.
- 25000 waits on those boundaries. 100000 is not authorized.

## Open defects

`FINDINGS.json` is the list. Corrected in source only, not in binary `96d8b1fb`: AUDIT-01 (nested health) and AUDIT-13 (mempool cap after recovery). Open and blocking for their gates: AUDIT-02 and AUDIT-03 (sealed fee policy), schema 2 (P02, P03). Open and not a consensus change: AUDIT-04, AUDIT-05, AUDIT-07, AUDIT-08, AUDIT-09, AUDIT-10, AUDIT-14 (V1 template size), AUDIT-15 (recovered child stalls the miner), AUDIT-16 and AUDIT-17 (checker limits).

## Gates

`FINAL_READINESS.json`. Consolidation `NOT_READY`. Production `NOT_ESTABLISHED`. A PARTIAL. B IN_PROGRESS. C PARTIAL. D PASS, not a runtime-isolation claim. E PARTIAL. F NOT_RUN. G PARTIAL. H NOT_RUN. The 24-hour result remains FAIL.

## Next engineering order

1. Wait for the generator. Read `result.json`. Follow the exit rule above.
2. Do not rebuild `evidence/v2/gochain`. If a binary of fingerprint `95f40ad2` is required, write it to a new path and record its hash.
3. After the machine is quiet, integrate `opt/v2mempool` on a new tree. Do not patch the sealed pool in place. Requalify that new binary before citing policy.
4. V1 miner coinbase reservation (AUDIT-10) can be fixed without a consensus decision. Run `go test ./pkg/miner/` on a quiet machine before keeping the patch.
5. Schema 2 stays blocked on owner decisions H, P02, and P03.
6. Owner decisions are `OWNER_DECISIONS.md`. Do not implement A through F, H, I, P02, or P03 from the recommendation alone.

## Environment

`GOMODCACHE=/tmp/adreno-go/pkg/mod`, `GOCACHE=/tmp/adreno-go/cache`, `GOTMPDIR=/tmp/adreno-go/tmp`, `GOPATH=/tmp/adreno-go`, `GOFLAGS=-buildvcs=false`, `GOTOOLCHAIN=go1.26.11`. Race builds need `CGO_ENABLED=1` and `/usr/bin/gcc`, then CGO off for profile binaries. One heavy job at a time.

## Where the older papers are

- Session checkpoint before this audit: `docs/hardening/autonomous-session/`
- XXIII Path A papers: `docs/hardening/xxiii/`
- This audit: `docs/hardening/post-implementation-audit/`
