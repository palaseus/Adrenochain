# External review assignments for RC II

Use the [candidate identity and reproducible build](README.md) and published RC II commit `6b366a9f7ca9ea1438dcd199a9c56f040392d854`. Include the Git tree, source inventory and binary hash in every submission. The [RC I assignments](../../research/INDEPENDENT_REVIEW_XI.md) retain the full protocol, cryptography, historical replay and deployment walkthrough. For RC II, apply the build and evidence selector documented here.

| Track | Reproduce or challenge |
| --- | --- |
| Protocol and monetary correctness | Compare accepted histories and independent UTXO state. Challenge claims about authorization, chainwork, equal-work selection and reorganization. |
| Dependency policy | Run `go test ./pkg/mempool -run '^TestFocused' -count=1`. Inspect the signed boundary tests, canonical-output descendants, index accounting and compatibility with prior block validity. |
| Ownership and mining | Inspect copies on admission, recovery, lookup and templates. Challenge fee, capacity or heap invariants with disposable fixtures. |
| Distributed operation | Follow the [operator procedure](OPERATOR.md). Record failed steps, alternate-peer recovery, candidate identity and independently replayed state. |
| Independent cryptography | Build the public C verifier and run the RC II selector against the pinned RC II executable. If comparing RC I, rebuild its separately pinned executable and use its candidate selector. Compare the accepted ML-DSA vectors, mutated cases, and compact fixture scope; the retained larger campaign is checked only through summary fields. [Verifier instructions](VERIFIER.md) |
| Supply chain and release | Validate the patch, source inventory, native hash and evidence manifest. Report mismatched identities, licensing questions or unreproducible evidence. [Integration record](INTEGRATION.md) |

Prepared invitation for owner approval: “Review Adrenochain RC II by reproducing its Linux amd64 build and choosing one qualification track. Please return the exact source and binary identities, your test commands, observed discrepancies and minimal reproducible evidence. For a suspected vulnerability, use the private reporting process.”

The recorded internal tests and AI-assisted reviews are not an external audit. The compact public fixture is available for independent reproduction; external technical and security review remain outstanding. [Security reporting](../../../SECURITY.md)
