# Native V2 schema 2

**Specification only.** Implementation is NOT_IMPLEMENTED. XIV qualification was NOT_RUN in Continuation XXII. Do not open a schema 1 database as schema 2. Do not migrate an endurance store or a frozen store.

Schema 1 remains the V1 txledger encoding in `/media/genius/INTERNAL SSD/adreno-xiv`. Its `TxHash` field does not say whether the bytes are an envelope hash or an IntentID. Continuation XX recorded that gap in `STORAGE_V2_REQUIREMENTS.md`.

## Namespace

A key is exactly:

```text
ASCII("adrenochain-schema-2") || 0x00 || network[32] || 0x02 || kind:u8 || body
```

Kinds: 1 block-by-height (u64be), 2 block-by-hash, 3 transaction-by-IntentID, 4 transaction-by-signed-id, 5 UTXO (IntentID || u32be index), 6 undo-by-block-hash, 7 generation, 8 journal. A schema-1 prefix is not read as schema 2. `tools/protocolref/schema2_vectors.py` prints the vectors. On 2026-11-26 it printed `SCHEMA2_VECTORS_OK` and vector digest `04e8167d80cf6bd74c36622c6d7cbc8056f27d843e40647d15cc71e1ac589af3`. That script does not open a database.

## Records

- Block record: height, header canonical bytes, and the canonical bytes of every transaction. The Merkle leaf is SHA-256 of those transaction bytes. The block hash is SHA-256 of the header canonical bytes.
- Outpoint: IntentID (32 bytes) and output index. The signed transaction identifier and the envelope hash are stored on the transaction record, not as the UTXO key.
- UTXO: value, height, coinbase flag, and the full ADNV2 lock. Type 2 data outputs are absent. Their indexes are not renumbered.
- Undo: the spent coins needed to restore value, height, coinbase flag, and the typed lock. Removing a data output changes no UTXO.
- Generation: tip hash, height, cumulative work as the minimal big-endian integer, outstanding supply, coinbase paid, and the canonical state digest. Publishing a generation is one commit after the block and undo records are durable.
- Journal: disconnect and connect lists name block hashes. Equal work does not replace the recorded tip. A heavier branch, including a shorter one, does.

## Recovery

A recovered generation must match its UTXO set and its tip. Reopening the same generation is idempotent. A torn commit stays on the previous generation. This specification does not claim physical power-loss durability.

## Interface encodings

These are the value bytes. The key format above is unchanged. `tools/protocolref/schema2_vectors.py` checks both. On 2026-11-26 it kept `VECTOR_DIGEST 04e8167d80cf6bd74c36622c6d7cbc8056f27d843e40647d15cc71e1ac589af3` and printed `INTERFACE_DIGEST 704de740eb85aac97a18e0b132c9859132bdd9e65ab229cb03f491fbf019a077`. The interface digest covers the value layouts below. It does not replace the four-key digest. The script printed `STORAGE_NOT_EXECUTED`. No database was opened.

Integers are big-endian. A monetary value is a `u64`. Dust 546 is a consensus rule, not a second encoding.

An outpoint is `IntentID[32] || index:u32`. On Native V2 the IntentID is the UTXO transaction hash. The signed identifier `txv2.ID` and the mempool envelope `tx.Hash` are stored beside it and are not interchangeable. The interface vector uses three different 32-byte patterns so those fields cannot collapse.

A typed lock is `ASCII("ADNV2") || kind:u16 || body`. Kind 1 carries 20 bytes. Kinds 2, 3, and 4 carry 32 bytes. Kind 2 is a data output and is absent from the UTXO set. Its output index is not renumbered.

A UTXO value is `value:u64 || height:u64 || coinbase:u8 || u32 length || lock`. The coinbase flag is 0 or 1.

A classical descriptor is `version:u32 = 1 || suite:u16 = 1 || count:u16 = 1 || alg:u16 = 0x0001 || size:u16 = 65 || public[65]`. The public key in the vector is synthetic: `0x04` followed by 64 bytes of `0x11`. It is not a live key. The descriptor commitment is SHA-256 of `u64 length || ASCII("ADRENOCHAIN_AUTH_DESC_V1") || u64 length || descriptor`. ML-DSA-65 and hybrid descriptors use the same header with suite 2 or 3, algorithm `0x0101`, and the 1952-byte public key. The vector does not build those keys.

A historical witness is `version:u32 = 1 || u32 descriptor length || descriptor || count:u16 ||` and then, for each signature, `alg:u16 || size:u16 || bytes`. The classical vector uses one 64-byte signature of `0x22`. That is a layout, not a signature check. The witness is stored on the transaction record, not in the UTXO value.

A transaction record is `version:u32 = 1 || intent[32] || signed_id[32] || envelope[32] || u32 witness length || witness`.

An undo value lists spent coins first, then created spendable outpoints. Each spent coin is `outpoint || utxo value`. Each created outpoint is the outpoint only. Data outputs appear in neither list. Restoring an undo puts the spent coins back and removes the created outpoints. Indexes stay the indexes from the transaction.

The canonical state digest is `DiagnosticDigest` from `pkg/chain/statedigest.go`. The domain length is a `u32`, the domain is `ADRENOCHAIN_STATE_V1`, and the version is `u32 = 1`. Work is the minimal big-endian integer with a `u32` length. UTXOs are strictly ordered by transaction hash, then index. This digest is the diagnostic commitment. A header does not commit to it. The synthetic vector's digest is `72bea87ad352f675a981d8a62eead86b3652d7644c55337ed5418bd55dad6593`. It is not a chain.

A generation value is `version:u32 = 1 || tip[32] || height:u64 || u32 work length || work || outstanding:u64 || coinbase_paid:u64 || state_digest[32]`. It is published only after the block record and the undo record for that tip are durable. A torn commit stays on the previous generation. Reopening the same generation is specified to be idempotent. This does not claim physical power-loss durability.

A journal value is `version:u32 = 1 || count:u32 ||` repeated `tag:u8 || block_hash[32]`. Tag 1 disconnects. Tag 2 connects. Equal work does not write a journal and does not replace the tip. A lighter candidate is rejected. One journal is stored per network, with an empty key body.

Block values keep the node's existing canonical bytes. The header preimage is `ADRENOCHAIN_BLOCK_V1` with a `u64` length prefix. The transaction preimage is `ADRENOCHAIN_TX_V1` with a `u64` length prefix, and its hash includes `ScriptSig`. Schema 2 does not define a second header codec.

## What remains deferred

No schema 2 storage code is in this tree. No migration tool exists. The vector script is not a storage engine. XIV scale, differential, and crash profiles stay PREPARED_NOT_RUN while `adreno-24h-e70825d326bf.service` is active.
