package pqauth

import (
	"bytes"
	"crypto/sha256"
	"fmt"
)

// Key is one public key inside a descriptor.
type Key struct {
	Alg    uint16
	Public []byte
}

// Descriptor is the versioned authorization commitment preimage.
type Descriptor struct {
	Suite uint16
	Keys  []Key
}

// Marshal encodes a descriptor. The encoding is rejected later if it is not
// the unique encoding Parse produces for the same fields.
func (d Descriptor) Marshal() ([]byte, error) {
	n, err := suiteCount(d.Suite)
	if err != nil {
		return nil, err
	}
	if len(d.Keys) != n {
		return nil, fmt.Errorf("%w: key count", ErrMalformed)
	}
	buf := make([]byte, 0, MaxDescriptorLen)
	buf = appendU32(buf, FormatVersion)
	buf = appendU16(buf, d.Suite)
	buf = appendU16(buf, uint16(len(d.Keys)))
	for i, key := range d.Keys {
		if err := algAt(d.Suite, i, key.Alg); err != nil {
			return nil, err
		}
		size := pubSize(key.Alg)
		if len(key.Public) != size {
			return nil, fmt.Errorf("%w: public key length", ErrMalformed)
		}
		buf = appendU16(buf, key.Alg)
		buf = appendU16(buf, uint16(size))
		buf = append(buf, key.Public...)
	}
	if len(buf) > MaxDescriptorLen {
		return nil, fmt.Errorf("%w: descriptor size", ErrMalformed)
	}
	return buf, nil
}

// ParseDescriptor accepts only the canonical encoding.
func ParseDescriptor(in []byte) (Descriptor, error) {
	if len(in) == 0 || len(in) > MaxDescriptorLen {
		return Descriptor{}, fmt.Errorf("%w: descriptor size", ErrMalformed)
	}
	r := reader{b: in}
	version, err := r.u32()
	if err != nil {
		return Descriptor{}, err
	}
	if version != FormatVersion {
		return Descriptor{}, fmt.Errorf("%w: version", ErrUnsupported)
	}
	suite, err := r.u16()
	if err != nil {
		return Descriptor{}, err
	}
	n, err := suiteCount(suite)
	if err != nil {
		return Descriptor{}, err
	}
	count, err := r.u16()
	if err != nil {
		return Descriptor{}, err
	}
	if int(count) != n {
		return Descriptor{}, fmt.Errorf("%w: key count", ErrMalformed)
	}
	d := Descriptor{Suite: suite, Keys: make([]Key, n)}
	for i := 0; i < n; i++ {
		alg, err := r.u16()
		if err != nil {
			return Descriptor{}, err
		}
		if err := algAt(suite, i, alg); err != nil {
			return Descriptor{}, err
		}
		pkLen, err := r.u16()
		if err != nil {
			return Descriptor{}, err
		}
		if int(pkLen) != pubSize(alg) {
			return Descriptor{}, fmt.Errorf("%w: public key length", ErrMalformed)
		}
		pk, err := r.bytes(int(pkLen))
		if err != nil {
			return Descriptor{}, err
		}
		d.Keys[i] = Key{Alg: alg, Public: pk}
	}
	if r.rest() != 0 {
		return Descriptor{}, fmt.Errorf("%w: trailing descriptor bytes", ErrMalformed)
	}
	canon, err := d.Marshal()
	if err != nil {
		return Descriptor{}, err
	}
	if !bytes.Equal(canon, in) {
		return Descriptor{}, fmt.Errorf("%w: noncanonical descriptor", ErrMalformed)
	}
	return d, nil
}

// Commitment is SHA-256 of the domain and the canonical descriptor.
func Commitment(descriptor []byte) ([32]byte, error) {
	if _, err := ParseDescriptor(descriptor); err != nil {
		return [32]byte{}, err
	}
	buf := appendDomain(nil, DescDomain)
	buf = appendLenBytes(buf, descriptor)
	return sha256.Sum256(buf), nil
}

func suiteCount(suite uint16) (int, error) {
	switch suite {
	case SuiteClassical, SuiteMLDSA65:
		return 1, nil
	case SuiteHybridAND:
		return 2, nil
	default:
		return 0, fmt.Errorf("%w: suite", ErrUnsupported)
	}
}

func algAt(suite uint16, index int, alg uint16) error {
	var want uint16
	switch suite {
	case SuiteClassical:
		want = AlgSecp256k1
	case SuiteMLDSA65:
		want = AlgMLDSA65
	case SuiteHybridAND:
		if index == 0 {
			want = AlgSecp256k1
		} else if index == 1 {
			want = AlgMLDSA65
		} else {
			return fmt.Errorf("%w: key count", ErrMalformed)
		}
	default:
		return fmt.Errorf("%w: suite", ErrUnsupported)
	}
	if alg == want {
		return nil
	}
	switch alg {
	case AlgSecp256k1, AlgMLDSA65:
		return fmt.Errorf("%w: algorithm order", ErrMalformed)
	default:
		return fmt.Errorf("%w", ErrUnsupported)
	}
}

func pubSize(alg uint16) int {
	switch alg {
	case AlgSecp256k1:
		return SecpPubSize
	case AlgMLDSA65:
		return MLDSA65PubSize
	default:
		return -1
	}
}
