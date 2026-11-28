package block

import "encoding/binary"

// Native V2 data outputs are carried inside a version-1 transaction script.
// The envelope version stays SupportedTransactionVersion. The prefix is what
// a V1 monetary check still rejects, because the value is zero.
const (
	nativeV2LockPrefix = "ADNV2"
	nativeV2DataType   = uint16(2)
	nativeV2DataBody   = 32
)

// IsNativeV2DataScript reports a value-0 data carrier.
// It does not authorize the output and it does not make the output spendable.
func IsNativeV2DataScript(script []byte) bool {
	if len(script) != len(nativeV2LockPrefix)+2+nativeV2DataBody {
		return false
	}
	if string(script[:len(nativeV2LockPrefix)]) != nativeV2LockPrefix {
		return false
	}
	return binary.BigEndian.Uint16(script[len(nativeV2LockPrefix):len(nativeV2LockPrefix)+2]) == nativeV2DataType
}
