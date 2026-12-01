# Native V2 protocol candidate

**Experimental protocol; not frozen for production.** Select this separate network with the native executable's `--network native-v2` option. Existing Native V1 stores retain their original profile. See the [RC II candidate record](release-candidate-ii/README.md) for the pinned source, executable and scope of verification. The earlier specification remains available at its original Git revisions; the clarifications here do not change the wire format or consensus rules.

## 1. Transaction identity decision

Design B is the working construction.

`txv2.ID` stays SHA-256 of `Marshal`, and `Marshal` includes witnesses. The XVIII sample identifier `6fc31b624869c3870d3a214d2b1a76daf2d4e9dfb1abf39e68df9c678737286e` is unchanged. Intent identity is a second digest. It does not replace `txv2.ID`.

Design A, a single witness-committing identifier used as the outpoint, was rejected for dependent transactions. Hedged ML-DSA-65 can produce many valid signatures for one message. Under Design A each signature would be a different outpoint, so a child built before the parent is mined could name an outpoint the included parent does not create.

Design B keeps that witness-committing digest and adds a stable intent identifier for outpoints. The block still commits the exact witness, because the native Merkle leaf is the envelope hash and the envelope includes `ScriptSig`. There is no second witness Merkle root and no coinbase witness commitment copied from another chain.

### Identifiers

| Name | Input | Role |
| --- | --- | --- |
| `txv2.ID` | SHA-256(`Marshal`), witnesses included | XVIII codec identifier. Preserved. |
| `txv2.IntentID` | SHA-256 of the witness-free preimage below | Native outpoint. Domain `ADRENOCHAIN_TXID_V2`. |
| Envelope leaf | SHA-256(`Transaction.CanonicalBytes()`), `ScriptSig` included | Native Merkle leaf and `CalculateHash`. |
| Block hash | SHA-256 of the header canonical bytes | Proof of work and chain identity. The header commits the Merkle root of envelope leaves. |

`IntentID` covers logical version 2, the 32-byte network digest, lock time, declared fee, every input outpoint and sequence, and every output. It omits witnesses. Duplicate inputs are rejected when the input count is nonzero. Dust is not part of identity, so the genesis output of value 5 still has an outpoint. `Marshal` still rejects a below-dust spendable output. A coinbase has zero inputs and uses the same function.

The independent check file is `pkg/txv2/testdata/intent_v2.hex`. Go and `tools/protocolref/txv2_ref.py` agree on `9a438f58bdced518149f2703e746560e4c746c685a0980f1a8fc000e62117313` for that vector. Flipping a witness byte changes `txv2.ID` and leaves `IntentID` unchanged.

### Malleability

The candidate enforces exact witness lengths, low-S secp256k1, and ML-DSA-65 signature verification. A structurally valid witness is not treated as a signature. The recorded negative cases cover altered signatures, keys, missing required signatures and wrong witness classes. These checks address specific forms of third-party malleability; they are not a proof that every possible malleability attack is excluded.

Signer-controlled malleability remains. The signer can produce another valid witness for the same intent, including a second hedged ML-DSA-65 signature. Those witnesses share `IntentID`. They differ in `txv2.ID` and in the envelope leaf. The included block commits exactly one of them. A witness changed after inclusion is a different block.

Consequences that follow from this construction:

- Outpoints of unconfirmed parents stay stable across a re-sign.
- A child names `IntentID`. It remains spendable if the parent is included with any valid witness of that intent.
- Two valid witnesses of one intent are conflicting attempts to create the same outpoint. They are not two coins.
- The mempool keys admissions by the witness-committing envelope hash. The second witness conflicts on the input and is rejected while the first remains. That rejection is duplicate-input detection. It is not feerate replacement.
- Relay of a second witness is a replacement attempt, not a second transaction.
- After a reorganization, outputs created only on the losing branch leave the UTXO set. Outputs spent only on that branch return. A child of a restored output can be admitted again. A child of a removed output cannot.
- Historical validation recomputes the envelope leaf. A block whose witness bytes differ from the committed leaf is a different block.

Wallets may build a dependent transaction from `IntentID` before the parent's witness bytes are final. They must treat any other witness of that intent as the same outpoint.

### What this specification does not copy

Bitcoin's segregated witness identifier and coinbase witness commitment are not used. This candidate does not need them: the Merkle leaf already covers `ScriptSig`. Changing a witness changes the Merkle root and the block hash.

The XVIII sighash domain `ADRENOCHAIN_SIGHASH_V2` is unchanged and is not the authorization message. It does not bind the previous output.

## 2. Network identity

| Item | Value |
| --- | --- |
| Policy name | `native-v2` |
| Protocol identifier | `adrenochain-native-v2` |
| Selection | The `--network native-v2` CLI option selects the configured monetary/consensus profile. No separate header version or profile nibble is introduced. |
| Network digest domain | `ADRENOCHAIN_NETWORK_V1` |
| Digest contents | Domain, canonical policy bytes (the name is inside them), target block time, retarget interval, minimum difficulty, maximum difficulty, and the factor as a rational. |
| Genesis previous hash | That digest. |
| Genesis time | Unix `1231006505`. |
| Genesis difficulty | 1. |
| Issuance | Development schedule numbers: genesis allocation 5, later subsidy `1000000`, halving interval 0, max supply 0. The name differs from `adrenochain-devnet-monetary-v1`, so the digest differs. |
| Frozen devnet digest | `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. Asserted by `TestNativeV2DevnetDigestStaysFrozen`. |
| Header version | 1. |
| Envelope transaction version | 1. |
| Logical version inside `IntentID` and `AuthDigest` | `txv2.Version` (2). |
| Database identity | The genesis previous hash. `NewChain` returns `stored genesis does not commit network %s; chain data was not modified` when the stored genesis does not match, and it does not rewrite the files. |
| Wallet identity | The same network digest. No separate wallet file format was added. |
| P2P handshake | Unchanged. This candidate does not define a new magic. |

A connection that never sees a magic still fails closed. A V2 node opening a frozen-network directory stops before replay. A V1 node opening a V2 directory stops the same way. A V1 block or transaction that does reach V2 validation fails the typed-script parser. A V2 witness does not satisfy the V1 rule that a non-coinbase `ScriptSig` is 129 bytes: the V2 classical witness is a 2-byte type plus 129 bytes.

V1 signatures authorize V1 transactions. V2 signatures authorize the `ADRENOCHAIN_AUTH_V2` digest, which includes the V2 network digest. A signature over one network does not authorize the other. `TestNativeV2RejectsTheOtherProfile` covers both directions and both store openings.

The default development profile is Native V1. Both pinned RC I and RC II executables also accept `--network native-v2`, which selects the separate Native V2 network digest `cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c`. For the exact candidate identities, see the [RC I record](release-candidate-i/INTEGRATION.md) and [RC II record](release-candidate-ii/README.md).

**Interpreting the reported version.** In both pinned candidates, the startup banner reads the static `version.Protocol` constant (`native-v1`). The diagnostic endpoint likewise records `protocol: native-v1` and separately reports the active `consensus_profile: native-v2` when that profile is selected. The later development checkout at `cbfbbcd76973876a9cf242c3828ece75f70c11d8` selects the startup protocol label dynamically; its diagnostic protocol field still uses the static constant. The `release: unreleased` field is also a static development identifier, not a statement about whether a candidate's source and evidence have been published. Use the active consensus profile, network digest, genesis, and pinned executable hash to identify a run. Do not silently relabel historical operator evidence.

Source: [RC II startup](https://github.com/palaseus/Adrenochain/blob/6b366a9f7ca9ea1438dcd199a9c56f040392d854/cmd/gochain/main.go), [RC II diagnostics](https://github.com/palaseus/Adrenochain/blob/6b366a9f7ca9ea1438dcd199a9c56f040392d854/cmd/gochain/control.go), [version constants](https://github.com/palaseus/Adrenochain/blob/6b366a9f7ca9ea1438dcd199a9c56f040392d854/pkg/version/version.go). No metadata or executable changes are made by this clarification.

## 3. Typed outputs

Locks are `ADNV2` (5 bytes) || type `uint16be` || body.

| Type | Body | Value | Spend rule |
| --- | --- | --- | --- |
| 1 classical | 20 bytes | Dust and above, except the unspendable genesis value 5 | secp256k1, low-S. The lock is the last 20 bytes of SHA-256 of the uncompressed public key. |
| 2 data | 32 bytes | Exactly 0 | Not spendable. Not inserted into the UTXO set. Index is preserved. |
| 3 ML-DSA-65 | 32-byte descriptor commitment | Dust and above | One ML-DSA-65 signature over `AuthDigest`. The commitment is `pqauth.Commitment` of the descriptor. |
| 4 hybrid AND | 32-byte descriptor commitment | Dust and above | secp256k1 and ML-DSA-65 both verify over the same `AuthDigest`. |
| 5 and any other | — | — | Rejected. Groth16 is not monetary authorization. |

Unknown transaction versions and unknown witness types are rejected. A spend of a data output is rejected. A nonzero data amount is rejected. The spender does not choose the algorithm. The referenced output does. There is no fallback to a weaker algorithm.

Output indexes stay stable when a data output sits between spendable outputs. A transaction may contain mixed classical, ML-DSA-65, hybrid, and data outputs.

## 4. Authorization message

`AuthDigest` domain is `ADRENOCHAIN_AUTH_V2`, format `1`. It binds logical version 2, the network, the input index, the required witness class, the referenced type, value, and lock, the spent outpoint and sequence, lock time, declared fee, every input outpoint without witnesses, and every output. Both algorithms sign that 32-byte digest. ML-DSA uses context `adrenochain-auth-v1` and hedged signing. The context is domain separation inside ML-DSA. It is not a second transaction message.

Other inputs contribute outpoints and sequences. Their amounts come from the UTXO view. The spent output's own amount is inside the digest.

The sample authorization digest for the XVIII fields plus a previous classical output of value 1200 remains `0fef9bcbec8a1fde8937d3d256021bb1247d23fc299459be08bfd90d3cf596ad`. The data-byte `0x56` mutation remains `88247d9b922c826d6a2bf0b388471562cfc29ac9349dbc305d321facd65c9530`.

## 5. One validation path

Mempool admission, block acceptance, mining candidates, startup replay, and reorganization replay call the same native checks:

1. Decode the envelope into a logical transaction. Parsing a witness does not verify it.
2. Compute `IntentID`. Duplicate inputs fail here.
3. Count verification operations and reject an over-budget transaction before signature work.
4. Load the referenced coin by `IntentID`. The stored lock is the authority.
5. Reject data outputs, unknown types, and below-dust spendable coins.
6. Apply `txv2.Conservation`.
7. Call `txauth.Authorize` for every input.

`pkg/txauth.Map` is not this path. `consensus.ValidateBlock` does not verify signatures. Signature checks live in UTXO validation, which `applyBlock` calls. A failed block is applied on a clone first. The live tip and statistics change only after that clone succeeds.

Coinbase transactions have no inputs. On this profile the coinbase pays one classical typed lock from `ChainConfig.V2CoinbaseProgram`. An empty program pays 20 zero bytes and has no known key. The V1 coinbase script `COINBASE_%d` is unchanged on the V1 profile and is rejected on this profile. Coinbase maturity is not enforced. The coinbase is not a `txv2.Marshal`, because that encoding requires an input. Its outpoint is still `IntentID`.

## 6. Monetary rules

The schedule numbers are the development schedule. No permanent policy was added.

Conservation matches V1. `actual` is the input sum minus the spendable output sum. Data outputs add zero. The transaction is rejected when `actual` is below the declared fee or above half the input sum. The gap between `actual` and the declared fee is the same implicit burn V1 allows. Fees the coinbase does not collect leave the UTXO set. Dust rejects a spendable value below `txv2.Dust` before conservation. Arithmetic rejects overflow.

A data output does not create a coin, does not pay value, and does not become an input. Invalid transactions and invalid blocks leave the authoritative set unchanged. Double spends inside one block are rejected. Intra-block spends of an output created earlier in that block are valid when authorization and conservation pass.

Genesis value 5 remains below dust and cannot be spent. Tests spend a later coinbase of `1000000`.

## 7. Block commitment and work

The Merkle leaf is the envelope hash, so every accepted block commits the transaction bytes and the witness bytes required to replay authorization. Proof of work, `BlockWork = 2^difficulty`, and the strict greater-accumulated-work rule are unchanged. Difficulty adjustment is unchanged. Equal work keeps the incumbent. Confirmation depth is not finality.

A document inclusion proof for a block that later loses a reorganization stays cryptographically valid. Canonical membership becomes displaced. `doccommit` reports finality as `not_claimed`.

## 8. Document binding

`doccommit.Verify` parses `ADRENOCHAIN_TX_V1` canonical bytes. After a valid Merkle proof, a type-2 `ADNV2` body equal to the bundle commitment sets transaction binding to `valid`. Carriers that do not match set it to `invalid`. No carrier, or bytes that are not that canonical encoding, stay `not_anchored`. Existing V1 proofs stay `not_anchored`.

The binding is between the document commitment and a recognized native data output in that transaction. It does not prove authorship, legal authenticity, real-world identity, irreversible finality, or a trusted wall-clock time.

`AnchorBlocked()` remains the V1 fact: `ANCHOR_BLOCKED` / `no_consensus_carrier`.

## 9. Resource accounting

These integers are consensus verification budgets. They are not elapsed time, not a throughput claim, and not the mempool fee rate.

| Limit | Value | Where it is applied |
| --- | --- | --- |
| ML-DSA-65 verifications per transaction | 4 | Before signature verification. A hybrid input counts as one classical and one ML-DSA. |
| Classical verifications per transaction | 64 | Same. This matches the codec input cap. |
| ML-DSA-65 verifications per block | 8 | `BlockBudget`, before signature verification. |
| Classical verifications per block | 256 | `BlockBudget`. |
| Data outputs per transaction | 8 | `ValidateSpend`, before signatures. |
| Witness bytes per transaction | 60000 | Before signatures. |
| Transaction bytes | `txv2.MaxTxBytes` (65536) | Codec. |
| Inputs and outputs | 64 | Codec and `IntentID`. |
| Block bytes | Configured `MaxBlockSize` `1048576` | Existing block-size check. |
| Public keys and signatures | Exact suite lengths | Parser, before verify. Classical witness body 129. ML-DSA-65 public key 1952, signature 3309. |

`BlockBudget` sums classical and ML-DSA counts. It does not accumulate data outputs across the block. A transaction with too many data outputs fails in `ValidateSpend`. The weight function in `pkg/txauth/weight.go` is a proposal and is not a consensus rule. Mempool minimum fee rate and the mempool size cap are relay policy.

## 10. Persistence and compatibility boundaries

This candidate uses the existing file store. Canonical blocks are stored as the same block encoding. V2 identity is the genesis previous hash plus the typed scripts inside those blocks. No storage migration was added. XIV schema 1 was not merged. See `STORAGE_V2_REQUIREMENTS.md`.

Historical V1 identifiers, sighash `b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a`, block hashing, authorization, monetary rules, and the devnet digest stay on the V1 profile. A version integer of 2 inside `ADRENOCHAIN_TX_V1` is not this protocol.

## 11. Outside this candidate

Incremental synchronization is a separate implementation concern, not a transaction-format rule. The later [consolidation record](consolidation-iii/INTEGRATION.md) reports retained coinbase-only histories at heights 9,999, 10,000, 10,001 and 10,301, including restart and substitute-peer recovery. The 9,999 case was a harness smoke below the formal 10,000-block boundary. The RC II record separately identifies a retained transaction-heavy run; neither establishes general scalability.

The native profile uses file-backed storage. Transactional storage schema 2 and the Continuation XIV ledger remain deferred. Separate-process localhost operation has bounded qualification. Confidential transfers, nullifiers, private asset issuance, an unrestricted script engine, and Groth16 monetary authorization are not activated. Placeholder cryptography and unknown algorithm identifiers stay fail-closed.

This candidate does not make the blockchain quantum-resistant. Hybrid authorization requires both signatures on the outputs that use it. Classical outputs remain classical.
