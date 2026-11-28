# Adrenochain Release Candidate I

**Technical private laboratory release gate PASS. Independently administered private execution BLOCKED. Unrestricted public operation BLOCKED.** The release worktree is a review proposal, with no commit, tag, push, release or deployment performed.

## Scope and provenance

Origin main was directly queried at `2e14280f7dac4f59e771111db6028eb3ee1d449f`, the consolidated public experimental baseline and exact parent of the frozen candidate. The owner's primary local main remains clean at `b751e8971c2c8c2105bee0e25edfdc1428f4daae`, one commit behind origin. Published main contains the earlier Native V1/V2, incremental sync, V2 policy, and independent reference integration. The cumulative changes listed below remain local.

| Phase | Scope retained in the proposed implementation |
| --- | --- |
| Targeted Remediation I | Bounded ancestor-first admission, more selective reverse/covered history pulls, and validated-prefix handling. |
| Operational Hardening I | Sparse private authorization view, operator-initiated direct retransmission and ingress limits, and native recovery qualification. |
| Operational Hardening II | Indexed Native V2 producers, intent/envelope separation and controlled partial-marker plus chain publication crash checks. |
| Operational Hardening III | Indexed resident spends, lower-allocation capacity planning, and cursor replacement crash checks. |

Fifteen tracked paths change and four source paths are added, for 750 source lines added and 193 removed against current origin main. Eleven tracked implementation paths and two added implementation paths accompany four modified tests and two new tests. `go.mod` and `go.sum` match the published parent. The [manifest](RELEASE_MANIFEST.json) enumerates every source path, line count, owner phase and hash. Recovery uses the final cumulative overlay once against the public parent. Earlier overlays are provenance and must stay separately identifiable.

Fresh reconstruction from Git archive plus overlay verified all 2,716 source paths and logical modes. The Go 1.26.11 Linux amd64 build reproduced `ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64` byte for byte. Source inventory SHA-256 is `0d39978d0ea3a17c6ccfd644962db5e221d058d5a92745a5f8538d6c15403994`. The inventory covers the frozen implementation, before this release documentation. Focused tests, module verification, vet and a two-node loopback operator rehearsal passed. Full previous qualification is attributed to this release by byte identity and the unchanged build inputs. This phase did not rerun the 1,000-block profile.

## Review and publication proposal

Proposed designation **Adrenochain RC I, private experimental candidate**. Preserve existing version and license. Proposed branch `release-candidate-i`. After explicit owner authorization, create that branch within the already prepared detached worktree and stage only the manifest's 19 source paths. Suggested commit `Integrate qualified dependency recovery and operational hardening`. Stage README and `docs/hardening/release-candidate-i/` separately with suggested commit `Document private experimental release candidate and qualification`. Treat local evidence and uncommitted work as distinct from both commits.

Before any separately approved push, refresh origin main, confirm unchanged base or reconcile any drift explicitly, test a tracked-content-only reconstruction of the proposed commits, and compare resulting binary with the sealed hash. Publish the review branch first and use the normal review workflow. A main update, release or tag requires separate approval and applicable branch protection.

Prior to publication, rollback means retaining the isolated worktree and choosing the currently published base in a new worktree. For an authorized rollback after integration, revert the release documentation and source commits in reverse order with normal Git history, reproduce the selected binary, and re-evaluate runtime store compatibility separately. Preserve existing stores and test reopen on disposable copies before any rollback deployment.

## Evidence and operator decisions

Include the reviewed implementation, tests, operator smoke script, runbook, manifest, README correction and endurance plan in the proposed Git review. Keep raw qualification drivers and experiment results, source checksums, patches, compiled binaries, independent verifier artifacts, exact commands, failure archives and unique logs in the external checksummed evidence. Omit local configuration, identities, key files, generated databases, caches and binaries from Git. The external evidence path is adjacent to the worktree at `adreno-release-candidate-i-evidence`. The independent verifier has separate provenance and redistribution requirements.

Native V1/V2, classical and separate ML-DSA/hybrid verification, document commitments, interrupted and alternate-peer sync, dependent admission and operator retransmission, controlled publication/cursor process crashes, mixed loopback operation and reproducible builds have bounded evidence. The original failed 1,000-block run and four successor passes, the historical four-hour pass, and original 24-hour failure remain separate. Neither new 4-hour nor new 24-hour endurance ran.

Before the private exercise, supply three independently administered hosts, approve the topology and verify restrictive network reachability. Follow the [operator package](OPERATOR.md) and its acceptance matrix. Before unrestricted public use, qualify sustained aggregate isolation and fairness, peer identity churn and budget behavior, extended endurance and external security review. Feasible eviction planning retains occupancy-dependent work. Pending reconciliation remains operator-assisted. Physical power-loss durability is unqualified. Production readiness remains unestablished.

[Release manifest](RELEASE_MANIFEST.json) · [Operator guide](OPERATOR.md) · [Endurance plan](ENDURANCE.md)

After approval, the proposed local commands are:

```bash
git switch -c release-candidate-i
jq -r '.source.paths | keys[]' docs/hardening/release-candidate-i/RELEASE_MANIFEST.json |
  while IFS= read -r path; do git add -- "$path" || exit; done
git diff --cached --check
git diff --cached --stat
git commit -m 'Integrate qualified dependency recovery and operational hardening'
git add -- README.md docs/hardening/release-candidate-i/
git diff --cached --check
git commit -m 'Document private experimental release candidate and qualification'
```

A separately approved branch publication uses `git push -u origin release-candidate-i` after the tracked-content verification above. Neither the branch push nor these commits were performed during preparation.
