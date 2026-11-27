# Test integrity review

No test was executed. The notes below come from reading production call sites and the test entry points that call them. A passing suite, including any earlier suite, is not evidence for the functions those tests do not call.

## Native tests that can stay green while a neighboring check is wrong

`pkg/consensus/consensus_test.go` calls `Consensus.ValidateBlock`. That function does not verify signatures or the coinbase ceiling. A broken `verifyInputAuthorization` or a broken `checkEconomy` is invisible to those tests. `Chain.AddBlock` is the test that would see it. `pkg/chain/authorization_test.go` does call `ValidateBlock` on a sibling and is subject to the same limit unless another assertion goes through `AddBlock`.

`Chain.validateBlock` is documented in `pkg/chain/chain.go` as a helper that `AddBlock`, restart, and reorganization do not call. It checks signatures against the canonical set, so a valid side branch can fail and an invalid one can pass. Tests that use only this helper do not prove fork choice.

`TestMempoolConfig` sets `TestMode: true`. In that mode `isTransactionValid` skips `UTXOSet.ValidateTransaction`. Mempool tests written on that config do not prove signature or UTXO admission. `DefaultMempoolConfig` sets `TestMode: false`. Production construction must keep using the default.

`Wallet.VerifyTransaction` tests, if they only round-trip a key the wallet just created, do not prove the script hash matches the coin. `AUD-WALLET-VERIFY-SCOPE` can survive that kind of test. Chain tests that spend a real UTXO are the ones that cover it.

## Research tests that ratify the placeholder

`pkg/layer2/rollups/zk_rollup.go` installs `MockProofVerifier` in the constructor. A test that builds a rollup with `NewZKRollup` and expects verification to succeed is checking the mock. The file also defines `FailingProofVerifier` in the test file, which shows the production constructor is the weak one. A useful test calls the default verifier with an empty proof and expects failure. That test would fail today. Do not weaken it.

`pkg/zk` tests that compare `NewRangeProof` with `Verify` on the same inputs pass because the proof contains the commitment. They do not show that an out-of-range value fails, and they do not show that a stranger cannot forge the prefix.

`pkg/security/quantum_resistant` tests that sign and then verify with the same object pass because `Verify` ignores the signature bytes after the length check. A second test must flip those bytes and expect failure. Today that test would fail.

`pkg/crypto/pqc` has the same shape. `Verify` accepts any 64-byte classical half when the hash half matches.

`pkg/contracts/consensus` tests that expect `ValidateBlock` to succeed for a made-up hash are asserting the sleep. They should expect an error.

`pkg/ai/strategy_gen` draws PnL from `math/rand`. An assertion of a specific profit would be flaky. An assertion that the generator is a market backtest would be false even when it is stable.

`pkg/defi/amm` can be correct for token A to token B and wrong for token B to token A. A single-direction happy path misses `AUD-AMM-DIRECTION`. The missing test is the other direction, plus a check that neither reserve goes negative.

WASM tests that deploy a module with a start function do not cover the success return when `Start` is nil. EVM tests that avoid `0xF2`, `0xF4`, and `0xF5` do not cover the aliased opcodes.

## What the native tests appear to cover, from call sites only

This is not a result. It is a map of where a future run should look.

- Monetary cap and signature rejection belong with `pkg/chain` tests that call `AddBlock` or `applyBlock`, and with `pkg/utxo` tests that call `ValidateTransactionInBlock`.
- Low-S and the network digest belong with `pkg/block/sighash.go` and `verifyInputAuthorization`.
- Equal work belongs with fork-choice tests around `isBetterChain`.
- Restart genesis binding belongs with tests that reload a store whose genesis previous-hash differs.
- Work sync belongs with tests that a bad block from a peer returns an `AddBlock` error.

Those tests were not opened line by line and were not run.

## Proposed regressions

Add these only when the corresponding fix is made. Do not add them as allowed failures, and do not delete tests that currently encode the real native rules.

1. Default `NewZKRollup` verifier rejects an empty proof.
2. `QuantumResistantCrypto.Verify` rejects a mutated signature once the function is fail-closed. Until then, do not add a test that expects true.
3. `pqc.Verify` rejects a classical signature that is 64 zero bytes.
4. AMM swap of token B increases `ReserveB` and decreases `ReserveA` by the quoted output.
5. EVM `DELEGATECALL`, `CALLCODE`, and `CREATE2` return the invalid-opcode error.
6. WASM execute of an 8-byte magic-and-version module returns `Success: false`.
7. A native block with a bad signature fails `AddBlock` and can still pass `Consensus.ValidateBlock`. That locks the split in place so nobody "fixes" it by weakening `AddBlock`.
8. A future-locktime transaction is rejected by the default mempool and, until a consensus rule exists, is not rejected by `applyBlock` for that field alone.

## Tests that must not be weakened

- Coinbase overpayment rejection.
- Immediate coinbase spend, until an authorized maturity rule replaces it. Changing the test first would hide the policy change.
- Low-S rejection.
- Genesis network-digest mismatch on restart.
- Equal-work retention of the incumbent.
- `TestMode` remaining off in `DefaultMempoolConfig`.

## Dynamic status

`NOT_RUN` for every proposal above. The endurance unit was active. A static reading of a test name is not a pass.
