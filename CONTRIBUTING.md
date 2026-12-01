# Contributing

Start with the [published experimental candidate and release gates](docs/hardening/release-candidate-ii/README.md). Independent verification, reproduction, and counterexamples are welcome. Preserve the frozen PoW/UTXO scope. Research modules remain welcome as explicitly isolated research; their presence or package tests do not make them supported financial execution.

Before changing code, read [the native rules](docs/protocol/CONSENSUS_RULES.md), [capabilities](docs/hardening/CAPABILITY_MATRIX.md), [defects](docs/hardening/DEFECT_REGISTER.md), and [developer guide](docs/DEVELOPER_GUIDE.md).

A change should state the concrete problem, intended behavior, affected compatibility boundary, regression evidence and limitations. Add meaningful tests for correctness changes, particularly monetary, signature, persistence and network behavior. Preserve failures and command exits; do not rewrite expected values to turn a failure into PASS. Documentation-only edits need link/claim checks rather than mirrored implementation tests. Follow the [publication conventions](docs/PUBLICATION_CONVENTIONS.md) and preserve historical evidence and pinned source identities.

Consensus or monetary changes need explicit owner review before adoption: document old/new encodings or acceptance rules, NetworkDigest consequences, historical replay impact, mixed-version behavior, upgrade activation and vectors. Do not silently change a running network's rules, coin distribution, or production policy. Dependency changes need a reason, effective-module inventory, advisory checks and reproducibility review. New native interfaces must preserve loopback controls and avoid speculative remote administration.

Build and targeted tests come first; run affected race/distributed/reference stages as needed. Full verification is required when material native changes invalidate the qualified input set. Operational changes need negative configuration tests, cancellation/cleanup evidence, and safe isolated execution. Keep source inventories complete, including previously ignored required configuration source. Never commit chain stores, wallet/peer keys, caches, build outputs or unrelated data.

Substantial work in this repository has been AI-assisted. Disclose substantial AI assistance in contributions. Contributors must understand, reproduce and take responsibility for submitted code and evidence. AI-generated tests or a second internal model are not external independent audits. Maintainers should review changes on their technical merits and preserve authorship/license requirements.

Submit a focused reviewable change with reproduction commands and actual results. The owner controls commits, releases, and launch authorization. Sensitive defects follow [SECURITY.md](SECURITY.md).
