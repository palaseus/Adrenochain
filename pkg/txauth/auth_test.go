package txauth

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"os"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/pqauth"
	"github.com/palaseus/adrenochain/pkg/txv2"
)

func TestAuthPreimageMatchesIndependentReference(t *testing.T) {
	raw, err := os.ReadFile("testdata/auth_v2.hex")
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(raw), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("vector lines %d", len(lines))
	}
	tx := sampleAuthTx(0x55)
	prev := txv2.Output{Type: txv2.OutLegacy, Value: 1200, Body: bytes.Repeat([]byte{0x66}, 20)}
	got, err := AuthDigest(tx, 0, prev)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(got[:]) != string(lines[0]) {
		t.Fatalf("auth digest %x", got)
	}
	mut := sampleAuthTx(0x56)
	mutDig, err := AuthDigest(mut, 0, prev)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(mutDig[:]) != string(lines[1]) {
		t.Fatalf("mutated digest %x", mutDig)
	}
	sigh, err := txv2.Sighash(tx, 0, tx.Network[:])
	if err != nil || sigh == got {
		t.Fatal("authorization digest collapsed into the XVIII sighash")
	}
	const frozenSighash = "fcd702f068583d51527b43032057b861b8ac04ed3e4a15d77296f9798c37f84e"
	if hex.EncodeToString(sigh[:]) != frozenSighash {
		t.Fatalf("XVIII sighash changed %x", sigh)
	}
}

func TestSpendFixtures(t *testing.T) {
	mlPub, mlPriv := mustML(t)
	hyPub, hyPriv := mustML(t)
	classical := mustSecp(t)
	hybridSecp := mustSecp(t)
	otherSecp := mustSecp(t)

	t.Run("classical", func(t *testing.T) {
		coin := legacyOut(2000, classical.pub)
		op := fakeOutpoint(0x21)
		m := NewMap()
		if err := m.Credit(op, 0, coin); err != nil {
			t.Fatal(err)
		}
		tx := spend(op, 0, 7, coin, legacyOut(1400, otherSecp.pub), dataOut(0x90))
		wit, err := Sign(tx, 0, coin, Secrets{Secp: classical.priv})
		if err != nil {
			t.Fatal(err)
		}
		tx.Inputs[0].Witness = wit
		if err := Authorize(tx, 0, coin); err != nil {
			t.Fatal(err)
		}
		bad := cloneTx(tx)
		bad.Inputs[0].Witness.Body[len(bad.Inputs[0].Witness.Body)-1] ^= 1
		if err := m.Apply(bad); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("bad signature %v", err)
		}
		if m.Len() != 1 {
			t.Fatal("rejected spend mutated the view")
		}
		if err := m.Apply(tx); err != nil {
			t.Fatal(err)
		}
		if _, ok := m.Get(op, 0); ok {
			t.Fatal("spent output remained")
		}
		id := mustID(t, tx)
		if _, ok := m.Get(id, 1); ok {
			t.Fatal("data output became spendable")
		}
		if _, ok := m.Get(id, 0); !ok {
			t.Fatal("spendable output was not created")
		}
	})

	t.Run("mldsa", func(t *testing.T) {
		desc := mustDesc(t, pqauth.SuiteMLDSA65, pqauth.Key{Alg: pqauth.AlgMLDSA65, Public: mlPub})
		coin := committedOut(txv2.OutMLDSA, 2000, desc)
		op := fakeOutpoint(0x31)
		m := NewMap()
		if err := m.Credit(op, 0, coin); err != nil {
			t.Fatal(err)
		}
		tx := spend(op, 0, 3, coin, legacyOut(1400, classical.pub))
		wit, err := Sign(tx, 0, coin, Secrets{ML: mlPriv, Descriptor: desc})
		if err != nil {
			t.Fatal(err)
		}
		tx.Inputs[0].Witness = wit
		if err := Authorize(tx, 0, coin); err != nil {
			t.Fatal(err)
		}
		if err := m.Apply(tx); err != nil {
			t.Fatal(err)
		}
		flipped := *tx
		flipped.Inputs = []txv2.Input{cloneInput(tx.Inputs[0])}
		flipped.Inputs[0].Witness.Body[len(flipped.Inputs[0].Witness.Body)-1] ^= 1
		if err := Authorize(&flipped, 0, coin); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("sized invalid ML-DSA signature %v", err)
		}
		if _, ok := m.Get(op, 0); ok {
			t.Fatal("failed signature removed the coin")
		}
	})

	t.Run("hybrid", func(t *testing.T) {
		desc := mustDesc(t, pqauth.SuiteHybridAND,
			pqauth.Key{Alg: pqauth.AlgSecp256k1, Public: hybridSecp.pub},
			pqauth.Key{Alg: pqauth.AlgMLDSA65, Public: hyPub},
		)
		other := mustDesc(t, pqauth.SuiteHybridAND,
			pqauth.Key{Alg: pqauth.AlgSecp256k1, Public: otherSecp.pub},
			pqauth.Key{Alg: pqauth.AlgMLDSA65, Public: hyPub},
		)
		coin := committedOut(txv2.OutHybrid, 2000, desc)
		op := fakeOutpoint(0x41)
		m := NewMap()
		if err := m.Credit(op, 0, coin); err != nil {
			t.Fatal(err)
		}
		tx := spend(op, 0, 4, coin, legacyOut(1400, classical.pub))
		sec := Secrets{Secp: hybridSecp.priv, ML: hyPriv, Descriptor: desc}
		wit, err := Sign(tx, 0, coin, sec)
		if err != nil {
			t.Fatal(err)
		}
		tx.Inputs[0].Witness = wit
		if err := m.Apply(tx); err != nil {
			t.Fatal(err)
		}
		start := snapshot(m)
		base, err := txv2.Marshal(tx)
		if err != nil {
			t.Fatal(err)
		}
		_ = base
		badSig := cloneTx(tx)
		badSig.Inputs[0].Witness.Body[len(badSig.Inputs[0].Witness.Body)-1] ^= 1
		if err := Authorize(badSig, 0, coin); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("invalid ml half %v", err)
		}
		badClassical := cloneTx(tx)
		mat, err := txv2.OpenWitness(badClassical.Inputs[0].Witness)
		if err != nil {
			t.Fatal(err)
		}
		mat.Sigs[0][0] ^= 1
		rebuilt, err := rebuildHybrid(desc, mat.Sigs)
		if err != nil {
			t.Fatal(err)
		}
		badClassical.Inputs[0].Witness = rebuilt
		if err := Authorize(badClassical, 0, coin); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("invalid classical half %v", err)
		}
		shortBody := append([]byte(nil), wit.Body[:len(desc)+2]...)
		short := cloneTx(tx)
		short.Inputs[0].Witness.Body = shortBody
		if _, err := txv2.Marshal(short); err == nil {
			t.Fatal("missing post-quantum signature was encoded")
		}
		swapped := cloneTx(tx)
		swappedCoin := committedOut(txv2.OutHybrid, 2000, other)
		if err := Authorize(swapped, 0, swappedCoin); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("swapped descriptor %v", err)
		}
		replaced := cloneTx(tx)
		replaced.Inputs[0].Witness.Body[20] ^= 1
		if err := Authorize(replaced, 0, coin); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("replaced key %v", err)
		}
		down := cloneTx(tx)
		down.Inputs[0].Witness = txv2.Witness{Type: txv2.WitLegacy, Body: bytes.Repeat([]byte{0x11}, txv2.LegacyWitLen)}
		if err := Authorize(down, 0, coin); !errors.Is(err, txv2.ErrAuth) {
			t.Fatalf("downgrade %v", err)
		}
		if !sameSnapshot(m, start) {
			t.Fatal("rejected hybrid mutation changed the view")
		}
	})

	t.Run("data", func(t *testing.T) {
		coin := legacyOut(2000, classical.pub)
		op := fakeOutpoint(0x51)
		m := NewMap()
		if err := m.Credit(op, 0, coin); err != nil {
			t.Fatal(err)
		}
		doc := bytes.Repeat([]byte{0x5a}, 32)
		tx := spend(op, 0, 5, coin, legacyOut(1400, otherSecp.pub), dataOutBytes(doc))
		wit, err := Sign(tx, 0, coin, Secrets{Secp: classical.priv})
		if err != nil {
			t.Fatal(err)
		}
		tx.Inputs[0].Witness = wit
		if err := m.Apply(tx); err != nil {
			t.Fatal(err)
		}
		id := mustID(t, tx)
		if _, ok := m.Get(id, 1); ok {
			t.Fatal("document output was inserted")
		}
		mut := cloneTx(tx)
		mut.Outputs[1].Body[0] ^= 1
		mut.Outputs[1].Digest[0] ^= 1
		if err := Authorize(mut, 0, coin); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("mutated commitment stayed authorized %v", err)
		}
		nonzero := cloneTx(tx)
		nonzero.Outputs[1].Value = 1
		if _, err := txv2.Marshal(nonzero); !errors.Is(err, txv2.ErrMoney) {
			t.Fatalf("nonzero data %v", err)
		}
		spendData := spend(id, 1, 1, txv2.Output{Type: txv2.OutData, Value: 0, Body: doc}, legacyOut(546, otherSecp.pub))
		spendData.Inputs[0].Witness = txv2.Witness{Type: txv2.WitLegacy, Body: bytes.Repeat([]byte{0x22}, txv2.LegacyWitLen)}
		if err := Authorize(spendData, 0, txv2.Output{Type: txv2.OutData, Value: 0, Body: append([]byte(nil), doc...)}); !errors.Is(err, txv2.ErrUnsupported) {
			t.Fatalf("data spend %v", err)
		}
		if err := m.Apply(spendData); !errors.Is(err, ErrNoCoin) {
			t.Fatalf("data outpoint %v", err)
		}
	})

	t.Run("mixed", func(t *testing.T) {
		leg := legacyOut(2000, classical.pub)
		desc := mustDesc(t, pqauth.SuiteMLDSA65, pqauth.Key{Alg: pqauth.AlgMLDSA65, Public: mlPub})
		ml := committedOut(txv2.OutMLDSA, 2000, desc)
		opL, opM := fakeOutpoint(0x61), fakeOutpoint(0x62)
		m := NewMap()
		if err := m.Credit(opL, 0, leg); err != nil {
			t.Fatal(err)
		}
		if err := m.Credit(opM, 0, ml); err != nil {
			t.Fatal(err)
		}
		tx := &txv2.Tx{
			Network: network(),
			Fee:     100,
			Inputs: []txv2.Input{
				{Prev: opL, Index: 0, Sequence: 1},
				{Prev: opM, Index: 0, Sequence: 2},
			},
			Outputs: []txv2.Output{legacyOut(3000, otherSecp.pub)},
		}
		w0, err := Sign(tx, 0, leg, Secrets{Secp: classical.priv})
		if err != nil {
			t.Fatal(err)
		}
		w1, err := Sign(tx, 1, ml, Secrets{ML: mlPriv, Descriptor: desc})
		if err != nil {
			t.Fatal(err)
		}
		tx.Inputs[0].Witness = w0
		tx.Inputs[1].Witness = w1
		if err := m.Apply(tx); err != nil {
			t.Fatal(err)
		}
		if _, ok := m.Get(opL, 0); ok {
			t.Fatal("classical input remained")
		}
		if _, ok := m.Get(opM, 0); ok {
			t.Fatal("ml input remained")
		}
		swapped := cloneTx(tx)
		swapped.Inputs[0].Witness, swapped.Inputs[1].Witness = swapped.Inputs[1].Witness, swapped.Inputs[0].Witness
		fresh := NewMap()
		if err := fresh.Credit(opL, 0, leg); err != nil {
			t.Fatal(err)
		}
		if err := fresh.Credit(opM, 0, ml); err != nil {
			t.Fatal(err)
		}
		if err := fresh.Apply(swapped); err == nil {
			t.Fatal("cross-input witnesses were accepted")
		}
		if fresh.Len() != 2 {
			t.Fatal("failed mixed spend mutated the view")
		}
	})
}

func TestAdversarialAuthorization(t *testing.T) {
	keys := mustSecp(t)
	coin := legacyOut(2000, keys.pub)
	op := fakeOutpoint(0x71)
	m := NewMap()
	if err := m.Credit(op, 0, coin); err != nil {
		t.Fatal(err)
	}
	tx := spend(op, 0, 8, coin, legacyOut(1400, bytes.Repeat([]byte{0xcd}, 20)))
	wit, err := Sign(tx, 0, coin, Secrets{Secp: keys.priv})
	if err != nil {
		t.Fatal(err)
	}
	tx.Inputs[0].Witness = wit
	if err := Authorize(tx, 0, coin); err != nil {
		t.Fatal(err)
	}

	over := cloneTx(tx)
	over.Outputs[0].Value = 1900
	over.Fee = 0
	if err := Authorize(over, 0, coin); err == nil {
		t.Fatal("mutated output remained authorized")
	}
	if err := m.Apply(over); err == nil {
		t.Fatal("invalid authorization applied")
	}
	if m.Len() != 1 {
		t.Fatal("invalid transaction mutated the view")
	}

	rich := cloneTx(tx)
	rich.Outputs[0].Value = 546
	rich.Fee = 100
	if _, err := txv2.Marshal(rich); err != nil {
		t.Fatal(err)
	}
	if err := txv2.Conservation([]uint64{2000}, rich); !errors.Is(err, txv2.ErrMoney) {
		t.Fatalf("excessive burn %v", err)
	}
	if err := m.Apply(rich); !errors.Is(err, txv2.ErrMoney) {
		t.Fatalf("hidden burn apply %v", err)
	}

	low := cloneTx(tx)
	low.Fee = 700
	if err := m.Apply(low); !errors.Is(err, txv2.ErrMoney) {
		t.Fatalf("fee above actual %v", err)
	}
	if m.Len() != 1 {
		t.Fatal("monetary rejection mutated the view")
	}

	dup := cloneTx(tx)
	dup.Inputs = append(dup.Inputs, dup.Inputs[0])
	if _, err := txv2.Marshal(dup); !errors.Is(err, txv2.ErrMalformed) {
		t.Fatalf("duplicate %v", err)
	}
	missing := cloneTx(tx)
	missing.Inputs[0].Prev[0] ^= 0xff
	if err := m.Apply(missing); !errors.Is(err, ErrNoCoin) {
		t.Fatalf("missing %v", err)
	}
	stale := legacyOut(1800, keys.pub)
	if err := Authorize(tx, 0, stale); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("stale amount %v", err)
	}
	wrongLock := legacyOut(2000, bytes.Repeat([]byte{0x11}, 20))
	if err := Authorize(tx, 0, wrongLock); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("wrong lock %v", err)
	}
	foreign := cloneTx(tx)
	foreign.Network[0] ^= 0xff
	if err := Authorize(foreign, 0, coin); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("cross network %v", err)
	}

	raw, err := txv2.Marshal(tx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := txv2.Parse(append(raw, 0x00)); !errors.Is(err, txv2.ErrMalformed) {
		t.Fatalf("trailing %v", err)
	}
	ver := append([]byte(nil), raw...)
	ver[28] = 1
	if _, err := txv2.Parse(ver); !errors.Is(err, txv2.ErrUnsupported) {
		t.Fatalf("version %v", err)
	}
	if _, err := txv2.Parse(raw[:len(raw)-1]); err == nil {
		t.Fatal("truncated encoding parsed")
	}
	huge := bytes.Repeat([]byte{0x01}, txv2.MaxTxBytes+1)
	if _, err := txv2.Parse(huge); !errors.Is(err, txv2.ErrMalformed) {
		t.Fatalf("oversize %v", err)
	}
	proof := cloneTx(tx)
	proof.Outputs = []txv2.Output{{Type: txv2.OutProof, Value: 1000, Body: bytes.Repeat([]byte{0x01}, 32)}}
	if _, err := txv2.Marshal(proof); !errors.Is(err, txv2.ErrUnsupported) {
		t.Fatalf("proof %v", err)
	}
	two := cloneTx(tx)
	two.Inputs = append(two.Inputs, cloneInput(tx.Inputs[0]))
	if err := txv2.Conservation([]uint64{math.MaxUint64, 1}, two); !errors.Is(err, txv2.ErrMoney) {
		t.Fatalf("overflow %v", err)
	}
	if err := m.Apply(tx); err != nil {
		t.Fatal(err)
	}
	if err := m.Apply(tx); !errors.Is(err, ErrNoCoin) {
		t.Fatalf("replay %v", err)
	}
}

func TestWeightIsAnIntegerProposal(t *testing.T) {
	keys := mustSecp(t)
	coin := legacyOut(2000, keys.pub)
	tx := spend(fakeOutpoint(0x81), 0, 1, coin, legacyOut(1400, bytes.Repeat([]byte{0xab}, 20)))
	wit, err := Sign(tx, 0, coin, Secrets{Secp: keys.priv})
	if err != nil {
		t.Fatal(err)
	}
	tx.Inputs[0].Witness = wit
	raw, err := txv2.Marshal(tx)
	if err != nil {
		t.Fatal(err)
	}
	w, err := Weight(raw, tx)
	if err != nil {
		t.Fatal(err)
	}
	if w != len(raw)*WeightPerByte+WeightClassical {
		t.Fatalf("weight %d", w)
	}
	if WeightMLDSA <= WeightClassical {
		t.Fatal("proposed ML-DSA weight does not exceed classical weight")
	}
}

type secpPair struct {
	priv []byte
	pub  []byte
}

func mustSecp(t *testing.T) secpPair {
	t.Helper()
	priv, err := btcec.NewPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	return secpPair{priv: priv.Serialize(), pub: priv.PubKey().SerializeUncompressed()}
}

func mustML(t *testing.T) (pub, priv []byte) {
	t.Helper()
	pub, priv, err := pqauth.GenerateMLDSA()
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func mustDesc(t *testing.T, suite uint16, keys ...pqauth.Key) []byte {
	t.Helper()
	raw, err := (pqauth.Descriptor{Suite: suite, Keys: keys}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func legacyOut(value uint64, pub []byte) txv2.Output {
	sum := sha256.Sum256(pub)
	return txv2.Output{Type: txv2.OutLegacy, Value: value, Body: append([]byte(nil), sum[12:]...)}
}

func committedOut(kind uint16, value uint64, descriptor []byte) txv2.Output {
	sum, err := pqauth.Commitment(descriptor)
	if err != nil {
		panic(err)
	}
	return txv2.Output{Type: kind, Value: value, Body: sum[:], Digest: sum}
}

func dataOut(fill byte) txv2.Output {
	return dataOutBytes(bytes.Repeat([]byte{fill}, 32))
}

func dataOutBytes(body []byte) txv2.Output {
	var dig [32]byte
	copy(dig[:], body)
	return txv2.Output{Type: txv2.OutData, Value: 0, Body: append([]byte(nil), body...), Digest: dig}
}

func network() [32]byte {
	var net [32]byte
	for i := range net {
		net[i] = 0x11
	}
	return net
}

func fakeOutpoint(fill byte) [32]byte {
	var id [32]byte
	for i := range id {
		id[i] = fill
	}
	return id
}

func spend(prev [32]byte, index uint32, sequence uint32, coin txv2.Output, outs ...txv2.Output) *txv2.Tx {
	_ = coin
	return &txv2.Tx{
		Network: network(),
		Fee:     100,
		Inputs:  []txv2.Input{{Prev: prev, Index: index, Sequence: sequence}},
		Outputs: outs,
	}
}

func mustID(t *testing.T, tx *txv2.Tx) [32]byte {
	t.Helper()
	id, err := txv2.ID(tx)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func cloneInput(in txv2.Input) txv2.Input {
	in.Witness.Body = append([]byte(nil), in.Witness.Body...)
	return in
}

func cloneTx(tx *txv2.Tx) *txv2.Tx {
	out := *tx
	out.Inputs = make([]txv2.Input, len(tx.Inputs))
	for i := range tx.Inputs {
		out.Inputs[i] = cloneInput(tx.Inputs[i])
	}
	out.Outputs = make([]txv2.Output, len(tx.Outputs))
	for i := range tx.Outputs {
		out.Outputs[i] = tx.Outputs[i]
		out.Outputs[i].Body = append([]byte(nil), tx.Outputs[i].Body...)
	}
	return &out
}

func rebuildHybrid(desc []byte, sigs [][]byte) (txv2.Witness, error) {
	d, err := pqauth.ParseDescriptor(desc)
	if err != nil {
		return txv2.Witness{}, err
	}
	return assemblePQ(txv2.WitHybrid, desc, d, sigs)
}

func snapshot(m *Map) int {
	return m.Len()
}

func sameSnapshot(m *Map, n int) bool {
	return m.Len() == n
}

func sampleAuthTx(dataByte byte) *txv2.Tx {
	var prev, net [32]byte
	for i := range prev {
		prev[i] = 0x22
		net[i] = 0x11
	}
	return &txv2.Tx{
		Network:  net,
		LockTime: 9,
		Fee:      100,
		Inputs: []txv2.Input{{
			Prev:     prev,
			Index:    1,
			Sequence: 2,
			Witness:  txv2.Witness{Type: txv2.WitLegacy, Body: bytes.Repeat([]byte{0x33}, txv2.LegacyWitLen)},
		}},
		Outputs: []txv2.Output{
			{Type: txv2.OutLegacy, Value: 1000, Body: bytes.Repeat([]byte{0x44}, 20)},
			dataOut(dataByte),
		},
	}
}
