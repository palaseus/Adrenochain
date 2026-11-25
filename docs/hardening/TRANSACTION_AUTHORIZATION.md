# Transaction authorization

Status: development-network sighash version 1 is implemented and covered by the tests named below. It is a consensus break relative to the little-endian preimage. Historical signatures are not reinterpreted. A store whose genesis previous hash is a different `NetworkDigest` fails `NewChain` and is not deleted. A store with the same digest but spends signed under the old preimage fails while replaying those spends. Coinbase-only history on the same digest can still load.

M3 is closed for this signing rule. It is not a claim that every node entry point has been exhaustively audited. That remainder is M4.

## Representations

1. Unsigned transaction. `ScriptSig` is empty. `Hash` may be unset. Neither field enters the sighash.
2. Per-input signing commitment. `block.SigningDigest(tx, inputIndex, networkID)`.
3. Signed transaction. Each `ScriptSig` is a 65-byte uncompressed secp256k1 public key followed by a 64-byte `R || S`. `S` must be in the lower half of the curve order.
4. Canonical transaction identifier. `CalculateHash` after the signatures are attached. The identifier commits to `ScriptSig`. The sighash does not commit to the identifier.
5. Wire serialization. `Transaction.Serialize` requires a non-nil `Hash` and appends that hash. It is not the sighash.

The signature is not an input to the digest that creates it.

## Sighash version 1

Domain `ADRENOCHAIN_SIGHASH_V1`. One SHA-256. Big-endian. `appendDomain` writes a uint64 length and the domain bytes. `SigningDigest` in `pkg/block/sighash.go` is the normative encoder. `manualSighash` in `pkg/block/sighash_test.go` repeats the encoding without calling it.

| Order | Field | Encoding |
| --- | --- | --- |
| 1 | Domain | uint64 length, `ADRENOCHAIN_SIGHASH_V1` |
| 2 | Format version | uint32 = 1 |
| 3 | Sighash mode | uint32 = 1 (`SighashAll` only) |
| 4 | Network identity | uint64 length and exactly 32 bytes. Empty is rejected. There is no local default |
| 5 | Transaction version | uint32 |
| 6 | Lock time | uint64. `validateAmounts` still rejects values above `math.MaxUint32` |
| 7 | Declared fee | uint64 |
| 8 | Input index being signed | uint32 |
| 9 | Input count | uint64 |
| 10 | Each input | presence byte, then previous-hash length and bytes, previous index uint32, sequence uint32. `ScriptSig` is omitted |
| 11 | Output count | uint64 |
| 12 | Each output | presence byte, then value uint64 and script length and bytes |

Nil input or output elements encode presence 0. A wrong-length network id or an out-of-range input index is an error.

`SighashAll` commits every input and every output. Reordering inputs or outputs changes every input's digest. The input index separates two signatures inside one transaction, so swapping `ScriptSig` values does not authorize the swapped inputs.

The network identity is `consensus.NetworkDigest`. It covers the monetary schedule and the retarget parameters. It does not cover finality depth, checkpoints, `ChainID`, or the CLI `--network` flag. `NewUTXOSet` starts unbound. `NewChain` binds the chain set and every set created by `newUTXOSet`. Wallet signing and verification use that bound id and fail if it is missing. `cmd/gochain` points the mempool at `chain.UTXOSet`. Test helpers default to `crypto_utils.TestNetworkID` (`32` bytes of `0xA1`), which is not the devnet digest. A test that submits to a chain must call `SetNetworkID(chain.NetworkID())`.

Declared `Fee` is inside the sighash. The coinbase cap still uses input value minus output value. Over-declaration fails after the signature matches (`actual fee < tx.Fee`). Under-declaration remains allowed, and the coinbase may claim the larger actual fee.

Verification uses `crypto/ecdsa` and `btcec` public-key parsing. No new signature algorithm was added. The spent `ScriptPubKey` must be the raw 20-byte suffix of SHA-256 of the 65-byte public key. The address string is the hex of those 20 bytes.

## Frozen vector

Inputs: version 1, lock time 9, fee 3, network `32` bytes of `0xA1`, input index 0, previous hash `32` bytes of `0x11`, previous index 1, sequence 2, scriptsig `{0xee}` (excluded), one output value 7 script `{0xdd}`.

```text
b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a
```

`TestSighashVectorMatchesIndependentEncoding` compares `SigningDigest` with `manualSighash` and checks that network, version, fee, lock time, amount, script, and previous hash each change the digest, and that scriptsig does not. `TestSighashDeterministicAcrossProcesses` runs a second test process and requires the same hex.

## Tests

- `TestSignatureIsNetworkBoundAndReplayed`: a spend signed with `chain.NetworkID()` is accepted, survives `NewChain`, and keeps the devnet supply. The same key on network `32` bytes of `0xB2` passes `Consensus.ValidateBlock` and is rejected by `AddBlock`. A flipped signature byte is rejected.
- `TestSpendRevalidatedAfterReorg`: a heavier branch drops the light outpoint, replaying the old spend fails, a bad signature on the heavy outpoint fails, and a fresh signature is accepted. Supply matches genesis allocation plus three subsidies.
- `TestMultiInputAuthorizationIsInputBound`: two inputs verify; swapped signatures, substituted outpoint, recipient, amount, fee, lock time, version, short script, missing script, invalid public key, and a different bound network are rejected.

`Consensus.ValidateBlock` still does not verify signatures or the monetary cap. A nil error from it is not acceptance.
