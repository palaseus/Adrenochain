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
