package pqauth

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

func TestLibraryIdentity(t *testing.T) {
	if mldsa65.PublicKeySize != MLDSA65PubSize || mldsa65.PrivateKeySize != MLDSA65SKSize || mldsa65.SignatureSize != MLDSA65SigSize {
		t.Fatalf("library sizes pk=%d sk=%d sig=%d", mldsa65.PublicKeySize, mldsa65.PrivateKeySize, mldsa65.SignatureSize)
	}
	if mldsa65.Scheme().Name() != "ML-DSA-65" {
		t.Fatalf("scheme %s", mldsa65.Scheme().Name())
	}
	if MaxDescriptorLen != 2033 || MaxWitnessLen != 5424 {
		t.Fatalf("descriptor %d witness %d", MaxDescriptorLen, MaxWitnessLen)
	}
}

func TestNISTMLDSA65(t *testing.T) {
	raw, err := os.ReadFile("testdata/nist_mldsa65.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Keygen []struct {
			TcID int    `json:"tcId"`
			Seed string `json:"seed"`
			PK   string `json:"pk"`
			SK   string `json:"sk"`
		} `json:"keygen"`
		SigGen []struct {
			TcID    int    `json:"tcId"`
			Context string `json:"context"`
			Message string `json:"message"`
			PK      string `json:"pk"`
			SK      string `json:"sk"`
			Sig     string `json:"signature"`
		} `json:"siggen_deterministic_external_pure"`
		SigVer []struct {
			TcID    int    `json:"tcId"`
			Passed  bool   `json:"testPassed"`
			Reason  string `json:"reason"`
			Context string `json:"context"`
			Message string `json:"message"`
			PK      string `json:"pk"`
			Sig     string `json:"signature"`
		} `json:"sigver_external_pure"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Keygen) != 2 || len(doc.SigGen) != 4 || len(doc.SigVer) != 5 {
		t.Fatalf("vector counts keygen=%d siggen=%d sigver=%d", len(doc.Keygen), len(doc.SigGen), len(doc.SigVer))
	}
	for _, tc := range doc.Keygen {
		seed := mustHex(t, tc.Seed)
		pk, sk, err := ExpandMLDSA(seed)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(pk, mustHex(t, tc.PK)) || !bytes.Equal(sk, mustHex(t, tc.SK)) {
			t.Fatalf("keygen tc %d mismatch", tc.TcID)
		}
	}
	for _, tc := range doc.SigGen {
		sk := mustHex(t, tc.SK)
		msg := mustHex(t, tc.Message)
		ctx := mustHex(t, tc.Context)
		sig, err := SignMLDSADeterministic(sk, msg, ctx)
		if err != nil {
			t.Fatalf("siggen tc %d: %v", tc.TcID, err)
		}
		if !bytes.Equal(sig, mustHex(t, tc.Sig)) {
			t.Fatalf("siggen tc %d mismatch", tc.TcID)
		}
		if !VerifyMLDSA(mustHex(t, tc.PK), msg, ctx, sig) {
			t.Fatalf("siggen tc %d did not verify", tc.TcID)
		}
		flipped := append([]byte(nil), msg...)
		flipped[0] ^= 1
		if VerifyMLDSA(mustHex(t, tc.PK), flipped, ctx, sig) {
			t.Fatalf("siggen tc %d accepted a modified message", tc.TcID)
		}
	}
	for _, tc := range doc.SigVer {
		ok := VerifyMLDSA(mustHex(t, tc.PK), mustHex(t, tc.Message), mustHex(t, tc.Context), mustHex(t, tc.Sig))
		if ok != tc.Passed {
			t.Fatalf("sigver tc %d passed=%v want %v (%s)", tc.TcID, ok, tc.Passed, tc.Reason)
		}
	}
}

func TestPrimitiveRejections(t *testing.T) {
	pk, sk, err := GenerateMLDSA()
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte("adrenochain-pqauth")
	sig, err := SignMLDSAHedged(sk, msg, []byte(MLContext))
	if err != nil {
		t.Fatal(err)
	}
	sig2, err := SignMLDSAHedged(sk, msg, []byte(MLContext))
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(sig) == hex.EncodeToString(sig2) {
		t.Fatal("hedged signatures matched")
	}
	if !VerifyMLDSA(pk, msg, []byte(MLContext), sig) || !VerifyMLDSA(pk, msg, []byte(MLContext), sig2) {
		t.Fatal("hedged signature did not verify")
	}
	det, err := SignMLDSADeterministic(sk, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	det2, err := SignMLDSADeterministic(sk, msg, []byte{})
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(det) != hex.EncodeToString(det2) {
		t.Fatal("nil and empty context diverged")
	}
	if VerifyMLDSA(pk, msg, []byte("other-context"), sig) {
		t.Fatal("wrong context accepted")
	}
	bad := append([]byte(nil), sig...)
	bad[len(bad)-1] ^= 1
	if VerifyMLDSA(pk, msg, []byte(MLContext), bad) {
		t.Fatal("modified signature accepted")
	}
	otherPK, _, err := GenerateMLDSA()
	if err != nil {
		t.Fatal(err)
	}
	if VerifyMLDSA(otherPK, msg, []byte(MLContext), sig) {
		t.Fatal("wrong public key accepted")
	}
	if VerifyMLDSA(pk, msg, []byte(MLContext), sig[:len(sig)-1]) {
		t.Fatal("truncated signature accepted")
	}
	if VerifyMLDSA(pk, msg, []byte(MLContext), append(sig, 0)) {
		t.Fatal("oversized signature accepted")
	}
	if VerifyMLDSA(pk[:len(pk)-1], msg, []byte(MLContext), sig) {
		t.Fatal("truncated public key accepted")
	}
	if VerifyMLDSA(append(pk, 0), msg, []byte(MLContext), sig) {
		t.Fatal("oversized public key accepted")
	}
	long := make([]byte, 256)
	if _, err := SignMLDSADeterministic(sk, msg, long); err == nil {
		t.Fatal("overlong context signed")
	}
	if VerifyMLDSA(pk, msg, long, sig) {
		t.Fatal("overlong context verified")
	}
	// A public key of ML-DSA-44's length is not ML-DSA-65.
	if VerifyMLDSA(make([]byte, 1312), msg, nil, sig) {
		t.Fatal("ML-DSA-44 sized key accepted")
	}
	if _, _, err := ExpandMLDSA(make([]byte, 16)); err == nil {
		t.Fatal("short seed expanded")
	}
}

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
