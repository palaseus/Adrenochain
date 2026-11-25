# Capability matrix

Levels are the mandate's ladder. Level 2 here means the named Go tests passed in this session. It does not mean the whole package is validated.

| Module | Class | Level | Notes |
| --- | --- | --- | --- |
| Native PoW retarget and target check | Validated core, with open gaps | 2 | `pkg/consensus/difficulty.go`. Not independently reimplemented |
| Fork choice and reorg | Validated core, in-process | 2 | `pkg/chain/forkchoice.go` |
| UTXO apply and signature check on the chain path | Supported. Sighash version 1 | `TestMultiInputAuthorizationIsInputBound`, `TestSignatureIsNetworkBoundAndReplayed` | Coinbase value is capped by the devnet policy on `applyBlock`. `Consensus.ValidateBlock` does not check signatures |
| File and LevelDB storage | Supported non-consensus | 1 | Commit integration is through `StorageInterface` |
| Mempool, miner, libp2p | Exercised on local processes. Not a network graduation | 2 for the named dist tests | After Kademlia removal, `tests/dist` exited 0 in 52.317s and, with `-race`, in 81.388s (`dist-vi.txt`, `dist-race-vi.txt`). The supported node has no DHT. This row is not VALIDATED MULTI-NODE CORE |
| Hybrid consensus | Disabled for authoritative use | 1 | Non-PoW `ValidateBlock` errors. Research file kept |
| EVM | Experimental | 2 for the package's own tests only | Unsupported opcodes in the switch no longer succeed silently. Not Ethereum-compatible |
| PDF document commitment | Experimental | 2 for recomputation tests only | `pkg/pdf`. Versioned length-prefixed commitment. Not a chain-inclusion proof. Signature is not verified. Upload time is the local clock |
| WASM, ZK, post-quantum, bridges, IBC, Solana, AMM, lending, governance, AI, MEV, L2 | Experimental or unverified | 0–1 | Present in the tree. Not on the native `AddBlock` path. Not audited here |

Graduation into validated core requires: a written rule, known-answer vectors, chain-level tests that check state rather than error strings, and a node path that cannot enable the module by a config flag alone.
