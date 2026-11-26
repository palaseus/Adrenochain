package pqauth

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Sentinels. Wrappers add a static reason and never the key or signature bytes.
var (
	ErrMalformed    = errors.New("pqauth: malformed encoding")
	ErrUnsupported  = errors.New("pqauth: unsupported algorithm")
	ErrUnauthorized = errors.New("pqauth: authorization rejected")
	ErrAccount      = errors.New("pqauth: monetary check failed")
)

func appendU16(dst []byte, v uint16) []byte {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], v)
	return append(dst, b[:]...)
}

func appendU32(dst []byte, v uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return append(dst, b[:]...)
}

func appendU64(dst []byte, v uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	return append(dst, b[:]...)
}

func appendDomain(dst []byte, domain string) []byte {
	dst = appendU64(dst, uint64(len(domain)))
	return append(dst, domain...)
}

func appendLenBytes(dst, value []byte) []byte {
	dst = appendU64(dst, uint64(len(value)))
	return append(dst, value...)
}

type reader struct {
	b []byte
}

func (r *reader) u16() (uint16, error) {
	if len(r.b) < 2 {
		return 0, fmt.Errorf("%w: truncated", ErrMalformed)
	}
	v := binary.BigEndian.Uint16(r.b[:2])
	r.b = r.b[2:]
	return v, nil
}

func (r *reader) u32() (uint32, error) {
	if len(r.b) < 4 {
		return 0, fmt.Errorf("%w: truncated", ErrMalformed)
	}
	v := binary.BigEndian.Uint32(r.b[:4])
	r.b = r.b[4:]
	return v, nil
}

func (r *reader) u64() (uint64, error) {
	if len(r.b) < 8 {
		return 0, fmt.Errorf("%w: truncated", ErrMalformed)
	}
	v := binary.BigEndian.Uint64(r.b[:8])
	r.b = r.b[8:]
	return v, nil
}

func (r *reader) bytes(n int) ([]byte, error) {
	if n < 0 || len(r.b) < n {
		return nil, fmt.Errorf("%w: truncated", ErrMalformed)
	}
	out := append([]byte(nil), r.b[:n]...)
	r.b = r.b[n:]
	return out, nil
}

func (r *reader) rest() int { return len(r.b) }
