# Placeholder inventory

A row is a placeholder only when the body does not do what the name claims. Test doubles that are named `Mock` and used only from tests are marked as test mocks. `NewZKRollup` is not in that category: the constructor used by non-test code installs the mock.

Published tree `e852f5a` unless noted. None of these symbols are referenced by `cmd/gochain`.

| ID | Location | Classification | What the name implies | What the body does | Public node path |
| --- | --- | --- | --- | --- | --- |
| AUD-L2-MOCK | `pkg/layer2/rollups/zk_rollup.go` `NewZKRollup` | PLACEHOLDER wired as default | A ZK rollup | `VerifyProof` returns true. State reads return `mock_state`. Batch state root is four fixed bytes | No |
| AUD-PQ-VERIFY | `pkg/security/quantum_resistant.go` `Verify` | SIMULATION_ONLY | Lattice, hash, code, multivariate, and isogeny signatures | SHA-256 compare plus a length check, then true. Signing XORs private-key bytes with the hash | No |
| AUD-PQC-SIM | `pkg/crypto/pqc/pqc.go` | SIMULATION_ONLY | Hybrid KEM and ML-DSA-sized signatures | Random key bytes. Classical signature not checked beyond length 64. Plaintext appended to the shared-key field | No |
| AUD-ZK-RANGE | `pkg/zk/zk.go` | SIMULATION_ONLY | Pedersen, ElGamal, Bulletproofs | SHA-256. `Verify` compares an embedded prefix | No |
| AUD-CONTRACT-SLEEP | `pkg/contracts/consensus/consensus_integration.go` `performValidation` | SIMULATION_ONLY | Block validation | 10 ms sleep and nil error | No |
| AUD-MEV-XOR | `pkg/mev/mev.go` `NewPrivateTx` | PLACEHOLDER | Private transaction encryption | XOR with a nonce that is stored on the struct | No |
| AUD-WASM-SUCCESS | `pkg/contracts/wasm/wasm_engine.go` `executeWASMContract` | PARTIALLY_IMPLEMENTED | WASM execution | No-start modules return `Success: true` and 32 memory bytes. Empty logs are commented as implemented | No |
| AUD-EVM-CALLS | `pkg/contracts/evm/evm_engine.go` | PARTIALLY_IMPLEMENTED | `CALLCODE`, `DELEGATECALL`, `CREATE2` | Implemented as `CALL` or `CREATE`. Other unknown opcodes return `ErrInvalidOpcode` | No |
| AUD-AMM-DIRECTION | `pkg/defi/amm/amm.go` `Swap` | PARTIALLY_IMPLEMENTED | Constant-product swap | Quote uses the selected reserves. The write always edits `ReserveA` and `ReserveB` as a token-A input | No |
| AUD-AI-SIM | `pkg/ai/strategy_gen/automated_strategy_generator.go` | SIMULATION_ONLY | Strategy backtest | `math/rand` PnL. Comment says a real implementation would use strategy logic | No |
| AUD-CONSENSUS-SIGSKIP | `pkg/consensus/consensus.go` `validateTransaction` | PARTIALLY_IMPLEMENTED helper | Full transaction validation | Structure only. Comment says signatures are assumed. Chain acceptance does not stop at this function | Indirect. `AddBlock` continues into `applyBlock` |
| AUD-COINBASE-MATURITY | `pkg/utxo/utxo.go` | INTENTIONAL gap | Optional maturity comment | No maturity comparison. Economic note says UNRESOLVED | Yes |
| AUD-HASH256-COMMENT | `pkg/consensus/consensus.go` `hash256` | Comment defect | Double SHA-256 | Single SHA-256. Tests only | No |

## Not placeholders

These were checked because the names look incomplete. They are not fail-open.

- `pkg/bridge/security.go` `IsSuspicious` returns true when an address is blacklisted or a pattern matches. That is the function's job.
- `pkg/utxo.verifyInputAuthorization` checks key parsing, key hash, low-S, and `ecdsa.Verify`.
- `pkg/chain.checkEconomy` rejects a coinbase that pays more than subsidy plus fees.
- `pkg/storage.encryptData` is AES-GCM. It is off unless encryption is configured. It is not used for the ordinary block files.
- `pkg/wallet.Encrypt` is AES-GCM under Argon2id. `Save` is not crash-atomic. That is `AUD-WALLET-DURABILITY`, not a fake cipher.
- Native V2 `BlockBudget` omits a block-wide data-output sum. The candidate spec states that. Data outputs are not coins. `AUD-V2-DATA-BUDGET`.

## Commented "in a real implementation" on the native path

`pkg/utxo/utxo.go` uses that phrase for coinbase maturity in three validators. The behavior is "spend allowed", and the hardening note already calls the rule unresolved. Do not treat the comment as an unimplemented check that currently rejects.

`pkg/consensus/consensus.go` uses a similar assumption for signatures inside `validateTransaction`. The chain path's real check is `verifyInputAuthorization`.

## Candidate-only note

`continuation-xxii-b` still contains the published `pkg/crypto/pqc` simulation and also contains `pkg/pqauth`, which calls CIRCL. Those are different packages. The simulation must not be used as the independent ML-DSA check. CIRCL itself was not executed in this audit.
