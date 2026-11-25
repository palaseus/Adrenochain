# ADR 0001: Native proof-of-work fork choice

## Status

Accepted for the native chain in this working tree. Not deployed.

## Context

`Chain.AddBlock` rejected every block that did not extend the tip. Difficulty was an exponent (`target = 2^(256-D)`) but the retarget multiplied by `actual/expected`, which rewards faster blocks with a lower exponent. The in-memory difficulty counter and `ExpectedDifficulty` were different functions.

## Decision

- One retarget function, `Consensus.ExpectedDifficulty(parent)`, integer arithmetic. The first formula recorded here, `new = floor(old * expected / actual)`, was replaced. The current formula is in the Revision section. The effective maximum exponent is 256.
- Fork choice is the sum of `2^difficulty`. Strictly greater work wins, including a shorter chain. Equal work keeps the current canonical tip.
- `MaxReorgDepth` does not reject a heavier chain.
- `StoreChainState` is the commit marker. The live UTXO set is published after it.
- Hybrid non-PoW validation fails closed. The node does not construct that engine.

## Revision

Continuation II replaced the exponent product. The current native formula is `new = old + trunc(log2(expected/clampedActual))` toward zero, with no ±1 step. Work, not the exponent, is what the time ratio scales. The fork-choice bullets above are unchanged. Coinbase value is now the devnet schedule in `docs/hardening/MONETARY_POLICY.md`, not an open decision to leave uncapped. `GetAccumulatedDifficulty` still returns the raw sum and is not fork choice.

## Consequences

Development chains mined under the inverted retarget, under exponent multiplication, or under the earlier un-length-prefixed identifiers must not be migrated in place. `NewChain` rejects a genesis that does not commit `NetworkDigest` and does not delete the files. No public network is deployed.
