# RC II integration record

The published RC II candidate is `6b366a9f7ca9ea1438dcd199a9c56f040392d854`, tree `dfc3a5fa33880fe49232a7873569bb7f4e0489d8`. Its qualified native executable SHA-256 is `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`. Use the [build and public verification instructions](README.md#build-and-verify) for exact reproduction.

## History and scope

Main before integration and the historical RC I reference were at `207b9d92260ba77eb228539a83e70e5a9c22fe21`. The four independent verification commits end at `8622fe2696cf580bb8243cbb89b094a261359307`, which is the parent of the three RC II consolidation commits. Main integration preserves all seven commits and adds publication documentation. Check the actual integrated main revision and tree with:

```bash
git fetch origin main
git log -1 --format='%H %T' FETCH_HEAD
git merge-base --is-ancestor 6b366a9f7ca9ea1438dcd199a9c56f040392d854 FETCH_HEAD
```

The [39-file inventory](FILES.txt) documents the original consolidation only. It covers the qualified mempool implementation and invariant tests, candidate-selectable public evidence and C verifier, and release and participation materials. The [native source inventory](evidence/native-source.sha256) and [evidence inventory](evidence/SHA256SUMS) preserve their qualification identities. The closeout adds no native implementation changes.

## CI disposition and repair

GitHub reported no branch protection, active ruleset or required check on main when closeout began. The existing CI workflow runs on pushes to main or develop and pull requests targeting those branches. A candidate branch push alone does not run it. A pull request is the existing trigger for pre-integration CI. The earlier unrelated run `44774724913` did not start jobs because the account was locked for billing. See the actual check results on the integration revision for current status.

The owner must clear any GitHub Actions billing lock. A workflow edit cannot resolve that blocker. After Actions can start, a narrowly scoped improvement is a manually dispatchable native verification job on review refs using the pinned Go version, focused native tests, the published executable hash, and both curated evidence selections with the pinned public verifier. Keep this distinct from the broad repository workflow. The closeout leaves workflow configuration in place.

## Rollback and participation

Keep RC I, the independent-review branch, and the published RC II branch available as historical identities. If main integration needs reversal, use a normal reviewed revert that preserves Git history. Before operational rollback, verify the chosen executable, shut down cleanly, and test a copy of the store. Pending transaction residency and recovery behavior differ by candidate. Retain original evidence with its executable identity.

Confirm security triage ownership and notification coverage. Obtain separate owner approval before inviting technical reviewers or recruiting three independently administered operators. Agree on the private topology, configured genesis, and process access before any deployment. Each operator should independently build the candidate, collect strict evidence, and reconcile independent replay. [Security reporting](../../../SECURITY.md) · [Reviewer assignments](REVIEW.md) · [Operator procedure](OPERATOR.md)
