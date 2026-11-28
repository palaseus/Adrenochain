// Package txv2 is an isolated Native V2 transaction codec.
//
// It does not replace pkg/block, does not run inside cmd/gochain, and does
// not activate a consensus rule. Version 1 transactions stay on the existing
// canonical preimage. A version field of 2 inside that preimage is not a V2
// transaction. Proof-bearing output type 5 is reserved and rejected.
package txv2
