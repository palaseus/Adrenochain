// Package zk contains retired research placeholders.
//
// NewCommitment is SHA-256(value || blinding || "ped"). It is not a Pedersen
// commitment. EncryptAmount is a hash, not ElGamal. RangeProof, balance, and
// transfer verification fail closed: the previous range check accepted any
// blob whose first 32 bytes equaled the commitment, including values outside
// the advertised range. Experimental proofs live in pkg/zkopen.
//
// See pkg/zk/README.md.

package zk

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"math/big"
	"time"
)

// ---------------------------------------------------------------------------
// Constants
// ---------------------------------------------------------------------------

const (
	// CommitmentSize is the size of a Pedersen commitment (32 bytes).
	CommitmentSize = 32

	// ProofSize is the size of a serialized ZK proof (placeholder).
	ProofSize = 64

	// CiphertextSize is the size of an encrypted amount (placeholder).
	CiphertextSize = 64

	// RangeBits is the number of bits in a Bulletproofs-style range proof.
	RangeBits = 64
)

// ---------------------------------------------------------------------------
// Hash labeled as a commitment
// ---------------------------------------------------------------------------

// Commitment is a 32-byte SHA-256 digest. It is not a Pedersen commitment.
type Commitment [CommitmentSize]byte

// NewCommitment hashes value, blinding, and the label "ped".
func NewCommitment(value, blinding *big.Int) Commitment {
	var c Commitment
	h := sha256.New()
	h.Write(value.Bytes())
	h.Write(blinding.Bytes())
	h.Write([]byte("ped"))
	copy(c[:], h.Sum(nil))
	return c
}

// Open opens a commitment, returning the value and blinding factor used.
// In a real implementation this requires knowledge of the opening; here we
// simply recompute and compare (placeholder).
func (c Commitment) Open(value, blinding *big.Int) bool {
	return c == NewCommitment(value, blinding)
}

// ---------------------------------------------------------------------------
// Encrypted amount (EC-ElGamal style placeholder)
// ---------------------------------------------------------------------------

// Ciphertext is an encrypted amount (EC-ElGamal style placeholder).
type Ciphertext [CiphertextSize]byte

// EncryptAmount encrypts an amount under a public key (placeholder).
func EncryptAmount(amount *big.Int, pubKey []byte) Ciphertext {
	var ct Ciphertext
	h := sha256.New()
	h.Write(amount.Bytes())
	h.Write(pubKey)
	h.Write([]byte("elgamal"))
	copy(ct[:], h.Sum(nil))
	return ct
}

// ---------------------------------------------------------------------------
// Range-proof placeholder
// ---------------------------------------------------------------------------

// RangeProof is a 64-byte hash blob. It is not a Bulletproof.
type RangeProof [ProofSize]byte

// NewRangeProof creates a range proof for a committed value (placeholder).
// The proof binds to the commitment so Verify can check consistency.
func NewRangeProof(value, blinding *big.Int) RangeProof {
	var p RangeProof
	h := sha256.New()
	h.Write(value.Bytes())
	h.Write(blinding.Bytes())
	h.Write([]byte("rangeproof"))
	digest := h.Sum(nil)
	copy(p[:], digest)
	// Bind the proof to a commitment derived from the same inputs.
	commitment := NewCommitment(value, blinding)
	copy(p[:CommitmentSize], commitment[:])
	return p
}

// Verify rejects the proof. The previous implementation returned true when
// the proof's first 32 bytes matched the commitment and did not read the value.
func (p RangeProof) Verify(commitment Commitment) bool {
	return false
}

// ---------------------------------------------------------------------------
// Confidential balance
// ---------------------------------------------------------------------------

// ConfidentialBalance is an encrypted account balance with a view key for
// selective disclosure (auditor/regulator can decrypt).
type ConfidentialBalance struct {
	// Commitment is the SHA-256 label from NewCommitment.
	Commitment Commitment
	// Encrypted is the balance encrypted under the account's encryption key.
	Encrypted Ciphertext
	// RangeProof proves the committed balance is in [0, 2^RangeBits).
	RangeProof RangeProof
	// ViewKey allows selective disclosure to auditors/regulators.
	ViewKey []byte
	// UpdatedAt is when the balance was last updated.
	UpdatedAt int64
}

// NewConfidentialBalance creates a confidential balance for an amount.
func NewConfidentialBalance(amount, blinding *big.Int, viewKey []byte) ConfidentialBalance {
	return ConfidentialBalance{
		Commitment: NewCommitment(amount, blinding),
		Encrypted:  EncryptAmount(amount, viewKey),
		RangeProof: NewRangeProof(amount, blinding),
		ViewKey:    viewKey,
		UpdatedAt:  timeNowUnix(),
	}
}

// Verify rejects the balance. A matching range-proof prefix is not a proof.
func (cb *ConfidentialBalance) Verify() bool {
	return false
}

// ---------------------------------------------------------------------------
// Confidential transfer
// ---------------------------------------------------------------------------

// ConfidentialTransfer is a confidential transfer: sender and recipient are
// visible, but amounts are encrypted and validity is proven via ZKPs.
// Mirrors Solana's Token-2022 Confidential Transfer extension.
type ConfidentialTransfer struct {
	// Sender is the transfer source (visible).
	Sender []byte
	// Recipient is the transfer destination (visible).
	Recipient []byte
	// EncryptedAmount is the amount encrypted under a shared ephemeral key.
	EncryptedAmount Ciphertext
	// SenderCommitment proves the sender's balance is sufficient and updated.
	SenderCommitment Commitment
	// RecipientCommitment proves the recipient's balance is updated.
	RecipientCommitment Commitment
	// SenderRangeProof proves the sender's post-transfer balance is in range.
	SenderRangeProof RangeProof
	// RecipientRangeProof proves the recipient's post-transfer balance is in range.
	RecipientRangeProof RangeProof
	// Nonce prevents replay.
	Nonce []byte
	// Signature authorizes the transfer.
	Signature []byte
}

// NewConfidentialTransfer builds a confidential transfer (placeholder).
func NewConfidentialTransfer(sender, recipient []byte, amount, senderBlinding, recipientBlinding *big.Int, viewKey []byte) *ConfidentialTransfer {
	nonce := make([]byte, 16)
	_, _ = rand.Read(nonce)
	// Signature authorizes the transfer (placeholder: derived hash).
	sig := sha256.Sum256(append(sender, append(recipient, nonce...)...))
	return &ConfidentialTransfer{
		Sender:              sender,
		Recipient:           recipient,
		EncryptedAmount:     EncryptAmount(amount, viewKey),
		SenderCommitment:    NewCommitment(amount, senderBlinding),
		RecipientCommitment: NewCommitment(amount, recipientBlinding),
		SenderRangeProof:    NewRangeProof(amount, senderBlinding),
		RecipientRangeProof: NewRangeProof(amount, recipientBlinding),
		Nonce:               nonce,
		Signature:           sig[:],
	}
}

// Verify rejects the transfer. A non-empty signature is not authorization,
// and the embedded range-proof prefix is not a range proof.
func (ct *ConfidentialTransfer) Verify() bool {
	return false
}

// ---------------------------------------------------------------------------
// ViewKey / selective disclosure
// ---------------------------------------------------------------------------

// ViewKeyDerivation derives a per-asset view key from a master key (placeholder).
func ViewKeyDerivation(masterKey []byte, assetID []byte) []byte {
	h := hmac.New(sha256.New, masterKey)
	h.Write(assetID)
	return h.Sum(nil)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// timeNowUnix returns the current unix timestamp.
func timeNowUnix() int64 {
	return time.Now().Unix()
}
