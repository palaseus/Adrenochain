# Review the release by trying to disprove it

Adrenochain has a native PoW/UTXO path with network-bound signatures, cumulative-work selection and reorganizations. The four-hour, single-host experiment recovered from prescribed faults and reconciled its monetary ledger in independent Python. The repeatable local build and retained failures make useful review material. The work was substantially AI-assisted. External review and independent deployment remain outstanding.

| Assignment | Reproduction and requested evidence |
|---|---|
| Consensus | Run the portable reference vectors and the historical replay. Trace epoch rounding, equal-work selection, backward/future timestamps and a displacement through validation. Return vector IDs, source identity and any mismatch. |
| Cryptography | Compare canonical serialized bytes, Merkle commitments and signed domains with the normative reference. Check network replay rejection and fields committed by authorization. File vector IDs and reduced benign discrepancies. |
| Monetary | Replay each stored canonical chain independently. Compare the UTXOs, work and digest at a common tip and explain underclaimed rewards and fee accounting. Supply exact arithmetic and replay hashes. |
| Distributed systems | Reproduce the local demonstration using isolated stores, then review late joins, retry, connection and aggregate resource limits. Supply topology, elapsed recovery, retained disagreement and agreement samples. |
| Release engineering | Rebuild both executables from the source archive in a clean host, record compiler and dependencies, and compare hashes. Explain any byte difference. Review notices, source obligations, image provenance and checksum trust. |

Use the [review entry point](../PROJECT_REVIEW.md), [protocol reference](../hardening/PROTOCOL_REFERENCE.md), [demonstration](../hardening/DEMONSTRATION.md) and [reproduction record](../hardening/RELEASE_ENGINEERING.md). Send sensitive findings only through a maintainer-approved private route described in [SECURITY.md](../../SECURITY.md).

## Comparable designs

Bitcoin shares native UTXOs and cumulative proof-of-work selection, but uses compact targets and long-window retarget. Ergo couples PoW with programmable extended UTXOs and Autolykos mining. CKB uses cells and NC-Max with different propagation and chain rules. Cardano's extended UTXOs support scripts under proof-of-stake. Polkadot's relay architecture, validator selection and finality address a different problem. Adrenochain has no demonstrated equivalence in script execution, economic security, operator diversity or ecosystem maturity. Established networks have much deeper operational evidence. [Bitcoin](https://developer.bitcoin.org/devguide/block_chain.html) · [Ergo](https://docs.ergoplatform.com/mining/autolykos/) · [CKB](https://docs.nervos.org/docs/ckb-fundamentals/consensus) · [Cardano](https://docs.cardano.org/about-cardano/learn/eutxo-explainer) · [Polkadot](https://wiki.polkadot.network/)

The project can credibly emphasize exact release identities, a portable monetary replay and transaction-specific accounting through reorgs. These practices are established engineering techniques. Their combination is the project's current research emphasis. To test lightweight validation, publish same-hardware benchmarks at increasing history and UTXO counts, vary peer and sync concurrency, record restart and reorg cost, and repeat across amd64 and physical ARM64. Fix datasets, loads, OS and build fingerprints and record warm/cold repetitions, validation rate, CPU time, RSS, disk, bandwidth and startup latency. A small local chain gives no comparative efficiency claim against a mature public network.
