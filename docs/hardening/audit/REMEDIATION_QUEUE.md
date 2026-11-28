# Remediation queue

Original snapshot (unmodified history): at pinned audit base `e852f5a` no item in this queue was applied and the 24h endurance unit was still running. **Superseded for current disposition by the dated remediation record `docs/hardening/REMEDIATION_DISPOSITION_I.md`.** Consensus rules, monetary policy, Native V2 encoding, the frozen executable, and the live store are not changed. Native V2 is a separate experimental published profile, not a consensus change to Native V1.

Do not start XXIII. Do not merge `continuation-xxii-b`, XIII, or XIV. Do not replace a simulator with a new cryptographic design during cleanup. Research remediations below are fail-closed cleanups in unwired packages; they are not native consensus changes and do not wire research packages into `cmd/gochain`.

## Now, without a protocol change

These are source edits in research packages or comments. They are still deferred until the endurance unit is idle enough that editing the main tree is ordinary work. They do not need to land on `main` before the post-endurance queue.

| Order | ID | Change | Test | Complexity |
| --- | --- | --- | --- | --- |
| 1 | AUD-L2-MOCK | `NewZKRollup` must not install `MockProofVerifier`, `MockStateManager`, or `MockBatchProcessor`. Return an error from those methods if no real implementation is injected | Empty proof does not verify | Small |
| 2 | AUD-PQ-VERIFY | `QuantumResistantCrypto.Verify` returns an error for every algorithm | Non-empty stand-in signature is not true | Small |
| 3 | AUD-PQC-SIM | `Verify` and `HybridEncrypt` return errors. Leave the file unwired | 64 random bytes do not verify | Small |
| 4 | AUD-ZK-RANGE | `RangeProof.Verify` returns false until a reviewed prover exists | Copied commitment prefix fails | Small |
| 5 | AUD-CONTRACT-SLEEP | `performValidation` returns unsupported and does not sleep | Arbitrary hash is rejected | Small |
| 6 | AUD-EVM-CALLS | `CALLCODE`, `DELEGATECALL`, and `CREATE2` use the unknown-opcode error | Each opcode fails | Small |
| 7 | AUD-WASM-SUCCESS | No-start modules return `Success: false` | Magic-only module fails | Small |
| 8 | AUD-MEV-XOR | Keep `NewPrivateTx` out of every operational import. Rename is enough if the function stays as a demo | None that claims confidentiality | Small |
| 9 | AUD-AMM-DIRECTION | Add the input amount to the reserve of `tokenIn` and subtract the output from the reserve of `tokenOut` | Token B to token A reserve directions | Small |
| 10 | AUD-CONFIG-DEFI | Label `config/production.yaml` as a sample and remove unread `defi.enable_*` flags | Node bind of `0.0.0.0` becomes `127.0.0.1` | Small |
| 11 | AUD-API-DUMMY | Do not register wallet routes for `wallet.Wallet{}` | Accounts route is absent or explicitly empty and not a chain balance | Small |
| 12 | AUD-DOCS-HISTORICAL | Keep the historical banners. Do not cite the bodies. Optional later archive heading | Banner still precedes the 100 percent claim | Small |

## Do not change without an authorized rule

| ID | Why it waits |
| --- | --- |
| AUD-COINBASE-MATURITY | Owner decision. `ECONOMIC_SECURITY.md` already says UNRESOLVED. A depth would change consensus |
| AUD-LOCKTIME-SPLIT | Defining lock time as consensus is a new rule. Documenting it as relay-only is the smaller edit |
| AUD-HYBRID-FLOAT | Leave the engine unwired. Do not "fix" the float into the native retarget |
| AUD-V2-DATA-BUDGET | The candidate spec already describes the behavior. A block data cap is a consensus change |
| AUD-CONSENSUS-SIGSKIP | Do not copy signature checking into `validateTransaction`. A comment or name that says the check is stateless is enough |
| Native V2 encoding, genesis, or sighash | Out of scope. The candidate is unfrozen and unqualified |

## After the endurance unit exits

Follow `docs/hardening/POST_ENDURANCE_QUEUE.md` on the candidate. That queue is still the qualification order. This audit does not add a step in front of it and does not mark any gate ready.

When the machine is free:

- Run the native tests that cover `applyBlock`, sighash, and reorg. A green `Consensus.ValidateBlock` test is not that run.
- Only then consider the small research fail-closed edits above, on a branch that is not the frozen V1 history.
- XIII receiver and independent ML-DSA stay where the existing queue put them.

## Explicitly not in this queue

- Inventing ML-DSA, Bulletproofs, or a WASM interpreter.
- Enabling the EVM or the API on a public address.
- Dependency upgrades. No scan was run, so no upgrade is justified by this audit.
- License changes. The candidate's CIRCL dependency needs a later notice check before redistribution of that branch. Published `main` does not require CIRCL.
- Rewriting historical guides in place.
