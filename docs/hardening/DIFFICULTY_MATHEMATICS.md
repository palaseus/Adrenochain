# Difficulty mathematics

Status: native-chain rule in this working tree. The adjustment was changed again after the earlier `floor(old * expected / actual)` formula. Both formulas are consensus-breaking relative to commit `e21d8b8716d5f3cd25a3be5569d96affd87ff2bd`. No new target encoding was added. The simulation below is not a live mining measurement.

## Model

Difficulty `D` is an integer exponent.

```text
target = 2^(256-D)
work   = 2^D
```

`hashLessThan` is strict. A hash equal to the target is invalid, so the expected work of a valid block is `2^256 / target`, which is `2^D`. It is not `floor(2^256 / (target+1))`.

A valid mined block has `1 <= D <= 256`. `ConsensusConfig.Validate` rejects a minimum of 0 and a maximum above 256. The old default maximum `1073741824` is not a network config. `D = 0` and `D > 256` contribute zero work if they are passed to `BlockWork` directly.

The probability that one hash succeeds is `target / 2^256 = 2^(-D)`, ignoring the negligible exclusive-boundary difference of one value. Expected hashes per block are `2^D`. If hashpower is constant, expected block time is proportional to expected work.

## Why the exponent must not be multiplied by the time ratio

The previous formula in this program was `newD = floor(oldD * expected / actual)`. That moves `D` in the right direction, and it is what `docs/adr/0001-native-pow-fork-choice.md` originally recorded. It is not the work adjustment. Work is exponential in `D`, so multiplying the exponent by a time ratio multiplies work by far more than that ratio. Old `D = 8` and a twofold speedup became `D = 16`, which multiplies work by `2^8 = 256`, not by 2.

The required relationship is on expected work:

```text
newWork / oldWork = expectedTime / actualTime
```

With `work = 2^D`:

```text
newD = oldD + log2(expectedTime / actualTime)
```

Only integer `D` exists. The encoded result keeps complete doublings and discards the fraction.

## Encoded rule

`RetargetDifficulty` clamps `actual` so `expected/actual` lies in `[1/factor, factor]`. The factor float is converted once by `factorRational`. Later arithmetic is integer. `actual <= 0` is treated as 1 nanosecond inside `RetargetDifficulty`, then the clamp applies. `ExpectedDifficulty` separately treats a header Unix gap below 1 second as 1 second, because the header commits `Timestamp.Unix()` and not nanoseconds.

```text
shift = trunc(log2(expected / clampedActual))   toward zero
newD  = clamp(oldD + shift, min, max)
```

`trunc` toward zero was chosen instead of `floor`. Every ratio in `[1/2, 1)` has `floor(log2) = -1`, so any slowdown would halve work while a matching speedup below 2× would not move `D`. That ratchet is not the rule. A ratio in `(1/2, 2)` leaves `D` unchanged. Exact powers of two move by their exponent: ratio 2 is +1, ratio 1/4 is -2, ratio 4 is +2.

There is no extra ±1 step when the clamp leaves `D` unchanged. That step was removed. It existed only to force a move under the old exponent-multiplication formula.

Default factor 2 becomes 2/1. A twofold speedup or slowdown moves `D` by 1. A smaller change, including 10%, does not. Factor 1.1 becomes 11/10. `trunc(log2(1.1)) = 0` and `trunc(log2(1/1.1)) = 0`, and the clamp never reaches 2, so that factor cannot move integer `D`. `Validate` rejects it. The choice to keep the exponent instead of a higher-precision target is `docs/adr/0002-integer-exponent-retarget.md`.

Truncation undershoots. A speedup is never encoded harder than the greatest complete doubling at or below the ideal ratio, and a slowdown is never eased by a fractional halving. The residual can sit just below 2× and then stick, because the next epoch is no longer far enough from the target to complete another doubling.

## Window

`ExpectedDifficulty(parent)` is the only retarget used by validation and by `Chain.CalculateNextDifficulty`. Collected `blockTimes` are not an input.

Let `H` be the height being checked and `I` the interval.

- Height 0 uses difficulty 1 in `createGenesisBlock`.
- A non-retarget height copies the parent difficulty.
- Retarget when `I > 1` and `H >= I` and `H % I == 0`. If `I == 1`, every height `>= 2` retargets.
- The window ends at the parent and starts `I-1` blocks earlier. The gap count is `I-1`.
- Elapsed time is the difference of header Unix seconds on that parent branch.
- Expected time is `gaps * TargetBlockTime`.

Zero or negative elapsed time becomes 1 second at this layer. The same Unix second with a non-zero nanosecond field still counts as 1 second. `TestSameUnixSecondCountsAsOneSecond` locks that: interval 2, target 10s, factor 4, parent difficulty 8, timestamps Unix 1000 and Unix 1000 plus 500ms, next difficulty 10.

## Known answers

`TestRetargetDirection` and `TestRetargetFactorClampAndExponentStep`. Times are durations.

| Old | Actual | Expected | Factor | Result |
| --- | --- | --- | --- | --- |
| 8 | 10s | 20s | 4 | 9 |
| 8 | 40s | 10s | 4 | 6 |
| 8 | 10s | 10s | 4 | 8 |
| 8 | 1s | 10s | 4 | 10 |
| 8 | 1s | 10s | 16 | 11 |
| 1 | 5s | 10s | 1.1 | 1 |
| 10 | 10s | 12s | 1.1 | 10 |
| 4 | 40s | 10s | 1.1 | 4 |
| 8 | 11s | 10s | 4 | 8 |
| 1 | 100s | 10s | 4 | 1 |
| 250 | 1s | 1h | 4 | 252 |
| 255 | 1s | 1h | 4 | 256 |

Parent branch, interval 2, target 10s, factor 4, parent difficulty 1 (`TestExpectedDifficultyUsesParentBranch`):

- Parent Unix 1001, ancestor 1000: next difficulty 3.
- Parent Unix 1040, ancestor 1000: next difficulty 1.

Chain work in `TestForkChoiceReorganizesToGreaterWork`: a difficulty-1 branch whose stored work is 10 (genesis work 2 plus four more work-2 blocks) loses to a branch of work 12 (genesis 2, parent 2, child difficulty 3 contributes 8). The older vector that used child difficulty 4 and work 20 described the exponent-multiplication retarget. It is obsolete.

## Simulation

`pkg/consensus/difficulty_sim_test.go` advances a fixed hashrate for whole epochs by `blockTime = target * 2^(D-start) * den / num` and calls `RetargetDifficulty`. It does not run the miner.

| Scenario | Start | Hashrate | Factor | Encoded difficulties |
| --- | --- | --- | --- | --- |
| Constant | 8 | 1/1 | 4 | 8, 8, 8, 8 |
| Double | 8 | 2/1 | 4 | 9, 9, 9 |
| Half | 8 | 1/2 | 4 | 7, 7, 7 |
| Tenfold faster | 8 | 10/1 | 16 | 11, 11, 11 |
| Tenfold slower | 8 | 1/10 | 16 | 5, 5, 5 |
| Tenfold faster, tight clamp | 8 | 10/1 | 4 | 10, 11, 11 |
| Oscillating 2× then 1/2 | 8 | absolute | 4 | 9, 7, 9, 7 |

Work at difficulty 11 equals work at difficulty 8 shifted left by 3 (`8×`). The 10× increase therefore leaves a 10/8 residual and does not step again when the factor allows three steps. With factor 4 the first epoch takes two steps (8 → 10, `4×` work) and the next epoch takes one more (→ 11), then stops. A year-long window at factor 4 from difficulty 8 encodes 6. `actual <= 0` matches the 1-nanosecond result, which is 10.

`TestRetargetMakesFastBlocksHarderOnChain` and `TestRetargetIsStableAcrossRestart` expect next difficulty 3 and the same chain work after `NewChain`.

## Default factor 2

`TestDefaultFactorTwoMultiEpoch` uses `DefaultConsensusConfig`: factor 2, interval 2016, target 12s, minimum 1, maximum 256. One call of `RetargetDifficulty` from difficulty 8 moves by the expected step: stable 0, twofold either direction ±1, tenfold either direction still ±1, a change just under twofold 0, and a thousandfold slowdown still −1 because the factor clamps the ratio at 2. Six alternating twofold epochs return to 8. Twenty tenfold speedups from 250 stop at 256. Ten tenfold slowdowns from 2 stop at 1.

Changing the factor to 4 changes `NetworkDigest`. Two nodes with different factors are not the same network.

A quantized exponent cannot represent a 10% work change, or the residual between 2× and the next power of two. With factor 2 the largest move in one period is one exponent, so work changes by 2× even when the observed rate changed by 10×. Hashrate can therefore oscillate by one exponent when it alternates across the twofold boundary. After an abrupt drop to the clamp, block production stays slow until later periods walk `D` back one step at a time. At the minimum, further slowdowns do not make the target easier. At the maximum, further speedups do not make it harder.

`TestDefaultFactorMovesMinedChain` mines eight blocks at one-second spacing with factor 2 and interval 4. Difficulty becomes 2 at height 4 and 3 at height 8. Restart reports the same next difficulty. A 2016-block mined retarget was not executed.

## Not ported

`HybridConsensus.calculateExpectedDifficulty` is still the inverted ratio. `cmd/gochain` does not construct that engine. Non-PoW hybrid validation returns an error. Do not point the node at it.
