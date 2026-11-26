# Portable document proof version 1

Domain `ADRENOCHAIN_DOC_PROOF_V1`, version `1`. The encoding is at most 64 KiB. Parsing rejects an unknown flag, a truncated buffer, trailing bytes, a step count above 32, a document set above 1024, a transaction set above 2^20, a transaction preimage above 48 KiB, more than 32 ancestor headers, and a header list that is not attached to a block. Sections are allocated only after those bounds are checked.

The bundle contains the 32-byte network identifier and the 32-byte document commitment. It does not contain the document, the salt, or the metadata. Those stay with the verifier.

Flag bits:

| Bit | Section |
| --- | --- |
| 0 | Document-set inclusion |
| 1 | Transaction inclusion |
| 2 | Ancestor headers |

Other bits are rejected. Bit 2 requires bit 1.

The document-set section is the leaf count, the index, the sibling hashes, and the root defined in [DOCUMENT_COMMITMENT.md](DOCUMENT_COMMITMENT.md).

The transaction section is the transaction index, the transaction count, the sibling hashes, the exact transaction canonical bytes, and the header fields needed to rebuild `ADRENOCHAIN_BLOCK_V1`. The transaction identifier is SHA-256 of those canonical bytes. The path is the native transaction Merkle path: SHA-256 of the raw concatenation of two 32-byte children, with the odd-tail duplicate applied only after an identical adjacent pair has been rejected. The sibling of that duplicate is implied and is not stored. This path is not the document-set tree.

Ancestor headers are the parent, then its parent, toward genesis. Each header hash must equal the previous header’s previous-block field, and each height must be one less than the child. If the oldest header has height 0 and its previous-block field equals the bundle network, `genesis_reached` is true. That is a hash link, not a consensus validation of the genesis block and not a proof-of-work check.

## Transaction binding

Version 1 has no consensus field that carries this document commitment. A transaction section proves that the supplied canonical bytes are a leaf of the supplied header. It does not prove that those bytes commit to the document. The outcome is `not_anchored`. A malformed transaction path is `invalid`. The data-carrier proposal is not implemented and is not reported as success.

## Verification outcomes

`finality` is always `not_claimed`. Confirmation depth counts blocks built after the inclusion block. The canonical tip has depth 0. Depth is not finality.

| Check | Outcomes |
| --- | --- |
| Document commitment | `valid`, `invalid`, `absent` |
| Document-set inclusion | `valid`, `invalid`, `absent` |
| Transaction binding | `not_anchored`, `invalid` |
| Block inclusion | `valid`, `invalid`, `absent` |
| Header link | `valid`, `invalid`, `absent` |
| Canonical membership | `member`, `displaced`, `unknown`, `wrong_network`, `unavailable`, `not_claimed` |
| Depth | `sufficient`, `insufficient`, `not_applicable` |

`not_claimed` is used when no local history was supplied, and when the bundle has no valid transaction section. A document-only proof is not assigned `wrong_network`. A valid block inclusion in a displaced block stays `block_inclusion=valid` and `canonical_membership=displaced`. Inclusion in a displaced block is not inclusion in the current canonical chain.

Canonical membership is read from a local chain that has loaded and checked its own stored history. A hash returned by a peer is not an input. A block that is only a raw storage record, with no validated-tree entry, is `unknown`. A bundle network that differs from that chain is `wrong_network` and is not looked up. If the chain cannot be opened, the outcome is `unavailable`. Opening a directory does not create a genesis block.

The portable verifier recomputes hashes. It does not accept a block, check proof of work, or apply the monetary rules. Those checks remain in the native validator that produced the local history.
