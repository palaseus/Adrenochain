# Document attestation

`pkg/pdf` is experimental. It is not called from `Chain.AddBlock` or `cmd/gochain`.

## Confirmed by source, then corrected

Before this change, `CalculatePDFHash` concatenated `DocumentType` and `DocumentName` without lengths, hashed only title, author, subject, page count, uploader id, and description, and appended `Transaction.Hash`. `NewPDFTransaction` then stored that digest in `Transaction.Hash`. A later call included the new value, so the stored digest was not a fixed point. `IsValid` compared `Transaction.Hash` with itself and did not recompute the preimage. `UploadTimestamp` is `time.Now().UTC()`.

The replacement, commitment version 1, is implemented in `CalculatePDFHash`:

- Domain `ADRENOCHAIN_PDF_COMMITMENT_V1` and version `1`.
- Length prefixes on variable-length fields.
- Document hash, size, type, name, local Unix nanoseconds, and content hash.
- Base transaction version, fee, lock time, and length-prefixed inputs and outputs. `Transaction.Hash` is not an input.
- Metadata title, author, subject, description, page count, file size, uploader id, keywords and tags in stated order, and custom fields sorted by key.
- `Commitment` stores the digest. `IsValid` recomputes it.
- `Signature` and `PublicKey` stay outside the preimage and are not verified.

`TestPDFCommitmentRecomputationAndCanonicalEncoding` checks the name/type boundary, custom-field order, a keyword change, a stale commitment, and a tampered serialized name. `TestPDFCommitmentVector` locks the known answer in `docs/protocol/TEST_VECTORS.md`. `go test ./pkg/pdf/ -count=1 -timeout 3m` exited 0.

## Not implemented

- A portable inclusion receipt.
- A Merkle proof against a block.
- A check that the block is on the best chain, or that a reorganization removed it.
- Restart replay of attestation status. There is no attestation state in the chain.
- External anchoring.
- Verification of the uploader signature.

A matching commitment shows that the committed fields are unchanged. It does not show that a document was included in a valid history, that the local clock was correct, or that the file remains available.

## Serialization incompatibility

Stored PDF JSON that lacks `commitment`, or that was produced by the previous self-referential hash, fails `DeserializePDF`. No chain data migration is involved, because this object is not chain state.
