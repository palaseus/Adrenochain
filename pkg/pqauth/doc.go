// Package pqauth is an experimental authorization candidate.
//
// The signature primitive is ML-DSA-65 as exposed by
// github.com/cloudflare/circl/sign/mldsa/mldsa65. The package does not
// implement lattice arithmetic itself. ML-DSA-44, ML-DSA-87, SLH-DSA, and
// ML-KEM are not authorization algorithms here.
//
// Hybrid authorization means both secp256k1 and ML-DSA-65 verify the same
// digest. One valid signature is not enough. There is no OR mode and no
// fallback to the other algorithm.
//
// Spend checks in this package use an in-memory box. They do not call
// Chain.AddBlock, the mempool, or the native UTXO verifier. A witness from
// this package is not a native ScriptSig. Nothing here activates a
// consensus rule or makes Adrenochain quantum-proof.
package pqauth
