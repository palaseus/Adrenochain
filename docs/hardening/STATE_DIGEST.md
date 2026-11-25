# Diagnostic state digest

`Chain.StateDigest` is a local comparison commitment. Block headers do not contain it. `Consensus.ValidateBlock` does not check it. Two nodes that executed the same canonical history should produce the same digest. A match is evidence. It is not, by itself, a consensus rule.

Domain: `ADRENOCHAIN_STATE_V1`. Version: uint32 `1`. Hash: SHA-256 of the encoding below. Integers are big-endian. Every variable-length field is prefixed by a uint32 length.

```text
u32 len(domain) | domain
u32 version
32-byte NetworkDigest
32-byte canonical tip identifier
u64 height
u32 len(work) | work.Bytes()     # nil work encodes as length 0; negative work is rejected
u64 utxo count
for each UTXO, strictly increasing by transaction hash bytes, then output index:
    u32 len(tx hash) | tx hash
    u32 output index
    u64 value
    u32 len(script) | script
    1 byte coinbase flag (1 or 0)
    u64 creation height
u64 outstanding     # UTXOSet.TotalValue
u64 coinbase paid   # sum of canonical coinbase output values, including collected fees
```

`UTXOSet.Entries` sorts before encoding. The digest does not depend on Go map iteration. The encoder rejects a list that is not strictly ordered.

The digest covers network identity, tip, height, cumulative `2^D` work, unspent outputs, outstanding value, and coinbase accounting. It does not cover the mempool, side branches, wallet keys, or header checkpoints.

Frozen vector, both `DiagnosticDigest` and the independent encoder in `pkg/chain/statedigest_test.go`:

```text
64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203
```

`GET /v1/diagnostic` on the loopback control server returns the digest, work as a decimal string, issuance totals, UTXO records, and mempool hashes. It does not return private keys and it has no mutation method. The public `pkg/api` server does not expose this route.

The node mempool is reconciled synchronously after a canonical commit. That reconciliation is not part of the digest. A node can hold a recovered transaction in its mempool while a peer that never saw it reports an empty mempool and the same digest.
