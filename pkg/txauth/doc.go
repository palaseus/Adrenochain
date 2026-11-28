// Package txauth authorizes Native V2 spends and applies an isolated
// monetary transition.
//
// The decision comes from the referenced output, not from an algorithm
// selected by the spending transaction. Classical secp256k1, ML-DSA-65, and
// hybrid AND are the only spendable authorization types. Proof-bearing
// outputs stay rejected. This package does not import the native chain, does
// not admit mempool transactions, and does not activate a consensus rule.
//
// ML-DSA-65 verification is pqauth's CIRCL implementation. This package does
// not contain a second ML-DSA. SLH-DSA and ML-KEM are not implemented.
// A hybrid witness is authorized only when both signatures verify over the
// same digest. Structural completeness is not authorization.
//
// The AND construction retains authorization security only while all of the
// following hold: both signatures are checked and neither is skipped; both
// cover AuthDigest; the descriptor commitment is taken from the referenced
// output; the ML-DSA context is adrenochain-auth-v1; the ML-DSA parameter
// set is ML-DSA-65; and the classical signature is low-S secp256k1. A break
// of both schemes, a consensus-rule bypass, or a collision of the descriptor
// commitment is outside this claim. The construction is not quantum-resistant
// confidentiality and is not a claim that secp256k1 survives a quantum break.
package txauth
