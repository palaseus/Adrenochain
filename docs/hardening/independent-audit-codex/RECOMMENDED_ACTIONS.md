# Recommended actions

These are proposed future gates. All dynamic work in this audit is NOT_RUN.

## Before integration

1. Resolve configured-genesis identity on main and the remediation branch. Verify migration implications for existing stores and consider the XXII-B exact-identity check as a reference. Define and test post-rename error handling before treating the file-store tip marker as a reliable publication boundary. See N01–N03 and M01.
2. Correct XIII frame-aware packing, locator fallback, peer state bounds and durable progress attribution. Gate a frozen candidate on dense pages, multiple fork shapes, restart, substitution, negative ancestry and coverage across the former height ceiling. Require proof of the negotiated protocol and the validated resume anchor. See S01–S04 and Q03.
3. Keep XIV isolated until the serialized generation contract, coherent reader snapshot, validator-owned deltas, complete replay reconciliation and reorg complexity are resolved. Cover concurrent commits, write interruption, schema mismatch, chainwork, UTXO identity, intra-block dependencies and independently checked undo across reorgs. See P01–P03.
4. Pin the exact source snapshot, executable, harness and protocol configuration at each gate. Prove validation of competing equal-work branches before measuring incumbent stability. Test block and transaction rejection independently. Compare the authenticated witnesses included in blocks and require complete independent ML-DSA-65 verification for claims of independent V2 authorization. See Q01–Q03.
5. Keep research verifier and VM placeholders outside operational startup. Verify the fail-closed paths and the reserve-direction correction before incorporating the remediation work. See R01–R04.

## Before protocol freeze

- Define coinbase maturity and same-block or next-block spendability in branch context. Define consensus locktime and sequence semantics, including whether policy and consensus intentionally differ.
- Specify V2 genesis identity, allowed coinbase lock types and count, data-output budget, namespace and transaction identifier usage at wallet, relay, pool, diagnostics, UTXO and persistent schema boundaries. Set activation and migration rules for existing history and wallets.
- Specify the timestamp and retarget assumptions, integer quantization, network parameters and equilibrium behavior. Review low-power startup, work swings, clock manipulation and long disruptions with independent vectors.
- Decide subsidy and mining incentives, fee treatment and underclaimed issuance, dust and implicit burn. Specify limits and checked arithmetic against projected long-run supply. The existing schedule is development policy.

## Before public testnet consideration

- Resolve the high-severity blockers, seal candidate identities and obtain separate authorization. Prove restart and fault recovery, bounded resource use, relay compatibility, peer diversity assumptions and measurable multi-host convergence. Keep privileged interfaces private.
- Establish wallet recovery with atomic persistence and verified backups. Define key handling, incompatible configuration detection and supported migration paths. Document what confirmation depth means under strictly greater-work reorganization.
- Establish resource envelopes for history, UTXO cardinality, side branches and catch-up under load. Define operational limits separately from validity. Preserve reconstruction from genesis.

## Before mainnet consideration

- Obtain explicit economic and upgrade governance decisions, independent implementation checks and external security review. Model mining security, subsidy and fee incentives, hashpower concentration and recovery from partitions or sustained disruption.
- Require reproducible candidate qualification, independent administration and long-duration evidence under a fixed identity. Make archival responsibility, long-term state growth and recovery part of published operating requirements.

XXII-B also needs template-level signature budget enforcement (V03) and a chain identity commitment that distinguishes incompatible genesis configurations (V04). Cover both before candidate integration.
