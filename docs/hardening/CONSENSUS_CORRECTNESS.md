# Consensus correctness

## Problem

`Consensus.calculateExpectedDifficulty` computed `adjustmentFactor = actual/expected` and `new = uint64(float64(old) * adjustmentFactor)`. `adjustDifficulty` did the same to an in-memory counter that started at `MinDifficulty` and was not the value validators read from headers. `GetDifficulty` returned that counter. `CalculateNextDifficulty` returned `GetDifficulty`. Validators and miners did not share one function, and the shared formula moved difficulty the wrong way.

Difficulty means the exponent in `target = 2^(256-difficulty)`. Confirmed in `calculateTarget`.

## Change

`ExpectedDifficulty(parent)` is the only retarget. `GetDifficulty`, `GetNextDifficulty`, `GetTarget`, and `Chain.CalculateNextDifficulty` read it from the canonical tip. `UpdateDifficulty` only records durations and refreshes the cache. Validation uses the provided parent, so a side branch is not retargeted from the canonical height index.

Arithmetic is integer after the configured factor is converted to a rational with scale `1_000_000`. The default factor is 2. A factor of 1.1 cannot move difficulty and is rejected. One difficulty unit doubles the work. See `docs/protocol/CONSENSUS_RULES.md`.

Effective difficulty cannot exceed 256. Higher configured maxima are not representable.

## Tests

`pkg/consensus/difficulty_test.go` and `TestRetargetMakesFastBlocksHarderOnChain`.

`go test ./pkg/consensus/ -count=1` exit 0 after the change.

## Limits

`HybridConsensus.calculateExpectedDifficulty` is unchanged and still inverted. It is not used by the node. Header timestamps use Unix seconds. The future-time check uses the local clock.
