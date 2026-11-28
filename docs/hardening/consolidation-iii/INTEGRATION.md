# Qualified experimental baseline

The integration applies the exact Consolidation II source overlay to baseline `b751e8971c2c8c2105bee0e25edfdc1428f4daae`, with a small documentation reconciliation. Candidate provenance includes `native-v2-integrated-qualified` at `b61a5b4`, `native-v2-stage2b-qualified` at `53726a8`, `continuation-xiii-qualified` at `cfaf56a`, and the post-audit lineage at `d94fff4`. The consolidated source selection takes precedence over historical branch snapshots.

- Qualified source fingerprint `fff1e20612ad0f649a5c1b0f7a621a799bb78a26767736e06bf1d4f93c3e9a3d`.
- Qualified Linux amd64 binary SHA-256 `f52e32803661c56fc138fb3783ed18343aadbdd96ec7aa88650b56d448871f12`.
- Build with Go 1.26.11 from tracked source using `CGO_ENABLED=0 go build -mod=readonly -buildvcs=false -trimpath -o OUTPUT ./cmd/gochain`. The qualification fingerprint describes a baseline plus source overlay. Git commit and tree identity identify the published source with its documentation updates.

Consolidation II ran six Native V2 profiles and retained-history sync at 9,999, 10,000, 10,001 and 10,301. At 9,999, the driver returned exit 2 with `HARNESS_SMOKE` because the fixture lies below the formal 10,000-block boundary. Native transfer, restart, substitute-peer resume and independent state reconciliation all passed, with the independent verifier exiting 0. The three formal boundary drivers exited 0. Applied framed bytes count successful response frames. The histories contain only coinbase transactions.

Independent Python replay reconstructed encodings, work, monetary state and authorization context. Classical verification checked 20 canonical input records, including the classical side of three hybrid inputs, and 42 negative cases. A separate ML-DSA-65 implementation checked 43 canonical input records and two alternative-witness records with 180 negative cases. The pinned verifier source tag is unsigned. Local profiles do not establish public-network operation or network-wide quantum resistance.

Early full-suite failures remain recorded. The qualified successor corrected the foreign-store error assertion while retaining a failed-open check and reopening the original store to verify its tip and network. See [pre-commit verification](VERIFICATION.json) for fresh integrated normal and race results. The original long-history attempt and 24-hour workload-accounting failures remain historical failures.

The scope covers Native V1, opt-in Native V2, bounded incremental synchronization, file-store recovery and research capability boundaries. Schema 2, P02/P03, public-testnet qualification, production readiness and release redistribution review remain open. License, contributor notices and funding configuration are preserved. Source integration does not resolve third-party binary redistribution obligations.

The retained Consolidation II evidence, qualified executable, corrected overlay and source inventory are indexed in the [handoff](HANDOFF.md).
