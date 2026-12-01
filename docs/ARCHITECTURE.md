# Native architecture

This describes the experimental native runtime. The [Native V1 rules](protocol/CONSENSUS_RULES.md) and [Native V2 specification](hardening/NATIVE_V2_SPEC.md) control protocol details. The [RC II release record](hardening/release-candidate-ii/README.md) defines current qualification; [Continuation X](hardening/CONTINUATION_X.md) is historical evidence.

```mermaid
flowchart LR
  W[Local wallet signs] --> T[Signed transaction]
  T --> C[Loopback submission]
  P[P2P peers] --> S[Native sync / transaction relay]
  S --> V[Canonical validation and branch work]
  C --> M[Mempool]
  M --> N[Dependency-aware miner]
  N --> V
  V --> U[UTXO state]
  V --> F[Persistent file history / tip marker]
  V --> R[Reorg reconciliation]
  R --> M
  V --> D[Read-only local diagnostics]
```

`cmd/gochain` constructs the native consensus engine. Blocks enter through canonical validation, which checks version, identifiers, Merkle commitments, proof of work, difficulty, contextual signatures, inputs and monetary limits. A validated side branch is stored; strictly greater cumulative `2^D` work can reorganize canonical state. Equal work keeps the incumbent. Confirmed transactions are removed, losing conflicting spends are dropped, and eligible displaced non-coinbase transactions are recovered and relayed. Mining computes fees by applying ordered candidates to a cloned UTXO state, allowing recovered dependencies.

The file store retains immutable history records and a committed tip marker. Startup validates/replays canonical history and indexes valid side branches. Process-crash tests are not power-loss durability proofs. Operational quota/free-space refusals do not alter consensus; LevelDB lacks those safeguards and remains research for this release.

P2P uses libp2p, explicit configured bootstrap peers with retry and native work/transaction streams. Optional mDNS is local discovery; no Kademlia DHT is constructed. Private deployments disable mDNS and use reviewed peer lists. Every node needs a unique persisted peer key and its own store. There is no shared authoritative database.

Loopback control includes privileged mining/connect/disconnect/submit operations and read-only lookup on the same listener. It has no remote authentication boundary. The minimal explorer forwards only GET inspection operations and binds loopback. Monitoring, health, wallet and legacy research APIs are not public release services.

Native V2 is a separate opt-in network with classical, ML-DSA-65 and hybrid AND authorization, witness-independent outpoints and document commitment carriers. Hybrid consensus, contracts, bridges, DeFi, AI, other PQ research, L2 and other document systems remain separate research components. Import/link presence is not authoritative financial execution. The supported startup constructs no alternate consensus or contract state machine, and no native mode flag activates those modules. See the [capability matrix](hardening/CAPABILITY_MATRIX.md).
