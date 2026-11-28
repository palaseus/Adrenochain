# RC II integration proposal

Create `rc2-final-consolidation` from the verified published `rc1-independent-verification` head `8622fe2696cf580bb8243cbb89b094a261359307`. Its tree is `6a5b90d21d88b04819be9f38e59c4a57863419b4`. The four RC I review commits are already ancestors of the base. The live main and RC I references were both checked at `207b9d92260ba77eb228539a83e70e5a9c22fe21`.

The consolidation is unstaged. The complete proposal is reproduced from the base plus the archived RC II integration patch. Compare the [file inventory](FILES.txt), the candidate [native source inventory](evidence/native-source.sha256), and the [candidate evidence inventory](evidence/SHA256SUMS). The native build must reproduce SHA-256 `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`. The native input inventory SHA-256 is `0ec7035d7459e2daafb021dfc4c3d05f0619f09a4de6e67e0f3745f506f88e1a`.

## Commit boundaries for approval

1. **Consolidate qualified RC II mempool corrections and tests.** Stage only the seven listed `pkg/mempool` files. Preserve the archived remediation as applied.
2. **Add candidate-selectable evidence and public ML-DSA verification.** Stage the two evidence scripts, `tools/protocolref/independent-mldsa/`, and `docs/hardening/release-candidate-ii/evidence/`.
3. **Document RC II release, operation and independent review.** Stage `README.md`, `SECURITY.md`, `docs/hardening/HANDOFF.md` and the seven top-level RC II documentation and inventory files.

Inspect the staged contents for each commit with `git diff --cached --check` and `git diff --cached --name-status`. Include only the file inventory. No private keys, generated executables, raw stores, private infrastructure logs, or third-party source archives belong in this branch.

After owner approval, verify current upstream identities and use the isolated RC II worktree:

```bash
git ls-remote origin refs/heads/main refs/heads/release-candidate-i \
  refs/heads/rc1-independent-verification refs/heads/rc2-final-consolidation
test "$(git rev-parse HEAD)" = 8622fe2696cf580bb8243cbb89b094a261359307
git switch -c rc2-final-consolidation
```

Stage and commit the approved groups. Reconstruct the committed revision in a fresh checkout, run the release build and both evidence selectors, and inspect the exact changed-file list. With separate push authorization, publish using `git push -u origin rc2-final-consolidation`. Any main integration follows the repository’s review and protection rules. [Build and verification](README.md#build-and-verify)

## Rollback

Keep RC I and its review branch available as historical identities. If the proposal is unpublished, stop using the isolated worktree and select the relevant verified RC I tree. If a review branch exists, preserve its history and withdraw the proposal. If approved RC II integration later needs reversal, use a normal reviewed revert against the integration history. For an operational rollback, independently verify the selected executable, shut down cleanly, and test a copy of the store before switching. Pending transaction residency and recovery behavior differ by candidate. Keep original evidence and operator records with their actual executable identities.
