# Experimental development baseline handoff

Use the verified integration commit recorded in the closeout evidence. The [integration record](INTEGRATION.md) describes the native implementation and qualification scope. From the Git source, select Go 1.26.11, run `go mod verify`, and rebuild `./cmd/gochain` using the flags in that record. Compare SHA-256 to the qualified identity before attributing prior runtime evidence. On Linux amd64, `bash scripts/distributed-native-v2.sh smoke BINARY NEW_LOCAL_DIRECTORY` exercises the tracked three-process Native V2 lifecycle. Use a private disposable directory and loopback only.

The owner SSD preserves the following sibling directories relative to the primary repository:

- `../adreno-consolidation-i-evidence` holds the historical qualified native binary and bounded Consolidation I evidence.
- `../adreno-consolidation-ii-evidence` holds exact full-matrix driver identities, retrospective qualification, independent verifier records, all four receiver archives, and the tested clean reconstruction.
- `../adreno-consolidation-iii-evidence` holds the qualified source overlay and manifest, staged and committed tree checks, fresh complete-suite logs, committed reconstruction, and the publication record. Verify the hashes recorded there before recovery.

The standing next engineering priority is transaction-heavy historical synchronization and independently operated multi-host testing under an approved scope. Schema 2 migration and P02/P03 transactional ownership and recovery semantics remain separate design decisions. Preserve the original 24-hour and XIII failed-run evidence. Public exposure, permanent network rules and release artifacts require separate authorization.
