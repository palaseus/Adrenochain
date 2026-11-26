# When a ten-second target took twelve minutes

**QUALIFIED_NATIVE_PROTOCOL: UNCHANGED.** This work reads archived history and simulates alternatives outside the native build.

## What the chain and the sampler say

| Clock and event | Count | Min | Median | Mean | p90 | p95 | p99 | Max | Population variance |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Adjacent canonical header times, excluding genesis | 537 | 0 | 11 | 26.87 | 60 | 98 | 255 | 722 | 3,281 s² |
| Node 0 sampled tip update | 377 | 10 | 20 | 38.07 | 80 | 120 | 340 | 723 | 4,249 s² |

Thirty subsequent headers share a second with their parent. The fixed genesis predates the experiment by years and is recorded separately. The sampler mostly polled every 10 seconds and often saw multiple blocks at once, including one 19-height jump. Node 0's sampled positive height updates and tip updates coincide in this series. This does not rule out branch changes between samples or on the other nodes.

The 722-second header gap is from heights 453 to 454. Their exponents were 27 and 25. The 723-second sampled gap ends when height 453 becomes visible. This ordering is consistent with the miner spending much of the time at exponent 27 before constructing height 454. Local logging lacks per-candidate attempt counts, monotonic start and completion, and interruption records with sufficient attribution to prove that causal claim. Partition and restart records capture imposed interruptions, while the longest gap occurred well after those scheduled faults. [Timing output](../../artifacts/hardening/verification/xi/historical-timing.json) · [Fault and final evidence](../../docs/hardening/FOUR_HOUR_FINAL.md)

## Existing mathematics

A non-genesis block of exponent d requires the first d hash bits to be zero and adds work 2^d. The development range is 1–256. Genesis uses the configured initial exponent and its fixed identity. For a candidate at height h the parent exponent persists except at positive multiples of the interval I. At an epoch, compare parent timestamp h−1 against height h−I, in whole Unix seconds, with a one-second floor. For I greater than one, the span covers I−1 timestamp differences and the target is (I−1) times the configured interval. I=1 uses one gap once a prior timestamp exists. Clamp actual duration to expected/factor through expected×factor with integer nanosecond division. Add trunc(log₂(expected/clamped actual)) toward zero, then saturate to the configured exponent bounds. The timestamp policy permits equality, rejects backward headers and bounds future time at validation. It therefore depends on the verifier's clock near the future boundary. The mining candidate fixes its timestamp before the nonce search.

The qualified profile has I=2, factor 4 and a ten-second target. The independent reference reproduces the quantization and clamps, including shifts of ±2. The replay found 55 +2, 40 +1, 90 unchanged, 40 −1 and 44 −2. The maximum exponent was 28. The duration conversion of very large timestamp spans deserves range review before a new profile permits such spans. The retained range exercises no duration overflow. [Native math](../../pkg/consensus/difficulty.go) · [Independent reference](../../tools/protocolref/adreno_ref.py) · [Timestamp policy](../../docs/hardening/TIMESTAMP_POLICY.md)

## Comparative simulations

Eight deterministic seeds across 2,760 trials. The reference passes four frozen retarget vectors and a 100,000-draw exponential sanity check. Mining uses integrated exponential work at a piecewise constant aggregate hash rate. The creation clock, solution-time proxy, jitter and bounded forward/backward selections are modeled as separate timestamp inputs. Scenarios include stable, growth, 2×/10×/100× shocks, dominant miner loss, outage, switching, burst and prolonged low hash rate. The output retains each run, including right-censored cases at the finite 172,800-second horizon. The alternative-family models are float approximations for comparison only.

| Exponent window, clamp 4 | Stable median of trial means | Stable median trial p99 | Worst completed interval after 100× loss |
|---|---:|---:|---:|
| 2 | 24.05 s | 206.43 s | 18,411 s |
| 16 | 10.27 s | 47.65 s | 4,187 s |
| 64 | 10.17 s | 46.22 s | 5,768 s |
| 2016 | 10.17 s | 46.22 s | 6,716 s, all eight trials censored |

For window 2, bounded backward timestamp selection raised the stable median of trial means to 43.73 seconds and the worst completed gap to 55,487 seconds. The comparable creation-clock figures were 24.05 and 2,289 seconds. This is sensitivity to the modeled timestamp rule and shared clocks. It does not reproduce an attack against Adrenochain. The last column is the worst completed interval in the shock scenario, including either side of the shock. The long window had no modeled recovery in eight 100× loss trials. Window 2 oscillated even at stable hash rate. A 16- or 32-block window is worth a second study with measured clocks and miner interruptions. No adjustment can occur during a complete outage, and any block-driven design must produce an eligible block before that block can drive another update. Censoring, one-miner abstraction, hardware variability, forks and validation limits prevent direct network prediction. [Trial definitions and seed inventory](../../artifacts/hardening/verification/xi/simulation/run.json) · [All profile aggregates](../../artifacts/hardening/verification/xi/simulation/comparison.json)

Bitcoin fixes adjustment windows and clamps aggregate elapsed time, giving slow shock response. DigiShield-style per-block updates damp and clamp the latest observation, with clock and small-sample sensitivity. LWMA weights recent solve estimates for faster reaction and demands careful timestamp bounds. ASERT relates cumulative time to expected schedule and a half life, avoiding epoch jumps but depending on its anchor and timestamp assumptions. No reference code was imported. The independently implemented models are not compatible implementations of those protocols. [Bitcoin Core](https://github.com/bitcoin/bitcoin/blob/master/src/pow.cpp) · [Dogecoin reference](https://github.com/dogecoin/dogecoin/blob/master/src/dogecoin.cpp) · [LWMA author description](https://github.com/zawy12/difficulty-algorithms/issues/3) · [ASERT specification](https://bitcoin-cash-node.gitlab.io/bchn-sw/bitcoincash-upgrade-specifications/2020-11-15-asert/)

A finer integer target could reduce quantization. Specify canonical encoding and target comparison first. With an exclusive target T the exact expected trials are 2²⁵⁶/T. Integer chain scoring needs a separately specified rounding and accumulation rule. Changing representation, scoring, timestamps or retarget affects block validity or fork choice and needs versioned activation, migration tests, reference vectors and new distributed qualification. A median-time floor or candidate refresh also needs explicit clock and miner semantics. Prepare opt-in instrumentation in a separate research binary with one bounded record per candidate. Capture monotonic candidate creation/search/solution/abandonment, attempts and workers, header timestamp, starting/ending tip, transaction count, canonical outcome and cancellation reason.

```bash
python3 research/consensus-performance/historical.py /tmp/adreno-tx-endurance.KHfYoV
python3 scripts/resource-guard.py python3 research/consensus-performance/simulate.py --output /tmp/adreno-sim-replay --blocks 8192 --seeds 8
```
