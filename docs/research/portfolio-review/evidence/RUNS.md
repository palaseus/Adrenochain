# Verification run provenance

Executed on 2026-11-28 UTC. Portfolio inspection used authenticated read-only GitHub metadata and commit-pinned source archives. The Adrenochain continuation service was failed and no matching qualification processes were observed before the checks.

| Check | Identity and configuration | Result |
| --- | --- | --- |
| RC II compact evidence | Local documentation head `8c4e23a82664ff36f508b63967ac6e40c1ecd948` before review edits. Verifier script SHA-256 `758401398d688f3cdfbd36ebc903459e4d1da9ca861ef04a1102d6da2d5f15be` matched the candidate's script. Existing executable SHA-256 `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`. Python 3.12.3, GCC 13.3.0, Linux amd64. Upstream archive SHA-256 `27254e84170bd296ad9e1c8082350d5761a8e5ee2e81404d12ce2e4b9765aa19`. Native V2 network and genesis are in the public fixture manifest. | **PASS**, exit 0, 1.67 s wall. All nine reported gates passed. Two ML-DSA inputs, ten signature cases and two malformed frames. [Verifier JSON](rc2-compact.json) |
| Freehold migration files | Default HEAD `09c92f9ecc305bf768c7e0e96cdc13c17031702c`. Commit-pinned source archive, Node.js v22.23.5. No services, keys or database connections. | **PASS**, exit 0, 0.20 s wall, 34 nonempty migration files with valid name prefixes and SHA-256 fingerprints. [Command output](freehold-migrations.txt) |

From the Adrenochain root, with `RC2_BIN` pointing to the qualified executable and `MLDSA_ARCHIVE` to the pinned archive:

```bash
python3 scripts/verify-rc1-evidence.py --candidate rc2 \
  --binary "$RC2_BIN" --upstream-archive "$MLDSA_ARCHIVE"
```

The gate checks source/archive/evidence identities, binary hash, digest vectors, encoded history and classical signatures, UTXO/accounting and proof of work, three recorded node views, document inclusion and independent ML-DSA verification. The retained 1,000-block qualification is associated through checked records. There was no new native build or live node run. [Candidate and fixture instructions](../../../hardening/release-candidate-ii/README.md) · [Compact fixture manifest](../../../hardening/release-candidate-ii/evidence/manifest.json)

From a pinned Freehold checkout or source archive:

```bash
npm run check:migrations
```

The migration script reads SQL files without applying them. Database semantics, reconciliation, deployment and hosted checks were **NOT RUN**. [Freehold verification commands](https://github.com/palaseus/Freehold/blob/09c92f9ecc305bf768c7e0e96cdc13c17031702c/README.md#development-and-verification)

Source/metadata discrepancies retained in the assessment include signed-out GitHub 404s, the access-blocked fork, the truncated Contrakt report, the older failed Adrenochain CI record, and documented commands with missing paths or mismatched test targets. [Inventory](../IDENTITIES.md) · [Repository assessments](../README.md)
