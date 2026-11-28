package doccommit

import "encoding/binary"

const nativeDataPrefix = "ADNV2"

// dataCarriers lists 32-byte data-carrier bodies in a native transaction
// preimage. parsed is false when the preimage is not the version-1
// canonical encoding. An empty list with parsed true means the transaction
// has no data carrier.
func dataCarriers(canonical []byte) (found [][32]byte, parsed bool) {
	r := reader{b: canonical}
	dlen, err := r.u64()
	if err != nil || dlen != uint64(len("ADRENOCHAIN_TX_V1")) {
		return nil, false
	}
	dom, err := r.exact(len("ADRENOCHAIN_TX_V1"))
	if err != nil || string(dom) != "ADRENOCHAIN_TX_V1" {
		return nil, false
	}
	if _, err = r.u32(); err != nil {
		return nil, false
	}
	if _, err = r.u64(); err != nil {
		return nil, false
	}
	if _, err = r.u64(); err != nil {
		return nil, false
	}
	nIn, err := r.u64()
	if err != nil || nIn > 10000 {
		return nil, false
	}
	for i := uint64(0); i < nIn; i++ {
		flag, err := r.u8()
		if err != nil || (flag != 0 && flag != 1) {
			return nil, false
		}
		if flag == 0 {
			continue
		}
		if _, err = r.bytes(); err != nil {
			return nil, false
		}
		if _, err = r.u32(); err != nil {
			return nil, false
		}
		if _, err = r.bytes(); err != nil {
			return nil, false
		}
		if _, err = r.u32(); err != nil {
			return nil, false
		}
	}
	nOut, err := r.u64()
	if err != nil || nOut > 10000 {
		return nil, false
	}
	for i := uint64(0); i < nOut; i++ {
		flag, err := r.u8()
		if err != nil || (flag != 0 && flag != 1) {
			return nil, false
		}
		if flag == 0 {
			continue
		}
		if _, err = r.u64(); err != nil {
			return nil, false
		}
		script, err := r.bytes()
		if err != nil {
			return nil, false
		}
		if body, ok := dataBody(script); ok {
			found = append(found, body)
		}
	}
	if err := r.done(); err != nil {
		return nil, false
	}
	return found, true
}

func dataBody(script []byte) ([32]byte, bool) {
	var out [32]byte
	if len(script) != len(nativeDataPrefix)+2+32 {
		return out, false
	}
	if string(script[:len(nativeDataPrefix)]) != nativeDataPrefix {
		return out, false
	}
	if binary.BigEndian.Uint16(script[len(nativeDataPrefix):len(nativeDataPrefix)+2]) != 2 {
		return out, false
	}
	copy(out[:], script[len(nativeDataPrefix)+2:])
	return out, true
}

func (r *reader) bytes() ([]byte, error) {
	n, err := r.u64()
	if err != nil {
		return nil, err
	}
	if n > uint64(len(r.b)-r.i) {
		return nil, errProof
	}
	return r.exact(int(n))
}

func bindStatus(canonical []byte, commitment [32]byte) string {
	found, parsed := dataCarriers(canonical)
	if !parsed || len(found) == 0 {
		return StatusNotAnchored
	}
	for _, body := range found {
		if body == commitment {
			return StatusValid
		}
	}
	return StatusInvalid
}
