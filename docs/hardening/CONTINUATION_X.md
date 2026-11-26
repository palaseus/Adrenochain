# Continuation X — experimental release consolidation

Prepared 2026-11-25. This report supersedes current-status claims in IX and earlier handoffs while preserving their evidence. No commit, push, release/tag/image/site publication, external deployment, paid resource, grant submission, solicitation, domain registration or 24-hour experiment was performed. No native protocol feature was added.

## A. Executive assessment

**EXPERIMENTAL RELEASE CANDIDATE**, with prepared reproducible independent-deployment materials and executed internal local deployment checks. Production readiness is **NOT_ESTABLISHED**. “Candidate” describes owner-review material, not an approved release, independently operated network or external audit. D1/R6 remain partial pending owner review/checkpoint authorization.

The supported freeze is native PoW/UTXO, ordinary network-bound signed transfers, monetary enforcement, cumulative-work selection/reorganizations, native sync/relay, persistent bounded file storage, configured-peer retry, local participant tooling and diagnostics. Broader research modules remain outside authoritative execution. [Capability matrix](CAPABILITY_MATRIX.md).

## B. Four-hour execution reconciliation

Only `/tmp/adreno-tx-endurance.KHfYoV` is the successful consolidated run. Actual steady window **14,402 seconds**, 2026-11-25 **13:35:31–17:35:32 CST**; target 14,400 seconds. `exit-status.json` records completed true / exit 0. All recorded original/restarted harness/node/workload PIDs were absent at retrospective inspection. Exact shutdown timing cannot be recovered from the old cleanup code; future cleanup now explicitly waits and records process exit.

Broad run source identity `135b39bed0d3092a6c05fe5034e4e87ee2eeca8662c6032fee9aff6e6b8331b3`; native binary `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`; workload `67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120`. Go 1.26.11, linux/amd64, CGO=1, `-trimpath -buildvcs=false`. Custom retarget interval 2 / factor 4 / target 10s, workload seed 20261124 / 2s attempts / amount 1000 / fee 546, 2,000 minimum steady confirmations and 600s drain ceiling.

The harness ran independently of the coding-agent session. Native contents match the retained manifest; absence of every operator/environment intervention is not independently provable. Earlier native-defect and harness-failure four-hour attempts remain incomplete and separately retained. [Complete reconciliation](FOUR_HOUR_FINAL.md).

## C. All 6,001 accepted transaction dispositions

Constructed/submitted/accepted/unique accepted **6,001**; initial rejects **0**. Steady snapshot: confirmed **5,991**, pending **7**, absent **3**. Final canonical workloads **5,998**, pending **0**, node0 mempool **0**. Lifecycle categories: **5,994 confirmed + 4 reconfirmed + 3 input-specific contextual rejections**; **54,038 unique node/session/sequence events**; unexplained absences **0**.

The three rejected IDs are `3ef8b7b0bd29fedc319f417a9bb09efca467ae355aa5b94de7bec7bcb7fb760b`, `57569ff9368f79d68a4516d40296a9609278daa24b98c4edf0024eb7ed339110`, and `fd73bac2ae90bfcc34f0f62286d43203388716dc065808fe582a750134aa92fc`. Their exact missing input parents occur only in retained losing-branch records; transaction-specific journal reasons name those outpoints. The first two spend displaced coinbase outputs, the third losing conflict change.

Reconfirmed IDs are `045e49bbda16f4afcb0e9b08fac696a1a11eae8666c40d25b2139d1d1c98c124`, `6fd6240e79d53eb0b8fac1e66cb5fe99988e2be5cf5aeeb7cee3814f5ee442f9`, `b4759b74b90bad2c076678892cd11eaea7eec38fbcbc1d8b26d0cb4d16feb98f`, and `37ea1524ff8040e48ab530373b8517579008b32a716811d53c67bb0cafd5c46b`. Each has actual prior inclusion, displacement, recovery and later inclusion, with matching block records.

Every accepted identifier and proof is in [transaction-dispositions.json](../../artifacts/hardening/verification/endurance/ix-14400/transaction-dispositions.json); [the report](FOUR_HOUR_FINAL.md) provides outpoints/timelines. The 5,999th ordinary canonical transaction is winning conflict `31dcf169875da291d05e857daf77fdc39f6dfcd4df7e11c2b413140f4ca0bf54`, outside the workload loop. Its rival is not canonical.

## D. Monetary verification

Independent Python replay of **each separate store** verified all 539 canonical blocks, all 5,999 ordinary transactions, identifiers/Merkle/PoW/retarget/work, unique existing inputs and exact final UTXOs. It imports no production Go helpers. Separate native startup replay on disposable key-free copies validates native acceptance/signatures and matches the independently reconstructed states; originals remain untouched.

Authorized test issuance **5 + 538 × 1,000,000 = 538,000,005**. Fees **3,275,454**. Coinbase payments **541,275,459 = issuance + fees**. Outstanding **538,000,005**; UTXOs **6,538**. All allowed subsidy/fees were claimed in this history. General protocol rules allow post-genesis underclaim; unclaimed subsidy is uncreated and unpaid fees are not recreated. No nonexistent/double input spend, unauthorized value or arithmetic overflow was found. This is development policy, not permanent tokenomics or external review.

## E. Distributed correctness and retained limits

All three persisted canonical states independently match height **538**, work **13804852568**, difficulty **23**, tip `00000189770f27520023dd65aca7f091f3b283664f4a142d9a961360707808e2`, diagnostic digest `749f3711d8b21a8e9578fee4cb59cb6c3b484e397a93ee4464894ea0e3032bc2`, and NetworkDigest `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e`. Original live full final diagnostics exist only for node0. Node1/2 marker/history replay proves stored-state equality; it is not a fabricated original live snapshot or proof of their exact final live mempools. The digest is diagnostic, not a consensus-enforced header root.

The actual faults were partition at 2s, heal 30s, node1 restart 200s, second partition 500s/heal 560s, node2 restart 1200s. Both isolation checks show zero peers. Initial distinct tips had equal work 873816. Journal/block proofs show the winning conflict, reorganization and recovered confirmations; peer IDs survive restart. Sampled matching tips return roughly within the next 10-second sample after each heal. See [fault details](FOUR_HOUR_FINAL.md). This is single-host loopback evidence.

## F. Full resource analysis

All **1,440** samples analyzed. RSS MiB min/median/p95/max: node0 **32.46 / 45.18 / 54.66 / 66.34**; node1 **28.32 / 46.19 / 58.51 / 65.95**; node2 **28.39 / 47.01 / 59.12 / 63.84**. Combined **92.46 / 138.85 / 172.56 / 184.39 MiB**. Quarter medians rise materially with history/UTXO growth; a four-hour run does not establish leak absence or production capacity.

Node0 goroutines **74–97**, median 81. FD ranges **16–24 / 12–20 / 11–20**. Node0 mempool median **28**, p95 **202**, maximum **387**. Node-directory use **108 → 24,636 KiB**. Sampled UTXOs **5 → 6,529**, final 6,538. Positive CPU-counter deltas **21,872.02 / 261.04 / 365.64 CPU seconds**, not wall time or instantaneous utilization. Tmp/workspace reserve minima **54.63 / 93.16 GB** (decimal). Longest sampled no-tip-advance interval **723s**; sampled disagreement intervals and all caveats are retained. [Full distribution/trend report](RESOURCE_ANALYSIS_X.md).

## G. Retarget analysis

All **269** canonical epochs independently verified: **179 changes**, **95 upward / 84 downward / 90 unchanged**. Maximum exponent **28**; longest increasing-epoch sequence **11**. Non-genesis header gaps: median **11s**, mean **26.87s**, p95 **98s**, maximum **722s**, **30** same-second gaps. The historical genesis gap is excluded from empirical summaries but included wherever the protocol uses it.

Candidate timestamps are fixed at creation, so header gaps can reflect predecessor work rather than the current labeled block's solve duration. Separate sampled time-by-tip and chain-required-next-difficulty observations are retained. Long gaps at heights 204 and 454, short-window quantization and delayed feedback deserve liveness/economic review. No consensus rule was changed. [Retarget/time interpretation](RESOURCE_ANALYSIS_X.md).

## H. Current source and executable identity

HEAD **5ced7eecb0a6ace7131eb4c1c0e6502e04afacc4**, branch **main**, working tree dirty/untracked. This is the last authorized checkpoint base, not a released executable identity.

V3 linux/amd64/CGO=1 native dependency-closure fingerprint: `4e7216f7c244cac51c053bf58c096132cce2e425b372726f7154668d89919b81` (70 project/module inputs); workload `cd36cc30b8d995aa015cd9d276ae24cb34c57107b6697f12ffca150d0291530e` (29). Every input matches the successful run inventory. Full corrected IX verification broad v2 `e31a73c6…` differs from the run broad v2 only through the documented Docker/harness corrections. Earlier `8e478a…` or old binaries are not substituted for the actual final run.

The generated package `BUILD_INFO.json` and [final release manifest](../../artifacts/hardening/verification/x/release-manifest.json) contain exact final native/workload/test/harness/ops/documentation/source/dependency fingerprints, dirty status, version/profile/config references and binary hashes. Documentation fingerprints are recorded externally to avoid a self-referential digest. `go list -m all` records 250 modules including main, no replacement directives. Final source/package identity must be regenerated if reviewed content changes.

## I. Current verification

Corrected IX full driver exit **0**, unchanged start/end inputs: module verification, build, vet, full repository tests, coverage report, frozen/reference vectors, adversarial native checks, full repository race, three bounded fuzz stages, race-built native distributed processes, source and native binary scans. Actual per-stage exits: [verification-final-exits.txt](../../artifacts/hardening/verification/ix/verification-final-exits.txt). Failures from earlier drivers remain retained.

Since native/workload inputs are unchanged, that full pipeline was not unnecessarily repeated. X separately ran independent/native all-store replay, new-tool build/vet/advisory scan, operator/schema/ownership/restart/explorer regressions, short native demonstration, cancellation, isolated bridge rehearsal, Python/shell checks, link/claim and bounded secret screening. [New-tool verification record](../../artifacts/hardening/verification/x/new-tool-verification.json). The replay-tool source scan reports no vulnerabilities. Govulncheck v1.10.0 and recorded advisory database metadata are scoped evidence, not an exhaustive vulnerability or external security assessment.

## J. Local release package and platform scope

Proposed version **0.8.0-experimental-rc.1**, runtime still development/unreleased. The locally generated package/source archive and exact checksums are listed in [release-manifest.json](../../artifacts/hardening/verification/x/release-manifest.json). Packaging requires two clean source reconstructions whose host native/workload hashes match both each other and the four-hour-qualified bytes. `SHA256SUMS`, BUILD_INFO, SBOM, VERIFICATION, known limitations, licenses, safe config and operator/reference docs accompany binaries; no keys or chain stores are packaged. [Reproduction instructions](RELEASE_ENGINEERING.md).

Linux amd64 is the verified runtime. Linux arm64 pure-Go cross-build **PASS**, ARM runtime **NOT_RUN**; no Raspberry Pi claim. Container image `sha256:2e7def018244abd7198536e9b5210bfefc7deea14bd9183174be23cd15a942c4` embeds native `a3e25d3e355921e0a9014e96bdf5772b62f0ff91b1ae9daf7a18449b9473007b`, exactly matching the previously scanned musl executable. It differs legitimately from the CGO host binary. Container workload/static executable has its own hash in the supply-chain manifest. Base content digests and installed apk packages are recorded; complete OCI reproducibility and OS CVE scanning are not claimed. No package/image was published.

## K. Proposed checkpoint

The exact proposed paths, hashes/sizes, exclusions, tracked diff statistics and bounded credential-screen findings are in [checkpoint-inventory.json](../../artifacts/hardening/verification/x/checkpoint-inventory.json); see [review/staging commands](CHECKPOINT.md). No staging or commit occurred. Proposed message: **Consolidate experimental native release and private deployment qualification**. Runtime wallets/keys, databases, caches, binaries/layers, separately archived raw histories and large duplicate evidence are excluded. An explicitly reviewed individual-path staging list includes compact successful/failed evidence and required previously ignored source. Commit and push need explicit owner authorization.

## L. Independent deployment preparation

Prepared topology: owner bootstrap, independent validator, independent mining-capable validator, optional extra validator/monitor. Separate keys/processes/stores, compatible network and independently validated history; no shared authoritative database. Default prepared devnet uses digest `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`, not the custom endurance digest. Examples fail on unresolved placeholders and default to loopback/no mining.

The native supervisor pins executable/profile/directory ownership, locks the store, checks ports/reserve, controls incidental config/env and verifies runtime NetworkDigest. Only reviewed P2P TCP exposure is contemplated; administrative/health/metrics/wallet/debug listeners stay private, optionally through operator-managed restricted tunneling. No remote administration service was added. Native, safe local Compose and uninstalled systemd templates are included. [Full onboarding/firewall/monitoring/recovery runbook](MULTI_HOST_RUNBOOK.md).

## M. Executed local deployment rehearsal

Internal bridge `adreno-x-bridge-40st3eap`: three distinct network namespaces, persistent volumes/peer identities and explicit DNS/TCP peers. Signed transaction propagation/confirmation, stopped/restarted node identity/state/catch-up, actual bridge disconnection and configured-peer retry, final matching tip/work/digest/monetary state all passed. All owned containers stopped with exit **0**; stores/network remain inspectable, no host ports published. [Actual result](../../artifacts/hardening/verification/adreno-x-bridge-40st3eap/result.json).

The complementary [native demo](DEMONSTRATION.md) passed with 241 steady seconds, 94/94 workloads canonical after drain, full final all-node equality and cleanup. The earlier 120s drain failure remains a failure; the separate passing run used the established 600s allowance. A first bridge-driver method error and operator TIME_WAIT preflight failure are retained with corrections. None is external multi-host evidence.

## N. Extended qualification and supervision

A frozen **86,400-second** profile is prepared with the qualified binaries, fixed seed 20261125, 2s attempts, **12,000 minimum steady confirmations**, zero unexplained absence, final drain/all-node equality, partitions/restarts/conflicts, independent replay and explicit cleanup. It is **NOT_RUN**, pending an owner-authorized execution window. Start/monitor/cancel commands and the **604,800-second** independently hosted plan are in [EXTENDED_QUALIFICATION.md](EXTENDED_QUALIFICATION.md). The seven-day proposal uses at least three hosts, daily evidence, scheduled outages/restarts/backups and a proposed 20,000 canonical-workload minimum to adopt before launch; it is not authorized or executed.

The prepared supervisor can use an explicitly named user systemd unit to survive an interactive coding session. No detached long-duration service was started. SIGTERM cancellation was actually tested: incomplete exit 143 with retained diagnostics and owned-process cleanup true. Power loss/SIGKILL cannot guarantee finalization. Genuine node/diagnostic/drain failures remain detectable; no criterion is retroactively lowered.

## O. Independent review preparation

[22-section technical whitepaper](../WHITEPAPER.md), [reviewer source/checklist/questions](REVIEW_SCOPE.md), normative specifications, vectors/reference, reproduction commands, defect history and [security policy](../../SECURITY.md) are prepared. The owner must approve/configure a monitored private disclosure channel; no address, guaranteed response deadline or bounty was invented. External review remains **NOT_RUN**. AI assistance is disclosed; human contributors/maintainers remain accountable.

## P. Public presentation and documentation cleanup

README and current developer/architecture/API/deployment/index docs now prioritize actual native scope/evidence. Current ledger, defects, capability freeze, threats, risks, gates, handoff and runbooks replace contradictory current-status claims. Historical engineering/research context remains clearly labeled. Preexisting broken local references were corrected or explicitly marked unavailable, without inventing missing implementations.

The [static website](../../site/README.md) is local-only, dependency-free and suitable for later reviewed Pages preparation. Browser checks covered desktop/mobile/narrow layouts, navigation/disclosure, accessible structure and no page errors. Historical metrics are clearly labeled, no live public-network statistics or token/investment content. No independent-provider design evaluator was available; local QA is not external review. No domain, DNS or hosting was configured.

## Q. Funding preparation

[Adrenochain Independent Network Validation Program](../research/INDEPENDENT_VALIDATION_FUNDING.md) describes scoped deliverables/risks, AI-assisted methodology, absent external review, illustrative **500 / 5,000 / 20,000 USD** planning envelopes split into infrastructure credits and cash ceilings, and proposed sponsorship text. These are not vendor quotations, audit-price promises or eligibility claims. No account/campaign, application, financial arrangement, contact, solicitation, equity or token offer was created.

## R. Qualification gates

[Complete normalized A–G, R1–R7, P1–P10, D1–D10 table](RELEASE_QUALIFICATION.md) and [machine-readable gates](../../artifacts/hardening/verification/x/qualification-gates.json).

- A–G: **PASS / PASS / PARTIAL / PASS / PASS / PASS / PARTIAL**, all PASS results scoped to the internally tested native/file/local boundary.
- R1–R7: **PASS / PASS / PARTIAL / PARTIAL / PASS / PARTIAL / NOT_RUN**. R4 still requires 24 hours; R6 is not a commit; R7 needs external evidence.
- P1–P10: **PARTIAL / PARTIAL / PARTIAL / PARTIAL / PASS / PARTIAL / PARTIAL / NOT_RUN / NOT_RUN / PARTIAL**.
- D1–D10: **PARTIAL / NOT_RUN / PASS / PASS / NOT_RUN / NOT_RUN / NOT_RUN / NOT_RUN / NOT_RUN / NOT_RUN**. D3/D4 are prepared/executed local deployment and independent initialization, never a substitute for D5/D6 actual independent hosts/operators.

## S. Remaining material defects and risks

[Current full register](DEFECT_REGISTER.md) classifies all M-series and later issues with targeted evidence. No new native implementation release blocker was established for this frozen experimental boundary. M9 clock policy, custom retarget/liveness tails, resource growth/longer qualification, public service/faucet durability, independent operation/review and launch governance remain public-testnet blockers. Power-loss/storage guarantees, permanent monetary policy and economic assurance remain production blockers. LevelDB operational capacity is unsupported. M7 hybrid, M8 EVM aliases and M15 document-inclusion/signature issues remain isolated research defects. Historical eligible two-hour absences retain insufficient causal evidence. [Remaining risks](REMAINING_RISKS.md).

## T. Owner decisions requiring explicit authorization

Review the exact candidate/package and checkpoint inventory. Decide whether to authorize the commit, separately any push/tag/publication, and an uninterrupted 24-hour execution window. Approve independent operator participation, future host/network/firewall exposure, seven-day acceptance profile, private disclosure channel and appropriately scoped external review. Domain/website publication and any funding application/solicitation or purchase remain separate choices. Permanent monetary/economic/governance/mainnet decisions remain unresolved; no allocation or production launch date was invented.

## U. Exact next commands

All commands start from the reviewed checkout. Inspect manifests before substituting local package/profile paths.

```bash
# Review only; no commit/push:
git status --short
git diff --check
python3 scripts/prepare-checkpoint.py
python3 -m json.tool artifacts/hardening/verification/x/checkpoint-screen.json

# Build/reproduce two clean local source trees and package; no publication:
python3 scripts/resource-guard.py python3 scripts/build-experimental.py --arm64

# Inspect the actual prepared package path/checksums:
python3 -m json.tool artifacts/hardening/verification/x/release-manifest.json
# Set RELEASE_DIR to its package_directory value, then:
(cd "$RELEASE_DIR" && sha256sum -c SHA256SUMS)

# Short loopback native demonstration:
bash scripts/demo-native.sh "$RELEASE_DIR/bin"

# Prepare another unique 24h profile without starting:
python3 scripts/extended-qualification.py prepare --bin-dir "$RELEASE_DIR/bin" --output /ABSOLUTE/NEW/qualification-24h
# ONLY after explicit execution-window authorization:
python3 scripts/extended-qualification.py start /ABSOLUTE/NEW/qualification-24h/profile.json --authorized-window --detach

# Independent operator: edit all placeholders in an owner-approved local config.
python3 scripts/private-node.py validate /ABSOLUTE/operator/node.json
python3 scripts/private-node.py init /ABSOLUTE/operator/node.json
# Start locally; any future external bind/firewall needs separate authorization:
python3 scripts/private-node.py run /ABSOLUTE/operator/node.json
python3 scripts/operator-evidence.py collect --control 127.0.0.1:18080 --node-id NODE_LABEL --binary "$RELEASE_DIR/bin/adrenochain" --output /ABSOLUTE/operator/new-evidence.json
python3 scripts/operator-evidence.py compare /ABSOLUTE/node-a.json /ABSOLUTE/node-b.json /ABSOLUTE/node-c.json
```

A new independent source reproduction needs only the reviewed source archive, its expected checksum, pinned Go/CGO/platform and build flags, plus dependency access; see [portable instructions](RELEASE_ENGINEERING.md). Neither original owner's home files, wallet nor peer private key is required. Optional exact staging/commit/push commands and their authorization boundaries are in [CHECKPOINT.md](CHECKPOINT.md); they were not executed here.

## V. Continuation handoff and preservation

Next engineering/operational milestone: owner review of the content-identified checkpoint/package, followed by an explicitly authorized uninterrupted 24-hour local run. Then independent operator build reproduction and actual separately authorized private host operation/recovery/endurance, followed by external review. Do not expand native capabilities to avoid these release requirements.

Preserve `ix-14400/` compact evidence/checksums, the separately hashed public raw archive, original successful/failed stores, new verification results and local source/package archives. They contain no packaged/public private keys; original operator stores/wallets remain private outside ordinary commits. Local preservation is not off-host archival: back up owner-controlled evidence before reclaiming disks. No unrelated files or Docker resources were pruned. No external network has launched.
