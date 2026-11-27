# Evidence integrity

Date 2026-11-27. This review did not rewrite historical results. Append-only notes are in this directory.

## Preserved failures

The original 24-hour Native V1 endurance result remains FAIL. This audit did not open the live store `/tmp/adreno-tx-endurance.sM9lKh` and did not change the acceptance floors. The archive identity carried forward is SHA-256 `a38fee41915e43dd3e51d1340789064d2a120fefe2784978b0a01e2f782c1d85`, with 560 unexplained capacity absences. That failure was not reclassified because a later forensic cause was found.

Native V2 FAIL directories `evidence/v2/standard`, `evidence/v2/standard-2`, and `evidence/v2/adversarial` were not rewritten. `standard-3` remains a pass of the earlier binary `f88f04bc…`, not of `96d8b1fb…`.

`adversarial-2/ghost.tx.json` remains INCOMPLETE. Its previous output was not invented.

## Fingerprints checked this audit

| Artifact | SHA-256 | Matches the prior record |
| --- | --- | --- |
| `evidence/v2/gochain` | `96d8b1fb0fdea72054cec02efd13c8208dcf03e5d78ddee2b4612f47d3a6a9a7` | yes, not rebuilt |
| `evidence/v2ref/RESULT.json` | `95bdbce357731474448e212053fe06e17df3140de917390dd4c8fb16e92985f7` | yes |
| `evidence/mldsa/RESULT.json` | `3ee0a3e377497fa611aa85fba7bb7dcbb43657caeac72e94689ce5dbe16647ee` | yes |
| `opt/v2ref/check.py` | `d0535548340ae50d51710d6e220be37d664f40065b35d98e0c34f0584b785205` | yes |
| `opt/v2ref/corrupt.py` | `07f54a464c983e06cdcf3c2947500ed922ca6f8d7235302239d858afb565b407` | yes |
| `opt/v2ref/props.py` | `dd5a992e5679d139bc810f5162d864346d9829875b1a8e29c296e7ad7860d244` | yes |
| `opt/mldsa-verify/verify65` | `74b9208f67d7fa0a7ed5b176750c08152d3edcb350adf5d901989fa460accd29` | yes |
| `evidence/xiii/h9999/syncqualify` | `6b1b0d496bd1843122e01033f19c0dc42fe6fa7797bcc22d896303935eabca88` | yes, still the live process |
| `tools/qualify/xiii_receiver.py` | `ef840465fdc350908b935b4b24a294d93eb269bf4078338662b8a0e1342707c4` | yes |

`evidence/v2ref/corrupt/RESULT.json` hashes to `fa541df7819fde5fca613af640849793edecb4a91b99a6506000c19e96d2aefb`. Token `INDEPENDENT_CORRUPTION_REJECTED`, failures empty. This audit did not regenerate it.

`evidence/v2ref/props/RESULT.json` hashes to `0df9739d7b1da63e7a183a275fdd6366faa684c76b54251c8cc8ffba62276f2b`. Token `PROPERTY_CHECKS_OK`. The file itself says `signatures_checked: false` and `imports_node_codec: false`. That token is a property check of the Python checker, not a node qualification.

## Source and binary split

Before this audit the sealed dirty tree fingerprinted as `git diff HEAD | sha256sum` = `b0fc412848986252e936affc8771568de4851eec9267fa0471d8f120f628e364` at HEAD `aabefb4d9b993a135f1635ba13d196045dd66bec`.

This audit's health report and mempool cap moved that fingerprint to `95f40ad2e1c137a82d5adff152ff711ec4031cbe314918e42416ba4bd9b47449`. Binary `96d8b1fb…` and worktree binary `5803c108…` were not replaced. Passes of `96d8b1fb…` stay attributed to the earlier source fingerprint. They do not cover the health strings or the cap fix.

## What is not a pass

- XIII height 9999 is still generating. At 2026-11-27T07:33:48-06:00 the process was alive, about 8214 files, no `result.json`. At 2026-11-27T07:51:10-06:00 the same PID was alive, 8724 files, still no `result.json`. Generation is not receiver synchronization.
- The mempool-policy pass belongs to binary `388b8d0f…` and source `d00337c7…`. It was not relaunched and it is not inside `96d8b1fb…`.
- The capacity profile remains criteria PASS and driver FAIL.
- The policy export remains `result=PASS` with `subprocess_disposition` `NOT_RECORDED`. That field was not repaired.
- Harness replay files may still say `PARTIAL_PQ_NOT_VERIFIED`. The separate ML-DSA file says `MLDSA_NATIVE_VERIFY_OK`. Both statements stand. The harness token was not edited into a pass.
- `candidates/xxii-b/gochain` is not the qualified binary.
- Published `docs/hardening/HANDOFF.md` is an older note. Its uncommitted two-line appendix points at `docs/hardening/audit/`, a static audit from while endurance was still running. This audit did not edit that file and did not overwrite that directory.
- `docs/NEXT_ENGINEERING_HANDOFF.md` item 1 still describes an older 7533-file sample. The live count is higher. Use the process and `result.json`, not that sentence.

## Checker limits that the evidence already states

`authorize()` in `opt/v2ref/check.py` verifies secp256k1 locally and writes ML-DSA inputs for `verify65`. A row can stay `pending-mldsa` until that external program runs. A failed classical half is status `reject` even if an ML-DSA case was queued. `corrupt/RESULT.json` records that split, and its `pq_half_damaged.status` remains `pending-mldsa` while `pq_verify65.status` is `PASS`. The rejection of the damaged PQ half is the verify65 object, not the row status. The limits array already says this is not formal certification.

The checker applies `GENESIS_ALLOCATION = 5` and `BLOCK_SUBSIDY = 1_000_000`. It does not recompute `NetworkDigest`. Agreement with the node on those constants is a shared assumption. A bug in both the node schedule and these constants would not be caught by the replay.

`check.py` `main` was not run. `RESULT.json` was not rewritten.
