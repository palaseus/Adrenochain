> Release context: this package/application guide does not establish a supported native network capability or production assurance. See the [current release scope](../../../docs/hardening/CAPABILITY_MATRIX.md) and [Continuation X](../../../docs/hardening/CONTINUATION_X.md). Research features and historical package metrics do not imply validated native financial execution.

# `pkg/crypto/stealth` — ERC-5564 Stealth Addresses

Experimental secp256k1 stealth-address construction inspired by ERC-5564 and ERC-6538. Standards conformance, unlinkability and native integration have not been established. Do not use it to protect real funds or sensitive identities.

## Protocol

A recipient publishes a **meta-address** `(spend_pub, view_pub)`. A sender who
wants to pay them:

1. Generates an **ephemeral** key pair `(e_priv, e_pub)`.
2. Computes `spend_shared_x = ECDH(e_priv, spend_pub)` and
   `spend_shared = SHA-512(e_pub || spend_pub || spend_shared_x)`.
3. Derives `scalar = spend_shared[0:32] mod n` and the **stealth address**
   `stealth_spend = spend_pub + scalar * G`.
4. Computes `view_shared_x = ECDH(e_priv, view_pub)` and
   `view_shared = SHA-512(e_pub || view_pub || view_shared_x)`;
   sets `view_tag = view_shared[32]`.
5. Publishes an **announcement** `(e_pub, stealth_spend, view_tag)` with the
   transfer.

The recipient:

* **Scans** announcements off-chain using the **viewing key**: recomputes
  `view_shared` from `ECDH(view_priv, e_pub)` and compares `view_tag`. The intended property is recipient recognition without publicly linking the stealth address to the meta-address. This is a design objective, not a verified privacy guarantee.
* **Recovers spend authority** with the **spending key**:
  `stealth_priv = spend_priv + scalar(spend_shared[0:32])`, where
  `spend_shared` comes from `ECDH(spend_priv, e_pub)`.

## API

* `GenerateMetaAddress()` — recipient meta-address + spend/view private keys.
* `GenerateEphemeralKey()` — sender ephemeral key pair.
* `GenerateStealthAddress(meta, ephem)` — stealth address + announcement.
* `meta.Scan(ann, viewPriv)` — off-chain recognition (viewing key).
* `RecoverSpendPrivateKey(meta, spendPriv, ann)` — spend authority (spending key).

## Privacy properties

* Recipient-address unlinkability is a research objective, not a proven property of this implementation.
* Sender learns nothing about the recipient beyond the meta-address.
* Viewing key enables scanning without spend authority.
* Security: view tag reveals one byte (~124-bit privacy); the scalar derivation
  is ~128-bit against the discrete-log assumption on secp256k1.

## Related

* [`pkg/crypto/pqc`](../pqc/README.md) — retired placeholders; not a usable KEM or signature suite
* ERC-5564: https://eips.ethereum.org/EIPS/eip-5564
* ERC-6538: https://eips.ethereum.org/EIPS/eip-6538
