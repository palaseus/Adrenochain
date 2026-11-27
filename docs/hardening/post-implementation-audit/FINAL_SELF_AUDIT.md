# Post-implementation audit

Date 2026-11-27. Path A. Consolidation `NOT_READY`. Production `NOT_ESTABLISHED`.

This audit treated the earlier ledgers as claims to check. The height-9999 generator was not stopped. No commit, push, release, license change, consensus activation, or storage migration was made.

## What the preceding work actually did

The post-endurance queue qualified Native V2 profiles `standard-4`, `adversarial-2`, and `witness` on binary `96d8b1fb…`. Earlier FAIL directories were kept. An independent Python checker replays those histories and rejects the corruption cases in `evidence/v2ref/corrupt/RESULT.json`. ML-DSA evidence is `evidence/mldsa/RESULT.json`, token `MLDSA_NATIVE_VERIFY_OK`, not formal certification.

Continuation XXIII stayed on Path A. No `adreno-xxiii` tree exists. Schema 2 is specified and not implemented. The V2 mempool policy was not linked into the sealed pool. The autonomous session added `opt/v2ref/props.py` and recorded three inspection notes. It did not patch the publication-health gap.

The original 24-hour endurance result remains FAIL.

## What this audit checked

Live state at 2026-11-27T07:24:26-06:00: generator PIDs 3665564 and 3666167, no `result.json`, sealed binary and the then fingerprint `b0fc4128…` unchanged. A later sample at 07:33:48 still had no result and about 8214 files. At 2026-11-27T07:51:10-06:00 the same PIDs were alive, 8724 files, still no `result.json`. Source fingerprint at that recount was `95f40ad2…`. Binary `96d8b1fb…` was unchanged.

The published repository is dirty only in ways this audit did not create: `docs/hardening/HANDOFF.md` has a two-line appendix, and untracked `docs/hardening/audit/` plus `docs/hardening/independent-audit-codex/` are an older static audit. They were not overwritten. `candidates/xxii-b` was already dirty. This audit added the health correction on top of that dirt.

Consensus, authorization, coinbase accounting, miner sizing on the Native V2 path, mempool admission, legacy work sync, and the publication fence were read from the current source. Hashes of the qualified binary, the checker, the ML-DSA verifier, and the live XIII executable match the previous record.

## What held

Configured genesis is the only proof-of-work exemption, and only after the stored header matches `expectedGenesisBlock`. `AddBlock` rejects height 0. `authorizePQ` requires every descriptor key. Equal work does not replace the incumbent tip. Native V2 template accounting uses the same `GetBlockSize` and verification budget as validation, and coinbase value is fixed-width. The independent checker rejects a damaged classical hybrid half even when an ML-DSA case was queued. Public ZK verification returns `ErrPlaceholder`. The rollup mock verifier returns false. `cmd/gochain` does not import those packages.

## What did not hold

Nested health reported `live` and `startup_replay_verified` while `PublicationError` was set. That is AUDIT-01. Recovery could also leave the mempool above its cap, and the next admission wrapped the free-space subtraction. That is AUDIT-13. Both are corrected in source fingerprint `95f40ad2…` and are not in binary `96d8b1fb…`.

The sealed mempool still evicts without an exact fee comparison and still orders by the declared fee. Those are open. They are not the qualified policy binary. The cap itself is restored after this audit's source change.

The V1 miner path still measures a different size from `GetBlockSize` and does not reserve the coinbase. A reviewer and the two size formulas agree that a full 1,000,000-byte mempool selection of 225-byte transactions overshoots the 1,048,576-byte chain cap. That scenario was not executed. The Native V2 path uses `GetBlockSize`.

Recovery can admit a Native V2 parent and child, then order the child first because the pool index is the envelope hash. `coinbaseFor` then fails and the miner returns nil. That path was not executed.

`corrupt.outcome` treats `pending-mldsa` as success and does not run `verify65`. The published hybrid case does run `verify65`. The replay keeps only the last index-0 coinbase in its cap. Preserved profiles have one coinbase.

No unauthorized issuance path was established in the functions that were read. That sentence is limited to `AUDIT_COVERAGE.json`.

## Correction review

The health change does not alter consensus, transaction identity, fees, or fork choice. It calls `PublicationError`, which already takes `mutationMu`. It does not admit blocks. The regression fails if the new branch is removed: the preserved log shows expected `degraded` and actual `live`. The defective edit was restored before the second passing run.

The change does invalidate one attribution. Binary `96d8b1fb…` must not be described as containing the new health strings. Monetary passes of that binary remain passes of that binary.

## Requalification

Only the focused health test was run, including the mutation. Race, fuzz, miner, mempool, chain, replay, XIII receiver, and dependency scans were not run. The generator is why.

## Readiness

See `FINAL_READINESS.json`. Short form: A PARTIAL, B IN_PROGRESS, C PARTIAL, D PASS for the previously recorded fail-closed boundary and the entry points reread here, E PARTIAL, F NOT_RUN, G PARTIAL, H NOT_RUN. The system is not ready for another long endurance run and not ready for a public experimental testnet.
