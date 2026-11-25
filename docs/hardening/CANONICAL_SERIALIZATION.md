# Canonical serialization

Status: development-network identifier version 1. Historical un-length-prefixed identifiers are not reinterpreted. A stored block whose hash was computed with the old preimage fails to load. Its files are left in place. This change is consensus-breaking relative to commit `e21d8b8716d5f3cd25a3be5569d96affd87ff2bd`, and it is a further break relative to the monetary-policy genesis previous-hash that briefly replaced 32 zero bytes.

Signature preimages are a different object. They are specified in `TRANSACTION_AUTHORIZATION.md` and are not length-prefixed.

## Transaction identifier

`Transaction.CalculateHash` is one SHA-256 of `CanonicalBytes`. The hash output is not an input. Byte order is big-endian. Domain `ADRENOCHAIN_TX_V1`.

1. uint64 length of the domain, then the domain bytes.
2. Version, uint32.
3. Lock time, uint64.
4. Declared fee, uint64. The field is part of the identifier. The coinbase cap does not treat it as the fee.
5. uint64 input count. Each element has a presence byte: 0 if nil, 1 otherwise. A present input is previous-hash length and bytes, index uint32, script length and bytes, sequence uint32.
6. uint64 output count. Each element has a presence byte. A present output is value uint64, then script length and bytes.

Nil slices and empty slices of inputs encode the same count of zero. A nil element is not an empty struct. `TestCanonicalTransactionVector` locks both facts.

Frozen vector from that test: version 1, lock time 9, fee 0, one input whose previous hash is 32 bytes of `0x11`, index 1, script `{0xaa}`, sequence 2, one output of value 7 and script `{0xdd}`.

```text
ffe4370463deb3e74311331cb618727332f9822757bb2abf0c7f2d2dd14dd072
```

`TestCanonicalPreimageSeparatesAmbiguousFields` builds two transactions that share one preimage under the old concatenation: two inputs `(P1,I1,S1,Q1)(P2,I2,S2,Q2)` versus one input whose script is `S1 || Q1 || P2 || I2 || S2` and whose sequence is `Q2`. Their canonical hashes differ. The legacy concatenator exists only in the test file.

## Block identifier

`Block.CalculateHash` is one SHA-256 of `Header.CanonicalBytes`. Domain `ADRENOCHAIN_BLOCK_V1`. It is not double SHA-256.

1. uint64 length of the domain, then the domain bytes.
2. Version, uint32.
3. Previous-hash length and bytes.
4. Merkle-root length and bytes.
5. Unix seconds, uint64. A zero `time.Time` encodes 0. Any other timestamp uses `uint64(Timestamp.Unix())`.
6. Difficulty, uint64.
7. Nonce, uint64.
8. Height, uint64.

The same test shows a 31-byte previous hash plus a 32-byte Merkle root colliding, under the old concatenation, with a 32-byte previous hash formed from those 31 bytes plus the first Merkle byte and a 31-byte Merkle root. The canonical hashes differ.

`Chain.calculateTransactionHash` and `Miner.calculateTransactionHash` return `tx.CalculateHash()`. Wallet code already delegated. `Consensus.validateTransaction` rejects a transaction whose stored `Hash` differs from `CalculateHash` after `IsValid`. `checkEconomy` rejects a non-coinbase with the same mismatch. Structural `Transaction.IsValid` still requires only that the hash length is 32, so a unit test of `IsValid` can use a dummy 32-byte hash. That dummy hash is not an authoritative acceptance.

## Merkle roots

`Consensus.calculateMerkleRoot` hashes each transaction with `CalculateHash`. One transaction returns that hash. An odd level duplicates the last hash. A pair is one SHA-256 of the two digests concatenated. `Consensus.hash256` is a single SHA-256. The comment above it that says double SHA-256 does not describe the code.

`Block.CalculateMerkleRoot` hashes the stored `Transaction.Hash`, not `CalculateHash`. An empty transaction list returns SHA-256 of an empty slice. The consensus helper returns nil for an empty list, and validation rejects a block with no transactions before that result is used.

Authoritative `ValidateBlock` compares the header Merkle root with the recomputed `CalculateHash` root. The miner sets `Hash = CalculateHash()` before `Block.CalculateMerkleRoot`, so a block the miner builds agrees with consensus. A caller that puts a different 32-byte value in `Hash` and then uses `Block.CalculateMerkleRoot` will not match consensus. That split remains. It is not the length-prefix defect.

Wire size encoding in `Transaction.Serialize` is separate and already length-prefixed. Hashing does not call it.

## Who must share the identifier

Transaction creation, consensus validation, mining, both Merkle constructors, storage restore (the stored key is compared with `CalculateHash()`), and historical replay use `CalculateHash` on the native path. `MerkleRoot` rejects an identical adjacent pair. The sighash is a separate encoding, `ADRENOCHAIN_SIGHASH_V1`, and does not include the transaction identifier.
