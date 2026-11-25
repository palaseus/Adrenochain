# Handoff

## Baseline

- Parent: `e21d8b8716d5f3cd25a3be5569d96affd87ff2bd`
- Branch: `main`
- This file is part of the continuation VI checkpoint. The owner authorized the commit and the push to `origin/main` on 2026-11-25. The checkpoint hash is the revision of this file.
- Toolchain: `go 1.26.6`, `toolchain go1.26.11`. Dockerfile builder is `golang:1.26.11-alpine`. The tag exists on Docker Hub. The image was not pulled and was not built locally. CI `.github/workflows/ci.yaml` pins `go-version: "1.26.11"` locally. Remote CI was not run.
- Readiness: PRIVATE TESTNET CANDIDATE
- Production readiness: NOT_ESTABLISHED
- `verification_commit`: the revision that contains this file. It is not written as a hash inside the file.
- This is not a public testnet candidate. The measured network is one host with operator-configured peers.

## What continuation VI changed

Kademlia is gone from `pkg/net` and from the module graph. ADR 0004. Symbol and binary govulncheck v1.10.0 both exited 0. Database `2026-11-24T15:56:00Z`. Scanned binary SHA-256 `2c3b72e25f544a59e3f7e6a9e09704fe64f64a98e333ab9b5acac927410ea6f8`. The compress replace was removed. `go mod why` says the main module does not need `klauspost/compress`.

The supported node dials explicit multiaddrs. `--no-discovery` disables mDNS. There is no DHT. That is operator-configured connectivity, not decentralized discovery.

The eleven race packages were fixed and each passed a later `go test -race -count=1`. `pkg/testing` waits for `monitoringLoop` to exit before stopping the performance monitor. `tests/dist` after the DHT removal: exit 0 in 52.317s, and exit 0 in 81.388s with `-race`. Logs: `artifacts/hardening/verification/dist-vi.txt` and `dist-race-vi.txt`.

`scripts/devnet-tx-endurance.sh` ran a custom profile for `STEADY_ELAPSED 600s`. Confirmed ordinary transactions: 136, target 20. Partition `peers2=0`. Two distinct tips at equal work `873816`. Restart of node 1. Final height 40 on all three, one tip, one digest. Retarget calculation matched. Monetary identity: outstanding equals UTXO sum equals `5 + 1000000 * height`, and coinbase outputs are higher by the fees. Devnet digest on a separate process stayed `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. `ONE_HOUR_ENDURANCE: NOT_RUN`.

`go vet ./...` in the VI verify-native run exited 1 because `pkg/router/health_monitor.go` formatted an address with `%s:%d`. That call is now `net.JoinHostPort`. `go vet ./pkg/router` then exited 0. Do not treat the script's vet exit as the post-fix result.

The same script's non-race `go test ./...` exited 0. Its race stage exited 1 on `pkg/layer2/sidechains` `TestGetCrossChainTransactions`. Create now stores a snapshot and Get returns a snapshot. The same change was made in `pkg/layer2/sharding`. A following full race run then failed only `pkg/pdf` `TestNetworkSimulator_ConcurrentAccess`, because two readers shared one `math/rand.Rand`. Draws from that generator now take `rngMu`. `go test ./... -race -count=1 -timeout 40m` after that change exited 0. `go vet ./...` after that change exited 0. The script's `EXIT race 1` and `EXIT vet 1` are the pre-fix results.

## Next engineering task

The checkpoint inventory is `docs/hardening/CHECKPOINT.md`. The next measurement, if resources allow, is one continuous hour:

```bash
export GOMODCACHE=/tmp/adreno-go/mod GOCACHE=/tmp/adreno-go/build GOTMPDIR=/tmp/adreno-go/tmp GOPATH=/tmp/adreno-go/gopath GOTOOLCHAIN=go1.26.11 GOTELEMETRY=off
ADRENO_ENDURANCE_SECONDS=3600 ADRENO_TX_MIN_CONFIRMED=20 bash scripts/devnet-tx-endurance.sh
```

`ONE_HOUR_ENDURANCE` is NOT_RUN. Do not add the 90-second smoke to the 600-second run and call that an hour.

Open code defects that are not on the native `AddBlock` path: M7, M8, M15. M9 is on the native path: acceptance uses the local wall clock. A cumulative disk quota for distinct side blocks is not implemented. Remote CI and the local Docker image build were not run.

Continuation V text below describes the tree before DHT removal. Its kad-dht version, compress replace, single govulncheck finding, and "eleven packages still fail" sentences are that earlier state.

## What continuation V changed

The module moved from go1.23.12 to go1.26.11. libp2p is v0.52.0, kad-dht v0.43.1, pubsub v0.19.0, quic-go v0.64.1, webtransport-go v0.13.0, pion/dtls/v3 v3.1.4, gorilla/websocket `v1.5.4-0.20240701034025-d67f41855da4`. The compress replace now selects v1.20.3. `go mod verify` exited 0. `dht.New` no longer takes a context.

govulncheck v1.10.0 symbol scan of `./...` and a binary scan of `cmd/gochain` each exited 3 with one finding, GO-2024-3218. There is no fixed version. Gate E stays partial. Inventory: `artifacts/hardening/verification/vulnerability-inventory-v.json`. The older inventory file is the pre-upgrade tree.

P2P, API, metrics, and health default to `127.0.0.1`. Shipped configs match. `0.0.0.0` is an explicit override. Advertised peer addresses rewrite an unspecified listen address to loopback. libp2p can also report `/p2p-circuit` when hole punching is on. That is not an IPv4 wildcard.

In-memory non-canonical tips are capped at 128 and can be restored from disk before they are treated as orphans. `CleanupMemory` still returns an error. Work sync rejects a pull above 10000 block frames. Each frame remains capped at 8 MiB. Disk of stored side branches is not capped by the memory limit.

`emitEvent` in `pkg/bridge` copies handlers and runs them after releasing the lock. On go1.26.11, `go test -race` passed for `pkg/bridge` and `pkg/crypto/stealth`. Eleven experimental packages still fail. `tests/dist` with `-race` exited 0 in 90.218s. Full `go test ./...` was not re-run. Details are in `CONCURRENCY_REMEDIATION.md`.

Devnet NetworkDigest on the new binary remained `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. Frozen sighash and the frozen state-digest test were re-run on this toolchain and were not edited. A 600-second three-node run is in `ENDURANCE_VALIDATION.md`. `STEADY_ELAPSED 600s`, height 2892, tips matched. Signed user transactions and a competing heavier fork were NOT_RUN.

Continuation IV text below is the previous session. Where it says go1.23.12, an unmodified `go.mod`, twelve affecting vulnerabilities, or a four-second endurance result, those sentences describe IV, not this tree.

## What continuation IV changed

Header version other than 1 fails closed on `AddBlock`, startup replay, and the work-sync stream. The rejected file is kept.

`SetCanonicalTimestamp` stores `time.Unix(seconds, 0).UTC()` before proof-of-work, the future window, retarget, or storage. The future window is 7200 Unix seconds on the local wall clock.

`IsBlockFinal` is local confirmation depth plus an optional checkpoint. It does not sum work and does not gate `AddBlock`. `GetAccumulatedDifficulty` is still the raw exponent sum from height 1. Fork choice is `ChainWork`.

`CleanupMemory` returns an error and deletes nothing.

`NewChain` ignores crash environment variables. Startup and reorganization SIGKILL probes are installed by the test, not by normal node startup. SIGKILL is not power-loss durability.

`--network` defaults to `devnet` and rejects consensus overrides. `--network custom` changes `NetworkDigest`. `mainnet` and `testnet` fail closed. A foreign genesis refuses the store and does not delete it. Observed devnet digest `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4` was reconfirmed. It is not a frozen protocol constant.

Recovered mempool transactions are announced on `/adrenochain/tx/1.0.0` after reconciliation, excluding coinbases and hashes that were already present.

Node tests set the process working directory to the data directory so `./config/config.yaml` is not loaded. In continuation IV that file bound API listeners on `0.0.0.0`. Continuation V changed the shipped addresses to `127.0.0.1`.

## Distributed evidence

Harness: `tests/dist`, external package `dist_test`. Child binaries are rebuilt with `-race` when the parent test is race-instrumented or `ADRENOCHAIN_RACE_NODES=1`. `go test -race` on the parent does not by itself instrument the child. `record` fails the test if a node log contains `DATA RACE`.

`/tmp/adreno-iv/heavy.log` (I 0.98s, J 5.14s) and the first network-profile run were started from the repository root before each node used its data directory as the working directory. They are not the clean runs. Do not cite them.

- Isolated non-race `/tmp/adreno-iv/dist-iv.log` exit 0. Adversary 21.51s. A 2.02s, B 1.65s, C 5.19s, D 2.47s, E 3.02s, F 1.90s, G 0.92s, H 3.73s, I 0.76s, J 4.93s (shared miner script). Profile 3.15s. `child race instrumentation=false`.
- Race-built children `/tmp/adreno-iv/dist-race2.log` exit 1 only because J's miner overshot (work `6` vs `4`). Adversary 24.57s, A–I, and profile 2.91s passed. No `DATA RACE` string in that log.
- J after posted blocks and a scripted sibling push: `/tmp/adreno-iv/dist-race3-j.log` exit 0, 8.89s, `child race instrumentation=true`.

`/tmp/adreno-iv/dist-race3-full.log` exit 1. Adversary 24.78s, A, B, D–J, and `TestNetworkProfile` passed. J was 9.58s. C-partition failed at `require.Never`: a peer count was non-zero during the two seconds after disconnect. `WorkSync.Pull` used `host.NewStream`, which dials and can reconnect a peer that `DisconnectAll` just closed. Pull now sets `network.WithNoDial`. After that change, `/tmp/adreno-iv/dist-race-c3.log` exit 0: C passed three times under `-race` (7.56s, 7.74s, 8.09s), `child race instrumentation=true`. The combined suite after the same change is `/tmp/adreno-iv/dist-race4-full.log`, exit 0, 80.754s, `child race instrumentation=true`, no `DATA RACE` line. Adversary 23.17s. A 4.47s, B 3.98s, C 7.88s, D 4.35s, E 4.91s, F 4.88s, G 1.97s, H 5.82s, I 2.81s, J 9.44s. Profile 3.44s.

Protocol and crash: `/tmp/adreno-iv/protocol-crash.log` exit 0. Frozen sighash and state-digest tests were re-run and passed. Constants were not changed. Frozen sighash `b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a`. Frozen diagnostic digest `64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203`.

## Dependency decision

govulncheck v1.10.0, scanner Go 1.26.11, exit status 3. 12 affecting, 8 imported, 36 required. Inventory: `artifacts/hardening/verification/vulnerability-inventory.json`. The `klauspost/compress` v1.15.15 replace stays. No drive-by bumps. Not a clean scan. The v1.1.4 report of 51 is a different, noisier scan on go1.23.12 and is not the affecting count.

## Whole-repository verification

`scripts/verify-native.sh` against fingerprint `10c51f424989cf26ef939ac3094a3a346a33c0c6b376e2c90f154b54793dfff1`. Log `/tmp/adreno-iv/verify-native.log`. `SCRIPT_EXIT 1`.

- `go mod verify` exit 0
- `go build ./...` exit 0
- `go vet ./...` exit 0
- `go test ./... -count=1 -timeout 30m -coverprofile=/tmp/adreno-iv/coverage.out` exit 0. `pkg/chain` 41.872s. `tests/dist` 56.455s. Total statement coverage 73.1%.
- `go test ./... -race -count=1 -timeout 40m` exit 1. `pkg/chain` 34.053s. `tests/dist` 82.872s. Thirteen packages failed, all outside the native `AddBlock` path: bridge, crosschain/validators, crypto/stealth, defi/lending/advanced, exchange/advanced/market_making, exchange/api, governance, governance/markets, layer2/sharding, layer2/sidechains, privacy/defi, security, testing.
- Fuzz 20s each, exit 0, no crash: `FuzzMerkleRootCalculation` 621164 execs, `FuzzMalformedWireData` 629242 execs, `FuzzDifficultyCalculation` 606133 execs.

Continuation IV's endurance script ran for 4 seconds. Continuation V recorded `STEADY_ELAPSED 600s` in `ENDURANCE_VALIDATION.md`. That is not a one-hour run and not a private-testnet qualification. Remote CI was not run.

## Do not

- Commit or push unless the user asks.
- Reset or discard the dirty tree.
- Treat a zero vulnerability count, the mining-only 600-second run, or a single-host process group as a public testnet or a production deployment. Do not deploy. Do not force-push.
- Point `cmd/gochain` at `HybridConsensus`.
- Treat the diagnostic digest as a consensus state root.
- Treat `GetAccumulatedDifficulty` or `IsBlockFinal` as fork choice.
- Call `CleanupMemory`.
- Claim power-loss durability from SIGKILL.
- Claim public-testnet or production readiness.
- Freeze `018f0850…` as a protocol constant.
- Change the frozen sighash or the frozen state-digest vector.
- Delete a store whose genesis previous hash does not match the current `NetworkDigest`.
- Pass `--listen-ip 0.0.0.0` unless a public bind is intended. Shipped configs listen on `127.0.0.1`.

## Consensus breaks already in the tree

- Genesis previous hash is `NetworkDigest`.
- Identifiers are canonical version 1.
- Sighash version 1 commits that digest.
- Retarget is trunc-log2 of expected work. Default factor is 2. Default max difficulty is 256.
- Devnet subsidy is `adrenochain-devnet-monetary-v1`: genesis 5, later subsidy 1_000_000, no halving, no ceiling.
- Header timestamp order is Unix seconds. Only header version 1 is accepted.
