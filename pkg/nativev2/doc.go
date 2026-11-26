// Package nativev2 is the experimental Native V2 profile.
//
// It is a separate network. The frozen Native V1 devnet policy is unchanged.
// Header version and the transaction envelope version stay 1 because those
// checks are part of the frozen structural rules. V2 payloads are typed
// locks inside that envelope. A V1 chain never enables this profile.
//
// Outpoints are txv2.IntentID. The native merkle leaf remains
// Transaction.CalculateHash, which covers the witness. txv2.ID still covers
// the witness-committing codec bytes and is not redefined.
package nativev2
