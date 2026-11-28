package txv2

// Material is the parsed authorization content of one witness.
// Opening a witness checks structure only. It does not verify a signature.
type Material struct {
	Type       uint16
	Public     []byte
	Signature  []byte
	Descriptor []byte
	Algs       []uint16
	Publics    [][]byte
	Sigs       [][]byte
}

// OpenWitness splits a canonical witness into keys and signatures.
// The returned slices are copies. Encoding bytes are unchanged.
func OpenWitness(w Witness) (Material, error) {
	if _, err := witnessBody(w.Type, w.Body); err != nil {
		return Material{}, err
	}
	switch w.Type {
	case WitLegacy:
		pub := append([]byte(nil), w.Body[:SecpPubLen]...)
		sig := append([]byte(nil), w.Body[SecpPubLen:]...)
		return Material{
			Type:      WitLegacy,
			Public:    pub,
			Signature: sig,
			Algs:      []uint16{AlgSecp256k1},
			Publics:   [][]byte{pub},
			Sigs:      [][]byte{sig},
		}, nil
	case WitMLDSA, WitHybrid:
		return openPQ(w)
	default:
		return Material{}, ErrUnsupported
	}
}

func openPQ(w Witness) (Material, error) {
	c := cursor{b: w.Body}
	if _, err := c.u32(); err != nil {
		return Material{}, err
	}
	if _, err := c.u16(); err != nil {
		return Material{}, err
	}
	n, err := c.u16()
	if err != nil {
		return Material{}, err
	}
	algs := make([]uint16, n)
	pubs := make([][]byte, n)
	for i := 0; i < int(n); i++ {
		algs[i], err = c.u16()
		if err != nil {
			return Material{}, err
		}
		sz, err := c.u16()
		if err != nil {
			return Material{}, err
		}
		pk, err := c.take(int(sz))
		if err != nil {
			return Material{}, err
		}
		pubs[i] = append([]byte(nil), pk...)
	}
	desc := append([]byte(nil), w.Body[:c.i]...)
	count, err := c.u16()
	if err != nil {
		return Material{}, err
	}
	sigs := make([][]byte, count)
	for i := 0; i < int(count); i++ {
		if _, err := c.u16(); err != nil {
			return Material{}, err
		}
		sz, err := c.u16()
		if err != nil {
			return Material{}, err
		}
		sig, err := c.take(int(sz))
		if err != nil {
			return Material{}, err
		}
		sigs[i] = append([]byte(nil), sig...)
	}
	if c.i != len(c.b) {
		return Material{}, ErrMalformed
	}
	return Material{
		Type:       w.Type,
		Descriptor: desc,
		Algs:       algs,
		Publics:    pubs,
		Sigs:       sigs,
	}, nil
}
