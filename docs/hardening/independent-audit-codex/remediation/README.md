# Endurance-safe remediation candidates

Five patches were prepared in isolated source copies. Each patch passed `git apply --check` against its original checkout. Modified Go files were formatted with `gofmt`, and modified Python files parsed with the standard-library AST parser. Go compilation, tests, nodes, harness runs, and operational verification remain **PREPARED_NOT_RUN**. The patches target separate identities and should be reviewed and verified independently.

| Patch | Baseline | Prepared changes |
| --- | --- | --- |
| [main.patch](main.patch) | Published main at `e852f5a149fc8a7ea02117cd635eef37454fbf12` | Configured genesis check, canonical marker handling, atomic wallet backing writes, and selected research fixes ported from the existing remediation candidate |
| [xiii.patch](xiii.patch) | Dirty XIII snapshot at `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` | Configured genesis and marker handling, frame-aware pagination, genesis locator fallback, decoder and peer metadata bounds, cursor-write hardening |
| [xiv.patch](xiv.patch) | Dirty XIV snapshot at `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` | Per-handle serialization of generation checks, commits, journal transitions and reads, with a competing-commit regression |
| [xxii-b.patch](xxii-b.patch) | Published candidate at `aabefb4d9b993a135f1635ba13d196045dd66bec` | Canonical marker handling, mining signature budget, pinned executable gate, and dirty Go source manifest for the XIII receiver harness |
| [remediation.patch](remediation.patch) | Dirty remediation snapshot at `e852f5a149fc8a7ea02117cd635eef37454fbf12` | Configured genesis and marker handling, unique wallet temp files, and explicit post-rename durability errors |

The canonical marker change treats success of rename as the boundary for visible state. If the directory sync fails, the candidate publishes the corresponding in-memory generation and blocks further block mutations until reopen. This path requires filesystem fault injection before adoption. The V2 miner takes a fee-ordered prefix within the verification budget to retain emitted parent order. Remaining byte-accounting differences and selection efficiency need separate verification.

## Finding disposition

| Finding | Disposition |
| --- | --- |
| N01 | Prepared on main, XIII and the remediation branch. XXII-B already has an exact configured-genesis check. Review compatibility with intentionally supplied local histories before adoption. |
| N02 | Prepared on the four affected native source snapshots. Verify extension, reorg and restart under injected post-rename faults. |
| N03 | Prepared on main. Wallet encryption and record encoding are preserved. Verify interrupted writes and restore with disposable wallets. |
| N04 | Open. Incremental validation and independently reconstructed state require a bounded transition architecture and scaling verification. |
| S01 | Prepared. Page selection conservatively reserves frame metadata and record overhead. Added a boundary regression. |
| S02 | Prepared. A full locator list retains genesis even when a distinct resume point occupies a slot. Added a regression. |
| S03 | Prepared for the reported allocation and lifetime-map paths. Decoder checks configured count and remaining bytes before allocation. Released stream keys are removed and the backoff cache is capped. |
| S04 | Partial. Unique temp files, file sync and surfaced write failures are prepared. Per-branch cursor ownership, directory durability and actual resume attribution remain open. |
| P01 | Prepared for one Store handle. Reads and mutations share a mutex. Consumers of before-write hooks must avoid re-entering the handle from a hook. Verify under concurrent commits and the race detector. |
| P02 | Open. Validator-owned transition binding and independently reconstructed reopen state belong to the XIV integration design. |
| P03 | Open. Journal layout and recovery work need a coordinated schema and complexity change. |
| V01 | Open. Coinbase authorization forms and data-output caps are protocol decisions. |
| V02 | Open. Admission order and unconfirmed dependency behavior need explicit policy and relay/reorg verification. |
| V03 | Prepared for signature-budget accounting. Verification is still required for template assembly, final size and miner progress. |
| V04 | Open. Chain identity and miner payout must be specified separately, with compatibility and activation decisions. |
| Q01 | Partial. Non-smoke V2 qualification profiles now require the pinned historical candidate binary. Validated receipt instrumentation needs a separately fingerprinted executable and coordinated harness update. A patched node must receive a new pin after it is built and identified. |
| Q02 | Open. Requires independent ML-DSA verification and separately observed admission, block validation and replay checks. |
| Q03 | Partial. The receiver harness now emits the exact tracked and untracked Go source manifest and checks it before and after building. Negotiation and the actual post-restart validated anchor still need to be observed. |
| R01–R04 | Prepared on main by reusing the existing branch's changed research source and related regressions. These patches fail closed or correct reserve direction. They do not qualify the research components. |
| M01 | Prepared. Wallet replacement uses a unique same-directory file, and errors after rename report indeterminate durability. |

The original checkouts, service, binaries, stores, and qualification queue were left untouched. No patch is staged, committed, or merged. Preserve the per-candidate baselines in [the audit coverage record](../COVERAGE.md) when creating a full verification checkout.
