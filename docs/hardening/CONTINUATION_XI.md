# Continuation XI release assurance

## A–B. Assessment and frozen release

**EXPERIMENTAL RELEASE CANDIDATE.** Production readiness is **NOT_ESTABLISHED**. The sealed candidate was verified against 213 outer and 227 inner checksum entries, the source archive's 804 members, and the linked native/workload source inventories. The sealed review archive starts `3d65504d` and source archive starts `7fddb1d6`. Host native starts `4c2170c3`, workload `67306b1f`, and the recorded musl container native starts `a3e25d3e`. Full identities, compiler metadata and the container package inventory are attached. [Baseline evidence](../../artifacts/hardening/verification/xi/baseline-verification.json)

Release claims have increasing evidence requirements: code inspection; tests; whole-repository tests; race runs; independently implemented calculations; native single-host runs; container networking; clean local builds; independent builds; actual multi-host operation; external technical review; external audit; economic security. An independent Python calculation and independent human review are different claims. The 14,402-second steady window, exit 0, 5,998 final workload confirmations, three explained rejections and zero final pending remain four-hour local evidence. Final 539-block histories reconstructed separately and agreed. Issuance and final outstanding value were 538,000,005, with 6,538 UTXOs. [Reconciled four-hour experiment](FOUR_HOUR_FINAL.md)

## C–G. License, rights and brand

The local MIT history and contributor labels are inventoried. Existing MIT permissions remain. Retain MIT on the candidate, review linked Yamux and mixed notices, and produce a separately identified notice-complete successor before redistribution. Candidate future copyleft needs rights and packaging review. AGPL network source obligations are particularly consequential for modified node services. Human architecture and review should be preserved in the development record. The degree of protectable human expression and ownership of contributions or imported assets remain open. Proposed governance is inbound equals outbound with DCO if approved. A scoped anti-confusion trademark policy preserves truthful independent references. No brand clearance or domain registration. [Licensing decision](../governance/LICENSING_DECISION.md)

## H–J. Difficulty, timestamps and native identity

Replayed all 269 epochs. The later-header gap was 722 seconds and the prior sampled height-update gap 723 seconds. No direct solve duration exists. Comparative simulations show poor tails at window 2, and slow adjustment at window 2016 following a large loss. Windows 16 and 32 deserve controlled follow-up. Hold protocol selection pending independent research, timestamp measurements and compatibility review. Native release inputs match the frozen native and workload closures. [Timing and comparative research](../../research/consensus-performance/REPORT.md) · [Final identity comparison](../../artifacts/hardening/verification/xi/final-identity-comparison.json)

## K–O. Operations, independent nodes and interfaces

Four-hour combined RSS peaked near 184 MiB with median about 139 MiB. Evidence covers only a small local history. Preflight, read-only sampled monitor and portable profile are prepared. **24-hour qualification PREPARED_NOT_RUN.** Linux amd64 runtime is verified. ARM64 build passed and runtime is **NOT_RUN**. First remote session uses separate stores and keys, restricted P2P ingress and shared-tip comparisons. Seven-day acceptance requires late-join sync past height 10,000. Public gating also requires aggregate sync bounds, faucet crash-idempotency and explorer response and concurrency limits. Startup and forced-process-loss evidence does not establish physical power-loss safety. [Operation and authorization commands](CONTINUATION_XI_OPERATIONS.md)

## P–S. Reviewer, positioning, funding and site

Provide precise rebuild, timestamp, monetary and distributed-review tasks to separately authorized reviewers. Present Adrenochain as an experimental implementation with inspectable evidence. The funding draft covers a first remote build, paced validation, research and review, with current program restrictions and DoD ethics questions. The unchanged static site's historical figures, supported scope, fragments, local files and accessibility were checked against the existing local evidence and a fresh static check. Future generic domain custody and release signatures have a written proposal. [Review assignments](../research/INDEPENDENT_REVIEW_XI.md) · [Funding](../research/INDEPENDENT_VALIDATION_FUNDING.md) · [Release identity and custody](../governance/RELEASE_AUTHENTICITY.md)

## T. Checkpoint

HEAD is `5ced7eecb0a6ace7131eb4c1c0e6502e04afacc4` on main and the existing X worktree remains dirty. The XI delta is separate from the historical exact checkpoint. Review the paths and hashes together before any staging. Exclusions include executable copies, snapshots, transient logs, raw simulation trials and runtime stores/keys. No files staged or committed by XI. [Continuation X inventory](CHECKPOINT.md) · [Continuation XI delta](../../artifacts/hardening/verification/xi/checkpoint-delta.json)

## U. Qualification gates

| Family | PASS | PARTIAL | NOT_RUN |
|---|---|---|---|
| Native | A B D E F | C G | |
| Release | R1 R2 R5 | R3 R4 R6 | R7 |
| Independent deployment | D3 | D1 D4 | D2 D5 D6 D7 D8 D9 D10 |
| Public preparation | P5 | P1 P2 P3 P4 P6 P7 P10 | P8 P9 |
| License and IP | L1 L2 L5 L6 L7 L8 | L3 L4 | L9 L10 |
| Consensus research | CP1 CP2 CP3 CP4 CP5 CP6 CP7 CP8 | CP9 | CP10 |

The inherited native and release passes apply to the frozen release. D4 is partial because independent network compatibility requires independently initialized remote operation; local initialization passed. R2 records Go scan evidence in scope, with OS/component obligations outstanding. L2 is the available repository history, not a distribution/title finding. L3 and L4 remain partial for provenance and notice/source obligations. CP4–CP8 are conditional research results. CP9 lacks a reviewed migration and activation design. [Gate definitions and historical scope](../../artifacts/hardening/verification/x/qualification-gates.json)

## V–W. Holds and decisions

- Experimental redistribution needs a reviewed notices/source offer bundle, a decision on candidate version and a reviewed checkpoint.
- Independent deployment needs an independent rebuild, an operator-owned remote store, matching live shared-tip evidence and ARM64 physical runtime evidence for that platform.
- Public preparation needs extended endurance, late-join catch-up, timestamp/liveness and aggregate resource work, safe public services, independent review and approved launch governance.
- Production needs economical hash participation, settled monetary policy, credible decentralization, security review and separately approved upgrades and launch.
- IP requires permission/provenance review and professional review where needed. Owner approval is separate for licensing, contribution adoption, marks, domain, compensation, checkpoint, publication, external operations and the 24-hour window.

## X. Exact review commands

```bash
less docs/governance/LICENSING_DECISION.md
git status --short --branch
git diff --check HEAD
git diff --stat HEAD
git diff HEAD -- cmd/gochain pkg/consensus pkg/sync
jq -r '.files[].path' artifacts/hardening/verification/xi/checkpoint-delta.json
git diff --cached --stat
python3 scripts/release-identity.py > /tmp/adreno-reviewed-identity.json
release=artifacts/hardening/release/adreno-x-release-5det0t0c
(cd "$release/adrenochain-experimental" && sha256sum -c SHA256SUMS)
sha256sum "$release/source.tar.gz" "$release/adrenochain-experimental-review-linux-amd64.tar.gz"
```

For a clean build, extract into a fresh directory and follow the recorded compiler requirements. Compare outputs against the frozen hashes.

```bash
work=$(mktemp -d)
tar -xzf "$release/source.tar.gz" -C "$work" --strip-components=1
(
  cd "$work"
  export GOTOOLCHAIN=go1.26.11 GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=1 GOFLAGS=
  go mod verify
  mkdir -p bin
  go build -trimpath -buildvcs=false -o bin/adrenochain ./cmd/gochain
  go build -trimpath -buildvcs=false -o bin/devnet-txwork ./cmd/devnet-txwork
  sha256sum bin/adrenochain bin/devnet-txwork
)
```

Use the [operator notes](CONTINUATION_XI_OPERATIONS.md) for authorized launch, inspection and cancellation, and the [multi-host runbook](MULTI_HOST_RUNBOOK.md) for validate, initialize, start and evidence commands. At the first remote session collect local records from each operator and run `python3 scripts/operator-evidence.py compare owner.json remote.json`. Check test transaction observations and perform a second comparison after remote restart.

## Y. Continuation XII

Review the notice-complete distribution proposal, then authorize a continuous local 24-hour window for the frozen binaries. Independently reconcile the completed run before scheduling the first remote build and shared-tip ceremony. Qualify ordinary catch-up across the sync ceiling before scheduling a seven-day network.
