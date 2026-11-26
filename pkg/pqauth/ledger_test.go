package pqauth

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
)

func TestExperimentalSpend(t *testing.T) {
	net := bytes.Repeat([]byte{0x11}, 32)
	other := bytes.Repeat([]byte{0x22}, 32)
	aliceDesc, aliceCommit, alice := makeIdentity(t, SuiteHybridAND)
	bobDesc, bobCommit, bob := makeIdentity(t, SuiteMLDSA65)
	fund := bytes.Repeat([]byte{0x42}, 32)
	box := NewBox()
	if err := box.CreditDevelopment(Coin{TxHash: fund, Index: 0, Value: 2000, Commitment: aliceCommit}); err != nil {
		t.Fatal(err)
	}
	before, err := box.Total()
	if err != nil || before != 2000 {
		t.Fatalf("total %d %v", before, err)
	}

	tx := unsignedSpend(fund, 0, 1454, 546, bobCommit)
	witness, err := SignInput(tx, 0, net, aliceDesc, alice)
	if err != nil {
		t.Fatal(err)
	}
	if WitnessFitsNative(witness) || len(witness) == NativeScriptSigSize() {
		t.Fatalf("witness length %d looks like a native scriptSig", len(witness))
	}
	fmt.Printf("MEASURE hybrid_witness=%d hybrid_descriptor=%d commitment=%d\n", len(witness), len(aliceDesc), len(aliceCommit))
	tx.Inputs[0].ScriptSig = witness
	tx.Hash = tx.CalculateHash()
	if err := box.Accept(tx, net); err != nil {
		t.Fatal(err)
	}
	if _, ok := box.Get(fund, 0); ok {
		t.Fatal("spent coin still present")
	}
	got, ok := box.Get(tx.Hash, 0)
	if !ok || got.Value != 1454 || !bytes.Equal(got.Commitment, bobCommit) {
		t.Fatalf("new coin %+v", got)
	}
	after, err := box.Total()
	if err != nil || after != 1454 {
		t.Fatalf("total after spend %d %v", after, err)
	}
	if err := box.Accept(tx, net); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("replay: %v", err)
	}

	// The new output is spendable by its own key and not by Alice's key.
	change := bytes.Repeat([]byte{0x33}, 32)
	second := unsignedSpend(tx.Hash, 0, 908, 546, change)
	bobWitness, err := SignInput(second, 0, net, bobDesc, bob)
	if err != nil {
		t.Fatal(err)
	}
	wrong, err := SignInput(second, 0, net, aliceDesc, alice)
	if err != nil {
		t.Fatal(err)
	}
	second.Inputs[0].ScriptSig = wrong
	second.Hash = second.CalculateHash()
	if err := box.Accept(second, net); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("substituted descriptor: %v", err)
	}
	if _, ok := box.Get(tx.Hash, 0); !ok {
		t.Fatal("failed spend removed the coin")
	}
	second.Inputs[0].ScriptSig = bobWitness
	second.Hash = second.CalculateHash()
	if err := box.Accept(second, net); err != nil {
		t.Fatal(err)
	}

	// Reconstruct Alice's coin for the rejection cases below.
	fresh := NewBox()
	if err := fresh.CreditDevelopment(Coin{TxHash: fund, Index: 0, Value: 2000, Commitment: aliceCommit}); err != nil {
		t.Fatal(err)
	}
	good := unsignedSpend(fund, 0, 1454, 546, bobCommit)
	goodWitness, err := SignInput(good, 0, net, aliceDesc, alice)
	if err != nil {
		t.Fatal(err)
	}

	onlyPQ := dropSignature(t, goodWitness, 0)
	good.Inputs[0].ScriptSig = onlyPQ
	good.Hash = good.CalculateHash()
	if err := fresh.Accept(good, net); err == nil {
		t.Fatal("post-quantum signature alone was accepted")
	}
	onlyClassical := dropSignature(t, goodWitness, 1)
	good.Inputs[0].ScriptSig = onlyClassical
	good.Hash = good.CalculateHash()
	if err := fresh.Accept(good, net); err == nil {
		t.Fatal("classical signature alone was accepted")
	}

	good.Inputs[0].ScriptSig = goodWitness
	good.Outputs[0].Value = 1400
	good.Hash = good.CalculateHash()
	if err := fresh.Accept(good, net); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("mutated output: %v", err)
	}
	good.Outputs[0].Value = 1454
	good.Hash = good.CalculateHash()
	if !bytes.Equal(good.Hash, good.CalculateHash()) {
		t.Fatal("commitment helper drifted")
	}
	stale := append([]byte(nil), good.Hash...)
	good.Outputs[0].ScriptPubKey = change
	if err := fresh.Accept(good, net); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("stale commitment: %v", err)
	}
	good.Outputs[0].ScriptPubKey = bobCommit
	good.Hash = stale

	wrongNet := unsignedSpend(fund, 0, 1454, 546, bobCommit)
	wn, err := SignInput(wrongNet, 0, other, aliceDesc, alice)
	if err != nil {
		t.Fatal(err)
	}
	wrongNet.Inputs[0].ScriptSig = wn
	wrongNet.Hash = wrongNet.CalculateHash()
	if err := fresh.Accept(wrongNet, net); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("wrong network: %v", err)
	}

	nativeDigest, err := block.SigningDigest(good, 0, net)
	if err != nil {
		t.Fatal(err)
	}
	cross, err := SignSecp256k1(alice.Secp256k1, nativeDigest)
	if err != nil {
		t.Fatal(err)
	}
	authDigest, err := AuthDigest(good, 0, net, aliceDesc)
	if err != nil {
		t.Fatal(err)
	}
	pq, err := SignMLDSAHedged(alice.MLDSA65, authDigest, []byte(MLContext))
	if err != nil {
		t.Fatal(err)
	}
	crossed, err := MarshalWitness(Witness{Descriptor: aliceDesc, Sigs: []Signature{
		{Alg: AlgSecp256k1, Sig: cross},
		{Alg: AlgMLDSA65, Sig: pq},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyInput(good, 0, net, crossed, aliceCommit); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("native sighash accepted: %v", err)
	}

	otherCtx, err := SignMLDSADeterministic(alice.MLDSA65, authDigest, []byte("other-context"))
	if err != nil {
		t.Fatal(err)
	}
	ctxWitness, err := MarshalWitness(Witness{Descriptor: aliceDesc, Sigs: []Signature{
		{Alg: AlgSecp256k1, Sig: mustSecp(t, alice.Secp256k1, authDigest)},
		{Alg: AlgMLDSA65, Sig: otherCtx},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyInput(good, 0, net, ctxWitness, aliceCommit); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("wrong context: %v", err)
	}

	if _, err := ParseDescriptor(unsupportedDescriptor()); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("unsupported algorithm: %v", err)
	}
	if _, err := ParseWitness(append(goodWitness, 0)); !errors.Is(err, ErrMalformed) {
		t.Fatal("trailing witness accepted")
	}
	if _, err := ParseWitness(goodWitness[:len(goodWitness)-1]); !errors.Is(err, ErrMalformed) {
		t.Fatal("truncated witness accepted")
	}
	huge := make([]byte, MaxWitnessLen+1)
	start := time.Now()
	if _, err := ParseWitness(huge); !errors.Is(err, ErrMalformed) {
		t.Fatal("oversized witness accepted")
	}
	if time.Since(start) > time.Second {
		t.Fatalf("oversized rejection took %s", time.Since(start))
	}

	highFee := unsignedSpend(fund, 0, 900, 1100, bobCommit)
	hw, err := SignInput(highFee, 0, net, aliceDesc, alice)
	if err != nil {
		t.Fatal(err)
	}
	highFee.Inputs[0].ScriptSig = hw
	highFee.Hash = highFee.CalculateHash()
	if err := fresh.Accept(highFee, net); !errors.Is(err, ErrAccount) {
		t.Fatalf("high fee: %v", err)
	}
	if _, ok := fresh.Get(fund, 0); !ok {
		t.Fatal("rejected spend removed the coin")
	}

	_, err = SignInput(good, 0, net, bobDesc, alice)
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("key mismatch: %v", err)
	}
	if strings.Contains(err.Error(), hex.EncodeToString(alice.MLDSA65)) || strings.Contains(err.Error(), hex.EncodeToString(alice.Secp256k1)) {
		t.Fatal("error included a private key")
	}
}

func TestClassicalAndPostQuantumSuites(t *testing.T) {
	net := bytes.Repeat([]byte{0x11}, 32)
	for _, suite := range []uint16{SuiteClassical, SuiteMLDSA65, SuiteHybridAND} {
		desc, commit, secrets := makeIdentity(t, suite)
		fund := bytes.Repeat([]byte{byte(suite)}, 32)
		box := NewBox()
		if err := box.CreditDevelopment(Coin{TxHash: fund, Index: 0, Value: 2000, Commitment: commit}); err != nil {
			t.Fatal(err)
		}
		to := bytes.Repeat([]byte{0x55}, 32)
		tx := unsignedSpend(fund, 0, 1454, 546, to)
		w, err := SignInput(tx, 0, net, desc, secrets)
		if err != nil {
			t.Fatal(err)
		}
		tx.Inputs[0].ScriptSig = w
		tx.Hash = tx.CalculateHash()
		if err := box.Accept(tx, net); err != nil {
			t.Fatalf("suite %d: %v", suite, err)
		}
	}
}

func TestHedgedWitnessesDiffer(t *testing.T) {
	net := bytes.Repeat([]byte{0x11}, 32)
	desc, _, secrets := makeIdentity(t, SuiteMLDSA65)
	tx := unsignedSpend(bytes.Repeat([]byte{0x07}, 32), 0, 1454, 546, bytes.Repeat([]byte{0x08}, 32))
	a, err := SignInput(tx, 0, net, desc, secrets)
	if err != nil {
		t.Fatal(err)
	}
	b, err := SignInput(tx, 0, net, desc, secrets)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, b) {
		t.Fatal("hedged witnesses matched")
	}
}

func makeIdentity(t *testing.T, suite uint16) ([]byte, []byte, Secrets) {
	t.Helper()
	var keys []Key
	var secrets Secrets
	if suite == SuiteClassical || suite == SuiteHybridAND {
		priv, err := btcec.NewPrivateKey()
		if err != nil {
			t.Fatal(err)
		}
		secrets.Secp256k1 = priv.Serialize()
		keys = append(keys, Key{Alg: AlgSecp256k1, Public: priv.PubKey().SerializeUncompressed()})
	}
	if suite == SuiteMLDSA65 || suite == SuiteHybridAND {
		pk, sk, err := GenerateMLDSA()
		if err != nil {
			t.Fatal(err)
		}
		secrets.MLDSA65 = sk
		keys = append(keys, Key{Alg: AlgMLDSA65, Public: pk})
	}
	raw, err := Descriptor{Suite: suite, Keys: keys}.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	sum, err := Commitment(raw)
	if err != nil {
		t.Fatal(err)
	}
	return raw, sum[:], secrets
}

func unsignedSpend(prev []byte, index uint32, value, fee uint64, to []byte) *block.Transaction {
	return &block.Transaction{
		Version: 1,
		Inputs: []*block.TxInput{{
			PrevTxHash:  append([]byte(nil), prev...),
			PrevTxIndex: index,
			Sequence:    0xffffffff,
		}},
		Outputs: []*block.TxOutput{{
			Value:        value,
			ScriptPubKey: append([]byte(nil), to...),
		}},
		Fee: fee,
	}
}

func dropSignature(t *testing.T, witness []byte, drop int) []byte {
	t.Helper()
	w, err := ParseWitness(witness)
	if err != nil {
		t.Fatal(err)
	}
	sigs := append([]Signature(nil), w.Sigs[:drop]...)
	sigs = append(sigs, w.Sigs[drop+1:]...)
	// A short signature list is not a legal witness. Build the bytes directly
	// so the rejection comes from the parser rather than from MarshalWitness.
	buf := appendU32(nil, FormatVersion)
	buf = appendU32(buf, uint32(len(w.Descriptor)))
	buf = append(buf, w.Descriptor...)
	buf = appendU16(buf, uint16(len(sigs)))
	for _, sig := range sigs {
		buf = appendU16(buf, sig.Alg)
		buf = appendU16(buf, uint16(len(sig.Sig)))
		buf = append(buf, sig.Sig...)
	}
	return buf
}

func unsupportedDescriptor() []byte {
	pk := bytes.Repeat([]byte{0x11}, MLDSA65PubSize)
	buf := appendU32(nil, FormatVersion)
	buf = appendU16(buf, SuiteMLDSA65)
	buf = appendU16(buf, 1)
	buf = appendU16(buf, AlgMLDSA44)
	buf = appendU16(buf, uint16(len(pk)))
	return append(buf, pk...)
}

func mustSecp(t *testing.T, sk, digest []byte) []byte {
	t.Helper()
	sig, err := SignSecp256k1(sk, digest)
	if err != nil {
		t.Fatal(err)
	}
	return sig
}
