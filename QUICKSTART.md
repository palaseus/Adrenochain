# Quick start: isolated native development

Adrenochain is an experimental proof-of-work/UTXO blockchain. The current published research baseline is [Release Candidate II](docs/hardening/release-candidate-ii/README.md); public-testnet and production readiness are not established.

For a first local experiment, follow [Run a local node](README.md#run-a-local-node). It pins Go 1.26.11, builds the native executable from the current checkout, creates a disposable state directory, disables the generic API, binds to loopback and disables discovery. Mining starts disabled. Inspect the node using its local diagnostic endpoint.

A build of the current checkout is not necessarily the qualified RC II executable. To reproduce that exact executable, follow the [pinned source inventory and checksum procedure](docs/hardening/release-candidate-ii/README.md#build-and-verify). Preserve the candidate commit and its ancestry.

## Choose the next step

| Objective | Guide |
| --- | --- |
| Understand the research and limits | [Research overview](docs/research/OVERVIEW.md) |
| Reproduce the compact public evidence | [Researcher guide](docs/research/ADRENOCHAIN_RESEARCHER_GUIDE.md) |
| Build, test, and submit disposable signed transactions | [Developer guide](docs/DEVELOPER_GUIDE.md) |
| Explore the separate Native V2 profile | [Native V2 specification](docs/hardening/NATIVE_V2_SPEC.md) |
| Prepare an authorized private experiment | [RC II operator guide](docs/hardening/release-candidate-ii/OPERATOR.md) |
| Report a defect | [Security reporting](SECURITY.md) |

Use disposable keys and development assets only. Keep control, wallet, health, metrics and debug services on loopback. Do not use the prototype web wallet with real private keys. The root Docker Compose stack and legacy deployment scripts are not the current supported onboarding path. Independent multihost operation remains blocked pending owner approval, participants and infrastructure.

Historical quick-start instructions remain available in Git history; they are not current operating guidance.
