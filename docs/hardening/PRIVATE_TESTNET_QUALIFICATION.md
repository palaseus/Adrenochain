# Private testnet qualification

Status: PRIVATE TESTNET CANDIDATE. Production readiness is NOT_ESTABLISHED. This is a single-host network whose peers are chosen by the operator. It is not a public testnet candidate and not independently operated production decentralization. Gate E is not closed by the vulnerability count alone. It is closed by the post-fix vet exit and the second full race exit, recorded below.

## What was exercised on go1.26.11

- `--network devnet` stayed `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4` on the endurance nodes.
- An earlier unmined custom profile printed `1cc11a859d5237d72aa1fab8aa2e8eb2ca74ef7280dd815bb0e79564843098b9`. The mined transactional profile (factor 4, interval 2, target 10s) printed `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e` on all three nodes. Neither is the devnet digest.
- `go test` of `pkg/block`, `pkg/chain`, `pkg/consensus`, `pkg/sync`, `pkg/net`, `pkg/miner`, `pkg/api`, `pkg/monitoring`, `pkg/bridge`, and `cmd/gochain` exited 0 (`/tmp/adreno-v/post.log`, native step, 2026-11-24). That chain package includes the crash, side-branch, and state-digest tests. The block package includes the frozen sighash tests.
- `go test ./tests/dist/ -count=1` exited 0 in 52.317s after Kademlia removal (`artifacts/hardening/verification/dist-vi.txt`). The same package with `-race` exited 0 in 81.388s (`dist-race-vi.txt`). Child binaries are rebuilt with `-race` when the parent is race-instrumented.
- `scripts/devnet-endurance.sh` with `ADRENO_ENDURANCE_SECONDS=600` recorded the mining-only `STEADY_ELAPSED 600s`. `scripts/devnet-tx-endurance.sh` recorded a second `STEADY_ELAPSED 600s` with signed transactions. See `ENDURANCE_VALIDATION.md`.
- A live `--network devnet` process printed `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4` on the same binary.
- Shipped node configs listen on `127.0.0.1`.

## Gates

| Gate | Result | Why |
| --- | --- | --- |
| A Monetary integrity | PASS | Devnet policy only, including the custom profile, which changes retarget parameters and not the subsidy. `pkg/chain` monetary tests exited 0. The transactional run's UTXO sum equalled outstanding and equalled `5 + 1000000 * height`. Coinbase outputs were higher by `136 * 546`, the confirmed fees. Not a production schedule. |
| B Authorization and canonical validation | PASS | Frozen sighash test is in the passing `pkg/block` run. Constants were not edited. Distributed adversarial rejection is in the passing `tests/dist` run. `ValidateBlock` still does not check signatures. The chain path does. |
| C Consensus mathematics | PASS | `pkg/chain` and `pkg/consensus` exited 0. `TestDistributedNativeNodes` exited 0, which includes the shorter-heavier and equal-work cases. |
| D Persistent state integrity | PASS | Crash, restart, and side-branch tests are in the passing `pkg/chain` run. SIGKILL evidence is not power-loss durability. |
| E Engineering and security reliability | PASS | Toolchain is go1.26.11. `go mod verify` and `go build ./...` exited 0. Symbol and binary govulncheck exited 0 against database `2026-11-24T15:56:00Z`. The first full race stage exited 1. After the sidechain snapshot and the PDF generator lock, `go test ./... -race -count=1 -timeout 40m` exited 0 (`race-vi-rerun-2.log`). `go vet ./...` after those edits exited 0 at 2026-11-25T00:09:54-06:00. `tests/dist -race` exited 0 in 81.388s with race-built children. The script's earlier `EXIT vet 1` and `EXIT race 1` are the pre-fix results. Remote CI was not run. The Docker image was not built. A clean scan is not an audit. |
| F Distributed correctness | PASS | After DHT removal, `go test ./tests/dist/` exited 0 in 52.317s and `-race` exited 0 in 81.388s. The package covers synchronization, partition, relay, adversarial rejection, incompatible networks, and greater-work selection. The transactional run added a `peers2=0` partition, distinct tips, a restart, and 136 confirmed ordinary transactions. |
| G Operational reproducibility | PASS | `scripts/devnet-tx-endurance.sh`. `STEADY_ELAPSED 600s`. Confirmed ordinary transactions 136, above the predeclared target of 20. RSS, CPU ticks, goroutines, and file descriptors are in `tx-metrics.csv`. One partition with `peers2=0`, two distinct tips, one restart, final heights 40/40/40 and one digest. Retarget calculation matched accepted difficulty. Monetary identity matched. Process cleanup left no endurance processes. One hour is NOT_RUN and is not required for this gate. The earlier mining-only 600s run remains supporting evidence and does not by itself satisfy the gate. |

The gates above are the qualification. The monetary schedule is still the devnet policy. One hour of endurance was not run and is not required for these gates. Remote CI was not run. The Docker image was not built. Do not deploy this tree. Do not call it a public testnet.
