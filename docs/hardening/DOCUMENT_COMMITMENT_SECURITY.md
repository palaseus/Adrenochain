# Document commitment security and privacy

Version 1 assumes SHA-256 collision resistance and second-preimage resistance. It is not a post-quantum argument and it is not a zero-knowledge proof.

## Encoding

Domains separate a document commitment, a document-set leaf, a document-set node, a transaction Merkle node, a block header, a transaction sighash, and an optional detached signature statement. Variable-length fields carry an explicit length, so two different splits of the same byte string do not share a preimage. The document-set tree rejects every duplicate commitment it is asked to build. The transaction tree rejects an identical adjacent pair before it duplicates an odd tail. Those are different rules, and a document root is not a transaction root.

A proof does not accept a sibling on the wrong side: the side is implied by the index. Extra steps, missing steps, truncated bundles, and trailing bytes fail. Flipping a sibling, a commitment, a transaction identifier, or a header field changes the recomputed root or the block hash.

A single document-set path does not prove global uniqueness. The builder refuses duplicates. A verifier that sees only one path cannot see a second copy that was never put in the proof.

## Replay and substitution

The commitment itself is not bound to a network. The same bytes produce the same commitment everywhere. The proof bundle carries a network identifier. A canonical check rejects a bundle whose network is not the local chain. The optional signature statement also covers the network, so that statement is not the same bytes on two networks. Neither check is a consensus rule.

Replacing the document, the salt, or the metadata produces a different commitment. A valid proof for one commitment does not verify a different file. Putting a different commitment into an otherwise valid bundle fails the document-set path, because the leaf is the commitment.

## What a chain proof is

Transaction inclusion shows that one canonical transaction byte string is a leaf under the header’s Merkle root, and that the header bytes hash to a block identifier. It does not show that the document commitment is inside that transaction. No such consensus carrier exists. See [DATA_CARRIER_PROPOSAL.md](DATA_CARRIER_PROPOSAL.md). That proposal is not active.

A transaction signature authorizes an input spend under `ADRENOCHAIN_SIGHASH_V1`. It does not assert that the signer wrote a document. A block timestamp is the miner’s Unix-second field in the header. It is not an independently trusted wall clock and it is not a legal timestamp. Confirmation depth is reversible. This verifier does not claim finality.

## Privacy

The document is hashed locally. The tools open it read-only and do not send it to a node. The proof bundle does not contain the document, the salt, or the metadata. Logs and the machine-readable result contain the commitment and the status fields, not the file body.

Publishing a proof does not publish the document. Publishing an unsalted commitment to a short or guessable document lets anyone test candidates. A 32-byte salt blocks that guessing only while the salt stays off the channel the guesser can see. The caller generates and stores the salt. The anchor command does not exist as a successful operation, so the salt is not placed on chain by this tool.

Metadata is opaque and is hashed only when the caller marks it present. It is not parsed and not copied into the bundle.

## Bounds

Documents above 32 MiB, metadata above 1024 bytes, bundles above 64 KiB, proofs above 32 steps, and declared transaction preimages above 48 KiB are rejected before the corresponding buffer is used as a proof input. A claimed step count or preimage length above the bound is rejected before that many bytes are allocated. These bounds are application limits. They are not consensus block limits.
