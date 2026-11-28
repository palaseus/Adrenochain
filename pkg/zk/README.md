> Release context: this package does not implement a zero-knowledge proof and is not a supported native capability. See [Continuation XVII](../../docs/hardening/CONTINUATION_XVII.md).

# `pkg/zk` — retired placeholders

Public verification fails closed.

| Name in source | What the code actually does |
|---|---|
| `NewCommitment` | `SHA-256(value \|\| blinding \|\| "ped")`. Not a Pedersen commitment. |
| `EncryptAmount` | `SHA-256(amount \|\| key \|\| "elgamal")`. Not ElGamal. |
| `RangeProof.Verify` | Returns false. The old check accepted any blob whose first 32 bytes equaled the commitment, including `2^80`. |
| `ConfidentialBalance.Verify` | Returns false. |
| `ConfidentialTransfer.Verify` | Returns false. A non-empty signature is not authorization. |

`Open` recomputes the same hash. That is not a proof of knowledge.

The experimental Groth16 statement is `pkg/zkopen`. It is not wired into `cmd/gochain`, and it is not an anonymous or confidential transfer.
