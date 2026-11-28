# Native consensus rules

This document specifies Native V1. The separate experimental Native V2 profile is described in the [Native V2 specification](../hardening/NATIVE_V2_SPEC.md).

This document describes the rules enforced by `pkg/consensus` and `pkg/chain` after the hardening changes on top of commit `e21d8b8716d5f3cd25a3be5569d96affd87ff2bd`. It is the normative description of the native proof-of-work chain. Experimental engines are not part of these rules.

## Proof of work

The block hash is a single SHA-256 over the header encoding in `Block.CalculateHash`. It is not double SHA-256. A comment in `Consensus.hash256` that mentions double SHA-256 does not describe the header hash.

Difficulty `D` is an integer exponent, not a Bitcoin compact target.

- Valid range for a mined block: `1 <= D <= 256`. `ValidateProofOfWork` rejects anything outside that range.
- Target integer: `2^(256-D)`.
- A hash is valid only when it is strictly less than the target. A hash equal to the target is invalid.
- Expected work of a valid block: `2^D`. This is `2^256 / target` under the exclusive comparison. It is not `floor(2^256 / (target+1))`, which would apply to an inclusive comparison.
- `D = 0` and `D > 256` contribute zero work and cannot be mined.

## Difficulty adjustment

The authoritative function is `Consensus.ExpectedDifficulty(parent)`. Mining reads it through `Chain.CalculateNextDifficulty`. Validation of a block uses the same function on that block's parent. Collected `blockTimes` do not affect the result.

Let `H` be the height of the block being mined or validated, and let `I` be `DifficultyAdjustmentInterval`.

- `H == 0`: genesis uses difficulty 1 in `createGenesisBlock`. `calculateExpectedDifficulty(0)` returns `MinDifficulty` (default 1).
- Otherwise, if `H` is not a retarget height, the required difficulty is the parent's difficulty.
- Retarget height: `I > 1` and `H >= I` and `H % I == 0`. If `I == 1`, every height `>= 2` retargets.
- The window ends at the parent (`H-1`) and starts `I-1` blocks earlier (`H-I`). The number of inter-block gaps is `I-1`, not `I`. Using `I` would change difficulty even when blocks arrive on time.
- Elapsed time is the difference of header Unix seconds, the value committed in the header hash. If that difference is below 1 second, it is treated as 1 second.
- Expected time is `gaps * TargetBlockTime`.

Expected work of the parent block is `2^old`. The next expected work is that value multiplied by `expected/actual`, after `actual` is clamped so the ratio lies in `[1/factor, factor]`. The encoded difficulty keeps only complete doublings:

```text
new = old + trunc(log2(expected / clampedActual))
```

`trunc` is toward zero. A ratio in `(1/2, 2)` does not change `D`. `factor` is `DifficultyAdjustmentFactor` converted once to a rational `round(factor * 1_000_000) / 1_000_000`. The chain arithmetic after that conversion is integer. The default factor is 2, so the clamp is `[1/2, 2]` and a twofold change moves `D` by 1. Factor 1.1 becomes `1100000/1000000`. `trunc(log2(1.1))` is 0, and that clamp never reaches 2, so `ConsensusConfig.Validate` rejects it. `NetworkDigest` and `ExpectedDifficulty` call `Validate`.

There is no extra ±1 step. Multiplying the exponent by the time ratio is not the rule: that product changes work by much more than the time ratio. `floor(log2)` was rejected because every slow ratio in `[1/2, 1)` would subtract one while the matching speedup would not. The derivation, the quantization residual, and the simulation table are in `docs/hardening/DIFFICULTY_MATHEMATICS.md`.

Bounds: minimum difficulty must be in `1..256`, and maximum difficulty must be in `minimum..256`. The old default maximum `1073741824` is rejected. `RetargetDifficulty` treats a non-positive `actual` as 1 nanosecond and then applies the clamp. The header path still treats a Unix gap below 1 second as 1 second.

Direction:

- Blocks at least twice as fast as the clamped target increase difficulty by at least one, subject to the factor and the bounds.
- Blocks at least twice as slow decrease difficulty by at least one, subject to the same limits.
- On-time blocks, and any ratio that does not complete a doubling, keep the parent difficulty.

The implementation at HEAD multiplied by `actual/expected` and made fast blocks easier. An intermediate formula in this working tree multiplied the exponent by `expected/actual` and then applied a twofold ±1 step. Neither is the current rule. Nodes that mined under either formula are not compatible at the first boundary their history would change. No public network is deployed. Existing chain files are not deleted. A stored genesis that does not commit the current network digest fails closed.

## Fork choice

Each block stores chain work equal to its parent's chain work plus `2^difficulty`. Genesis contributes `2^1 = 2` under the default genesis difficulty.

The canonical chain is the branch with strictly greater chain work. Comparison is on the full branch, not on height and not on the sum of the raw difficulty field.

`GetAccumulatedDifficulty` still returns the historical sum of header difficulty values, with genesis contributing 0. That sum is not the fork-choice metric. Callers that need fork choice must use `Chain.ChainWork`.

Equal chain work does not replace the canonical tip. Two honest nodes that see equal-work blocks in opposite orders can differ until one branch gains more work. `TestIndependentNodesConvergeOnHeavierChain` covers that later step.

`MaxReorgDepth` (default 10) is not a fork-choice limit. `AddBlock` does not reject a heavier branch for exceeding it. `CleanupMemory` is disabled and deletes nothing: the old implementation dropped in-memory indexes that fork choice still needs. `IsBlockFinal` reports local confirmation depth behind the canonical tip, plus an optional local checkpoint at that horizon. It does not sum work, it does not use the raw difficulty sum, and it does not block a heavier valid fork.

## What is not a consensus rule

- Hybrid and proof-of-stake validation. `HybridConsensus.ValidateBlock` returns an error for every non-PoW mode. The node in `cmd/gochain` constructs `consensus.NewConsensus` only.
- A non-zero nonce. It is not a signature.
- A prefix of a block hash. It is not a validator identity.
- Checkpoint maps. They are local and empty unless an operator adds one. A checkpoint mismatch rejects a block in `ValidateBlock`. That is an operator-configured freeze, not a network-wide rule, unless every node is given the same checkpoint out of band.
- Mempool admission.

## Issuance

Development-network parameters only. See `docs/hardening/MONETARY_POLICY.md`. Genesis pays `GenesisAllocation` exactly (devnet 5). Every later coinbase pays at most `AuthorizedSubsidy(height) + fees`, where fees are computed from input and output values on the candidate branch. The devnet post-genesis subsidy is `1000000` and does not change. Unpaid subsidy is not created. Unpaid fees are not recreated. The declared `Fee` field is not the cap.

The genesis previous hash is `NetworkDigest`, not 32 zero bytes and not the monetary digest alone.

## Known rule gaps

These are open. They are not silently treated as settled.

- Sighash version 1 is in `docs/hardening/TRANSACTION_AUTHORIZATION.md`. `Consensus.ValidateBlock` still does not verify signatures. `Chain.applyBlock` does, through `ValidateBlockTransactions`, on `AddBlock`, reorganization, and startup replay. `Chain.validateBlock` is not an acceptance path.
- Merkle leaves are `CalculateHash`. An identical adjacent pair is rejected. `docs/hardening/CANONICAL_SERIALIZATION.md` describes the split that this replaced.
- Header timestamps may be equal. The header commits `Timestamp.Unix()` seconds. `ValidateBlock` and canonical load call `SetCanonicalTimestamp`, which replaces the value with `time.Unix(seconds, 0).UTC()` before proof-of-work, the future window, retarget, or storage observe it. Validation compares those seconds, not nanoseconds and not a monotonic clock. Only a strictly earlier second is rejected. A timestamp more than 7200 Unix seconds ahead of the local clock is rejected. The retarget already used Unix seconds, so the earlier nanosecond ordering bug did not change retarget arithmetic. The future window is still the local wall clock, not a median of peer clocks.
- The future-time limit is `time.Now() + 2h` on the validating machine. Two nodes with skewed clocks can disagree. This is a local acceptance policy, not a committed median-time rule.
- `GetAccumulatedDifficulty` sums raw difficulty exponents from height 1. Genesis contributes 0. That number is not computational work and is not fork choice. Fork choice uses `Chain.ChainWork`, the arbitrary-precision sum of `2^D`.
- `IsBlockFinal` is local confirmation depth. It is not irreversible proof-of-work finality. See the fork-choice section.
- The only accepted header version is 1 (`SupportedHeaderVersion`). Any other version fails closed in `Header.IsValid`, before proof-of-work. There is no version-bit upgrade. Startup replay of a canonical header with another version fails and does not delete the file.
- Startup recomputes Merkle roots and, from height 1, re-runs `ValidateBlock`. Genesis is not mined.
