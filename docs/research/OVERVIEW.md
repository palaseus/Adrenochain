# Adrenochain: protocol research and independent verification

Adrenochain is an experimental Layer 1 blockchain written in Go. Its central question is how to make a ledger's rules and behavior verifiable by someone who was not involved in building it. The work currently focuses on proof of work, transaction authorization, state recovery and document integrity.

Release Candidate II (RC II) is the published baseline for controlled private testing on Linux amd64. It is not a production release or an external security audit. The project uses existing cryptographic primitives; it does not claim to have invented them.

## Research scope

The native ledger uses proof of work, unspent transaction outputs and cumulative-work selection. Each node validates transactions and blocks locally, maintains its own state, and changes its canonical history only for a valid branch with strictly greater accumulated work. Equal work retains the incumbent. Reorganization can reverse confirmations.

Native V1 remains the default development profile. Native V2 is a separate opt-in experimental network that adds typed spending conditions for secp256k1, ML-DSA-65 and hybrid AND authorization. Its witness-independent intent identifier is distinct from the witness-committing envelope identifier: stable outpoints can survive alternative valid signatures for the same intent without changing the block's commitment to the actual included witness. Native V2 also supports nonspendable document commitment carriers. A commitment and an inclusion proof establish specific cryptographic relationships; they do not establish authorship, truth, identity or trusted time.

[Native V1 rules](../protocol/CONSENSUS_RULES.md) · [Native V2 specification](../hardening/NATIVE_V2_SPEC.md) · [Native architecture](../ARCHITECTURE.md)

## Evidence and boundaries

| Record | Interpretation |
| --- | --- |
| RC II identity and compact verification | Recorded PASS for the pinned executable and bounded three-process localhost fixture; includes independent ledger replay, two ML-DSA inputs and a document-inclusion proof. |
| Retained 1,000-block experiment | Recorded transaction-heavy substitute-peer experiment with independent replay and 1,998 ML-DSA inputs; full original history and logs are retained privately. Not a fresh repeat of that experiment. |
| Historical four-hour experiment | Bounded single-host transaction accounting and retained-store replay; applies to the original source and executable, not RC II endurance. |
| Historical 24-hour experiment | FAIL: 560 unexplained accepted outcomes. The failure remains part of the evidence record. |
| RC II endurance and external review | Four-hour and 24-hour campaigns and external technical/security review NOT RUN; independently administered three-host operation BLOCKED. |

The published RC II commit is `6b366a9f7ca9ea1438dcd199a9c56f040392d854`; its expected Linux amd64 executable SHA-256 is `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`. Use the release record for exact source, toolchain, fixture and verifier identities. Independent reference implementations are useful cross-checks; internal or AI-assisted review is not external independent validation.

[RC II release record](../hardening/release-candidate-ii/README.md) · [Historical endurance record](../hardening/release-candidate-i/evidence/history-endurance.json) · [Remaining risks](../hardening/REMAINING_RISKS.md)

## Questions for external research

1. **Authorization and transaction identity:** Can independent implementations reconstruct identical digests and reject invalid, mismatched or incomplete hybrid witnesses?
2. **Cryptographic agility and costs:** How do signing and verification costs, witness size and resource budgets change across authorization policies? What activation and downgrade rules would future schemes require?
3. **State transitions and recovery:** Do competing valid histories, equal-work tips, restarts and reorganizations reproduce the same monetary and UTXO state in separate implementations?
4. **Distributed resource pressure:** Where do synchronization, canonical state copying and mempool reconciliation become operationally limiting under bounded transaction-heavy workloads?
5. **Document integrity:** What exactly can an inclusion or canonical-membership proof establish, and what changes after reorganization?

These are questions to investigate, rather than conclusions. Start with the [researcher guide](ADRENOCHAIN_RESEARCHER_GUIDE.md) and [review assignments](../hardening/release-candidate-ii/REVIEW.md). Work in disposable local environments before arranging any independently operated network with the maintainer.

## Participation

Choose a result that interests you and try to reproduce it. Record the candidate commit, tree, executable hash, commands, environment and what happened, including failures and limitations. Use a private reporting route agreed with the maintainer for vulnerabilities. The broader EVM/WASM, DeFi, bridge, AI and privacy packages remain experimental extensions outside the qualified native boundary. Network-wide quantum resistance, public-network economic security and production readiness remain unestablished.

Substantial development and internal review have been AI-assisted. Maintainers and contributors are responsible for the claims and evidence they publish.

[Documentation map](../README.md) · [Contributing](../../CONTRIBUTING.md) · [Security reporting](../../SECURITY.md)
