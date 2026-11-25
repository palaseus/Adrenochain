// Package crypto_utils provides cryptographic testing utilities for the adrenochain project
package crypto_utils

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"testing"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
)

// TestNetworkID is a 32-byte identity for unit tests that do not build a Chain.
// It is not a NetworkDigest and it is not the development network.
var TestNetworkID = bytes.Repeat([]byte{0xA1}, block.NetworkIDSize)

// CryptoTestUtils provides comprehensive cryptographic testing utilities
type CryptoTestUtils struct {
	t         *testing.T
	networkID []byte
}

// NewCryptoTestUtils creates a new cryptographic testing utilities instance.
// Signatures use TestNetworkID until SetNetworkID selects a chain identity.
func NewCryptoTestUtils(t *testing.T) *CryptoTestUtils {
	return &CryptoTestUtils{t: t}
}

// SetNetworkID selects the identity CreateSignedTransaction commits to.
func (ctu *CryptoTestUtils) SetNetworkID(id []byte) {
	ctu.networkID = append([]byte(nil), id...)
}

// NetworkID returns the identity used for signing.
func (ctu *CryptoTestUtils) NetworkID() []byte {
	if len(ctu.networkID) == block.NetworkIDSize {
		return append([]byte(nil), ctu.networkID...)
	}
	return append([]byte(nil), TestNetworkID...)
}

// TestKeyPair represents a test cryptographic key pair
type TestKeyPair struct {
	PrivateKey *btcec.PrivateKey
	PublicKey  *btcec.PublicKey
	Address    string
}

// GenerateTestKeyPair generates a new test key pair
func (ctu *CryptoTestUtils) GenerateTestKeyPair() *TestKeyPair {
	privateKey, err := btcec.NewPrivateKey()
	if err != nil {
		ctu.t.Fatalf("Failed to generate private key: %v", err)
	}

	publicKey := privateKey.PubKey()
	address := ctu.generateAddress(publicKey.SerializeUncompressed())

	return &TestKeyPair{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Address:    address,
	}
}

// generateAddress generates a test address from a public key
// This matches the format expected by UTXO validation (last 20 bytes of SHA256 hash)
func (ctu *CryptoTestUtils) generateAddress(pubKeyBytes []byte) string {
	// Address generation matching UTXO validation: last 20 bytes of SHA256(publicKey)
	hash := sha256.Sum256(pubKeyBytes)
	return hex.EncodeToString(hash[len(hash)-20:])
}

// CreateSignedTransaction creates a transaction with valid cryptographic signatures
func (ctu *CryptoTestUtils) CreateSignedTransaction(
	inputs []*block.TxInput,
	outputs []*block.TxOutput,
	keyPairs map[string]*TestKeyPair, // address -> keyPair mapping
	fee uint64,
) *block.Transaction {
	tx := &block.Transaction{
		Version:  1,
		Inputs:   inputs,
		Outputs:  outputs,
		LockTime: 0,
		Fee:      fee,
	}

	// Sign each input with its corresponding private key
	for i, input := range inputs {
		// Find the key pair for this input's address
		var keyPair *TestKeyPair
		for _, kp := range keyPairs {
			// For simplicity, we'll use the first key pair
			// In a real scenario, you'd match by address
			keyPair = kp
			break
		}

		if keyPair == nil {
			ctu.t.Fatalf("No key pair found for input %d", i)
		}

		// Create signature data (hash of transaction without signatures)
		signatureData := ctu.CreateSignatureData(tx, i)

		// Sign the data
		signature, err := ctu.SignData(signatureData, keyPair.PrivateKey)
		if err != nil {
			ctu.t.Fatalf("Failed to sign input %d: %v", i, err)
		}

		// Create script signature: [public_key(65)][signature(64)]
		scriptSig := make([]byte, 0, 65+64)
		scriptSig = append(scriptSig, keyPair.PublicKey.SerializeUncompressed()...)
		scriptSig = append(scriptSig, signature...)

		input.ScriptSig = scriptSig
	}

	// Calculate transaction hash
	tx.Hash = ctu.calculateTxHash(tx)
	return tx
}

// CreateSignatureData returns the sighash version 1 digest for one input.
func (ctu *CryptoTestUtils) CreateSignatureData(tx *block.Transaction, inputIndex int) []byte {
	digest, err := block.SigningDigest(tx, inputIndex, ctu.NetworkID())
	if err != nil {
		ctu.t.Fatalf("signing digest: %v", err)
	}
	return digest
}

// SignData signs the given data with the private key (exported for debugging)
// The data should already be hashed - don't hash it again!
func (ctu *CryptoTestUtils) SignData(data []byte, privateKey *btcec.PrivateKey) ([]byte, error) {
	// Convert btcec private key to ecdsa format
	ecdsaPrivKey := privateKey.ToECDSA()

	// Use the data directly (it's already hashed by CreateSignatureData)

	// Sign the hash using ecdsa.Sign
	r, s, err := ecdsa.Sign(rand.Reader, ecdsaPrivKey, data)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}

	// Ensure canonical form (s <= N/2)
	curve := btcec.S256()
	N := curve.N
	if s.Cmp(new(big.Int).Div(N, big.NewInt(2))) > 0 {
		s.Sub(N, s)
	}

	// Encode as 64 bytes: [R(32)][S(32)]
	result := make([]byte, 64)
	r.FillBytes(result[:32])
	s.FillBytes(result[32:])

	return result, nil
}

// calculateTxHash calculates the hash of a transaction
func (ctu *CryptoTestUtils) calculateTxHash(tx *block.Transaction) []byte {
	return tx.CalculateHash()
}

// CreateTestTransaction creates a complete test transaction with valid signatures
func (ctu *CryptoTestUtils) CreateTestTransaction(
	fromKeyPair *TestKeyPair,
	toKeyPair *TestKeyPair,
	amount uint64,
	fee uint64,
) (*block.Transaction, error) {
	// Create inputs (simplified for testing)
	inputs := []*block.TxInput{
		{
			PrevTxHash:  []byte("mock_tx_hash"),
			PrevTxIndex: 0,
			ScriptSig:   []byte{}, // Will be filled during signing
			Sequence:    0xffffffff,
		},
	}

	// Create outputs
	outputs := []*block.TxOutput{
		{
			Value:        amount,
			ScriptPubKey: []byte(toKeyPair.Address),
		},
	}

	// Add change output if needed (assuming 10000 input for simplicity)
	totalInput := uint64(10000)
	changeAmount := totalInput - amount - fee
	if changeAmount > 0 {
		outputs = append(outputs, &block.TxOutput{
			Value:        changeAmount,
			ScriptPubKey: []byte(fromKeyPair.Address),
		})
	}

	// Create key pairs mapping for signing
	keyPairs := map[string]*TestKeyPair{
		fromKeyPair.Address: fromKeyPair,
	}

	// Create and sign the transaction
	tx := ctu.CreateSignedTransaction(inputs, outputs, keyPairs, fee)
	return tx, nil
}

// CreateComplexTestScenario creates a complex test scenario with multiple transactions
func (ctu *CryptoTestUtils) CreateComplexTestScenario() ([]*TestKeyPair, []*block.Transaction) {
	// Generate multiple key pairs
	alice := ctu.GenerateTestKeyPair()
	bob := ctu.GenerateTestKeyPair()
	charlie := ctu.GenerateTestKeyPair()

	keyPairs := []*TestKeyPair{alice, bob, charlie}

	// Create transactions
	transactions := []*block.Transaction{}

	// Alice sends 3000 to Bob
	tx1, err := ctu.CreateTestTransaction(alice, bob, 3000, 500)
	if err == nil {
		transactions = append(transactions, tx1)
	}

	// Bob sends 2000 to Charlie
	tx2, err := ctu.CreateTestTransaction(bob, charlie, 2000, 300)
	if err == nil {
		transactions = append(transactions, tx2)
	}

	return keyPairs, transactions
}
