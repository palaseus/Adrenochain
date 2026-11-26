// Package doccommit builds and checks portable document commitments.
//
// A commitment is SHA-256 of a versioned, length-prefixed preimage of the
// exact document bytes. It is not a transaction identifier, not a signature,
// and not a consensus rule. Nothing in this package changes block acceptance.
//
// The PDF commitment in pkg/pdf is a different construction and is left as it
// is. This package does not call it and does not call the chain validator.
package doccommit
