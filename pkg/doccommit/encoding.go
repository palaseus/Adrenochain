package doccommit

import (
	"encoding/binary"
	"hash"
	"io"
)

func writeU32(w io.Writer, v uint32) {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	_, _ = w.Write(b[:])
}

func writeU64(w io.Writer, v uint64) {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	_, _ = w.Write(b[:])
}

func writeDomain(w io.Writer, domain string) {
	writeU64(w, uint64(len(domain)))
	_, _ = w.Write([]byte(domain))
}

func writeBytes(w io.Writer, v []byte) {
	writeU64(w, uint64(len(v)))
	_, _ = w.Write(v)
}

func sum(h hash.Hash) [32]byte {
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

type reader struct {
	b []byte
	i int
}

func (r *reader) need(n int) error {
	if n < 0 || r.i > len(r.b) || n > len(r.b)-r.i {
		return errProof
	}
	return nil
}

func (r *reader) exact(n int) ([]byte, error) {
	if err := r.need(n); err != nil {
		return nil, errProof
	}
	p := r.b[r.i : r.i+n]
	r.i += n
	return p, nil
}

func (r *reader) u8() (byte, error) {
	p, err := r.exact(1)
	if err != nil {
		return 0, err
	}
	return p[0], nil
}

func (r *reader) u16() (uint16, error) {
	p, err := r.exact(2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(p), nil
}

func (r *reader) u32() (uint32, error) {
	p, err := r.exact(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(p), nil
}

func (r *reader) u64() (uint64, error) {
	p, err := r.exact(8)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(p), nil
}

func (r *reader) copy32() ([32]byte, error) {
	p, err := r.exact(32)
	if err != nil {
		return [32]byte{}, err
	}
	var out [32]byte
	copy(out[:], p)
	return out, nil
}

func (r *reader) done() error {
	if r.i != len(r.b) {
		return errProof
	}
	return nil
}
