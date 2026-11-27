# Test integrity

## What this audit executed

From `candidates/xxii-b`, with `CGO_ENABLED=0` and the `/tmp/adreno-go` caches:

`go test -count=1 -timeout 180s -run TestLocalHealthStartupIsolationCapacityAndRecovery$ ./cmd/gochain/`

The corrected tree passed. A disposable edit then removed the new publication branch from `operationalHealth` and `ChainHealthChecker`. The same test failed because liveness stayed `live` while the assertion required `degraded`. The log is `evidence/health-mutation-fail.log`. The correction was restored and the test passed again. `rg` confirmed `liveness = "degraded"` is back in `control.go`. No defective copy was left in the candidate.

That mutation covered the nested status object. The same test also asserts `ChainHealthChecker` returns `StatusDegraded` while the fence is set. The mutation deleted that branch too, and the process exited on the earlier liveness assertion, so the health-package assertion was not the line that failed. Restoring both files is what the second pass covers.

## What the new test does not prove

It uses `SetPublicationErrorForTest`. It does not fail a directory sync, kill a process, or show that a restarted node recovers. `pkg/chain/crash_test.go` is the existing process-crash suite and was not rerun. Power loss remains `NOT_CLAIMED`.

`CGO_ENABLED=1` race mode was not used. The generator is the heavy job.

## Checks that are narrower than their names

- `evidence/v2ref/props/RESULT.json` says `signatures_checked: false`. `PROPERTY_CHECKS_OK` does not mean the node accepted those transactions.
- `Chain.validateBlock` is documented as a test helper. `AddBlock`, restart, and reorganization do not call it. A test that only calls `validateBlock` does not qualify admission.
- `pkg/health/health_test.go` `TestChainHealthChecker` uses a mock checker, not `ChainHealthChecker`. The new degraded-status assertion is in `cmd/gochain/health_test.go`, which constructs a real chain.
- Many `pkg/utxo` tests build legacy coinbase transactions and call `ValidateTransactionInBlock`. They are not Native V2 hybrid fixtures.
- The independent corruption file rejects the listed mutations of preserved histories. It does not import the node. A shared mistake in header hashing or the subsidy constants would not show up there.
- `pkg/security/real_security_validator.go` can set status `PASS` because a fuzz probe found issues. That is a scanner result. It was not run, and `cmd/gochain` does not import it.

## Not run

Chain package tests, txauth tests, miner tests, mempool tests, storage tests, race, fuzz, distributed profiles, receiver sync, and the full `cmd/gochain` package. Passing the one health test does not requalify those packages.

The XIII generator was not a test of this audit. It was left running.
