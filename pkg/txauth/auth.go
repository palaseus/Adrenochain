package txauth

import (
	"bytes"
	"crypto/sha256"
	"errors"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/pqauth"
	"github.com/palaseus/adrenochain/pkg/txv2"
)

// ErrUnauthorized means the referenced output did not accept the witness.
// A failed new authorization type is not retried as a legacy spend.
var ErrUnauthorized = errors.New("txauth: unauthorized")

// Secrets holds disposable signing keys for one output descriptor.
// Descriptor is required for ML-DSA-65 and hybrid outputs. Its commitment
// must equal the referenced output body.
type Secrets struct {
	Secp       []byte
	ML         []byte
	Descriptor []byte
}

// Authorize verifies the witness on tx.Inputs[index] against prev.
// prev is the referenced output. The witness algorithm cannot replace it.
// Monetary conservation is not checked here.
func Authorize(tx *txv2.Tx, index int, prev txv2.Output) error {
	if tx == nil || index < 0 || index >= len(tx.Inputs) {
		return txv2.ErrMalformed
	}
	wit := tx.Inputs[index].Witness
	if err := txv2.CheckSpend(prev.Type, wit.Type); err != nil {
		return err
	}
	mat, err := txv2.OpenWitness(wit)
	if err != nil {
		return err
	}
	digest, err := AuthDigest(tx, index, prev)
	if err != nil {
		return err
	}
	switch prev.Type {
	case txv2.OutLegacy:
		sum := sha256.Sum256(mat.Public)
		if !bytes.Equal(sum[12:], prev.Body) {
			return ErrUnauthorized
		}
		if !pqauth.VerifySecp256k1(mat.Public, digest[:], mat.Signature) {
			return ErrUnauthorized
		}
		return nil
	case txv2.OutMLDSA, txv2.OutHybrid:
		return authorizePQ(prev, mat, digest[:])
	default:
		return txv2.ErrUnsupported
	}
}

func authorizePQ(prev txv2.Output, mat txv2.Material, digest []byte) error {
	got, err := pqauth.Commitment(mat.Descriptor)
	if err != nil {
		return err
	}
	if !bytes.Equal(got[:], prev.Body) {
		return ErrUnauthorized
	}
	d, err := pqauth.ParseDescriptor(mat.Descriptor)
	if err != nil {
		return err
	}
	switch prev.Type {
	case txv2.OutMLDSA:
		if d.Suite != pqauth.SuiteMLDSA65 {
			return ErrUnauthorized
		}
	case txv2.OutHybrid:
		if d.Suite != pqauth.SuiteHybridAND {
			return ErrUnauthorized
		}
	default:
		return txv2.ErrUnsupported
	}
	if len(mat.Sigs) != len(d.Keys) || len(d.Keys) == 0 {
		return txv2.ErrMalformed
	}
	for i, key := range d.Keys {
		if mat.Algs[i] != key.Alg || !bytes.Equal(mat.Publics[i], key.Public) {
			return ErrUnauthorized
		}
		switch key.Alg {
		case pqauth.AlgSecp256k1:
			if !pqauth.VerifySecp256k1(key.Public, digest, mat.Sigs[i]) {
				return ErrUnauthorized
			}
		case pqauth.AlgMLDSA65:
			if !pqauth.VerifyMLDSA(key.Public, digest, []byte(pqauth.MLContext), mat.Sigs[i]) {
				return ErrUnauthorized
			}
		default:
			return txv2.ErrUnsupported
		}
	}
	return nil
}

// Sign builds the witness for one input. Both hybrid signatures cover AuthDigest.
// ML-DSA signatures are hedged. The caller supplies disposable keys.
func Sign(tx *txv2.Tx, index int, prev txv2.Output, sec Secrets) (txv2.Witness, error) {
	var zero txv2.Witness
	digest, err := AuthDigest(tx, index, prev)
	if err != nil {
		return zero, err
	}
	switch prev.Type {
	case txv2.OutLegacy:
		return signLegacy(digest[:], prev, sec)
	case txv2.OutMLDSA, txv2.OutHybrid:
		return signPQ(digest[:], prev, sec)
	default:
		return zero, txv2.ErrUnsupported
	}
}

func signLegacy(digest []byte, prev txv2.Output, sec Secrets) (txv2.Witness, error) {
	var zero txv2.Witness
	if len(sec.Secp) != pqauth.SecpSKSize {
		return zero, txv2.ErrMalformed
	}
	priv, _ := btcec.PrivKeyFromBytes(sec.Secp)
	pub := priv.PubKey().SerializeUncompressed()
	sum := sha256.Sum256(pub)
	if !bytes.Equal(sum[12:], prev.Body) {
		return zero, ErrUnauthorized
	}
	sig, err := pqauth.SignSecp256k1(sec.Secp, digest)
	if err != nil {
		return zero, err
	}
	body := make([]byte, 0, txv2.LegacyWitLen)
	body = append(body, pub...)
	body = append(body, sig...)
	return txv2.Witness{Type: txv2.WitLegacy, Body: body}, nil
}

func signPQ(digest []byte, prev txv2.Output, sec Secrets) (txv2.Witness, error) {
	var zero txv2.Witness
	got, err := pqauth.Commitment(sec.Descriptor)
	if err != nil {
		return zero, err
	}
	if !bytes.Equal(got[:], prev.Body) {
		return zero, ErrUnauthorized
	}
	d, err := pqauth.ParseDescriptor(sec.Descriptor)
	if err != nil {
		return zero, err
	}
	kind := txv2.WitMLDSA
	if prev.Type == txv2.OutHybrid {
		kind = txv2.WitHybrid
		if d.Suite != pqauth.SuiteHybridAND {
			return zero, ErrUnauthorized
		}
	} else if d.Suite != pqauth.SuiteMLDSA65 {
		return zero, ErrUnauthorized
	}
	sigs := make([][]byte, len(d.Keys))
	for i, key := range d.Keys {
		switch key.Alg {
		case pqauth.AlgSecp256k1:
			sigs[i], err = pqauth.SignSecp256k1(sec.Secp, digest)
		case pqauth.AlgMLDSA65:
			sigs[i], err = pqauth.SignMLDSAHedged(sec.ML, digest, []byte(pqauth.MLContext))
		default:
			return zero, txv2.ErrUnsupported
		}
		if err != nil {
			return zero, err
		}
	}
	return assemblePQ(kind, sec.Descriptor, d, sigs)
}

func assemblePQ(kind uint16, descriptor []byte, d pqauth.Descriptor, sigs [][]byte) (txv2.Witness, error) {
	var zero txv2.Witness
	if len(sigs) != len(d.Keys) {
		return zero, txv2.ErrMalformed
	}
	buf := append([]byte(nil), descriptor...)
	buf = appendU16(buf, uint16(len(sigs)))
	for i, sig := range sigs {
		buf = appendU16(buf, d.Keys[i].Alg)
		buf = appendU16(buf, uint16(len(sig)))
		buf = append(buf, sig...)
	}
	w := txv2.Witness{Type: kind, Body: buf}
	if _, err := txv2.OpenWitness(w); err != nil {
		return zero, err
	}
	return w, nil
}
