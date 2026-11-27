# Continuation XIII

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

The sync successor lives only in `/tmp/adreno-xiii` at detached `9ee1cac` plus uncommitted edits. Frozen native SHA-256 `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0` was not rebuilt. No commit, push, image, or external deploy.

## Endurance

The authorized service `adreno-24h-e70825d326bf.service` was left running. Its directory remains `/tmp/adreno-tx-endurance.sM9lKh`. This continuation did not signal those processes, edit the harness under `artifacts/hardening/verification/xi/qualification-24h/`, or start another endurance run. Read the final status from the supervisor log after the service exits. A PASS line is not enough until cleanup and the independent replay have been checked.

## Synchronization

Version 2, `/adrenochain/work/2.0.0`, replaces the one-shot history download for peers that negotiate it. Each call is one page: NetworkDigest check, locator ancestor, native `block.Serialize` payloads, local hash check, then `AddBlock`. Resume state is the last validated hash in `sync-progress-v2.json`, or the chain itself when that file is missing or corrupt. Another peer can continue the same hash. The server snapshot is taken under the chain lock. Advertised work is not an adoption input.

Legacy version 1 still returns after status when height exceeds 10,000 and still counts received frames against that same constant. The node installs one limiter on both protocols so legacy transfers spend the same byte and stream budget. They still cannot cross the old ceiling. That is an incomplete legacy outcome, not a consensus rule.

## Complexity

Warm canonical height lookup is one map read. The previous miss walked from the tip and cached only the requested height, so a cold full scan was quadratic under the exclusive lock. A miss now caches the whole walk, and a broken parent link rebuilds the map once from the tip. Locator selection is logarithmic in height once that index is warm. `DiagnosticView` is still linear in height plus UTXO count and is no longer used to build sync status. Reorg and restart still replay canonical UTXO state from the relevant ancestor or from genesis. Those replays were not replaced.

## Tests and deferrals

PASS. `go test -count=1 -timeout 180s` exited 0 for `pkg/sync` (0.253s) and `pkg/chain` (0.198s) on the new tests, with `GOMAXPROCS=2`. `research/work-sync/syncv2.py` exited 0. Coverage of that command:

- Version-2 frame vector, aggregate budget, resume cursor, invalid prefix, partial pages, and one in-process libp2p page.
- Native `ApplyPage` of a shorter difficulty-3 branch. Local work became 12 against the longer chain's 10. Supply was `5 + 2×1_000_000`. Restart on the same store reproduced the tip, work, and supply. The advertised work hint was not the adopted work.
- Opt-in mine samples recorded attempts and header Unix time during that native test.
- Height 10,001 was served from an in-memory fixture. That fixture is not native proof-of-work and does not store 10,001 blocks.
- Canonical index repair and restart lookup passed.

A local compile `/tmp/adreno-xiii-bin` has SHA-256 `a27137dfa40bc8ad716b5f65fbd9952fd89d873e6159af58a2f8e903eb7f2cc8`. The command was `go build -buildvcs=false`, not `-trimpath`, with no second build and no vulnerability scan.

Synthetic `research/work-sync` joins through 10,301 remain the earlier Python evidence. Long histories, race, full `./...`, dist, govulncheck, and a trimpath identity are **PREPARED_NOT_RUN**.

## Remaining blockers

Native catch-up above height 10,000 is not yet demonstrated on a node. Seven-day qualification stays blocked. Public CI is billing-blocked and was not modified. Open consensus defects M7, M8, M9, M15, and M22 were not changed. Live faucet spend and the fault-proxy matrix remain undone. Disk side-history can still grow. The candidate has no executable identity until the deferred build is run.
