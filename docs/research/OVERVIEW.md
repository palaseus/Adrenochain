# Research questions

I started Adrenochain to explore distributed ledger design in practice. The part I am most interested in now is what happens when the authorization rules change, particularly when randomized post-quantum signatures are introduced into a proof-of-work UTXO ledger.

## What is being studied?

The underlying model is established: proof of work, unspent outputs, cumulative-work fork choice and Merkle commitments. The project uses existing secp256k1 and ML-DSA primitives. Witness-independent transaction identifiers and hybrid signatures are not new concepts in themselves. No priority or novelty claim is made here; a serious novelty claim would require a comparison with relevant prior work.

Native V2 is a concrete implementation of those ideas. It separates the spend identifier from the witness-committing envelope, binds authorization to the network and previous output, and supports classical, ML-DSA-65 and hybrid AND spending conditions. The [specification](../hardening/NATIVE_V2_SPEC.md) gives the exact encodings and rules; the [native architecture](../ARCHITECTURE.md) explains where they are enforced.

The research questions I would like to investigate are:

- How much do transaction size, verification costs and resource limits change as the mix of authorization schemes changes? Compare the same workload, hardware and ledger rules.
- Can independent implementations agree on intent identities and authorization digests, including alternative valid witnesses, invalid inputs and incomplete hybrid signatures?
- How does ledger state behave after a competing branch wins or a process is interrupted? Compare native state with replay of the same history.
- At what state sizes or workloads do copying, persistence, reconciliation and catch-up become bottlenecks? Measure the individual operations as well as the whole node.
- What does a document inclusion proof establish before and after a reorganization? Separate inclusion, canonical membership and claims about the document itself.

## What can be checked today?

The [RC II record](../hardening/release-candidate-ii/README.md) identifies the candidate, the compact fixture, retained runs and outstanding gates. The [researcher guide](ADRENOCHAIN_RESEARCHER_GUIDE.md) explains the difference between replaying the checked-in fixture, checking a recorded summary and running a new experiment.

The larger transaction-heavy experiment and the historical 24-hour accounting failure deserve scrutiny; neither is evidence of public-network performance. The full original transaction-heavy history and logs are private. See the [remaining risks](../hardening/REMAINING_RISKS.md) for operational and economic limitations.

The [other research packages](EXPERIMENTAL_MODULES.md) are not part of qualified native execution. I would keep a first review focused on the native ledger rather than trying to evaluate every idea in the repository.

[Documentation map](../README.md) · [Security reporting](../../SECURITY.md)
