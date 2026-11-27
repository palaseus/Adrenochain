# Research capability inventory

Classifications follow the audit assignment. Source inspection does not promote a capability. "This session" means the static pass on 2026-11-26. Earlier handoff evidence is cited only where this pass did not repeat it.

Native V2, pqauth, txauth, and txv2 exist only on `continuation-xxii-b` `aabefb4`. They are not in published `e852f5a`.

| Subsystem | Class | What exists | What is missing | Verification that exists | Next verification | Release home |
| --- | --- | --- | --- | --- | --- | --- |
| Native PoW, UTXO, mempool, file store, work sync | SUPPORTED_EXPERIMENTAL | Integer retarget, cumulative work, low-S authorization, coinbase cap, `AddBlock` sync | Public multi-host proof, sync above height 10,000, coinbase-maturity decision | Capability matrix and prior qualification records. Not re-run here | Post-endurance queue. Do not start it from this audit | Initial experimental native line |
| Hybrid / PoS | DISABLED_UNSUPPORTED | A second engine with float retarget. PoS and hybrid `ValidateBlock` return an error | Validator signatures, stake accounting, native selection | Fail-closed branch was read. No node enables it | Keep unwired | Not in the initial line |
| Document commitments | IMPLEMENTED_UNVERIFIED | Published package and the handoff's LEVEL 1 note. `doccommit anchor` was previously `ANCHOR_BLOCKED` | Native anchoring, this session did not re-test | Prior handoff only | Do not re-grade from this audit | Later, if anchored and tested |
| Native V2 candidate | PARTIALLY_IMPLEMENTED | Codec, intent id, typed locks, conservation, CIRCL spend path, data outputs excluded from the UTXO set | Frozen spec, distributed profiles, independent ML-DSA, endurance of this binary | Prior smoke evidence is on an older binary `b2161d55…`, not a qualification of `aabefb4` | `POST_ENDURANCE_QUEUE.md` after the V1 unit exits | Separate candidate. Not `main` |
| pqauth on the candidate | IMPLEMENTED_UNVERIFIED | CIRCL ML-DSA-65 in the candidate tree | Independent implementation. The pin is unsigned and the tarball hash was not fetched | Not executed here | A later explicit verification step. Do not use `pkg/crypto/pqc` | Later research |
| pkg/crypto/pqc | SIMULATION_ONLY | Random bytes and a hash-chain labeled as WOTS | Real KEM, real signatures, authenticated encryption | Static read. No callers | Fail closed or leave unwired | Not in the release |
| security quantum verifiers | SIMULATION_ONLY | Length-checked hash compare | Every named algorithm | Static read. No callers | Fail closed | Not in the release |
| pkg/zk | SIMULATION_ONLY | Hash commitments and prefix compare | Range proofs, hiding encryption, signatures | Static read. No callers | Do not present `Verify` as a proof | Not in the release |
| EVM | PARTIALLY_IMPLEMENTED | A subset of opcodes, gas meter calls, unknown opcode failure | `DELEGATECALL` semantics, `CREATE2`, full Ethereum compatibility | Static read of the opcode switch | Reject the three aliased opcodes before any further work | Later research |
| WASM | PARTIALLY_IMPLEMENTED | Magic-number parse and a start-function call when present | A real interpreter result. No-start modules succeed | Static read | Fail closed when nothing executed | Later research |
| Contract "consensus" validator | SIMULATION_ONLY | Sleep and success | Any block check | Static read | Return unsupported | Do not integrate |
| DeFi AMM | PARTIALLY_IMPLEMENTED | Constant-product quote, fee in basis points | Correct reserve update for token B. No native asset custody | Static read. Tests not run | One directional regression, still unwired | Later research |
| DeFi lending, oracles, derivatives | NOT_REVIEWED_THIS_AUDIT | Packages exist | — | Names and a few function symbols only | Read before any integration | Later research |
| Governance | NOT_REVIEWED_THIS_AUDIT | Packages exist. `quadratic_voting.go` had no placeholder keyword hit | — | Keyword sample only | Read vote accounting before any claim | Later research |
| Layer-2 rollup | PLACEHOLDER | `NewZKRollup` plus batch lists | A proof system and a real state commitment | Static read of the constructor | Remove the default mock | Later research |
| Privacy pools | NOT_REVIEWED_THIS_AUDIT | `generateCommitment` is SHA-256 of data and address | A reviewed privacy proof | One helper read | Do not cite the historical 100 percent claim | Later research |
| MEV private tx | SIMULATION_ONLY | XOR ciphertext with the nonce attached | Confidential relay | Static read | Leave unwired | Not in the release |
| AI strategy generator | SIMULATION_ONLY | Random trade history | A market | Static sample | Keep synthetic output labeled | Not in the release |
| Bridge, cross-chain, oracle, exchange, RWA, compliance | NOT_REVIEWED_THIS_AUDIT | Packages exist. Bridge blacklist check is a real predicate | Integration and the rest of each package | Spot check only | No graduation | Later research |
| Wallet library | PARTIALLY_IMPLEMENTED | secp256k1 signing, BIP-39, Argon2id, AES-GCM | Atomic save, mnemonic persistence, ownership check inside `VerifyTransaction` | Static read. Not the native faucet | Crash test of `Save` if this library becomes operational | Development tooling, not consensus |
| API server | PARTIALLY_IMPLEMENTED | Loopback HTTP reads of chain data | Authentication, a real wallet | Static read | Do not register wallet routes on the empty object | Local diagnostics only |
| XIII sync candidate | NOT_REVIEWED_THIS_AUDIT | Diff stat against `9ee1cac`: four files, 240 insertions, 29 deletions | Long-history evidence | Not read | Receiver harness already queued. Do not call it qualified | Not merged |
| XIV txledger | NOT_REVIEWED_THIS_AUDIT | Absent from published `main`. The XIV worktree's `pkg/storage` matched its own HEAD | Qualification | Not read | Existing XIV smoke notes. Do not integrate | Not merged |
| LevelDB | DISABLED_UNSUPPORTED | Backend code in published `pkg/storage` | Operational capacity limits, per the capability matrix | Not re-tested | Keep excluded from the supported node | Not the supported store |

Estimated complexity for moving any `SIMULATION_ONLY` or `PLACEHOLDER` row onto the native node is large: it needs a specification, vectors, chain-level tests, and an owner decision. Fixing the fail-open return values so they return errors is small and does not add a protocol.

Initial unified release, based on this inventory, means the native experimental line already described by the capability matrix. It does not include contracts, DeFi, privacy, layer 2, AI, bridges, or Native V2.
