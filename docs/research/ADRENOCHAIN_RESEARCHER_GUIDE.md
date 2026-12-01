# Adrenochain researcher guide

This is the practical guide for checking Release Candidate II (RC II). For the design and research questions, see the [research overview](OVERVIEW.md).

## What the evidence covers

| Evidence | Scope |
| --- | --- |
| RC II Linux amd64 executable | Candidate commit `6b366a9f7ca9ea1438dcd199a9c56f040392d854`, tree `dfc3a5fa33880fe49232a7873569bb7f4e0489d8`, executable SHA-256 `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`. |
| Compact public fixture | Six checked-in blocks, including genesis (final height 5). The public gate replays this history, compares three saved loopback node summaries, verifies two ML-DSA inputs and their negative cases, and checks a document inclusion proof. |
| Retained transaction-heavy experiment | A separate 1,000-block substitute-peer run on the same executable identity. Summaries record independent replay and verification of 1,998 ML-DSA inputs. The gate checks the summary's identity and selected fields, not the original history or all 1,998 signatures. The complete input export, history and logs are private. |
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

   Expect exit 0 and JSON status `PASS`. Record the candidate and executable identities, exact command, dependency and toolchain versions, and full result. This checks the supplied native binary by SHA-256; it does not execute it. The Python reference replays the checked-in history, and the C verifier checks its two ML-DSA inputs. The three saved node records are not three independently administered hosts. A new node experiment is a separate procedure. [Evidence manifest](../hardening/release-candidate-ii/evidence/manifest.json) · [Controlled operator procedure](../hardening/release-candidate-ii/OPERATOR.md)

## Check both authorization algorithms independently

- **Classical and ledger replay.** The Python reference reconstructs the network-bound authorization digest from the supplied history and referenced UTXOs. It verifies secp256k1 spends and the classical half of hybrid spends, checks proof of work, and recomputes monetary and UTXO state. Look for `CLASSICAL_AUTH_OK`, `HYBRID_SECP_OK`, `MONETARY_REPLAY_OK` and `STATE_DIGEST_OK`. The compact fixture does not exercise difficulty retargeting.
- **ML-DSA and hybrid AND.** Python exports the committed key, signature, digest and context. It emits `PQ_AUTH_NOT_VERIFIED` and `HYBRID_AUTH_NOT_VERIFIED` for its own replay stage. The independent C step verifies the ML-DSA-65 signatures over the same digest with context `adrenochain-auth-v1`. It also requires rejection of changed signatures, keys, digests and contexts. Look for `checks.independent_mldsa: PASS`. The compact fixture covers one standalone ML-DSA input and one hybrid input. The two implementations together check both required signatures for that hybrid fixture.
- **Document commitments.** The public gate recomputes the document commitment and verifies Merkle inclusion and membership in the supplied canonical view. That membership can change after a reorganization. Authorship, identity, legal authenticity and trusted wall-clock time require separate evidence.

[Reference behavior](../hardening/PROTOCOL_REFERENCE.md) · [Authorization digest and inclusion rules](../hardening/NATIVE_V2_SPEC.md) · [C verifier and mutation checks](../hardening/release-candidate-ii/VERIFIER.md)

## Run a new experiment

The [local smoke procedure](../hardening/release-candidate-ii/OPERATOR.md#local-smoke) starts three disposable processes using the verified executable. This is separate from the offline evidence check above. Compare the actual output with the recorded fixture and keep new results identified by source, binary, commands and environment.

For the authorization comparison, begin in the pinned RC II checkout with the existing tests:

```bash
GOTOOLCHAIN=go1.26.11 go test ./pkg/pqauth -run '^(TestClassicalAndPostQuantumSuites|TestHedgedWitnessesDiffer|TestBoundedCost)

## Report and participate

Use a repository issue for non-sensitive discrepancies or research proposals. Include the candidate commit, tree and binary hash, operating environment, network profile, expected behavior, commands, exit status and minimal shareable evidence. Route suspected vulnerabilities through the private reporting process. For collaborations, start with a bounded review assignment and discuss independent operator participation with the maintainer before arranging any deployment. [Issues](https://github.com/palaseus/Adrenochain/issues) · [Security reporting](../../SECURITY.md) · [Reviewer assignments](../hardening/release-candidate-ii/REVIEW.md) · [Contributing](../../CONTRIBUTING.md)
 -count=1 -v
GOTOOLCHAIN=go1.26.11 go test ./pkg/nativev2 -run '^TestVerificationBudget' -count=1 -v
GOTOOLCHAIN=go1.26.11 go test ./pkg/pqauth -run '^

## Report and participate

Use a repository issue for non-sensitive discrepancies or research proposals. Include the candidate commit, tree and binary hash, operating environment, network profile, expected behavior, commands, exit status and minimal shareable evidence. Route suspected vulnerabilities through the private reporting process. For collaborations, start with a bounded review assignment and discuss independent operator participation with the maintainer before arranging any deployment. [Issues](https://github.com/palaseus/Adrenochain/issues) · [Security reporting](../../SECURITY.md) · [Reviewer assignments](../hardening/release-candidate-ii/REVIEW.md) · [Contributing](../../CONTRIBUTING.md)
 -bench '^BenchmarkMLDSA65

## Report and participate

Use a repository issue for non-sensitive discrepancies or research proposals. Include the candidate commit, tree and binary hash, operating environment, network profile, expected behavior, commands, exit status and minimal shareable evidence. Route suspected vulnerabilities through the private reporting process. For collaborations, start with a bounded review assignment and discuss independent operator participation with the maintainer before arranging any deployment. [Issues](https://github.com/palaseus/Adrenochain/issues) · [Security reporting](../../SECURITY.md) · [Reviewer assignments](../hardening/release-candidate-ii/REVIEW.md) · [Contributing](../../CONTRIBUTING.md)
 -benchmem -count=5
```

These commands are starting points, not new results. `TestBoundedCost` prints three ML-DSA samples and one classical sample; it is not a statistically balanced comparison. `BenchmarkMLDSA65` measures signing and verification together. The budget tests use structurally formed witnesses, not valid signed workloads. A controlled comparison needs separate signing, verification, native admission and block-validation measurements with valid fixtures for all three suites. No new benchmark code or run is claimed here.

See the [research questions and proposed comparison](OVERVIEW.md) and [candidate review assignments](../hardening/release-candidate-ii/REVIEW.md).

## Report and participate

Use a repository issue for non-sensitive discrepancies or research proposals. Include the candidate commit, tree and binary hash, operating environment, network profile, expected behavior, commands, exit status and minimal shareable evidence. Route suspected vulnerabilities through the private reporting process. For collaborations, start with a bounded review assignment and discuss independent operator participation with the maintainer before arranging any deployment. [Issues](https://github.com/palaseus/Adrenochain/issues) · [Security reporting](../../SECURITY.md) · [Reviewer assignments](../hardening/release-candidate-ii/REVIEW.md) · [Contributing](../../CONTRIBUTING.md)
