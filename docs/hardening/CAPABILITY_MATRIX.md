# Frozen experimental release capability matrix

The release boundary is native `cmd/gochain`, ordinary `devnet-txwork` workflows and bounded file storage. Evidence applies to the identified native/workload binaries; current harness/docs have distinct fingerprints. No native capability was added by Continuation X.

| Capability | Release scope | Evidence / limit |
| --- | --- | --- |
| Native PoW and integer retarget | Supported experimental | Normative rules, frozen vectors, Python calculation and canonical replay; local-clock/retarget limits remain. |
| UTXOs, signed network-bound transfers, coinbase ceilings | Supported experimental | Chain negative/regression tests, native signed workflows, independent per-node monetary replay. |
| Cumulative work, reorganization, recovered dependencies | Supported experimental | Targeted regressions, race/distributed histories, four-hour transaction-specific proof. Equal work retains incumbent. |
| Native sync and transaction relay | Supported experimental | Work/transaction stream adversarial tests, paused-peer/fault proxy, bridge rehearsal. Bounded queues are not guaranteed delivery. |
| File-store persistence, identity, configured-peer retry | Supported experimental | Restart/recovery/inventory/capacity tests; no live-backup or power-loss durability claim. |
| Optional mDNS | Implemented local discovery | Supported startup can disable it; private prepared profile uses explicit peers, no DHT. |
| Native diagnostics and read-only block/tx lookup | Supported local interface | Loopback only; digest is diagnostic, confirmations reversible, health local. |
| Local wallets / funded test faucet | Supported disposable development workflow | Keys stay local; exact network pin, bounded existing funds, duplicate/request lock tests and native funded qualification. Public durability not established. |
| Reproducible Linux amd64 host executable | Supported verified platform | Two clean reconstructions match qualified bytes. Independent operator reproduction remains NOT_RUN. |
| Container deployment | Local qualification | Separate image/musl identity; isolated same-host namespaces are not independent multi-host operation. |
| Linux arm64 | Build-only if recorded PASS | No ARM runtime infrastructure executed; no Raspberry Pi claim. |
| LevelDB | Isolated experimental backend | Recovery tests exist; capacity limits unsupported, so excluded operationally. |
| Hybrid/PoS | Research; disabled authoritative modes | Native node has no alternate consensus enablement. Hybrid research retarget defect remains. |
| EVM/WASM, DeFi, bridges, MEV, AI, PQ, privacy/L2 | Research / unverified native integration | No supported native state execution, compatibility, economic-security or quantum-security claim. |
| Document commitments/inclusion | Research | Commitment recomputation tests do not prove inclusion/signature/time validity. |

Research graduation requires a reviewed rule/specification, portable vectors, authoritative chain-level regressions, threat/compatibility analysis and owner-approved release scope. A module's own tests or linking into a Go package do not supply that authorization.
