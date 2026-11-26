# Supported engineering scripts

See [the developer guide](../docs/DEVELOPER_GUIDE.md) and [release engineering](../docs/hardening/RELEASE_ENGINEERING.md). Native release paths:

| Script | Purpose |
| --- | --- |
| `verify-release.sh` | Complete pinned native/source verification with per-stage exits |
| `source-identity.py` | Historical broad v2 inventory |
| `release-identity.py` | Native/workload/test/harness/ops/docs v3 identities |
| `build-experimental.py` | Two clean reconstructions, local package/source archive, optional arm64 cross-build |
| `analyze-endurance.py` | Exact consolidated four-hour expected-data reconciliation and sanitized archive |
| `reconcile-money.py`, `audit-tx-lifecycle.py` | Independent monetary and transaction-specific lifecycle checks |
| `devnet-tx-endurance.sh` | Controlled local custom-network experiment; no external service |
| `extended-qualification.py` | Prepare/freeze 24h profile; explicitly authorized start/monitor/cancel |
| `private-node.py` | Validate/init/run a checksum/network-pinned operator node |
| `operator-evidence.py` | Collect sanitized public records and compare shared tips |
| `native-explorer.py` | Loopback-only GET inspection UI |
| `rehearse-private-network.py` | Three-container internal-bridge rehearsal with no host mappings |
| `resource-guard.py`, `directory-usage.py` | Filesystem reserve and rename-safe sampling |
| `tests/test_release_tools.py` | Configuration/ownership/restart/comparison/explorer regressions |
| `test-endurance-cancellation.py` | Fresh owned cancellation/partial-evidence test (explicit binary paths) |

Legacy broad deploy/benchmark/research scripts are not the reviewed release onboarding path. Do not use them as production readiness evidence. Never point test tools at financially meaningful assets, existing unrelated stores or public interfaces. Scripts preserve uniquely named evidence and require appropriate disk/runtime budgets. No commit/push/publication is performed by the release path.
