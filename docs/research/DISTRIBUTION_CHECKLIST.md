# Before sharing a repository copy

For an initial research discussion, start with the [research overview](OVERVIEW.md), [researcher guide](ADRENOCHAIN_RESEARCHER_GUIDE.md) and [RC II release record](../hardening/release-candidate-ii/README.md). There is no need to send compiled software or the complete research archive to introduce the protocol.

Preserve the original Git history and qualified candidate commit. Do not equate a mirror of a repository with a reviewed distribution. The two tasks require different checks.

## What was inventoried

This historical inventory describes the tracked paths at documentation checkpoint `844b24d972c9059c5564f703a9a2a0b010761d09`. It records file names, Git modes and byte counts, not the contents of compressed archives or the provenance of executables. Archive extensions and executable modes are useful screening signals, not a complete classification.

The older [redistribution decision](../governance/REDISTRIBUTION_XII.md) calls for review of third-party notices, covered source, packaged images and asset provenance. Its notice draft and module archive remain historical materials. The project license alone does not resolve every distribution obligation. No new legal determination is made here.

### Executable candidates

| Tracked path | Bytes |
| --- | ---: |
| `benchmark` | 2,404,737 |
| `bin/adrenochain-cli` | 10,060,898 |
| `cmd/benchmark/benchmark` | 2,404,737 |
| `cmd/simple_test/simple_test` | 2,649,824 |
| `cmd/test_runner/test_runner` | 2,649,299 |
| `gochain` | 48,745,918 |
| `artifacts/hardening/verification/xi/qualification-24h/bin/devnet-txwork` | 10,489,482 |

These are candidates for provenance and licensing review, not authenticated release executables. Prefer the pinned source build procedure. Do not distribute the tracked binaries until the applicable source, notices and build identities are checked.

### Archive and patch candidates

| Tracked path | Bytes |
| --- | ---: |
| `artifacts/hardening/verification/xii/redistribution/go-yamux-v5.1.0.module.zip` | 45,821 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/evidence/retained-extension-10000-through-10301.tar.gz` | 47,882 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/evidence/xiii-integrated-10000-1/receiver-canonical.tar.gz` | 1,576,836 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/evidence/xiii-integrated-10001-1/receiver-canonical.tar.gz` | 1,579,063 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/evidence/xiii-integrated-10301-1/receiver-canonical.tar.gz` | 1,626,427 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/evidence/xiii-integrated-9999-1/receiver-canonical.tar.gz` | 1,576,299 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/stage2b-delta.tar.gz` | 4,002 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/v2-incremental-delta.tar.gz` | 25,477 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/v2-integrated-delta.tar.gz` | 9,746 |
| `docs/hardening/codex-takeover/continuation-ii/qualification/xiii-integrated-delta.tar.gz` | 8,623 |
| `docs/hardening/codex-takeover/continuation-ii/smoke-130-verified-senders.tar.gz` | 39,218 |
| `docs/hardening/codex-takeover/continuation-ii/stage2-delta.tar.gz` | 5,880 |
| `docs/hardening/codex-takeover/continuation-ii/xiii-original-untracked.tar` | 112,640 |
| `docs/hardening/codex-takeover/continuation-ii/xiii-original.patch` | 41,572 |
| `docs/hardening/codex-takeover/continuation-ii/xiii-replay-delta.tar.gz` | 29,122 |
| `docs/hardening/codex-takeover/original-tracked.patch` | 27,188 |
| `docs/hardening/codex-takeover/original-untracked.tar` | 30,720 |
| `docs/hardening/codex-takeover/stage1-overlay.tar.gz` | 58,566 |
| `docs/hardening/independent-audit-codex/remediation/BASELINE_PREIMAGES.zip` | 565,240 |
| `docs/hardening/independent-audit-codex/remediation/main.patch` | 44,927 |
| `docs/hardening/independent-audit-codex/remediation/remediation.patch` | 9,076 |
| `docs/hardening/independent-audit-codex/remediation/revised/main.patch` | 49,899 |
| `docs/hardening/independent-audit-codex/remediation/revised/remediation.patch` | 10,196 |
| `docs/hardening/independent-audit-codex/remediation/revised/xiii.patch` | 18,932 |
| `docs/hardening/independent-audit-codex/remediation/revised/xiv.patch` | 7,975 |
| `docs/hardening/independent-audit-codex/remediation/revised/xxii-b.patch` | 33,478 |
| `docs/hardening/independent-audit-codex/remediation/xiii.patch` | 13,058 |
| `docs/hardening/independent-audit-codex/remediation/xiv.patch` | 5,859 |
| `docs/hardening/independent-audit-codex/remediation/xxii-b.patch` | 11,610 |
| `docs/research/portfolio-review/patches/Freehold-README.patch` | 1,697 |
| `docs/research/portfolio-review/patches/palaseus-README.patch` | 2,242 |
| `docs/research/portfolio-review/patches/screech-README.patch` | 3,796 |

The archive names suggest historical experiments, source deltas, verification data or third-party material. Their contents have not been inspected here. In particular, untracked-file archives and preimages warrant local review for personal data, credentials, private keys, and material belonging to other projects.

## Local review before any new distribution

Perform these steps in a disposable local copy, outside active development and chain data directories. Keep scanner reports private.

1. Record the checkout and tree identity with `git log -1 --format='%H %T'`. Confirm that the RC II candidate commit is present and that the documentation branch has not changed the pinned build inputs.
2. Inventory all tracked files with `git ls-tree -r -l HEAD` and reachable refs with `git for-each-ref`. Inspect actual binary formats, not just file extensions.
3. Scan the intended working tree and all history to be shared with a locally installed, maintained secret scanner. Review results without publishing matched values. Check for real keys, wallet material, credentials, private logs, personal information and internal paths. A clean automated scan is not a privacy guarantee.
4. List and inspect archive members locally. Treat unknown archives as untrusted; check member paths and sizes before extraction, use a disposable directory and do not execute embedded programs. Inspect historical patches and preimages as well.
5. Reconcile the exact intended distribution with the license, attribution and applicable third-party source obligations. Confirm provenance of PDFs, images, binaries and dependencies. Do not remove notices or alter sealed evidence.
6. Reproduce the [RC II build and compact verification](../hardening/release-candidate-ii/README.md#build-and-verify) from the pinned source if a recipient is to evaluate the qualified executable. Use the [developer guide](../DEVELOPER_GUIDE.md) for tests of a newer checkout and record actual results separately.
7. Test access from a reviewer-equivalent session. Confirm the intended documents and Git history can be reached without the maintainer's credentials. Confirm a private vulnerability reporting route before sharing sensitive findings.

If a secret is found, rotate or revoke it as appropriate before distributing history. Deleting a current file does not remove it from earlier commits. Any history rewrite or removal of evidence needs separate maintainer review; it can invalidate pinned identities and reproducibility instructions.

## Readiness at this checkpoint

| Item | Status |
| --- | --- |
| Source, research documents and pinned release identities | Available through authenticated repository access at review time |
| Archive and executable path inventory | Recorded above; contents and provenance not verified |
| Full-history secret scan and privacy review | NOT RUN |
| Binary and archive redistribution approval | Outstanding |
| Fresh regression and release verification | NOT RUN by the documentation review |
| Anonymous repository access and external hosting | Not established by authenticated access |
| External technical or security review | NOT RUN in the cited RC II record |

Keep private artifacts private until they have been reviewed. No change to the repository license, source history or network deployment is authorized by this checklist.

For the subsequent bounded archive and patch screening and the CIRCL notice gap, see the [distribution review](DISTRIBUTION_REVIEW.md). The remaining local checks are still required.

The subsequent research-readiness revision removes nine unrelated portfolio-review paths from its current checkout. The original files, including the three patch paths listed in this historical inventory, remain reachable in earlier commits. This is a presentation cleanup, not a privacy clearance or a history rewrite. Review the exact snapshot and every ref intended for transfer; do not assume a Git mirror excludes removed material.
