# Remaining risks

Open items:

1. Development-network subsidy only. `checkEconomy` rejects an over-subsidy coinbase. The numbers are not production policy. Chains whose genesis does not commit the current `NetworkDigest` do not load, and the store is not deleted.
2. `Consensus.ValidateBlock` does not check signatures. `applyBlock` does. A caller that treats `ValidateBlock` as the whole acceptance rule would miss authorization.
3. The future window is 7200 Unix seconds on the local wall clock (M9). It is not a median of peer time.
4. GO-2024-3218 is not in the current module graph. Symbol and binary govulncheck v1.10.0 both exited 0 on 2026-11-24 (database `2026-11-24T15:56:00Z`). The pre-upgrade inventory of 12 affecting findings remains `vulnerability-inventory.json`. The pre-removal inventory remains `vulnerability-inventory-v.json`. `klauspost/compress` has no replace. The main module does not import it. A clean scanner result is not an independent security audit. M12 is closed for the DHT finding.
5. The work-sync server sends blocks only when its cumulative work is strictly greater. The client still applies block frames it is given. Advertised work is not proof.
6. `CleanupMemory` is disabled. In-memory non-canonical tips are capped at 128 and reloaded from disk. Stored side-branch bodies are not capped by that limit. Restart indexes a valid persisted side branch and does not auto-adopt it. `MaxReorgDepth` is still not a consensus rule.
7. SIGKILL at the recorded commit points recovers the documented tip. That is not power loss and not a torn disk sector.
8. A PDF commitment is not a Merkle inclusion proof and does not move with reorganizations. PDF transactions are not applied by `Chain.AddBlock`.
9. Hybrid PoW retarget inside `hybrid_consensus.go` is still inverted (M7). The node cannot select that mode without a code change. Non-PoW modes error.
10. EVM `CALLCODE`, `DELEGATECALL`, and `CREATE2` still delegate to other opcodes (M8). The engine is not the native UTXO path.
11. Shipped node configs listen on `127.0.0.1`. `pkg/router` and the explorer are not started by `cmd/gochain` and still document `0.0.0.0`. `--listen-ip 0.0.0.0` is an explicit public override.
12. The first two full `go test ./... -race` runs exited 1. The sidechain getter now returns a snapshot. The PDF simulator locks its `math/rand.Rand`. The next `go test ./... -race -count=1 -timeout 40m` exited 0, and `go vet ./...` after those edits exited 0. `tests/dist` passed after DHT removal: 52.317s without `-race`, 81.388s with `-race`. Remote CI was not run. The Docker image was not built. The transactional 600-second run is in `ENDURANCE_VALIDATION.md`. Production remains NOT_ESTABLISHED. One continuous hour was not run.

Production readiness is not established. No security score is assigned. Classification is PRIVATE TESTNET CANDIDATE for the local operator-configured network. It is not a public testnet.
