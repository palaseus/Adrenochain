package nativev2

import (
	"encoding/binary"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/txv2"
)

// LockPrefix is the typed-output marker carried in ScriptPubKey.
const LockPrefix = "ADNV2"

// LockScript encodes one typed native output body.
func LockScript(kind uint16, body []byte) ([]byte, error) {
	switch kind {
	case txv2.OutLegacy:
		if len(body) != txv2.LegacyScriptLen {
			return nil, txv2.ErrMalformed
		}
	case txv2.OutData, txv2.OutMLDSA, txv2.OutHybrid:
		if len(body) != txv2.DigestLen {
			return nil, txv2.ErrMalformed
		}
	default:
		return nil, txv2.ErrUnsupported
	}
	buf := make([]byte, len(LockPrefix)+2+len(body))
	copy(buf, LockPrefix)
	binary.BigEndian.PutUint16(buf[len(LockPrefix):], kind)
	copy(buf[len(LockPrefix)+2:], body)
	return buf, nil
}

// DecodeLock reads a typed lock. Dust is not applied here. A data output
// must have value zero. Proof and unknown types are rejected.
func DecodeLock(script []byte, value uint64) (txv2.Output, error) {
	var out txv2.Output
	if len(script) < len(LockPrefix)+2 {
		return out, txv2.ErrMalformed
	}
	if string(script[:len(LockPrefix)]) != LockPrefix {
		return out, txv2.ErrUnsupported
	}
	kind := binary.BigEndian.Uint16(script[len(LockPrefix):])
	body := script[len(LockPrefix)+2:]
	switch kind {
	case txv2.OutLegacy:
		if len(body) != txv2.LegacyScriptLen {
			return out, txv2.ErrMalformed
		}
	case txv2.OutData:
		if value != 0 || len(body) != txv2.DigestLen {
			return out, txv2.ErrMoney
		}
	case txv2.OutMLDSA, txv2.OutHybrid:
		if len(body) != txv2.DigestLen {
			return out, txv2.ErrMalformed
		}
	default:
		return out, txv2.ErrUnsupported
	}
	out.Type = kind
	out.Value = value
	out.Body = append([]byte(nil), body...)
	if kind != txv2.OutLegacy {
		copy(out.Digest[:], body)
	}
	if kind == txv2.OutData && !block.IsNativeV2DataScript(script) {
		return out, txv2.ErrMalformed
	}
	return out, nil
}
