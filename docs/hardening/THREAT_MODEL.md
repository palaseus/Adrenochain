# Experimental native threat model

Scope: the frozen native PoW/UTXO candidate and prepared private operator boundary in [Continuation X](CONTINUATION_X.md). Production readiness and economic security are NOT_ESTABLISHED. Research modules are excluded authoritative engines, not implicitly trusted security mechanisms.

## Assets and trust boundaries

Protect native monetary/authorization integrity, compatible history selection, persisted data, peer identity, wallet signing keys, reproducible source/executable identity, and truthful experiment evidence. Each node independently validates its own history; bootstrap peers are connectivity hints, not financial authorities. A diagnostic digest compares executed local state but is not a header-enforced root. Operator records are unsigned observations unless an independently adopted authentication method is supplied.

Untrusted inputs include P2P messages/histories/transactions, peer address announcements, stored corruption/incomplete restores, signed submission envelopes, hostile workloads, dependency/build inputs and external reports. Local control is privileged: loopback/OS account access is its authorization boundary. Private wallet/peer files must never enter repository, package or public evidence. A backup of a node's identity is private operational data; never run two nodes using the same copied key.

## Main adversarial questions

| Surface | Controls/evidence | Remaining exposure |
| --- | --- | --- |
| Unauthorized issuance/spends | Branch-specific canonical input/output/signature/coinbase checks, overflow/duplicate regressions, independent replay | New adversarial histories and independent review remain necessary |
| Altered authorization or replay | Versioned domain/length preimages and network/input binding; frozen vectors | Key compromise/custody is outside test-wallet claims |
| Fork/retarget/timestamp divergence | Explicit exponent/work math, branch validation, whole-second normalization, partition/reorg tests | Local future-time window, tie-order temporary divergence, retarget stalls/oscillation |
| Malicious or unavailable peers | Native validation, bounded propagation, configured retry, adversarial/proxy/bridge tests | Internet resource exhaustion, kernel loss, eclipse/operator-peer concentration unqualified |
| Storage failure | Fail-closed inventory/replay, tip publication ordering, process-crash/restore/quota tests | Power-loss durability, live backup and long-term corruption resistance not established |
| Administrative exposure | Loopback-only controls/health/metrics, explicit P2P choice, wrapper disables generic API | Other local users, unsafe manual port publishing or broad tunnels |
| Faucet abuse | Existing funds only, explicit digest, request caps/lock/idempotency, funded qualification | Broadcast/ledger-save crash window, public auth/abuse/availability not qualified |
| Build/source substitution | Full inventory, dependency/toolchain/hash pinning, separate clean builds, SBOM/checksums | Unsigned checksums need trusted distribution; third-party modules/toolchain/OS repositories remain supply chain |
| Misleading evidence | Unique runs, preserved failures, exact exits, transaction-specific attribution, independent arithmetic | Same-program authorship, original live snapshot gaps, no external audit/operator evidence |
| Long-running supervision | Frozen prepared harness, reserve checks, explicit unit ownership, cancellation/final-state/cleanup records | SIGKILL/power loss can prevent finalization; longer memory/history behavior unqualified |

## Excluded claims and review requirements

The four-hour single-host result is not a Sybil/economic-resistance proof, an independent audit, financial settlement guarantee or public-network qualification. Hybrid/EVM/PQ/AI/bridges/L2/document systems do not supply authoritative native financial assurance. Mainnet monetary/mining/governance policy is unresolved.

Before external deployment, operators must review identity/source, ports/firewall, independent keys/stores, resource budget, monitoring, stopped-backup ceremony and incident handling. Before public launch, require independent hosts/recovery/endurance, appropriately scoped external protocol/security review, adopted network/economic/upgrade decisions and owner authorization. [Reviewer questions](REVIEW_SCOPE.md) and [remaining risks](REMAINING_RISKS.md) define the next challenges.
