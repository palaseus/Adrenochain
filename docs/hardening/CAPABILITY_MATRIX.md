# Experimental development capability matrix

See the [RC II release gates](release-candidate-ii/README.md#gates-and-owner-actions) for current deployment and verification status.

The native boundary is `cmd/gochain`, disposable development workflows and bounded file storage. This matrix covers the [integrated baseline](consolidation-iii/INTEGRATION.md). Historical evidence retains its original source and executable identity.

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
| Reproducible Linux amd64 host executable | Supported verified platform | The [RC II build procedure](release-candidate-ii/README.md#build-and-verify) pins the source, toolchain, flags and expected executable hash. Independently administered operator reproduction remains NOT RUN. |
| Container deployment | Local qualification | Separate image/musl identity; isolated same-host namespaces are not independent multi-host operation. |
| Linux arm64 | Build-only if recorded PASS | No ARM runtime infrastructure executed; no Raspberry Pi claim. |
| LevelDB | Isolated experimental backend | Recovery tests exist; capacity limits unsupported, so excluded operationally. |
| Hybrid/PoS | Research; disabled authoritative modes | Native node has no alternate consensus enablement. Hybrid research retarget defect remains. |
| EVM/WASM, DeFi, bridges, MEV, AI, other PQ research, privacy/L2 | Research / unverified native integration | No supported native state execution, compatibility, economic-security or quantum-security claim. |
| Native V2 authorization | Experimental opt-in | Independent checks covered classical, ML-DSA-65 and hybrid AND authorization on actual canonical inputs. Network-wide quantum resistance remains unestablished. |
| Native V2 document anchors | Experimental opt-in | Carriers commit a document digest and remain nonspendable. Authorship, truth, identity, legal authenticity and trusted time require separate evidence. |
| Incremental native synchronization | Experimental | Retained coinbase-only histories through height 10,301 passed local restart and substitute-peer recovery. Transaction-heavy scalability remains unqualified. |
| Transactional storage schema 2 | Deferred | P02/P03 and activation remain owner decisions. |

Research graduation requires a reviewed rule/specification, portable vectors, authoritative chain-level regressions, threat/compatibility analysis and owner-approved release scope. A module's own tests or linking into a Go package do not supply that authorization.
