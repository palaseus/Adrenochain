package pqauth

import (
	"fmt"
	"testing"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
)

func TestBoundedCost(t *testing.T) {
	msg := []byte("bounded-measurement")
	ctx := []byte(MLContext)
	for i := 0; i < 3; i++ {
		t0 := time.Now()
		pk, sk, err := GenerateMLDSA()
		if err != nil {
			t.Fatal(err)
		}
		keygen := time.Since(t0)
		t0 = time.Now()
		sig, err := SignMLDSAHedged(sk, msg, ctx)
		if err != nil {
			t.Fatal(err)
		}
		sign := time.Since(t0)
		t0 = time.Now()
		if !VerifyMLDSA(pk, msg, ctx, sig) {
			t.Fatal("verify")
		}
		verify := time.Since(t0)
		fmt.Printf("MEASURE sample=%d keygen=%s sign=%s verify=%s pk=%d sk=%d sig=%d\n",
			i, keygen, sign, verify, len(pk), len(sk), len(sig))
	}
	priv, err := btcec.NewPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	digest := make([]byte, 32)
	t0 := time.Now()
	sig, err := SignSecp256k1(priv.Serialize(), digest)
	if err != nil {
		t.Fatal(err)
	}
	ecdsaSign := time.Since(t0)
	t0 = time.Now()
	if !VerifySecp256k1(priv.PubKey().SerializeUncompressed(), digest, sig) {
		t.Fatal("ecdsa verify")
	}
	fmt.Printf("MEASURE ecdsa_sign=%s ecdsa_verify=%s ecdsa_pub=%d ecdsa_sig=%d\n",
		ecdsaSign, time.Since(t0), SecpPubSize, len(sig))
	fmt.Printf("SIZE descriptor_max=%d witness_max=%d native_scriptsig=%d\n",
		MaxDescriptorLen, MaxWitnessLen, NativeScriptSigSize())
}

// BenchmarkMLDSA65 is the deferred measurement. qualify-pqauth.sh does not run it.
func BenchmarkMLDSA65(b *testing.B) {
	pk, sk, err := GenerateMLDSA()
	if err != nil {
		b.Fatal(err)
	}
	msg := []byte("benchmark")
	ctx := []byte(MLContext)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sig, err := SignMLDSAHedged(sk, msg, ctx)
		if err != nil {
			b.Fatal(err)
		}
		if !VerifyMLDSA(pk, msg, ctx, sig) {
			b.Fatal("verify")
		}
	}
}
