# Document commitment version 1

This document specifies the byte commitment. Native V2 can carry the resulting digest as a [document anchor](../hardening/NATIVE_V2_SPEC.md). Native V1 has no consensus document carrier. It does not change transaction identifiers, block hashes, or proof of work. `pkg/pdf` version 1 is a different commitment and is unchanged. Its frozen digest remains `1852cf8a9eea66618da9f9f9c0a6aa4d32cd45afd8230c4dd8909f138d115121`.

## Commitment

Hash: SHA-256. Domain: `ADRENOCHAIN_DOC_V1`. Version: `1` as a 32-bit big-endian integer.

The preimage, in order, is:

1. A 64-bit big-endian length and the domain bytes.
2. The version.
3. A 64-bit big-endian salt length and the salt. The length is 0 or 32. Every other length is rejected.
4. A 64-bit big-endian document length and the exact document bytes.
5. One presence byte. `0` means metadata is absent. `1` means metadata is present and is followed by a 64-bit big-endian length and those bytes.

Present empty metadata is a different preimage from absent metadata. The document bytes are not rewritten. PDF structure, Unicode, line endings, and metadata are not normalized. The commitment does not include a signature, a public key, a transaction hash, or a clock reading.

This version refuses a document larger than 32 MiB and metadata larger than 1024 bytes before hashing the body. The length fields are wide enough to describe larger inputs. Callers above the limit are rejected rather than truncated.

An empty document is a valid input. Its commitment is `8ffc97fcbae9b1ed86bcb633a199d4298ecea17a6c275d6d8fbfe50ba27c1d3a`. The known answer for the bytes `alpha\n` with no salt and no metadata is `c9460b36b46fa59df47d8be9186ef01c189b42685a496a5249abf4558882a6e0`.

Salt is optional. It is 32 bytes from a cryptographic random source when the caller asks for one. The caller stores it. It is not written into the document and it is not part of the proof bundle. A short or low-entropy document without salt can be guessed by hashing candidates.

## Document-set tree

This tree is not the transaction Merkle tree.

A leaf is SHA-256 of the length-prefixed domain `ADRENOCHAIN_DOC_LEAF_V1`, version `1`, and the 32-byte commitment. An internal node is SHA-256 of the length-prefixed domain `ADRENOCHAIN_DOC_NODE_V1` and the two 32-byte children, left then right. The caller’s order is significant. Any duplicate commitment is rejected, including a non-adjacent duplicate. An empty set is rejected. A trailing odd commitment is promoted unchanged. It is not hashed with itself. The set is limited to 1024 commitments. A proof carries at most 32 sibling hashes.

The proof records a sibling only when the current node is paired. Its side is implied by the index and the current width. A promoted node consumes no sibling. Verification rejects a missing step, an extra step, a sibling that is not 32 bytes, an index outside the stated leaf count, and a root that does not match. A path shows that one commitment occupies that index under that root. It does not show that the same commitment is absent everywhere else, because the verifier does not receive the other leaves.

## Detached signature statement

An optional signature, if some later tool creates one, covers SHA-256 of this preimage:

1. Length-prefixed `ADRENOCHAIN_DOC_SIG_V1`.
2. Version `1`.
3. The 32-byte commitment.
4. The 32-byte network identifier.

That statement is not a transaction sighash. Verifying it would show that a key signed the commitment for that network. It would not show real-world identity, authorship, or chain inclusion. Version 1 of the verifier does not check signatures.

## What this does not claim

A matching commitment shows that the local bytes, salt, and metadata are the committed inputs. It does not show that a transaction paid for the document, that a block contains it, that a signer wrote it, or that a clock reading is a trusted timestamp.
