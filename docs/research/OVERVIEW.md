# Research questions

The question I want to examine is what changes in a proof-of-work UTXO ledger when randomized post-quantum signatures become part of its authorization rules.

## What is being studied?

The underlying model is established: proof of work, unspent outputs, cumulative-work fork choice and Merkle commitments. The project uses existing secp256k1 and ML-DSA primitives. Neither witness-independent transaction identity nor hybrid signatures is an original claim.

Native V2 is a concrete implementation of those ideas. It separates the spend identifier from the witness-committing envelope, binds authorization to the network and previous output, and supports classical, ML-DSA-65 and hybrid AND spending conditions. The [specification](../hardening/NATIVE_V2_SPEC.md) gives the exact encodings and rules; the [native architecture](../ARCHITECTURE.md) explains where they are enforced.

The research questions I would like to investigate are:

- How much do transaction size, verification costs and resource limits change as the mix of authorization schemes changes? Compare the same workload, hardware and ledger rules.
- Can independent implementations agree on intent identities and authorization digests, including alternative valid witnesses, invalid inputs and incomplete hybrid signatures?
- How does ledger state behave after a competing branch wins or a process is interrupted? Compare native state with replay of the same history.
- At what state sizes or workloads do copying, persistence, reconciliation and catch-up become bottlenecks? Measure the individual operations as well as the whole node.
- What does a document inclusion proof establish before and after a reorganization? Separate inclusion, canonical membership and claims about the document itself.

## A starting experiment

Compare classical, ML-DSA-65 and hybrid AND spends within Native V2 rather than comparing different chains. Use the same candidate, hardware, input/output topology, fee policy and comparable workload. Report serialized bytes, authorization latency, block validation time, memory and the resource limits reached. Use repeated measurements with distributions, not a single best run. Separate the effect of signature work from the size of the witness and from the configured verification budget. Keep failed cases and report workloads that cannot fit the same block constraints.

The configured native limits are part of the experimental design: a transaction permits up to four ML-DSA checks and 64 classical checks; a block permits eight and 256 respectively. Hybrid inputs consume both budgets. A block of one-input ML-DSA or hybrid spends cannot exceed eight such inputs under these rules, regardless of measured CPU speed. This is a verification-count limit, not a TPS estimate. The [proposed weight function](../../pkg/txauth/weight.go) assigns ML-DSA a weight of eight, but it is not enforced and is not an empirical cost ratio. Measure actual costs rather than assuming the weight is justified.

This is a proposed experiment, not an existing performance result. A useful outcome would be a measured trade-off or a failure that can be reproduced.

## Related work to begin with

- [Bitcoin BIP 141 (Segregated Witness)](https://github.com/bitcoin/bips/blob/master/bip-0141.mediawiki) separates transaction identity from witness identity, with a separate witness commitment. Native V2 instead commits its witness-bearing envelope directly through the native Merkle leaf while using a different witness-free outpoint identifier.
- [NIST FIPS 204](https://csrc.nist.gov/pubs/fips/204/final) specifies ML-DSA. Adrenochain uses an existing implementation; it does not introduce a new signature algorithm.
- [RFC 9794](https://www.rfc-editor.org/rfc/rfc9794.html) describes terminology for traditional/post-quantum hybrid constructions. Native V2's AND policy requires both component signatures, rather than offering either as a fallback.

These references establish context, not an exhaustive literature survey, a standards-conformance claim or proof of novelty.

## Earlier experiments

Two earlier studies illustrate the scope of the research beyond authorization. The [difficulty study](../../research/consensus-performance/REPORT.md) analyzes retained header timing and simulated retarget alternatives; its simulations are not measurements of a deployed alternative protocol. The [paged WorkSync prototype](../../research/work-sync/README.md) describes the earlier legacy transport and synthetic paging tests. It predates the native incremental protocol (`/adrenochain/work/2.0.0`); consult the [later native qualification record](../hardening/consolidation-iii/INTEGRATION.md) for the separately tested coinbase-only histories. Neither study establishes novelty, general scalability or public-network performance.

## What can be checked today?

The [RC II record](../hardening/release-candidate-ii/README.md) identifies the candidate, the compact fixture, retained runs and outstanding gates. The [researcher guide](ADRENOCHAIN_RESEARCHER_GUIDE.md) explains the difference between replaying the checked-in fixture, checking a recorded summary and running a new experiment.

The larger transaction-heavy experiment and the historical 24-hour accounting failure deserve scrutiny; neither is evidence of public-network performance. The full original transaction-heavy history and logs are private. See the [remaining risks](../hardening/REMAINING_RISKS.md) for operational and economic limitations.

The [other research packages](EXPERIMENTAL_MODULES.md) are not part of qualified native execution. I would keep a first review focused on the native ledger rather than trying to evaluate every idea in the repository.

[Documentation map](../README.md) · [Security reporting](../../SECURITY.md)
