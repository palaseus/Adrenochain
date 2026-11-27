# Current continuation handoff

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

Continuation XIII implemented a version-2 native sync candidate in a detached worktree. It is not merged, not committed, and not a new qualified executable. Start here, then read [Continuation XIII](CONTINUATION_XIII.md). [Continuation XII](CONTINUATION_XII.md) remains the record of the running endurance window and the synthetic paging result.

## Repository

- Qualified source checkpoint: `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` on `main`.
- Frozen native SHA-256: `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`.
- Candidate worktree: `/tmp/adreno-xiii`, detached at `9ee1cac`, dirty, uncommitted.
- The main working tree has `.gitignore` ignoring `AGENTS.md`, plus a short handoff pointer. `AGENTS.md` is local and untracked. The sync implementation is not checked out there.
- Do not treat the candidate as inheriting four-hour, two-hour, or 24-hour qualification.

## Active experiment

`adreno-24h-e70825d326bf.service` was active when this handoff was written. Evidence directory: `/tmp/adreno-tx-endurance.sM9lKh`. Steady window started 2026-11-25 19:24:07 CST and is expected to complete 2026-11-26 19:24:07 CST, plus drain. Do not stop it. Do not edit its harness, binaries, or evidence. Read status only:

```bash
systemctl --user status adreno-24h-e70825d326bf.service --no-pager
tail -n 30 /tmp/adreno-tx-endurance.sM9lKh/run.log
```

Public CI remains blocked by GitHub billing. Do not change CI to work around that. Remote CI is NOT_RUN.

## Sync candidate

Version 2 protocol `/adrenochain/work/2.0.0` exchanges one bounded, hash-anchored page at a time. Specification: `docs/protocol/SYNC_V2.md`. Legacy `/adrenochain/work/1.0.0` still refuses to serve above height 10,000. Version 2 has no height ceiling. Caps are 64 blocks, 16 MiB per page, and 8 MiB per frame, plus per-peer and global byte, request, and stream windows. Remote work is a hint. Local `AddBlock` computes work and adopts only strictly greater work.

Changed paths, all under `/tmp/adreno-xiii`:

- `pkg/sync/incremental.go`, `paging.go`, `budget.go`, `progress.go`, `chainhist.go`, `worksync.go`
- `pkg/chain/chain.go`, `pkg/chain/syncview.go`
- `pkg/consensus/consensus.go` and `cmd/gochain/main.go` for opt-in `--mine-trace`
- tests `pkg/sync/incremental_test.go`, `pkg/sync/native_apply_test.go`, `pkg/chain/syncview_test.go`

`SyncView` replaces diagnostic UTXO collection on the sync path. A cold height lookup now fills the walked index instead of repeating an O(n) walk per height. The height map is derived and rebuilt after a broken link, restart, extension, and reorganization. Disk side-history is still unbounded; memory eviction remains 128 side blocks. No prune was added.

## Verification in this session

PASS, exit 0, on 2026-11-25. `pkg/sync` 0.253s and `pkg/chain` 0.198s. The run was `go test -count=1 -timeout 180s` with `GOMAXPROCS=2` for the new sync tests plus `TestCanonicalIndexFillsAndRepairs`. It included one in-process libp2p page and one native shorter-heavier apply. The independent Python request vector also exited 0. This is not a race run, not `./...`, and not a long history.

A local binary `/tmp/adreno-xiii-bin` was produced with `go build -buildvcs=false` and without `-trimpath`. SHA-256 `a27137dfa40bc8ad716b5f65fbd9952fd89d873e6159af58a2f8e903eb7f2cc8`. It is not a release, not govulncheck-scanned, and not compared with a second build. Full `./...`, race, dist, vulnerability scan, trimpath rebuild, and long histories are **PREPARED_NOT_RUN** in `docs/hardening/LONG_HISTORY_SYNC.md`.

```bash
bash /tmp/adreno-xiii/scripts/qualify-long-sync.sh
```

That script prints the plan and exits 2. It does not mine.

## Other decisions

- Difficulty: no parameter change. Window 16 is the measured candidate for a future isolated prototype. `--mine-trace` records monotonic attempt time and does not alter headers. `docs/hardening/DIFFICULTY_COMPARISON.md`.
- Storage and interoperability limits: `docs/hardening/STORAGE_SYNC.md` and `docs/protocol/SYNC_V2.md`.
- MIT retained. Missing notice and image-source items: `docs/governance/REDISTRIBUTION_XIII.md`.
- Seven-day qualification and external deployment stay blocked. Native sync above 10,000 blocks has not been executed.

## Next commands

After the service exits and its node processes are gone, build a distinct candidate binary and run the tests in `docs/hardening/LONG_HISTORY_SYNC.md`. Reconcile the 24-hour evidence before any release-gate change. Do not commit unless the owner asks.
