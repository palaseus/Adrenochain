# Timestamp policy

Native acceptance uses the validating node's local wall clock. `maxFutureSeconds` is 7200. `FutureTimestamp` rejects `blockUnix > nowUnix + 7200`. Equal Unix seconds are allowed. Only an earlier second than the parent is rejected.

The comparison is not part of the block hash. A block rejected for being ahead of the window is not permanently invalid. The next `ValidateBlock` reads the clock again. `TestFutureRejectionIsTemporary` accepts the same header once `now` advances by one second. `Consensus.now == nil` uses `time.Now`. `TestConsensusClockIsLocal` checks an injected clock and the nil clock.

`Chain` also calls `FutureTimestamp` with `time.Now()` before proof-of-work on its direct validation path. `AddBlock` uses `Consensus.ValidateBlock`, which checks proof-of-work first and then the future window. Production does not expose a clock override.

## What was not changed

Median-time-past was not added. A peer-derived clock was not added. Either rule would be a consensus change and would need an architectural decision that names the trust assumption. M9 stays open: two honest nodes with wall clocks more than 7200 seconds apart can disagree on whether a header is currently acceptable. After the earlier node's clock enters the window, the same header can be accepted without a change to its bytes.

Restart does not store the rejection. A header that was only early becomes eligible on the next validation if the local clock has caught up. Retarget uses the Unix seconds committed in the headers, not the local clock at validation time, so a block that is accepted later still contributes the timestamp it mined.

No two-process experiment with `libfaketime` or skewed system clocks was run. The unit tests cover the predicate. They do not measure operating-system clock discipline.

Consensus behavior of the 7200-second local window is unchanged.