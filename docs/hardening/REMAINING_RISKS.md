# Remaining risks and release boundaries

Current scope: unreleased experimental candidate, internally validated on one host. **Production readiness: NOT_ESTABLISHED.** See [Continuation X](CONTINUATION_X.md) for the exact identity and gate record.

## Native and operational limitations

M9 remains: block future-time acceptance uses local wall clock +7200 seconds, not a committed median-time rule. Real clock-skew/multi-host qualification remains incomplete. Equal-work tips may differ until one valid branch obtains greater work. Confirmation depth is reversible; no irreversible finality is claimed.

The short custom retarget profile exhibited a 722-second block gap and significant exponent oscillation. Difficulty does not fall merely because wall time passes. Default devnet has different parameters, and neither profile establishes economic security. Memory increases with history/UTXO growth; four-hour success cannot exclude leaks or bound long-term capacity. The 24-hour run is not yet executed.

File storage is the supported engine. Process-crash/replay and stopped-copy restore tests do not prove power-loss durability, atomic storage-level batching, safe live backups or long-term corruption resistance. LevelDB capacity/quota safeguards remain unsupported and are excluded from the operational release boundary.

Administrative, wallet, health, metrics and debug services have no public service qualification. Loopback and host access controls are the authentication boundary. The native explorer is local GET-only and takes separate snapshots; it is not a hardened public service. P2P peer lists, transport budgets and adversarial catch-up need external testing. TCP proxy/bridge experiments are not kernel packet-loss or global-network evidence.

The funded faucet spends existing test funds with bounded requests, network pinning and file locking. A crash after broadcast and before ledger persistence can require manual reconciliation; do not claim exactly-once crash durability or expose it as a public signing service. Disposable test-wallet passphrases are unsuitable for production custody.

Original four-hour final live diagnostic was saved only for node0. Independent native/Python reconstruction of every retained store verifies stored canonical agreement, but cannot recreate exact node1/2 live final mempools. Older two-hour eligible absences retain insufficient historical causal evidence and remain documented.

## Missing external and launch evidence

Independent operator executable reproduction, separate-host private deployment, independent state/recovery/endurance and external technical/security review are NOT_RUN. Local processes/containers, internal model review and independent arithmetic implementation are not external audits. Advisory scans are time/database scoped and not exhaustive. Container base digests are pinned in the prepared recipe; apk package repositories remain build supply-chain inputs, so full OCI layer reproducibility is not claimed.

No new commit/tag, pushed code, published package/image/site, external host, public testnet, grant submission or solicitation is authorized here. The reviewed checkpoint remains a proposal. The security reporting channel needs owner approval/configuration before public outreach. Unpublished documentation links cannot stand in for a published release.

## Economic and research boundaries

Permanent denomination, subsidy/issuance/supply, maturity, target interval/retarget, fees, initial difficulty, mining incentives, genesis allocation, bootstrap, governance, upgrade activation and economic security remain unresolved owner decisions. No founder/treasury allocation or mainnet profile is created. Local cumulative work does not establish economic attack resistance.

M7 hybrid retarget, M8 EVM opcode aliases and M15 document inclusion/signature/time issues remain isolated research defects. EVM/WASM, DeFi, bridges, MEV, AI, PQ and L2 packages are not validated native capabilities. Graduation requires separate protocol/compatibility review and evidence.

The next required engineering milestone is owner review of the candidate/checkpoint and an explicitly authorized 24-hour execution window, followed by independent build/deployment/review. Do not substitute website/funding preparation for these gaps.
