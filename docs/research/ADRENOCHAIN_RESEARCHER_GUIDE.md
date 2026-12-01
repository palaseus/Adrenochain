# Adrenochain researcher guide

If you are coming to the project for the first time, start with one question you can test. You do not need to take the development reports on faith. The [first review](FIRST_REVIEW.md) offers a short reading path; this guide explains how to reproduce the evidence and where to investigate further.

Adrenochain is an experimental proof-of-work blockchain written in Go. Nodes validate blocks and signed unspent transaction output (UTXO) spends locally. They select a valid competing history only when it has strictly more cumulative work. Equal work leaves the current tip in place. The default development network uses Native V1. The separate, opt-in Native V2 network adds secp256k1, ML-DSA-65 and hybrid AND spending conditions, witness-independent spend identifiers, and document commitment carriers. The combination makes it possible to compare authorization policies while holding the ledger model constant. [Native consensus rules](../protocol/CONSENSUS_RULES.md) · [Native V2 specification](../hardening/NATIVE_V2_SPEC.md)

## What the evidence covers

| Evidence | Scope |
| --- | --- |
| RC II Linux amd64 executable | Candidate commit `6b366a9f7ca9ea1438dcd199a9c56f040392d854`, tree `dfc3a5fa33880fe49232a7873569bb7f4e0489d8`, executable SHA-256 `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`. |
| Compact public fixture | Three processes on one host. The public gate replays the canonical history, compares the three recorded operator views, verifies two ML-DSA inputs and their negative cases, and checks a document inclusion proof. |
| Retained transaction-heavy experiment | A separate 1,000-block substitute-peer run on the same executable identity. Summaries record independent replay and verification of 1,998 ML-DSA inputs. The public compact gate checks the association with that run. The full original history and logs are retained privately. |
| Operational limits | Independent multihost operation is **BLOCKED**. RC II four-hour and 24-hour endurance and external technical and security review are **NOT RUN** in the candidate record. Public-network performance, economic security, production monetary policy and network-wide quantum resistance remain unestablished. A historical 24-hour run failed transaction accounting. |

[RC II release and gates](../hardening/release-candidate-ii/README.md) · [Historical endurance record](../hardening/release-candidate-i/evidence/history-endurance.json)

## Reproduce the compact evidence

1. Use the [RC II build instructions](../hardening/release-candidate-ii/README.md) to check out the pinned candidate in a disposable workspace, validate its source manifest and reproduce the Linux amd64 executable using Go 1.26.11. Retain the candidate ancestry for the verifier’s base-tree check.
2. In that checkout, use the [public C verifier instructions](../hardening/release-candidate-ii/VERIFIER.md) to download the pinned `mldsa-native` archive and verify its SHA-256. Use Python 3.11 or newer, GCC, Bash and the documented GNU utilities. The evidence script builds its own temporary C verifier from the checked archive.
3. With `BUILD` from the build procedure, run:

   ```bash
   python3 scripts/verify-rc1-evidence.py --candidate rc2 \
     --binary "$BUILD/gochain" --upstream-archive "$BUILD/mldsa-native.tar.gz"
   ```

   Expect exit 0 and JSON status `PASS`. Record the candidate and executable identities, exact command, dependency and toolchain versions, and full result. This replays checked-in evidence without starting nodes. A fresh run is a separate experiment. [Evidence manifest](../hardening/release-candidate-ii/evidence/manifest.json) · [Controlled operator procedure](../hardening/release-candidate-ii/OPERATOR.md)

## Check both authorization algorithms independently

- **Classical and ledger replay.** The Python reference reconstructs the network-bound authorization digest from the supplied history and referenced UTXOs. It verifies secp256k1 spends and the classical half of hybrid spends, checks proof of work, and recomputes monetary and UTXO state. Look for `CLASSICAL_AUTH_OK`, `HYBRID_SECP_OK`, `MONETARY_REPLAY_OK` and `STATE_DIGEST_OK`. The compact fixture does not exercise difficulty retargeting.
- **ML-DSA and hybrid AND.** Python exports the committed key, signature, digest and context. It emits `PQ_AUTH_NOT_VERIFIED` and `HYBRID_AUTH_NOT_VERIFIED` for its own replay stage. The independent C step verifies the ML-DSA-65 signatures over the same digest with context `adrenochain-auth-v1`. It also requires rejection of changed signatures, keys, digests and contexts. Look for `checks.independent_mldsa: PASS`. The compact fixture covers one standalone ML-DSA input and one hybrid input. The two implementations together check both required signatures for that hybrid fixture.
- **Document commitments.** The public gate recomputes the document commitment and verifies Merkle inclusion and membership in the supplied canonical view. That membership can change after a reorganization. Authorship, identity, legal authenticity and trusted wall-clock time require separate evidence.

[Reference behavior](../hardening/PROTOCOL_REFERENCE.md) · [Authorization digest and inclusion rules](../hardening/NATIVE_V2_SPEC.md) · [C verifier and mutation checks](../hardening/release-candidate-ii/VERIFIER.md)

## Graduate research projects

These are starting points for research, not predetermined results. Use the pinned candidate, describe your assumptions and methods, and retain measurements and failed cases.

| Question | Bounded project |
| --- | --- |
| Hybrid authorization | Independently encode the authorization digest. Build positive and negative vectors for scheme selection, cross-network replay, and removal of one hybrid witness. Compare with Python, Go and C where applicable. |
| Cryptographic agility | Specify how a future signature scheme could be introduced without reinterpreting existing UTXOs. Model activation, version negotiation, rollback and downgrade conditions. |
| Post-quantum signature cost | Measure signing, verification, serialized witness size and block validation cost across classical, ML-DSA and hybrid mixes. Report hardware, workloads, variance and tails. |
| Distributed resource consumption | Measure CPU, memory, disk activity and peer traffic during bounded late join, alternate-peer recovery and reorganization. Use disposable loopback processes initially. |
| Document integrity | Compare inclusion and canonical membership before and after a reorganization. Evaluate privacy leakage from low-entropy documents and document how each kind of evidence should be interpreted. |
| Consensus behavior | Generate histories with competing tips, equal work, strictly greater work and difficulty transitions. Compare reference and native UTXO state after each accepted transition and restart. |

## Report and participate

Use a repository issue for non-sensitive discrepancies or research proposals. Include the candidate commit, tree and binary hash, operating environment, network profile, expected behavior, commands, exit status and minimal shareable evidence. Route suspected vulnerabilities through the private reporting process. For collaborations, start with a bounded review assignment and discuss independent operator participation with the maintainer before arranging any deployment. [Issues](https://github.com/palaseus/Adrenochain/issues) · [Security reporting](../../SECURITY.md) · [Reviewer assignments](../hardening/release-candidate-ii/REVIEW.md) · [Contributing](../../CONTRIBUTING.md)
