# Remaining risks and release boundaries

Scope covers the current published **RC II** experimental development baseline (RC I remains a separate historical candidate) and its bounded local qualification. Production readiness remains unestablished. See `docs/hardening/HANDOFF.md` and the current identity/gate record `docs/hardening/release-candidate-ii/README.md`. RC I records under `release-candidate-i/` are historical.

## Native and operational limitations

M9 remains: block future-time acceptance uses local wall clock +7200 seconds, not a committed median-time rule. Real clock-skew/multi-host qualification remains incomplete. Equal-work tips may differ until one valid branch obtains greater work. Confirmation depth is reversible; no irreversible finality is claimed.

The short custom retarget profile exhibited a 722-second block gap and significant exponent oscillation. Difficulty does not fall merely because wall time passes. Default devnet has different parameters, and neither profile establishes economic security. Memory increases with history/UTXO growth; four-hour success cannot exclude leaks or bound long-term capacity. The historical 24-hour run failed with 560 unexplained accepted outcomes. The four-hour and 24-hour campaigns on both RC I and RC II are NOT RUN.

File storage is the supported engine. Process-crash/replay and stopped-copy restore tests do not prove power-loss durability, atomic storage-level batching, safe live backups or long-term corruption resistance. LevelDB capacity/quota safeguards remain unsupported and are excluded from the operational release boundary.

Administrative, wallet, health, metrics and debug services have no public service qualification. Loopback and host access controls are the authentication boundary. The native explorer is local GET-only and takes separate snapshots; it is not a hardened public service. P2P peer lists, transport budgets and adversarial catch-up need external testing. TCP proxy/bridge experiments are not kernel packet-loss or global-network evidence.

The funded faucet spends existing test funds with bounded requests, network pinning and file locking. A crash after broadcast and before ledger persistence can require manual reconciliation; do not claim exactly-once crash durability or expose it as a public signing service. Disposable test-wallet passphrases are unsuitable for production custody.

Original four-hour final live diagnostic was saved only for node0. Independent native/Python reconstruction of every retained store verifies stored canonical agreement, but cannot recreate exact node1/2 live final mempools. Older two-hour eligible absences retain insufficient historical causal evidence and remain documented.

## Missing external and launch evidence

Separate-host private deployment is BLOCKED. Independent operator reproduction and external technical/security review are outstanding. Local processes/containers, internal model review and independent arithmetic implementation are not external audits. Advisory scans are time/database scoped and not exhaustive. Container base digests are pinned in the prepared recipe; apk package repositories remain build supply-chain inputs, so full OCI layer reproducibility is not claimed.

This risk record is not authorization to publish packages or images, host a site or network, submit a grant, or solicit participation. The security reporting channel needs owner triage confirmation before public outreach. GitHub private vulnerability reporting was re-checked on 2026-11-28 via authenticated `gh api repos/palaseus/Adrenochain/private-vulnerability-reporting` returning `{"enabled":true}`, matching `SECURITY.md`; it is not proof of triage/notification monitoring, and no external security review is claimed.

## Economic and research boundaries

Permanent denomination, subsidy/issuance/supply, maturity, target interval/retarget, fees, initial difficulty, mining incentives, genesis allocation, bootstrap, governance, upgrade activation and economic security remain unresolved owner decisions. No founder/treasury allocation or mainnet profile is created. Local cumulative work does not establish economic attack resistance.

M7 hybrid retarget, M8 EVM opcode aliases and M15 earlier document inclusion/signature/time issues concern separate research paths. EVM/WASM, DeFi, bridges, MEV, AI, other PQ experiments and L2 packages are not validated native capabilities. Native V2's specific ML-DSA authorization and document carrier rules are described in the [Native V2 specification](NATIVE_V2_SPEC.md). Graduation requires separate protocol/compatibility review and evidence.

Owner approval of the private topology and independently administered operators is needed for the private exercise. The [endurance plan](release-candidate-i/ENDURANCE.md) keeps the later campaigns separately gated.
