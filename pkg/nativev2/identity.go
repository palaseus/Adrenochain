package nativev2

import "github.com/palaseus/adrenochain/pkg/block"

// IntentID is the witness-free outpoint identifier.
// It is not a witness commitment and it is not the envelope hash.
type IntentID [32]byte

// EnvelopeID is SHA-256 of the native transaction canonical bytes, including ScriptSig.
// It is the Merkle leaf. It is not an outpoint on the native-v2 profile.
type EnvelopeID [32]byte

// Classify returns the two native identifiers for one envelope.
// signedID is txv2.ID when the caller has already computed it. This function
// does not recompute the codec identifier, so the two results cannot be swapped
// by reading a single [32]byte return.
func Classify(network []byte, tx *block.Transaction) (IntentID, EnvelopeID, error) {
	var intent IntentID
	var envelope EnvelopeID
	if tx == nil {
		return intent, envelope, errMalformed()
	}
	id, err := IntentOf(network, tx)
	if err != nil {
		return intent, envelope, err
	}
	intent = IntentID(id)
	sum := tx.CalculateHash()
	if len(sum) != 32 {
		return intent, envelope, errMalformed()
	}
	copy(envelope[:], sum)
	return intent, envelope, nil
}

func errMalformed() error {
	return errClass{msg: "nativev2: transaction identity is incomplete"}
}

type errClass struct{ msg string }

func (e errClass) Error() string { return e.msg }
