> Continuation X status: [current report](CONTINUATION_X.md), [gates](RELEASE_QUALIFICATION.md), [four-hour result](FOUR_HOUR_FINAL.md), [operator runbook](MULTI_HOST_RUNBOOK.md). Earlier checkpoint/status statements below retain their historical scope and are superseded for current readiness.

# Difficulty adjustment investigation

Difficulty `D` means expected work `2^D`. `RetargetDifficulty` clamps the expected/actual ratio to the adjustment factor, then adds `trunc(log2(expected/clamped))` toward zero. A ratio in `(1/2, 2)` leaves `D` unchanged. The factor is part of `NetworkDigest`. Devnet rejects consensus overrides. A custom profile is a different network.

## Devnet profile

Interval 2016, factor 2, target 12 seconds, minimum difficulty 1, maximum 256. Height 2 is not an adjustment boundary. `TestDefaultProfileRetargetsOnItsOwnInterval` and `TestDefaultFactorTwoMultiEpoch` check that. A one-second window against a 12-second target is clamped to a twofold speedup, so the exponent moves by 1. Tenfold faster is the same +1, because the factor is 2. Work at difficulty 2 is `2^2`.

## Custom endurance profile

The transactional script uses factor 4, interval 2, and a 10-second target. This is not devnet. Its digest in the continuation VI run was `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e`. The devnet digest stayed `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`.

Interval 2 means every even height is an epoch. The measured gap is one block: parent Unix time minus grandparent Unix time, and a non-positive gap is clamped to 1 second. Expected time is 10 seconds. A 1-second gap is faster than `expected/factor` (2.5 seconds), so the ratio is clamped to 4 and `trunc(log2(4))` is +2.

`TestCustomProfileOneSecondBlocksClimbByTwo` starts at difficulty 1 and records 3, 5, 7, 9. Work at difficulty 9 is `2^9`, not `2^18`.

## The reported climb from 3 to 21

Continuation VI observed 16 difficulty changes and a final difficulty of 25 on that custom profile. The first saved event, in `artifacts/hardening/verification/endurance/tx-retarget.json`, is one epoch:

- height 4
- parent difficulty 1
- accepted difficulty 3
- actual 1 second
- expected 10 seconds

A move from 3 to 21 is not one adjustment and it is not a 262144-fold change in a single epoch. It is several epochs. From difficulty 1, ten successive +2 epochs would reach 21, and twelve would reach 25. Sixteen changes whose shifts sum to +24 (final difficulty 25) average 1.5 per change. That fits early clamped-fast epochs of +2 and later epochs with a smaller shift once the single-threaded miner no longer finishes blocks in one second. The VI artifact stored only the first change, plus the stderr count of 16. It did not store the other fifteen epochs, so this note does not invent them.

`cmd/devnet-txwork retarget` now writes every epoch: height, parent and anchor hashes, old and new difficulty, old and new work (`2^D`), actual and expected seconds, the expected/actual ratio, the applied shift, the clamp (`clamped_fast`, `clamped_slow`, or `unclamped`), and the Unix timestamps. It still fails if the stored difficulty disagrees with `ExpectedDifficulty`, and it still fails if difficulty never changes. The next measured run is the source of the full trace. The algorithm is unchanged.

No consensus-breaking retarget redesign is proposed. The custom profile is aggressive because its window is one block and its factor allows a fourfold clamp. The devnet window is 2016 blocks and its factor is 2.

## Independent simulation

`tools/protocolref/adreno_ref.py` simulates retarget epochs with integer nanoseconds. It does not import the Go consensus package and it does not mine. `TestRetargetSimulationMatchesReference` checks every stored event against `RetargetDifficulty`. The corpus is `testdata/protocol/retarget-sim-v1.json`. An earlier draft of the simulator indexed the parent as the window anchor when the gap was one block, and every custom scenario climbed without bound. That was a simulator bug. The numbers below are from the corrected corpus.

Devnet, 4032 blocks, two epochs (heights 2016 and 4032):

| Scenario | Final difficulty | Shift sum |
| --- | --- | --- |
| stable | 1 | 0 |
| twofold faster | 2 | 1 |
| twofold slower | 1 | 0 |
| tenfold faster | 3 | 2 |
| tenfold slower | 1 | 0 |
| shock then restore | 1 | 0 |
| oscillate | 1 | 0 |
| same Unix second | 3 | 2 |

Two devnet epochs cannot show full recovery from a tenfold speedup. The factor allows only +1 per epoch. A slowdown at difficulty 1 cannot move, because the minimum is already 1. Same-second timestamps keep requesting a faster target. Equilibrium for a 1-second block against a 12-second target is near difficulty 5, one step per 2016 blocks. This run stopped at 3.

Custom profile, 64 blocks, 32 epochs:

| Scenario | Final difficulty | Shift sum |
| --- | --- | --- |
| stable | 1 | 0 |
| twofold faster | 2 | 1 |
| twofold slower | 1 | 0 |
| tenfold faster | 4 | 3 |
| tenfold slower | 1 | 0 |
| shock then restore | 1 | 0 |
| oscillate | 1 | 0 |
| same Unix second | 65 | 64 |

Same-second mining on the custom profile adds 2 every epoch and does not recover inside this run. That is the specified clamp, not a single-step jump from difficulty 3 to 21. The endurance log line `RETARGET old=3 new=21 at=10s` compares difficulty at the start of the window with difficulty ten seconds later. It is not one retarget step. The full epoch trace for the one-hour run is written only when that script finishes.