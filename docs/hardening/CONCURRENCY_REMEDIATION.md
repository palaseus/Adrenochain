# Concurrency remediation

Recorded on go1.26.11. Command:

```text
go test -race -count=1 -timeout 20m \
  ./pkg/bridge/ ./pkg/crosschain/validators/ ./pkg/crypto/stealth/ \
  ./pkg/defi/lending/advanced/ ./pkg/exchange/advanced/market_making/ \
  ./pkg/exchange/api/ ./pkg/governance/ ./pkg/governance/markets/ \
  ./pkg/layer2/sharding/ ./pkg/layer2/sidechains/ ./pkg/privacy/defi/ \
  ./pkg/security/ ./pkg/testing/
```

Exit 1. Log `/tmp/adreno-v/post.log`, copied to `artifacts/hardening/verification/post-v.log`. These packages are not hidden by a narrower `./...`. Full `go test ./... -race` was not re-run.

`go test -race ./tests/dist/ -count=1 -run 'TestDistributedNativeNodes$|TestAdversarialWorkSync|TestNetworkProfile'` exited 0 in 90.218s. The parent was started with `-race`. The harness adds `-race` to the child build when the parent race detector is on. The non-verbose log does not include the `child race instrumentation=true` line.

## Closed on this toolchain

`pkg/bridge`: `queueEvent` copies handlers under the write lock and the caller runs them after `Unlock`. `emitEvent` copies under `RLock` and runs handlers after unlock. `go test -race ./pkg/bridge` exited 0 in 1.041s.

`pkg/crypto/stealth`: the go1.23.12 race run failed `TestStealthRoundTrip` on an assertion (`unrelated recipient should not match`), not on a data-race report. `go test -race ./pkg/crypto/stealth` exited 0 in 1.404s on go1.26.11. That failure did not reproduce.

## Retested after the bounded fixes

The table below is the failure that was reproduced, not the current package status. Each package was run again with `go test -race -count=1` after the fix. Ten passed on the first retest. `pkg/defi/lending/advanced` failed that pass on the unlocked `AvailableLiquidity` compare in `ExecuteFlashLoan` and on `TestPerformanceBenchmarks`, whose allocation assertion used a 1ms budget the race detector could not meet. The early compare and the liquidity update now share `flm.mutex`. The callback stays outside the lock. The allocation assertion uses `allocationBudget`: 1ms without the detector and 50ms with it (`budget_race.go`, `budget_norace.go`). The assertion was not removed. The package then passed in 5.737s.

`go tool nm` on the scanned node binary (`2c3b72e25f544a59e3f7e6a9e09704fe64f64a98e333ab9b5acac927410ea6f8`) still shows only `pkg/security` init and `cryptoRand` from that package. The racing methods are not in the native symbol list. `pkg/security` remains reachable as a dependency of `pkg/api/enhanced_security.go`. `NewEnhancedSecurityMiddleware` is not on the node startup path.

`pkg/testing` `TestRunner.Stop` now waits on `monitorDone` before it stops the performance monitor. `monitoringLoop` closes that channel on the way out and reads `isRunning` under `RLock`. The worker exits before the owner releases the monitor.

The first `go test ./... -race -count=1 -timeout 40m` in `scripts/verify-native.sh` exited 1. Log: `/tmp/adreno-go/verify-native-vi.log`, `EXIT race 1`. Every previously listed package passed inside that run except `pkg/layer2/sidechains`. The new failure was `TestGetCrossChainTransactions`.

`GetCrossChainTransactions` returned the stored `*CrossChainTransaction`. `processCrossChainTransaction` writes `Status` and `UpdatedAt` on that object. The test read `Status` after the getter released `RLock`. `CreateCrossChainTransaction` had stored the caller's pointer, so `TestCreateCrossChainTransaction` also raced on `UpdatedAt` once the list getter was copied.

Create now fills the caller's accepted fields, then stores and queues `snapshotCrossChainTx`. Get returns that snapshot. The processor writes only the stored copy, and it still sleeps outside the manager lock. `pkg/layer2/sharding` had the same shape. `GetCrossShardTransactions` was not the failure in that full run. It was changed the same way so the next full run does not depend on timing. `go test -race -count=3 ./pkg/layer2/sidechains/ ./pkg/layer2/sharding/` then exited 0 (1.651s and 1.656s).

That package pass is not a pass of the repository. The verify-native race exit remains 1.

A later `go test ./... -race -count=1 -timeout 40m` exited 1. The only failure was `pkg/pdf` `TestNetworkSimulator_ConcurrentAccess`. `SimulateNetworkLatency` held `RLock` and called `math/rand.Rand.Float64`. A `*rand.Rand` is not safe for two readers. `updateNodeConditions` also drew from the same generator without the manager lock. Draws now go through `randFloat64` and `randIntn`, which take `rngMu` and do not take the manager lock. `go test -race -count=1 ./pkg/pdf/` then exited 0 in 16.186s. The concurrent-access test was also run with `-count=3` and exited 0. Log of the failed full run: `artifacts/hardening/verification/race-vi-first-rerun.log`. The repository result after that PDF fix is `go test ./... -race -count=1 -timeout 40m`, which exited 0. Log: `artifacts/hardening/verification/race-vi-rerun-2.log`. That log has no `DATA RACE` line and no `FAIL` line. `pkg/pdf`, `pkg/layer2/sidechains`, `pkg/security`, and `pkg/testing` are among the packages that printed `ok`. This is the current full-repository race result. The earlier exits of 1 remain the record of the failures that were fixed.

None of the packages below are imported by the native `AddBlock` path. No defi, exchange, governance, layer2, privacy, crosschain, bridge, explorer, or router symbol is in the node binary.

## Reproduced causes

| Package | Failing test | What the detector reported |
| --- | --- | --- |
| `pkg/crosschain/validators` | `TestLeaveChain` | `LeaveChain` deletes `Chains` on a goroutine after the unbonding sleep. The test reads the map without `mu`. The delete itself takes `mu`. |
| `pkg/defi/lending/advanced` | `TestFlashLoanManagerConcurrency` | Concurrent `executeFlashLoan` calls `Add` and `Sub` on the same `AvailableLiquidity` `*big.Int` without the manager mutex. |
| `pkg/exchange/advanced/market_making` | `TestMarketMaker_GetQuotes` | `MarketMaker.Start` runs a goroutine that races the test. |
| `pkg/exchange/api` | `TestMarketDataWebSocket_RunFunctionComprehensive` | `MarketDataWebSocket.Start` races the test. |
| `pkg/governance` | `TestGovernanceCoordinator` | `emitEvent` starts handlers with `go`. The test reads a flag the handler writes. |
| `pkg/governance/markets` | `TestOrderMatching` | `NewProposalMarkets` starts a goroutine. The test reads order fields while matching writes them. |
| `pkg/layer2/sharding` | `TestCrossShardTransactionStatusTransitions` | `NewShardingManager` starts `processCrossShardTransaction`, which writes status the test reads. |
| `pkg/layer2/sidechains` | `TestCrossChainTransactionStatusTransitions` | `NewSidechainManager` starts `processCrossChainTransaction`, which writes status the test reads. |
| `pkg/privacy/defi` | `TestExecuteDeFiOperationLimitReached` | `ExecuteDeFiOperation` starts `executeOperation`, which writes a field the test reads. |
| `pkg/security` | `TestRealSecurityValidator_RunAllRealSecurityValidations` | `testDataRaceConditions` and `testConcurrentOperations` write shared memory from several goroutines on purpose. The race detector fails the test. Those methods are not in the `cmd/gochain` symbol list. |
| `pkg/testing` | `TestRunAllTests` | `TestRunner.monitoringLoop` races `Stop`. |

No sleep was added to silence a race.
