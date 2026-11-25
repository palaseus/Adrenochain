# Test vectors

These are the known answers enforced by tests. Times are durations. Difficulty values are the integer exponent.

## Work

From `TestBlockWorkMatchesExclusivePowerOfTwoTarget`:

| Difficulty | Work |
| --- | --- |
| 0 | 0 (unrepresentable) |
| 1 | 2 |
| 4 | 16 |
| 257 | 0 |

`work(4) = 2^256 / 2^(256-4)`.

## Target boundary

Difficulty 1 target is 32 bytes whose first byte is `0x80` and whose remaining bytes are `0x00` (`2^255`). `hashLessThan` is false for that exact target and true for the same bytes with the first byte changed to `0x7f`. Test: `TestTargetComparisonIsExclusive`.

## Retarget

`RetargetDifficulty` in `TestRetargetDirection` and `TestRetargetFactorClampAndExponentStep`:

`new = old + trunc(log2(expected/clampedActual))` toward zero. The rows that used to list 16, 2, 32, and a ±1 step are obsolete.

| Old | Actual | Expected | Min | Max | Factor | Result | Why |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 8 | 10s | 20s | 1 | 256 | 4 | 9 | work doubles |
| 8 | 40s | 10s | 1 | 256 | 4 | 6 | work divides by 4 |
| 8 | 10s | 10s | 1 | 256 | 4 | 8 | on time |
| 8 | 1s | 10s | 1 | 256 | 4 | 10 | 10× clamped to 4×, two steps |
| 8 | 1s | 10s | 1 | 256 | 16 | 11 | unclamped trunc(log2(10)) = 3 |
| 4 | 6s | 12s | 1 | 256 | 2 | 5 | default factor, work doubles |
| 4 | 24s | 12s | 1 | 256 | 2 | 3 | default factor, work halves |
| 1 | 5s | 10s | 1 | 256 | 1.1 | 1 | factor 1.1 cannot move D and is rejected by Validate |
| 10 | 10s | 12s | 1 | 256 | 1.1 | 10 | same |
| 4 | 40s | 10s | 1 | 256 | 1.1 | 4 | same |
| 8 | 11s | 10s | 1 | 256 | 4 | 8 | slowdown below 2× must not halve work |
| 1 | 100s | 10s | 1 | 256 | 4 | 1 | already at the floor |
| 250 | 1s | 1h | 1 | 256 | 4 | 252 | clamp allows two steps, not the cap |
| 255 | 1s | 1h | 1 | 256 | 4 | 256 | cap |

## Parent branch

`TestExpectedDifficultyUsesParentBranch`: interval 2, target 10s, factor 4, parent difficulty 1.

- Parent timestamp 1001, ancestor 1000: next difficulty 3.
- Parent timestamp 1040, ancestor 1000: next difficulty 1.

The two parents are different blocks at height 1. The result does not depend on which one is canonical.

## Chain

`TestRetargetMakesFastBlocksHarderOnChain` builds those two cases through `Chain.AddBlock` and `CalculateNextDifficulty`.

`TestForkChoiceReorganizesToGreaterWork`: a difficulty-1 branch has chain work 10. A branch whose second block has difficulty 3 has chain work 12 (genesis 2, parent 2, child 8) and becomes canonical. The light coinbase balance becomes 0. The heavy coinbase values are the devnet subsidy. Restart from the same store keeps the heavy tip. `MaxReorgDepth` on that chain is 1.

## Monetary

Devnet allocation 5, post-genesis subsidy 1000000, no halving, no ceiling. Tests in `pkg/chain/monetary_test.go`: over-claim rejected, two same-script coinbases at different heights have different ids, forged `Fee` does not raise the cap, output-sum overflow and fee-sum overflow rejected, paying one below the subsidy leaves that unit uncreated, height 2 of a one-unit halving policy accepts a zero coinbase and rejects another unit, a heavier sibling that pays subsidy+1 is rejected and the light tip remains. `TestNetworkIdentityFollowsMonetaryPolicy`: genesis previous hash equals `NetworkDigest`, a renamed policy changes it, and target block time 30s differs from the 10s test config.

## Canonical identifier

`TestCanonicalTransactionVector`: `ffe4370463deb3e74311331cb618727332f9822757bb2abf0c7f2d2dd14dd072`.

`TestCanonicalPreimageSeparatesAmbiguousFields`: the legacy transaction collision and the legacy previous-hash/Merkle collision are distinct under version 1.

## Difficulty simulation

Not live mining. `TestDifficultySimulationConstantAndStepChanges` and `TestDifficultySimulationOscillationAndExtremes`. Full table in `docs/hardening/DIFFICULTY_MATHEMATICS.md`. Constant hashrate stays at 8. Double goes to 9 and stays. Half goes to 7 and stays. Tenfold at factor 16 goes to 11 or to 5. Tenfold at factor 4 goes 10, then 11, then stays. Oscillation is 9, 7, 9, 7.

`TestEqualWorkKeepsFirstCanonicalChain`: the second height-1 block is stored and does not become the tip.

`TestReorgPersistenceFailureKeepsPriorState`: a forced `StoreChainState` error during the heavier reorganization leaves height, tip, and UTXO stats unchanged. The same block is adopted after the error is cleared.

`TestIndependentNodesConvergeOnHeavierChain`: two processes are not used. Two `Chain` values with separate storage, fed the same blocks in opposite orders, finish on the same tip, the same chain work, and the same heavy-tip balance. The light-tip balance is 0 on both.

## PDF commitment v1

`TestPDFCommitmentVector`. This is not a native-chain consensus vector.

Inputs: base transaction version 1, fee 7, lock time 0, no inputs or outputs; document hash 32 bytes of `0x11`; content hash 32 bytes of `0x22`; size 9; type `application/pdf`; name `note.pdf`; upload time Unix `1700000000` seconds plus `123456789` nanoseconds, UTC; metadata title `Note`, author `Ada`, subject `s`, description `d`, page count 2, file size 9, uploader `ada`, keywords `b` then `a`, tag `t`, custom fields `a=1` and `b=2`.

Commitment: `1852cf8a9eea66618da9f9f9c0a6aa4d32cd45afd8230c4dd8909f138d115121`.
