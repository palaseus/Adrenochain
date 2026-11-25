# Threat model

Scope: the native proof-of-work node as wired in `cmd/gochain`. This is not a rating. Residual risk is what remains after the changes in this tree.

| Threat | Asset | What exists | Residual risk | Evidence |
| --- | --- | --- | --- | --- |
| Competing miners | Canonical history | Heavier chain work replaces the tip, including a shorter chain. Equal work keeps the current tip and stores the sibling | A later heavier child of the sibling wins. Restart indexes a valid side branch and does not auto-adopt it | Experiment I. Experiment J. `TestPersistedSideBranchCanWinAfterRestart` |
| Invalid block from a peer | State | Work-sync frames go through `AddBlock`. Invalid proof-of-work, difficulty, version, merkle, txid, parent, and economy failures leave the tip in place | `Consensus.ValidateBlock` alone skips signatures. The chain path checks them. The client applies frames even when advertised work is not greater | `TestAdversarialWorkSync` |
| Coinbase inflation | Supply | Devnet policy caps coinbase value at subsidy plus fees. Over-subsidy is rejected on the work-sync stream | The schedule is not production policy. Unpaid subsidy is not created | M1 tests. Adversary excessive-coinbase case |
| Double spend in one chain | UTXO set | Duplicate inputs and missing UTXOs fail. Reorg replay drops the old branch's outputs. Reconciliation drops conflicts and can return a disconnected spend | A spend that is valid on both branches is applied on the winner only | Experiment D and experiment E |
| Crash during commit | Tip and balances | Marker write is the commit. SIGKILL at extension, startup, and reorg stages reloads the documented tip | Not power loss. Storage is temp, sync, rename, and directory sync, not a cross-file transaction | `/tmp/adreno-iv/protocol-crash.log` |
| Reorg deeper than `MaxReorgDepth` | Convergence | Depth is not a consensus reject. `CleanupMemory` returns an error and deletes nothing. In-memory non-canonical tips are capped at 128 and can be reloaded from disk | Disk bodies of side branches are not capped by that memory limit. A peer can still send up to 10000 frames of 8 MiB. Confirmation depth is local and does not block a heavier fork | `TestCleanupMemoryDeletesNothing`. `TestSideBranchMemoryReloadsHeavierChild`. `docs/hardening/RESOURCE_SAFETY.md` |
| PoS placeholder | Validator set | Non-PoW hybrid validation fails closed | Optimized hybrid file was not switched. Nothing in `cmd/gochain` calls either | Source plus hybrid test |
| Clock manipulation | Retarget and acceptance | Retarget uses committed Unix seconds. Future blocks past two local hours are rejected | No median-time-past rule. A miner can still stamp timestamps inside the window | Source |
| Majority hash power | History | Not mitigated. Proof of work has no finality | Confirmation depth is local only | Source |
| Malformed EVM opcode | Contract state | Unknown switch arms now return `ErrInvalidOpcode` | `CALLCODE`, `DELEGATECALL`, and `CREATE2` still share another opcode's implementation. The engine is not on the native UTXO path | `go test ./pkg/contracts/evm`. No differential suite |
| Supply-chain pin | Build | Toolchain is go1.26.11. govulncheck v1.10.0, database `2026-11-24T15:56:00Z`, symbol scan and binary scan both exited 0 | GO-2024-3218 was removed with `go-libp2p-kad-dht`. No replace forces `klauspost/compress`. The main module does not import it. A clean scan is not an audit | `docs/hardening/DEPENDENCY_SECURITY.md`. `vulnerability-inventory-vi.json`. ADR 0004 |

`TestAdversarialWorkSync` is a local libp2p peer on the work-sync protocol. It is not an eclipse test and not a public-network test. Storage corruption beyond the recorded SIGKILL points was not tested.
