# Distribution review: recorded checks and limits

Reviewed checkout: `4eb94872333a7f9386470f01cd24294e632fe8c4`. This record covers the available authenticated repository data, not a local clone or a complete history scan.

## Content checks

- The 15 tracked patch files and 16 selected configuration/build/deployment files were screened for common credential formats, private-key PEM headers and literal credential assignments. No matches to those patterns were found. Default configuration credentials and service exposure remain separate concerns.
- Of 17 tracked TAR/ZIP archives, 13 were decoded in memory and their regular member contents screened using the same limited patterns. Their archive inventories contained 1,166 entries in total. No matching credential patterns or suspicious names were observed in the inspected archives. This is a bounded screening, not clearance of the contents; archive CRCs, nested archives, personal data, operator details and arbitrary secret formats were not comprehensively verified.
- Four larger receiver-canonical archives returned no usable gzip bytes through the connector. Their contents remain uninspected.
- Seven executable candidates were identified by Git blob ID and size. The root `benchmark` and `cmd/benchmark/benchmark` share the same blob. None of the seven binary payloads was available for static build-info inspection or SHA-256 calculation. Their provenance is outstanding.

No match values are included in this record. The full-history credential scan remains NOT RUN. The branch listing returned 16 refs under the heads namespace at the time of review; listing refs or a page of commits does not inspect the contents of their history.

## Licensing

The root MIT notice is unchanged. The current module and checksum files contain the versions named in the historical [redistribution review](../governance/REDISTRIBUTION_XII.md), including Yamux v5.1.0. Its retained module archive has both LICENSE and LICENSE-BSD entries; the recorded module hash matches the entry in go.sum. The ZIP contents were not independently verified against the Go module hash in this review.

The historical notice draft covers the named Yamux, pubsub, buffer-pool and base36 versions, but has no CIRCL entry. The current module pins CIRCL v1.6.5. See the [notice supplement](../governance/THIRD_PARTY_NOTICE_SUPPLEMENT.md) for the upstream license texts. The exact effective dependency graph and package-level obligations still need local reconciliation.

Do not distribute unreviewed binaries, images, archives or full history on the strength of these checks.

## Regression status

No new build, Go test, race test or release-evidence replay was executed. The available execution environment could not resolve GitHub and had Go 1.23.2 rather than the pinned Go 1.26.11. The GitHub API returned no workflow runs or check runs for the reviewed branch head. The existing workflow runs on pushes to main/develop and pull requests targeting those branches, not ordinary pushes to this documentation branch. No pull request or deployment was opened to trigger it.

The next step is the local procedure in the [distribution checklist](DISTRIBUTION_CHECKLIST.md), followed by the [developer guide](../DEVELOPER_GUIDE.md) and [RC II build procedure](../hardening/release-candidate-ii/README.md#build-and-verify). Keep detailed secret-scanner and provenance results private.


## Follow-up tracked-tree inventory

The complete, non-truncated GitHub recursive tree at [`400b38dba24f8da038f09a1e386a62b194f9d3bd`](https://github.com/palaseus/Adrenochain/tree/400b38dba24f8da038f09a1e386a62b194f9d3bd) contains 2,807 blob paths totaling 167,757,403 logical bytes. This is a snapshot inventory, not the compressed Git object database, clone size, payload inspection or history scan.

| Category | Paths | Logical bytes |
| --- | ---: | ---: |
| Seven previously identified executable candidates | 7 | 79,404,895 |
| TAR and ZIP archives (including compressed TAR) | 17 | 7,341,562 |
| Patch files | 12 | 273,770 |
| Go files | 587 | 7,719,142 |
| Markdown files | 202 | 956,784 |
| Compact RC II evidence directory | 17 | 54,169 |

The last row is a directory subtotal, not an additional disjoint file category. The tree contains 2,182 unique blob IDs. There are 284 groups of identical blobs at multiple paths, with 625 additional paths beyond one per group (13,472,945 logical duplicate bytes). Git can already deduplicate these objects; removal is not equivalent to reclaiming that amount of Git storage. Identical bytes at separate evidence paths can legitimately record different observations or preserve a manifest contract. For example, the three historical `native-replay-node*.json` paths share a blob, as do the two benchmark executables. Identity alone does not establish whether observations were independently collected.

Prioritize provenance and reference checks on the executable candidates, especially those outside historical evidence directories. Do not delete or deduplicate historical files until manifests, replay tools, references and retention requirements have been reconciled. Prefer pinned source builds over executing these tracked binaries. No payloads, binary build metadata, previously inaccessible archives or additional history were inspected in this follow-up. No removal or redistribution clearance is implied.
