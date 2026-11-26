package txv2

import (
	"crypto/sha256"
	"encoding/binary"
)

// IntentDomain separates the witness-free intent identifier from ID.
// ID remains SHA-256(Marshal(tx)) and still commits every witness.
// IntentID is not a redefinition of that identifier.
const IntentDomain = "ADRENOCHAIN_TXID_V2"

// IntentID is the transaction-intent identifier.
// It covers version, network, lock time, declared fee, outpoints, sequences,
// and outputs. It does not cover witnesses. A coinbase has zero inputs.
// Spending transactions use the same function with one or more inputs.
// Dust is not an identity rule: a genesis output below the spend threshold
// still has an intent identifier. Marshal still rejects that output.
func IntentID(tx *Tx) ([DigestLen]byte, error) {
	var zero [DigestLen]byte
	if tx == nil {
		return zero, ErrMalformed
	}
	if len(tx.Inputs) > MaxInputs || len(tx.Outputs) == 0 || len(tx.Outputs) > MaxOutputs {
		return zero, ErrMalformed
	}
	if len(tx.Inputs) > 0 {
		if err := duplicateInputs(tx.Inputs); err != nil {
			return zero, err
		}
	}
	buf := make([]byte, 0, 256)
	buf = appendU64(buf, uint64(len(IntentDomain)))
	buf = append(buf, IntentDomain...)
	buf = appendU32(buf, Version)
	buf = append(buf, tx.Network[:]...)
	buf = appendU64(buf, tx.LockTime)
	buf = appendU64(buf, tx.Fee)
	buf = appendU32(buf, uint32(len(tx.Inputs)))
	for i := range tx.Inputs {
		in := &tx.Inputs[i]
		buf = append(buf, in.Prev[:]...)
		buf = appendU32(buf, in.Index)
		buf = appendU32(buf, in.Sequence)
	}
	buf = appendU32(buf, uint32(len(tx.Outputs)))
	for i := range tx.Outputs {
		var err error
		buf, err = writeOutput(buf, &tx.Outputs[i], false)
		if err != nil {
			return zero, err
		}
	}
	return sha256.Sum256(buf), nil
}

// WitnessScript is the native ScriptSig body: witness type then witness body.
func WitnessScript(w Witness) ([]byte, error) {
	body, err := witnessBody(w.Type, w.Body)
	if err != nil {
		return nil, err
	}
	buf := appendU16(nil, w.Type)
	return append(buf, body...), nil
}

// ParseWitnessScript reverses WitnessScript. The witness is not a signature.
func ParseWitnessScript(script []byte) (Witness, error) {
	if len(script) < 2 {
		return Witness{}, ErrMalformed
	}
	kind := binary.BigEndian.Uint16(script[:2])
	body, err := witnessBody(kind, script[2:])
	if err != nil {
		return Witness{}, err
	}
	return Witness{Type: kind, Body: append([]byte(nil), body...)}, nil
}
