package block

import "encoding/binary"

// Development-network commitment version. These preimages are not the
// historical un-length-prefixed concatenation. A node does not reinterpret
// an old identifier as a new one: a stored block whose hash was computed
// with the previous preimage fails to load and its files are left in place.
const (
	txCommitmentDomain    = "ADRENOCHAIN_TX_V1"
	blockCommitmentDomain = "ADRENOCHAIN_BLOCK_V1"
)

// CanonicalBytes is the versioned, length-prefixed transaction preimage.
// The transaction hash is not an input. Declared fee is included so two
// transactions that differ only by that field have different identifiers.
// The monetary cap does not treat the field as the fee.
func (tx *Transaction) CanonicalBytes() []byte {
	buf := appendDomain(nil, txCommitmentDomain)
	buf = appendUint32(buf, tx.Version)
	buf = appendUint64(buf, tx.LockTime)
	buf = appendUint64(buf, tx.Fee)
	buf = appendUint64(buf, uint64(len(tx.Inputs)))
	for _, input := range tx.Inputs {
		if input == nil {
			buf = append(buf, 0)
			continue
		}
		buf = append(buf, 1)
		buf = appendBytes(buf, input.PrevTxHash)
		buf = appendUint32(buf, input.PrevTxIndex)
		buf = appendBytes(buf, input.ScriptSig)
		buf = appendUint32(buf, input.Sequence)
	}
	buf = appendUint64(buf, uint64(len(tx.Outputs)))
	for _, output := range tx.Outputs {
		if output == nil {
			buf = append(buf, 0)
			continue
		}
		buf = append(buf, 1)
		buf = appendUint64(buf, output.Value)
		buf = appendBytes(buf, output.ScriptPubKey)
	}
	return buf
}

// CanonicalBytes is the versioned, length-prefixed header preimage.
// The block hash is not an input. Timestamp is Unix seconds, the same clock
// the difficulty adjustment reads.
func (h *Header) CanonicalBytes() []byte {
	buf := appendDomain(nil, blockCommitmentDomain)
	buf = appendUint32(buf, h.Version)
	buf = appendBytes(buf, h.PrevBlockHash)
	buf = appendBytes(buf, h.MerkleRoot)
	var unix uint64
	if !h.Timestamp.IsZero() {
		unix = uint64(h.Timestamp.Unix())
	}
	buf = appendUint64(buf, unix)
	buf = appendUint64(buf, h.Difficulty)
	buf = appendUint64(buf, h.Nonce)
	buf = appendUint64(buf, h.Height)
	return buf
}

func appendDomain(dst []byte, domain string) []byte {
	dst = appendUint64(dst, uint64(len(domain)))
	return append(dst, domain...)
}

func appendBytes(dst, value []byte) []byte {
	dst = appendUint64(dst, uint64(len(value)))
	return append(dst, value...)
}

func appendUint32(dst []byte, value uint32) []byte {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], value)
	return append(dst, buf[:]...)
}

func appendUint64(dst []byte, value uint64) []byte {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], value)
	return append(dst, buf[:]...)
}
