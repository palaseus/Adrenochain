# Current development handoff

## Sparse fee-staging consolidation (CSE) — integration candidate
- Optimization: `pkg/chain/economy.go` `blockFees` builds a sparse `AdmissionView` of touched
  inputs/outputs instead of `state.Clone()` (full-state copy). CalculateFee + checked AddUint64 +
  ordered ApplyBlock + contextual authorization unchanged; no consensus/monetary/signing change.
- Integration evidence preserved outside the primary worktree under `adreno-cse-independent-review/evidence/`.
- Reproducible native executable (built twice identically):
  `5ad1d690b33e879577922a589004c48ebd8acadd86a9745fbe40d78315654188`
  (`go build -mod=readonly -trimpath -buildvcs=false ./cmd/gochain`, Go 1.26.11, CGO_ENABLED=0).
  Does NOT match old repo binary `5803c108…` or baseline `fd3dbb4b…`; no qualification inherited.
- Verification in this review (focused tests vs patched baseline 01cc0858):
  git apply --check exit 0; git apply exit 0; git apply --stat: 6 files, 1436 insertions,
  3 deletions; go vet ./pkg/chain ./pkg/utxo ./pkg/consensus exit 0; go mod verify exit 0;
  go test ./pkg/chain ./pkg/utxo ./pkg/consensus exit 0; go test -race ./pkg/chain
  ./pkg/utxo ./pkg/consensus exit 0; TestBlockFeesDifferentialParity 51/51 exit 0;
  native build exit 0; executable SHA-256 5ad1d690… (reproducible).
- Earlier full-suite results (prior sessions, retained for reference, not re-executed):
  go test ./... exit 0; go test ./tests/dist exit 0.
- Benchmarks (paired original vs AdmissionView, single host, not end-to-end): AddBlock at 100K UTXOs
  29.34% lower median (372.496 ms vs 527.155 ms); ~4,183x isolated `blockFees` component speedup
  (31,236 ns vs 130,670,336 ns); ~29.18 MB fewer allocated bytes/block at 100K. Full canonical-state
  equivalence (tip, digest, work, cardinality, outstanding) verified at 1K/10K/100K.
- Disposition: APPROVED WITH SPECIFIC REQUIRED CORRECTIONS (pending owner review). Patch at
  `adreno-cse-independent-review/evidence/integration.patch`. Proposed commit message and full
  results in `adreno-cse-independent-review/SUMMARY.md`.

## Repository Integrity Remediation I

- **Published review branch** `repository-integrity-remediation-i` HEAD `3b0f38f4e7830559f1b80f471de5a08e44721df3`, Git tree `553e1dfa055ec3f07bf1e056a6b06c3ec541f3d1`, **4 scoped commits** `6f8e92d` (docs+dispositions), `820e45f` (optional API + runtime protocol + validation clarity), `8acf03b` (research fail-closed + tests), `3b0f38f` (artifact-hygiene proposal), on base `e6d0d3b0345658803477410e39bf1d42fc813cbb`. **Main integration is a separate history-preserving fast-forward adding only this entry + `REMEDIATION_DISPOSITION_I` reconciliation; no feature work.** Disposition `docs/hardening/REMEDIATION_DISPOSITION_I.md`.
- **Newest development executable** (not the qualified RC II candidate) `fd3dbb4b4d3d9d5fe2d7b73d28ec57d29eb44456c2d028dbda790af206639abd`, `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=go1.26.11 go build -mod=readonly -trimpath -buildvcs=false ./cmd/gochain`, Go 1.26.11 Linux amd64, rebuilt byte-for-byte from committed source on a fresh checkout. **RC II remains separately qualified `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9` @ `6b366a9…`; RC I `ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64` @ `207b9d9…`; no historical qualification transferred to `fd3dbb4b…`.** Baseline pre-remediation dev `79960181ff7fdbc3e7a48a27e192d72a6d97f01ddf90721c75ec98a1712ac743`.
- **Qualification (scope):** `go test -p4 ./... -count=1 -timeout 8m` PASS; `go vet ./...`; `go mod verify`; `tests/dist` on fresh full clone no-GOFLAGS PASS ~163s; `go test -race` affected pkgs; `adreno_ref.py` 36 + `test_v2hist`5 + `test-verify`10 + `test-operator`3; `python3 scripts/verify-rc1-evidence.py --candidate rc1 …` PASS; `--candidate rc2 …` PASS (pinned `mldsa-native`); no new endurance. **CI status see repository Actions.** Passing tests ≠ production security.
- **No consensus/monetary/genesis/tx-encoding/signature/network-identity change; no tracked binary removed; no historical evidence deleted.** 
- **3 partial remediation items:** `AUD-PQC-SIM` (operational `pkg/crypto/pqc` fails closed; `Verify` is `bool`; test-only `legacy*`; unwired; native PQ=`pkg/pqauth`), `AUD-MEV-XOR` (`NewPrivateTx`→`NewXORDemoPrivateTx`; not confidentiality; `PrivateTx/PrivateMempool` names; not wired), `AUD-CONFIG-DEFI` (`defi.*` `UNSUPPORTED:unread` not removed). Owner-only NOT APPLIED unchanged. **Limitations:** research unwired; Native V2 experimental; coinbase maturity unresolved; no external audit; no independent multihost; no endurance; no production readiness; `Consensus.ValidateBlock` structural≠acceptance; optional API loopback+503+rate-limit+no-auth+`api.enabled` off. `docs/hardening/REMAINING_RISKS.md`.

## Incremental sync discrepancy review

- Reviewed resume hints, locator sampling and page snapshots on base `cafc76a217630a515e9cf96764b2efbf586a35a6` with no qualification run active. Four baseline regressions failed for stale canonical cursors, known side-branch prefixes, locator bounds and anchor changes during page selection.
- The receiver now offers canonical locators from highest to lowest and can reconstruct a missing or outdated cursor from a validated side-branch prefix. A replay of already known blocks cannot overwrite a cursor another pull updated in the meantime. The server tries the remaining offered locators when a reorganization invalidates its selected anchor before the span is read. Sampling stays within the locator limit and includes genesis across the `uint64` height range. Wire framing, consensus rules and local cumulative-work selection retain their existing definitions.
- Focused sync tests, race checks for sync, chain and the node CLI, vet, historical RC II compact verification and a fresh three-process Native V2 loopback smoke **PASS**. The development executable built with Go 1.26.11, Linux amd64 and `CGO_ENABLED=0` has SHA-256 `79960181ff7fdbc3e7a48a27e192d72a6d97f01ddf90721c75ec98a1712ac743`. The smoke reached height 5.
- Evidence is in `/tmp/adreno-sync-review.hy3jaW`. Repeat the package checks with `go test -race ./pkg/sync ./pkg/chain ./cmd/gochain -count=1`. The node persists one branch hint. Catch-up across several unrelated side branches, long-history qualification on this executable, endurance and independent multihost execution were **NOT RUN**.

## Native startup and diagnostics discrepancy review

- Reviewed canonical startup and reopen, diagnostic snapshots, legacy work-sync status and historical release identity on local base `8404d9135ce51f3a408c1ae8bda8b82e5f109528`. No qualification run was active at initialization. The earlier operator-evidence work was already present in the working tree.
- Genesis initialization now retries the missing marker when the sole stored block independently validates as the exact configured genesis. Wrong configurations, invalid bodies and inventories with additional blocks still fail closed. A real storage quota reproduced the original failure in devnet and Native V2. The new binary recovered both through its CLI and reproduced pristine diagnostics without rewriting either genesis file.
- Diagnostics return copied cumulative work and get difficulty from the same locked tip as the digest. The diagnostic encoding and consensus rules retain their existing definitions. Legacy work-sync status uses the existing lightweight `SyncView` instead of walking coinbases and copying and hashing the UTXO set.
- The compact RC II gate now hashes the inventory at the pinned published Git commit and checks its tree, allowing historical verification from a newer checkout. Both RC I and RC II gates **PASS** with their published executables. The RC II gate rejected the new executable with `candidate binary mismatch`. Sealed evidence was byte-identical to HEAD.
- New development executable SHA-256 `2aece9d3be3d6a2e3831613146480400a6f44f06edb85b320db01a9be408ba52`, Go 1.26.11 on Linux amd64, `CGO_ENABLED=0`, `-mod=readonly -trimpath -buildvcs=false`. CLI quota recovery, focused race checks, repository vet and three-process Native V2 loopback smoke **PASS**. Independent replay and the C verifier checked two ML-DSA inputs and ten signature cases on the new smoke export. The smoke reached height 5.
- `go test -p 4 ./... -count=1 -timeout 8m` **PASS** in 236.25 seconds. The distributed package retained ten passing experiments and 21 node logs in `distributed/native-dist-1001038958/`. Its test-built child SHA-256 was `e1be2fe1d984e2a8a5bce66a0f05cdcd116e17fcce09d314ffaabfd506239d3d`.
- Review logs, identity manifests and verification JSON are in `/tmp/adreno-native-review.9djql6`. Repeat the focused regressions with `go test ./pkg/chain -run 'TestGenesisInitialization|TestDiagnosticViewOwnsWork' -count=1`. Hosted CI, new endurance campaigns, independent multihost operation and external audit were **NOT RUN**. The new executable requires its own release qualification.

## Operator evidence discrepancy review

- Reviewed compact and standalone Native V2 verification on local baseline `8404d9135ce51f3a408c1ae8bda8b82e5f109528`. No qualification run was active. Three baseline regressions exposed diagnostics with an incorrect total coinbase payout and agreeing operator summaries with an incorrect payout or tip difficulty. The baseline ran through these contradictions to the missing-executable gate.
- `tools/protocolref/v2hist.py` now validates the diagnostic summary against the replayed chain and identifies mismatched fields. `scripts/verify-rc1-evidence.py` checks each operator's payout against the replay-verified diagnostic and difficulty against the verified tip header. Sealed compact diagnostics omit difficulty, while live diagnostics include it. Sealed evidence and native Go sources retain their published identities.
- **PASS** after correction for `python3 tools/protocolref/test_v2hist.py`, `python3 scripts/test-verify-rc1-evidence.py` and `python3 scripts/test-operator-evidence.py` (18 tests total). Both compact release gates **PASS** with the pinned C source archive, Python 3.12.3 and GCC 13.3.0 on Linux amd64. RC I rebuilt from `207b9d92260ba77eb228539a83e70e5a9c22fe21` with Go 1.26.11 and matched its published SHA-256. The initial RC I gate reported **FAIL** for a cached binary with the wrong identity and passed with the verified rebuild. RC II used the exact executable from the prior review.
- Commands and scope are in the [protocol reference](PROTOCOL_REFERENCE.md#native-v2-historical-replay) and the [RC II verifier](release-candidate-ii/VERIFIER.md). Local logs and gate JSON are in `/tmp/adreno-evidence-review.HUr2OU`. Hosted CI and fresh node experiments were **NOT RUN** during this pass.

## Repository review and corrections

- Reviewed the native entry point, consensus and restart paths, independent replay, release reproducibility, and the developer test workflow on local HEAD `8c4e23a82664ff36f508b63967ac6e40c1ecd948`. Existing documentation and image changes were present at initialization. The historical endurance service was failed and no qualification run was active.
- `tools/protocolref/v2hist.py` now checks the default Native V2 network digest, deterministic header rules, retarget boundaries, and additional transaction and monetary rules. It sums outstanding value once at the final tip. The original replay returned **FAIL** on a synthetic history at height 2,016. The updated replay and arithmetic tests **PASS**. The fixture reaches height 2,017 and has only coinbase transactions.
- `tests/dist/distributed_test.go` now writes to a temporary directory by default. `ADRENOCHAIN_DIST_EVIDENCE` and `scripts/verify-release.sh` retain each run in a fresh directory with the node executable digest. The baseline test overwrote the tracked report and wrote ignored node logs under `artifacts/hardening/distributed/`. The tracked report was restored and the generated baseline output was copied into the review evidence directory. The previous contents of any ignored logs overwritten by the baseline run could not be verified.
- The developer guide now uses the RC II build flags and links the pinned reproduction procedure. CI runs the Python replay and compact evidence regressions. The verification issue template accepts candidate-neutral reports.
- **PASS** for `go test -p 4 ./... -count=1 -timeout 8m` on the baseline, repository vet, module integrity, the focused native race suite, four replay tests, eight evidence-script tests, and the RC II compact gate using the freshly rebuilt executable and pinned C source archive. Go 1.26.11 on Linux amd64 reproduced RC II SHA-256 `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`. The compact gate checked two ML-DSA inputs and ten signature cases.
- **PASS** after the test harness change in both default and retained-output modes. The retained full package run exited 0 after 169.46 seconds and produced ten passing experiments and 21 verified log paths in `distributed/native-dist-3720979123/results.json`. The test's loopback child executable had SHA-256 `bbd0293630052226b5b83972aa580795c72da7f8bba88ca29cb2cd01b7c5947f`. Both runs left the restored tracked report byte-identical to HEAD.
- Local evidence is in `/tmp/adreno-repo-review.zpKfVg`. Re-run `python3 tools/protocolref/test_v2hist.py`, `python3 scripts/test-verify-rc1-evidence.py` and `ADRENOCHAIN_DIST_EVIDENCE=/absolute/evidence/path go test ./tests/dist -count=1 -timeout 8m` to repeat the review gates. Hosted CI, full race coverage, independent multihost operation, endurance and external audit were **NOT RUN** in this review.

## RC II experimental development baseline

- Use the [RC II candidate record](release-candidate-ii/README.md), [public verifier](release-candidate-ii/VERIFIER.md) and [integration inventory](release-candidate-ii/INTEGRATION.md). The published RC II candidate is `6b366a9f7ca9ea1438dcd199a9c56f040392d854`, tree `dfc3a5fa33880fe49232a7873569bb7f4e0489d8`. The baseline closeout preserves the candidate history and executable. Native SHA-256 `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9` matched the qualified Focused Correctness I binary.
- Focused regression, race, module integrity, vet, fresh three-process smoke and both public evidence selections passed. The retained 1,000-block qualification is associated by binary and fixture identities. The public C source build verified all 1,998 retained ML-DSA inputs and negative cases. Exact historical verifier bytes reproduced privately using the retained wrapper.
- GitHub private vulnerability reporting now reports enabled. Owner triage confirmation, external invitations and independently administered lab deployment remain pending. Both extended campaigns are deferred.

## Portfolio credibility and researcher onboarding

- Local base was `8c4e23a82664ff36f508b63967ac6e40c1ecd948`. Remote main was `e92e88eea56ade00f29a36195a138fd67cd42da4`, two commits ahead with two image changes. Published RC II source and executable identities are unchanged.
- Added the [researcher guide](../research/ADRENOCHAIN_RESEARCHER_GUIDE.md), README/index links, and the [public portfolio review](../research/portfolio-review/README.md). The review covers 21 projects, one access-blocked fork and the profile. The [proposed edits](../research/portfolio-review/PROPOSED_README_EDITS.md) include three checked README patches for other repositories.
- RC II compact verifier **PASS** using the existing qualified executable and a fresh pinned C build. Freehold migration-file check **PASS**. Commands, identities and outcomes are in the [run record](../research/portfolio-review/evidence/RUNS.md). Native rebuild, fresh distributed campaigns and Freehold database tests were **NOT RUN**. The historical endurance unit was failed and no qualification run was observed active.
- GitHub owner metadata was public, while signed-out requests to the sampled repositories returned 404. Next, verify from a reviewer-equivalent session before relying on public clone and evidence links. Owner review is required for any publishing or access changes. No remote changes were made.

## RC I independent verification

- Follow the [current release record](release-candidate-i/INTEGRATION.md), [implementation review](release-candidate-i/REVIEW.md), [operator package](release-candidate-i/OPERATOR.md) and [evidence verifier](release-candidate-i/EVIDENCE.md).
- Live `main` and `release-candidate-i` verified at `207b9d92260ba77eb228539a83e70e5a9c22fe21`, tree `0995ac3712a447d6c56bd879aca82b10f1d2b426`. Fresh remote checkout and Go 1.26.11 build reproduced SHA-256 `ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64`.
- The four review changes are scoped to the isolated `rc1-independent-verification` branch. The primary local main was clean at `b751e89`. The proposed changes cover documentation, evidence tooling, test-only Go code and curated evidence.
- Targeted unit, race, vet, fuzz and retry of the distributed suite passed. The first distributed invocation timed out. Classical two-process and mixed three-process loopback, strict comparisons and independent replay with the pinned C verifier passed. Review tests and commands are in the linked records.
- No qualification experiment was active at initialization. The historical 24-hour service was failed. RC I four-hour and 24-hour campaigns are NOT RUN and deferred.
- Independent deployment is BLOCKED on three approved independently administered machines, operator confirmations and restricted topology. At the RC I review, GitHub private vulnerability reporting was disabled.
- Next owner decisions are listed under proposed integration and operator checklist. Reproduce the exact binary and run `python3 scripts/test-operator-evidence.py` and `python3 scripts/test-verify-rc1-evidence.py` before reviewing the committed inventory.

## Historical navigation

The [Consolidation III handoff](consolidation-iii/HANDOFF.md) identifies the integrated experimental baseline and its verified build. The previous continuation entries below are retained for historical navigation. Their workspace, experiment status and qualification instructions apply to their original checkpoints.

# Current continuation handoff

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

Continuation XVIII is the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xviii` at parent `158e74b428de100c89c3694cef0e92acf32e901f`. Read that tree's `docs/hardening/CONTINUATION_XVIII.md`. It preserves XIII–XVII and adds an isolated Native V2 codec. The codec is not in this tree and is not activated. Do not merge XVIII into this branch.

Continuation XVII is the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xvii` at parent `158e74b428de100c89c3694cef0e92acf32e901f`. Read that tree's `docs/hardening/CONTINUATION_XVII.md`. One Groth16 commitment-opening statement has component verification only. LEVEL 1 is withheld. Native proof verification is BLOCKED. The candidate is not in this tree, is not wired into `cmd/gochain`, and is not an anonymous or confidential transfer. Do not merge XVII with XV or XVI.

Continuation XVI is the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xvi` at parent `158e74b428de100c89c3694cef0e92acf32e901f`. Read that tree's `docs/hardening/CONTINUATION_XVI.md`. ML-DSA-65 and the experimental `pqauth-1` box are LEVEL 1. Native authorization is BLOCKED. Level 2 is not claimed. The candidate is not in this tree and is not wired into `cmd/gochain`. Adrenochain is not quantum-proof. Do not merge XVI with XV.

Continuation XV is in this tree. Read `docs/hardening/CONTINUATION_XV.md`. Document commitments are LEVEL 1. `doccommit anchor` returns `ANCHOR_BLOCKED`. LEVEL 2 is not claimed. The candidate is not wired into `cmd/gochain`.

Continuation XIV remains the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xiv` at `9ee1cac`. Experimental package `pkg/storage/txledger` is not qualified and is not selected by the supported node. Do not merge it with XV or XVI.

Continuation XIII's native sync candidate is the detached, uncommitted worktree `/tmp/adreno-xiii` at `9ee1cac`. Do not merge it with XIV, XV, or XVI.

The checkpoint remains `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea`. Frozen native SHA-256 remains `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`. `AGENTS.md` is a local constitution file and is not part of the published tree.

`adreno-24h-e70825d326bf.service` was still active when XVI was recorded. Evidence is `/tmp/adreno-tx-endurance.sM9lKh`. Do not stop it, edit its harness, or migrate its stores. Seven-day qualification stays blocked until a candidate shows native sync above height 10,000. Public CI is billing-blocked.

```bash
systemctl --user status adreno-24h-e70825d326bf.service --no-pager
bash /tmp/adreno-xiii/scripts/qualify-long-sync.sh
bash "/media/genius/INTERNAL SSD/adreno-xiv/scripts/qualify-txledger.sh"
bash "/media/genius/INTERNAL SSD/adreno-xv/scripts/qualify-doccommit.sh"
bash "/media/genius/INTERNAL SSD/adreno-xvi/scripts/qualify-pqauth.sh"
bash "/media/genius/INTERNAL SSD/adreno-xviii/scripts/qualify-txv2.sh" light
bash "/media/genius/INTERNAL SSD/adreno-xvii/scripts/qualify-zkopen.sh" light
```

The XIII command and the default XIV command print `PREPARED_NOT_RUN` and exit 2. The XV default runs the lightweight document-commitment tests and does not open the endurance store. XV `distributed` prints `PREPARED_NOT_RUN` and exits 2 while the endurance service is active. The XVI default runs in the XVI worktree only. XVI `distributed` prints `PREPARED_NOT_RUN` and exits 2 while the endurance service is active. XVII `light` runs in the XVII worktree only and does not open the endurance store. XVII `distributed` prints `PREPARED_NOT_RUN` and exits 2 while the endurance service is active. The XVII Python check does not verify a Groth16 proof. XVIII `light` runs in the XVIII worktree only. XVIII `distributed` prints `PREPARED_NOT_RUN` and exits 2. The XVIII Python check does not verify ML-DSA or Groth16.

Continuation XIX is the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xix` at parent `158e74b428de100c89c3694cef0e92acf32e901f`. Read that tree's `docs/hardening/CONTINUATION_XIX.md`. Isolated Native V2 authorization is a component. Native V2 is BLOCKED. The candidate is not in this tree and is not wired into `cmd/gochain`. Adrenochain is not quantum-resistant. Do not merge XIX into this branch.

```bash
bash "/media/genius/INTERNAL SSD/adreno-xix/scripts/qualify-txauth.sh" light
bash "/media/genius/INTERNAL SSD/adreno-xix/scripts/qualify-sync-xiii.sh" smoke
bash "/media/genius/INTERNAL SSD/adreno-xix/scripts/qualify-ledger-xiv.sh" smoke
```

`qualify-txauth.sh light` runs in the XIX worktree only. `distributed` prints `PREPARED_NOT_RUN` and exits 2. The XIX Python check does not verify an ML-DSA signature. XIII and XIV smoke commands are bounded. Their long histories exit 2 while the endurance service is active.

Continuation XX is the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xx` at parent `158e74b428de100c89c3694cef0e92acf32e901f`. Read that tree's `docs/hardening/CONTINUATION_XX.md` and `docs/hardening/NATIVE_V2_SPEC.md`. The specification is not frozen. Local `AddBlock` tests in that worktree accept experimental `native-v2` blocks. The candidate is not in this tree, is not wired into `cmd/gochain`, and is not an upgrade of the frozen network. Adrenochain is not quantum-resistant. Do not merge XX into this branch.

```bash
bash "/media/genius/INTERNAL SSD/adreno-xx/scripts/qualify-native-v2.sh" light
bash "/media/genius/INTERNAL SSD/adreno-xx/scripts/qualify-sync-xiii.sh" smoke
```

`qualify-native-v2.sh light` runs in the XX worktree only. `distributed` prints `NOT_IMPLEMENTED` and exits 2. The Python reference still prints `NATIVE_V2_NOT_ACTIVATED` and does not verify ML-DSA. XIII smoke is bounded and does not generate histories at 9999 blocks or above.

Continuation XXI is the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xxi` at parent `158e74b428de100c89c3694cef0e92acf32e901f`. Read that tree's `docs/hardening/CONTINUATION_XXI.md`. One loopback native-v2 process accepted an anchor, an ML-DSA spend, and a hybrid spend, restarted, and matched an encoding replay. The specification is not frozen. The candidate is not in this tree. It is not an upgrade of the frozen network. Adrenochain is not quantum-resistant. Do not merge XXI into this branch.

```bash
bash "/media/genius/INTERNAL SSD/adreno-xxi/scripts/distributed-native-v2-xxi.sh"
```

That command prints `PREPARED_NOT_RUN` and exits 2. The XXI Python replay does not verify ML-DSA. The smoke command also needs the XXI binary and a fresh directory under `/tmp`.

Continuation XXII is the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xxii` at parent `158e74b428de100c89c3694cef0e92acf32e901f`. Read that tree's `docs/hardening/CONTINUATION_XXII.md`. A three-process loopback smoke relayed and mined an anchor, an ML-DSA spend, and a hybrid spend, then restarted and matched an encoding replay. The specification is not frozen. Independent ML-DSA verification is unavailable. The candidate is not in this tree. Do not merge XXII into this branch.

```bash
bash "/media/genius/INTERNAL SSD/adreno-xxii/scripts/distributed-native-v2.sh" standard /tmp/adreno-xxi-bin/adrenochain /tmp/adreno-xxii-not-run
```

`standard` prints `PREPARED_NOT_RUN` and exits 2 while endurance is active. The `smoke` profile is the run that printed `SMOKE_OK`.

Continuation XXII-B is `/media/genius/INTERNAL SSD/adreno-xxii-b`. Read that tree's `docs/hardening/CONTINUATION_XXIIB.md`. The endurance service still had no exit timestamp, so comprehensive qualification was not started. Executable `91be2e1fa04b4e6be674f681fd0fa33fbc6d082ca64716c2159b9c668c2337e5` checks configured genesis identity. Smoke-2 stays on `b2161d55…`. `standard`, `adversarial`, and `witness` exit 3 while endurance is active. Gates A, B, and C are NOT_READY. Do not begin XXIII.

XXII-B preparatory closeout is in that tree's `docs/hardening/POST_ENDURANCE_QUEUE.md`. The closeout tool refuses the live store. The receiver harness, schema 2 interface, and ML-DSA pin are prepared and were not executed as qualification. The service still had an empty exit timestamp when that handoff was written.

A static integrity audit is in `docs/hardening/audit/`. It did not compile, run tests, open the endurance store, or change consensus. The 24-hour unit was still active, with an empty exit timestamp, when that audit was written. No P0 was established on the native `AddBlock` path. Research packages contain simulated cryptography. `NewZKRollup` no longer installs a proof verifier that returns true; the mock verifier already failed closed and now `NewZKRollup` installs an explicit unsupported verifier/state-manager/batch-processor (`Mock*` types remain for explicit injection only) — see remediation record `docs/hardening/REMEDIATION_DISPOSITION_I.md`. Those packages are not selected by `cmd/gochain`. Do not begin XXIII. The post-endurance queue is unchanged.
