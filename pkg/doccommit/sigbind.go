package doccommit

import "crypto/sha256"

// SignatureDomain separates an optional detached signature from a transaction
// signature. Signing this message does not authorize a spend, does not prove
// real-world identity, and is not checked by Verify.
const SignatureDomain = "ADRENOCHAIN_DOC_SIG_V1"

// SignaturePreimage is the byte string an optional detached signature covers
// before hashing. The signed message is SHA-256 of this preimage. The
// commitment and the network are both inside it, so the statement is not a
// bare document hash and is not reusable as the same statement on another
// network. Consensus authorization is unchanged: this preimage is not a
// transaction sighash.
func SignaturePreimage(network, commitment [32]byte) []byte {
	var buf []byte
	buf = appendU64Bytes(buf, uint64(len(SignatureDomain)))
	buf = append(buf, SignatureDomain...)
	buf = appendU32Bytes(buf, Version)
	buf = append(buf, commitment[:]...)
	buf = append(buf, network[:]...)
	return buf
}

// SignatureMessage is the digest a detached signer would sign.
func SignatureMessage(network, commitment [32]byte) [32]byte {
	return sha256.Sum256(SignaturePreimage(network, commitment))
}

func appendU32Bytes(dst []byte, v uint32) []byte {
	var b [4]byte
	b[0] = byte(v >> 24)
	b[1] = byte(v >> 16)
	b[2] = byte(v >> 8)
	b[3] = byte(v)
	return append(dst, b[:]...)
}

func appendU64Bytes(dst []byte, v uint64) []byte {
	var b [8]byte
	b[0] = byte(v >> 56)
	b[1] = byte(v >> 48)
	b[2] = byte(v >> 40)
	b[3] = byte(v >> 32)
	b[4] = byte(v >> 24)
	b[5] = byte(v >> 16)
	b[6] = byte(v >> 8)
	b[7] = byte(v)
	return append(dst, b[:]...)
}
