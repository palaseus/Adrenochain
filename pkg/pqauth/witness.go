package pqauth

import "fmt"

// Signature is one algorithm's signature inside a witness.
type Signature struct {
	Alg uint16
	Sig []byte
}

// Witness reveals the descriptor and one signature per key, in the same order.
type Witness struct {
	Descriptor []byte
	Sigs       []Signature
}

// MarshalWitness encodes a witness. Callers must pass the canonical descriptor.
func MarshalWitness(w Witness) ([]byte, error) {
	d, err := ParseDescriptor(w.Descriptor)
	if err != nil {
		return nil, err
	}
	if len(w.Sigs) != len(d.Keys) {
		return nil, fmt.Errorf("%w: signature count", ErrMalformed)
	}
	buf := make([]byte, 0, MaxWitnessLen)
	buf = appendU32(buf, FormatVersion)
	if len(w.Descriptor) > MaxDescriptorLen {
		return nil, fmt.Errorf("%w: descriptor size", ErrMalformed)
	}
	buf = appendU32(buf, uint32(len(w.Descriptor)))
	buf = append(buf, w.Descriptor...)
	buf = appendU16(buf, uint16(len(w.Sigs)))
	for i, sig := range w.Sigs {
		if err := algAt(d.Suite, i, sig.Alg); err != nil {
			return nil, err
		}
		size := sigSize(sig.Alg)
		if len(sig.Sig) != size {
			return nil, fmt.Errorf("%w: signature length", ErrMalformed)
		}
		buf = appendU16(buf, sig.Alg)
		buf = appendU16(buf, uint16(size))
		buf = append(buf, sig.Sig...)
	}
	if len(buf) > MaxWitnessLen {
		return nil, fmt.Errorf("%w: witness size", ErrMalformed)
	}
	return buf, nil
}

// ParseWitness accepts only a canonical witness.
func ParseWitness(in []byte) (Witness, error) {
	if len(in) == 0 || len(in) > MaxWitnessLen {
		return Witness{}, fmt.Errorf("%w: witness size", ErrMalformed)
	}
	r := reader{b: in}
	version, err := r.u32()
	if err != nil {
		return Witness{}, err
	}
	if version != FormatVersion {
		return Witness{}, fmt.Errorf("%w: version", ErrUnsupported)
	}
	descLen, err := r.u32()
	if err != nil {
		return Witness{}, err
	}
	if descLen == 0 || int(descLen) > MaxDescriptorLen {
		return Witness{}, fmt.Errorf("%w: descriptor size", ErrMalformed)
	}
	desc, err := r.bytes(int(descLen))
	if err != nil {
		return Witness{}, err
	}
	d, err := ParseDescriptor(desc)
	if err != nil {
		return Witness{}, err
	}
	count, err := r.u16()
	if err != nil {
		return Witness{}, err
	}
	if int(count) != len(d.Keys) {
		return Witness{}, fmt.Errorf("%w: signature count", ErrMalformed)
	}
	w := Witness{Descriptor: desc, Sigs: make([]Signature, count)}
	for i := 0; i < int(count); i++ {
		alg, err := r.u16()
		if err != nil {
			return Witness{}, err
		}
		if err := algAt(d.Suite, i, alg); err != nil {
			return Witness{}, err
		}
		sigLen, err := r.u16()
		if err != nil {
			return Witness{}, err
		}
		if int(sigLen) != sigSize(alg) {
			return Witness{}, fmt.Errorf("%w: signature length", ErrMalformed)
		}
		sig, err := r.bytes(int(sigLen))
		if err != nil {
			return Witness{}, err
		}
		w.Sigs[i] = Signature{Alg: alg, Sig: sig}
	}
	if r.rest() != 0 {
		return Witness{}, fmt.Errorf("%w: trailing witness bytes", ErrMalformed)
	}
	return w, nil
}

func sigSize(alg uint16) int {
	switch alg {
	case AlgSecp256k1:
		return SecpSigSize
	case AlgMLDSA65:
		return MLDSA65SigSize
	default:
		return -1
	}
}
