# ADR 0002: Keep integer-exponent difficulty and require a twofold adjustment

## Status

Accepted for the development network. This changes `NetworkDigest` for any config that used the old default factor or the old unrepresentable maximum.

## Context

The target is `2^(256-D)` and the expected work is `2^D`. The encoded adjustment is

```text
newD = oldD + trunc(log2(expectedTime / clampedActualTime))
```

with truncation toward zero. The clamp keeps the time ratio inside `[1/factor, factor]`. A ratio in `(1/2, 2)` has `trunc(log2) = 0`.

The previous default factor was 1.1. That clamp never reaches 2, so integer `D` never moved. `RetargetDifficulty` still returns that result for factor 1.1. `ConsensusConfig.Validate` now rejects it, and `NetworkDigest` and `ExpectedDifficulty` call `Validate`.

## Alternatives

### A. Integer exponent, factor at least 2

Chosen. The minimum representable work change is a doubling or a halving. Factor 2 is the smallest clamp that can produce `trunc(log2) = ±1`. The default factor is 2, so one retarget moves `D` by at most 1. A tenfold hashrate change is still one step. A change below twofold, including the old 1.1 window, leaves `D` unchanged. There is no hidden fractional accumulator. Oscillation of one exponent is possible when timestamps sit on the twofold boundary. That step is the representation's resolution, not an extra policy.

`MaxDifficulty` must be in `MinDifficulty..256`. The old default `1073741824` was not a representable exponent. Proof-of-work already clamped it to 256, but the value was inside `NetworkDigest`, so two configs with the same effective cap and different stored maxima were different networks. The default maximum is now 256. `MaxDifficulty` 0 is not accepted. It used to mean "clamp to 256" while remaining a distinct digest.

### B. Higher-precision target

Not chosen. A full-width or compact target could move work by less than a factor of two. That is a new consensus encoding, a new work function, and a new comparison rule. Copying Bitcoin `nBits` would import its mantissa quirks without matching this chain's exclusive power-of-two target. The development network can retarget with the exponent it already validates. A finer target needs its own record and vectors before it replaces this rule.

## Consequences

- Default config: factor 2, maximum difficulty 256, target time 12s, interval 2016.
- Factor 1.1 remains a known answer of the pure function and is not a valid network config.
- Nodes that stored a genesis under the old default digest fail closed. Their files are not deleted.
- `TestDefaultRetargetCanChangeDifficulty` checks a twofold speedup, a twofold slowdown, a tenfold speedup clamped to one step, and rejection of factor 1.1 and of maximum 1073741824.
