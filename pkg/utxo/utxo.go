package utxo

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"sort"
	"sync"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/nativev2"
)

// UTXOSet represents the set of unspent transaction outputs
type UTXOSet struct {
	mu        sync.RWMutex
	utxos     map[string]*UTXO  // key: "txHash:index"
	balances  map[string]uint64 // address -> balance
	networkID []byte            // 32-byte consensus identity. Empty rejects signatures.
	// blockGuard, when set, is an additional contextual check (monetary policy
	// on the chain's live set). Clones do not copy it. It is not a substitute
	// for Chain.applyBlock.
	blockGuard func(*block.Block) error
	// sealed is set on the chain's live set. ApplyBlock refuses a sealed set.
	// ProcessBlock remains the checked mutation path. Clones are not sealed.
	sealed bool
	// profile selects Native V2 validation. Zero is the frozen V1 profile.
	// Clones and Restore copies keep it. V1 chains never set it.
	profile uint8
}

const profileNativeV2 uint8 = 1

// UTXO represents an unspent transaction output
type UTXO struct {
	TxHash       []byte `json:"tx_hash"`
	TxIndex      uint32 `json:"tx_index"`
	Value        uint64 `json:"value"`
	ScriptPubKey []byte `json:"script_pub_key"`
	Address      string `json:"address"`
	IsCoinbase   bool   `json:"is_coinbase"`
	Height       uint64 `json:"height"`
}

// NewUTXOSet creates a new UTXO set with no network identity.
// Signature checks fail until BindNetwork is called with the chain's NetworkDigest.
func NewUTXOSet() *UTXOSet {
	return &UTXOSet{
		utxos:    make(map[string]*UTXO),
		balances: make(map[string]uint64),
	}
}

// BindNetwork copies the 32-byte network identity used for signature checks.
func (us *UTXOSet) BindNetwork(id []byte) error {
	if us == nil {
		return fmt.Errorf("utxo set is nil")
	}
	if len(id) != block.NetworkIDSize {
		return fmt.Errorf("network identity must be %d bytes", block.NetworkIDSize)
	}
	us.mu.Lock()
	defer us.mu.Unlock()
	us.networkID = append([]byte(nil), id...)
	return nil
}

// Seal marks this set as authoritative. ApplyBlock then fails closed.
// ProcessBlock still mutates after its own checks. Clones are not sealed.
func (us *UTXOSet) Seal() {
	if us == nil {
		return
	}
	us.mu.Lock()
	us.sealed = true
	us.mu.Unlock()
}

// SetBlockGuard installs a check that ProcessBlock runs before it mutates.
// Chain uses this so a direct call on the live set still enforces issuance.
// ApplyBlock does not run the guard. Snapshot copies do not inherit it.
func (us *UTXOSet) SetBlockGuard(guard func(*block.Block) error) {
	if us == nil {
		return
	}
	us.mu.Lock()
	us.blockGuard = guard
	us.mu.Unlock()
}

// EnableNativeV2 selects the Native V2 validation profile.
// The frozen V1 profile is the zero value. Chain sets this only when the
// monetary policy name is the V2 profile.
func (us *UTXOSet) EnableNativeV2() {
	if us == nil {
		return
	}
	us.mu.Lock()
	us.profile = profileNativeV2
	us.mu.Unlock()
}

// NativeV2 reports whether this set uses the Native V2 profile.
func (us *UTXOSet) NativeV2() bool {
	if us == nil {
		return false
	}
	us.mu.RLock()
	defer us.mu.RUnlock()
	return us.profile == profileNativeV2
}

// NetworkID returns a copy of the bound identity, or nil when unset.
func (us *UTXOSet) NetworkID() []byte {
	if us == nil {
		return nil
	}
	us.mu.RLock()
	defer us.mu.RUnlock()
	return append([]byte(nil), us.networkID...)
}

// NewUTXO creates a new UTXO with the given parameters
func NewUTXO(txHash []byte, txIndex uint32, value uint64, scriptPubKey []byte, address string, isCoinbase bool, height uint64) *UTXO {
	return &UTXO{
		TxHash:       txHash,
		TxIndex:      txIndex,
		Value:        value,
		ScriptPubKey: scriptPubKey,
		Address:      address,
		IsCoinbase:   isCoinbase,
		Height:       height,
	}
}

// AddUTXO adds a UTXO to the set
func (us *UTXOSet) AddUTXO(utxo *UTXO) {
	us.mu.Lock()
	defer us.mu.Unlock()
	us.addUTXO(utxo)
}

func (us *UTXOSet) addUTXO(utxo *UTXO) {
	if utxo == nil {
		return
	}

	// Validate UTXO data (allow some flexibility for testing)
	if len(utxo.TxHash) == 0 {
		return // Invalid transaction hash (empty)
	}
	if len(utxo.Address) == 0 {
		return // Invalid address (empty)
	}

	key := us.makeKey(utxo.TxHash, utxo.TxIndex)
	balance := us.balances[utxo.Address]
	if old := us.utxos[key]; old != nil && old.Address == utxo.Address {
		balance -= old.Value
	}
	if utxo.Value > math.MaxUint64-balance {
		return
	}
	if old := us.utxos[key]; old != nil {
		us.removeUTXO(old.TxHash, old.TxIndex)
	}
	us.utxos[key] = cloneUTXO(utxo)

	// Update balance
	us.balances[utxo.Address] += utxo.Value
}

// AddUTXOSafe adds a UTXO to the set with proper locking (for external use)
func (us *UTXOSet) AddUTXOSafe(utxo *UTXO) {
	us.AddUTXO(utxo)
}

// RemoveUTXO removes a UTXO from the set
func (us *UTXOSet) RemoveUTXO(txHash []byte, txIndex uint32) *UTXO {
	us.mu.Lock()
	defer us.mu.Unlock()
	return us.removeUTXO(txHash, txIndex)
}

func (us *UTXOSet) removeUTXO(txHash []byte, txIndex uint32) *UTXO {
	key := us.makeKey(txHash, txIndex)
	utxo, exists := us.utxos[key]
	if !exists {
		return nil
	}

	// Update balance
	us.balances[utxo.Address] -= utxo.Value
	if us.balances[utxo.Address] == 0 {
		delete(us.balances, utxo.Address)
	}

	delete(us.utxos, key)
	return utxo
}

// RemoveUTXOSafe removes a UTXO from the set with proper locking (for external use)
func (us *UTXOSet) RemoveUTXOSafe(txHash []byte, txIndex uint32) *UTXO {
	return us.RemoveUTXO(txHash, txIndex)
}

// GetUTXO retrieves a UTXO by transaction hash and index
func (us *UTXOSet) GetUTXO(txHash []byte, txIndex uint32) *UTXO {
	us.mu.RLock()
	defer us.mu.RUnlock()

	key := us.makeKey(txHash, txIndex)
	return cloneUTXO(us.utxos[key])
}

// GetBalance returns the balance of an address
func (us *UTXOSet) GetBalance(address string) uint64 {
	us.mu.RLock()
	defer us.mu.RUnlock()

	return us.balances[address]
}

// GetAddressUTXOs returns all UTXOs for a given address
func (us *UTXOSet) GetAddressUTXOs(address string) []*UTXO {
	us.mu.RLock()
	defer us.mu.RUnlock()

	var addressUTXOs []*UTXO
	for _, utxo := range us.utxos {
		if utxo.Address == address {
			addressUTXOs = append(addressUTXOs, cloneUTXO(utxo))
		}
	}

	return addressUTXOs
}

// makeKey creates a key for the UTXO map
func (us *UTXOSet) makeKey(txHash []byte, txIndex uint32) string {
	return fmt.Sprintf("%x:%d", txHash, txIndex)
}

// extractAddress extracts an address from a script public key (which is now a public key hash)
func (us *UTXOSet) extractAddress(scriptPubKey []byte) string {
	return hex.EncodeToString(scriptPubKey)
}

// ProcessBlock is the fail-closed mutation entry for this set.
// It checks the optional monetary guard and contextual authorization, then applies the block.
// It does not prove proof-of-work, merkle linkage, or branch difficulty.
// Chain.applyBlock remains the authoritative transition: it selects the parent state,
// checks issuance, then applies. Callers that already performed those checks use ApplyBlock.
func (us *UTXOSet) ProcessBlock(b *block.Block) error {
	if us == nil {
		return fmt.Errorf("utxo set is nil")
	}
	if b == nil {
		return fmt.Errorf("block is nil")
	}
	if b.Header == nil {
		return fmt.Errorf("block header is nil")
	}
	us.mu.RLock()
	guard := us.blockGuard
	us.mu.RUnlock()
	if guard != nil {
		if err := guard(b); err != nil {
			return err
		}
	}
	if err := us.ValidateBlockTransactions(b); err != nil {
		return err
	}
	return us.mutateBlock(b)
}

// ApplyBlock mutates an unsealed set without signature or monetary checks.
// The chain's live set is sealed. Fee accounting uses this on a discarded clone.
// It is not an acceptance API.
func (us *UTXOSet) ApplyBlock(block *block.Block) error {
	if us == nil {
		return fmt.Errorf("utxo set is nil")
	}
	us.mu.RLock()
	sealed := us.sealed
	us.mu.RUnlock()
	if sealed {
		return fmt.Errorf("sealed utxo set rejects unchecked mutation")
	}
	return us.mutateBlock(block)
}

func (us *UTXOSet) mutateBlock(applied *block.Block) error {
	if applied == nil {
		return fmt.Errorf("block is nil")
	}
	if applied.Header == nil {
		return fmt.Errorf("block header is nil")
	}

	us.mu.Lock()
	defer us.mu.Unlock()

	for _, tx := range applied.Transactions {
		if err := validateAmounts(tx); err != nil {
			return err
		}
		if len(tx.Hash) == 0 {
			return fmt.Errorf("transaction hash is empty")
		}
	}

	// Record only touched entries so a failed application can be rolled back.
	undoUTXOs := make(map[string]*UTXO)
	type balanceEntry struct {
		value  uint64
		exists bool
	}
	undoBalances := make(map[string]balanceEntry)
	rememberBalance := func(address string) {
		if _, seen := undoBalances[address]; !seen {
			value, exists := us.balances[address]
			undoBalances[address] = balanceEntry{value, exists}
		}
	}
	rememberUTXO := func(hash []byte, index uint32) {
		key := us.makeKey(hash, index)
		if _, seen := undoUTXOs[key]; !seen {
			old := us.utxos[key]
			undoUTXOs[key] = old
			if old != nil {
				rememberBalance(old.Address)
			}
		}
	}
	for _, tx := range applied.Transactions {
		id, err := us.outputIdentity(tx)
		if err != nil {
			for key, old := range undoUTXOs {
				if old == nil {
					delete(us.utxos, key)
				} else {
					us.utxos[key] = old
				}
			}
			for address, old := range undoBalances {
				if old.exists {
					us.balances[address] = old.value
				} else {
					delete(us.balances, address)
				}
			}
			return err
		}
		for _, input := range tx.Inputs {
			rememberUTXO(input.PrevTxHash, input.PrevTxIndex)
		}
		for i, output := range tx.Outputs {
			if us.profile == profileNativeV2 && block.IsNativeV2DataScript(output.ScriptPubKey) {
				continue
			}
			rememberUTXO(id, uint32(i))
			rememberBalance(us.extractAddress(output.ScriptPubKey))
		}
		if err := us.processTransaction(tx, applied.Header.Height); err != nil {
			for key, old := range undoUTXOs {
				if old == nil {
					delete(us.utxos, key)
				} else {
					us.utxos[key] = old
				}
			}
			for address, old := range undoBalances {
				if old.exists {
					us.balances[address] = old.value
				} else {
					delete(us.balances, address)
				}
			}
			return fmt.Errorf("failed to process transaction: %w", err)
		}
	}

	return nil
}

// processTransaction processes a single transaction
func (us *UTXOSet) processTransaction(tx *block.Transaction, height uint64) error {
	outpoint, err := us.outputIdentity(tx)
	if err != nil {
		return err
	}
	// Remove spent inputs
	for _, input := range tx.Inputs {
		// Skip coinbase transactions (they have no inputs)
		if len(input.PrevTxHash) == 0 {
			continue
		}

		// Remove the spent UTXO
		us.removeUTXO(input.PrevTxHash, input.PrevTxIndex)
	}

	// Add new outputs. Native V2 data carriers are not spendable.
	for i, output := range tx.Outputs {
		if us.profile == profileNativeV2 && block.IsNativeV2DataScript(output.ScriptPubKey) {
			continue
		}
		if us.profile == profileNativeV2 {
			if _, err := nativev2.DecodeLock(output.ScriptPubKey, output.Value); err != nil {
				return err
			}
		}
		// Determine if this is a coinbase transaction
		isCoinbase := len(tx.Inputs) == 0

		// Extract address from script public key (simplified)
		address := us.extractAddress(output.ScriptPubKey)

		utxo := &UTXO{
			TxHash:       append([]byte(nil), outpoint...),
			TxIndex:      uint32(i),
			Value:        output.Value,
			ScriptPubKey: output.ScriptPubKey,
			Address:      address,
			IsCoinbase:   isCoinbase,
			Height:       height,
		}

		if us.profile == profileNativeV2 && us.utxos[us.makeKey(outpoint, uint32(i))] != nil {
			return fmt.Errorf("output identity already exists")
		}
		balance := us.balances[address]
		if old := us.utxos[us.makeKey(outpoint, uint32(i))]; old != nil && old.Address == address {
			balance -= old.Value
		}
		if output.Value > math.MaxUint64-balance {
			return fmt.Errorf("address balance overflow")
		}
		us.addUTXO(utxo)
	}

	return nil
}

// ValidateTransaction validates a transaction against the current UTXO set.
// It performs comprehensive validation including signature verification, UTXO existence,
// and proper fee calculation.
// Note: This method treats transactions with no inputs as potentially valid (coinbase-like),
// but for strict validation in block context, use ValidateTransactionInBlock.
func (us *UTXOSet) ValidateTransaction(tx *block.Transaction) error {
	if us.NativeV2() {
		return us.validateNativeV2(tx, tx != nil && len(tx.Inputs) == 0)
	}
	if err := validateAmounts(tx); err != nil {
		return err
	}
	if tx == nil {
		return fmt.Errorf("transaction is nil")
	}

	// Transactions with no inputs are potentially coinbase transactions
	if len(tx.Inputs) == 0 {
		if len(tx.Outputs) == 0 {
			return fmt.Errorf("transaction with no inputs must have at least one output")
		}
		// Validate outputs
		for i, output := range tx.Outputs {
			if output.Value == 0 {
				return fmt.Errorf("output %d has zero value", i)
			}
			if len(output.ScriptPubKey) == 0 {
				return fmt.Errorf("output %d has empty script public key", i)
			}
		}
		return nil // Transactions with no inputs are valid if they have valid outputs
	}

	// Regular transactions must have outputs
	if len(tx.Outputs) == 0 {
		return fmt.Errorf("transaction has no outputs")
	}

	// Check for duplicate inputs (double-spend prevention)
	inputSet := make(map[string]bool)
	for _, input := range tx.Inputs {
		inputKey := fmt.Sprintf("%x:%d", input.PrevTxHash, input.PrevTxIndex)
		if inputSet[inputKey] {
			return fmt.Errorf("duplicate input: %s", inputKey)
		}
		inputSet[inputKey] = true
	}

	// Calculate total input value and verify signatures
	totalInput := uint64(0)
	for i, input := range tx.Inputs {
		// Validate input structure
		if err := input.IsValid(); err != nil {
			return fmt.Errorf("invalid input %d: %w", i, err)
		}

		// Check if UTXO exists and is not already spent
		utxo := us.GetUTXO(input.PrevTxHash, input.PrevTxIndex)
		if utxo == nil {
			return fmt.Errorf("input UTXO not found: %x:%d", input.PrevTxHash, input.PrevTxIndex)
		}

		// Check if UTXO is coinbase and has matured (if applicable)
		if utxo.IsCoinbase {
			// For now, we'll allow coinbase UTXOs to be spent immediately
			// In a real implementation, you might want to enforce maturity requirements
		}

		if err := us.verifyInputAuthorization(tx, i, utxo); err != nil {
			return err
		}

		if utxo.Value > math.MaxUint64-totalInput {
			return fmt.Errorf("input value overflow")
		}
		totalInput += utxo.Value
	}

	// Calculate total output value and validate outputs
	totalOutput := uint64(0)
	for i, output := range tx.Outputs {
		if err := output.IsValid(); err != nil {
			return fmt.Errorf("invalid output %d: %w", i, err)
		}
		totalOutput += output.Value
	}

	// Check if outputs exceed inputs (including fees)
	if totalOutput > totalInput {
		return fmt.Errorf("output value %d exceeds input value %d", totalOutput, totalInput)
	}

	// Validate that the fee is reasonable
	fee := totalInput - totalOutput
	if fee < tx.Fee {
		return fmt.Errorf("actual fee %d is less than specified fee %d", fee, tx.Fee)
	}

	// Additional security checks
	if fee > totalInput/2 {
		return fmt.Errorf("fee %d is unreasonably high (more than 50%% of input value %d)", fee, totalInput)
	}

	// Check for dust outputs (very small outputs that are uneconomical)
	const dustThreshold = 546 // Satoshis, equivalent to Bitcoin's dust threshold
	for i, output := range tx.Outputs {
		if output.Value < dustThreshold {
			return fmt.Errorf("output %d value %d is below dust threshold %d", i, output.Value, dustThreshold)
		}
	}

	return nil
}

// ValidateTransactionBusinessLogic validates only the business logic of a transaction
// (fees, dust, outputs vs inputs) without performing signature verification.
// This is useful for testing business logic scenarios where signature creation would be complex.
func (us *UTXOSet) ValidateTransactionBusinessLogic(tx *block.Transaction) error {
	if err := validateAmounts(tx); err != nil {
		return err
	}
	if tx == nil {
		return fmt.Errorf("transaction is nil")
	}

	// Transactions with no inputs are potentially coinbase transactions
	if len(tx.Inputs) == 0 {
		if len(tx.Outputs) == 0 {
			return fmt.Errorf("transaction with no inputs must have at least one output")
		}
		// Validate outputs
		for i, output := range tx.Outputs {
			if output.Value == 0 {
				return fmt.Errorf("output %d has zero value", i)
			}
			if len(output.ScriptPubKey) == 0 {
				return fmt.Errorf("output %d has empty script public key", i)
			}
		}
		return nil // Transactions with no inputs are valid if they have valid outputs
	}

	// Regular transactions must have outputs
	if len(tx.Outputs) == 0 {
		return fmt.Errorf("transaction has no outputs")
	}

	// Check for duplicate inputs (double-spend prevention)
	inputSet := make(map[string]bool)
	for _, input := range tx.Inputs {
		inputKey := fmt.Sprintf("%x:%d", input.PrevTxHash, input.PrevTxIndex)
		if inputSet[inputKey] {
			return fmt.Errorf("duplicate input: %s", inputKey)
		}
		inputSet[inputKey] = true
	}

	// Calculate total input value (skip signature verification)
	totalInput := uint64(0)
	for _, input := range tx.Inputs {
		// Check if UTXO exists and is not already spent
		utxo := us.GetUTXO(input.PrevTxHash, input.PrevTxIndex)
		if utxo == nil {
			return fmt.Errorf("input UTXO not found: %x:%d", input.PrevTxHash, input.PrevTxIndex)
		}

		// Check if UTXO is coinbase and has matured (if applicable)
		if utxo.IsCoinbase {
			// For now, we'll allow coinbase UTXOs to be spent immediately
			// In a real implementation, you might want to enforce maturity requirements
		}

		// Skip signature verification for business logic testing

		if utxo.Value > math.MaxUint64-totalInput {
			return fmt.Errorf("input value overflow")
		}
		totalInput += utxo.Value
	}

	// Calculate total output value and validate outputs
	totalOutput := uint64(0)
	for i, output := range tx.Outputs {
		if err := output.IsValid(); err != nil {
			return fmt.Errorf("invalid output %d: %w", i, err)
		}
		totalOutput += output.Value
	}

	// Check if outputs exceed inputs (including fees)
	if totalOutput > totalInput {
		return fmt.Errorf("output value %d exceeds input value %d", totalOutput, totalInput)
	}

	// Validate that the fee is reasonable
	fee := totalInput - totalOutput
	if fee < tx.Fee {
		return fmt.Errorf("actual fee %d is less than specified fee %d", fee, tx.Fee)
	}

	// Additional security checks
	if fee > totalInput/2 {
		return fmt.Errorf("fee %d is unreasonably high (more than 50%% of input value %d)", fee, totalInput)
	}

	// Check for dust outputs (very small outputs that are uneconomical)
	const dustThreshold = 546 // Satoshis, equivalent to Bitcoin's dust threshold
	for i, output := range tx.Outputs {
		if output.Value < dustThreshold {
			return fmt.Errorf("output %d value %d is below dust threshold %d", i, output.Value, dustThreshold)
		}
	}

	return nil
}

// ValidateTransactionInBlock validates a transaction in the context of a block.
// This method properly distinguishes between coinbase transactions (first transaction in block)
// and regular transactions.
func (us *UTXOSet) ValidateTransactionInBlock(tx *block.Transaction, block *block.Block, txIndex int) error {
	if err := validateAmounts(tx); err != nil {
		return err
	}
	if tx == nil {
		return fmt.Errorf("transaction is nil")
	}
	if block == nil {
		return fmt.Errorf("block is nil")
	}
	if txIndex < 0 || txIndex >= len(block.Transactions) {
		return fmt.Errorf("transaction index %d out of bounds for block with %d transactions", txIndex, len(block.Transactions))
	}
	if us.NativeV2() {
		isCoinbase := txIndex == 0 && tx == block.Transactions[0]
		return us.validateNativeV2(tx, isCoinbase)
	}

	// Check if this is a coinbase transaction (first transaction in block)
	isCoinbase := txIndex == 0 && len(block.Transactions) > 0 && tx == block.Transactions[0]

	if isCoinbase {
		// Coinbase transactions have no inputs
		if len(tx.Inputs) != 0 {
			return fmt.Errorf("coinbase transaction should have no inputs")
		}
		if len(tx.Outputs) == 0 {
			return fmt.Errorf("coinbase transaction must have at least one output")
		}
		// Validate coinbase transaction outputs
		for i, output := range tx.Outputs {
			if output == nil || len(output.ScriptPubKey) == 0 {
				return fmt.Errorf("coinbase output %d has empty script public key", i)
			}
		}
		return nil // Value is bounded by the chain monetary rule, which may be zero.
	}

	// Regular transactions must have inputs and outputs
	if len(tx.Inputs) == 0 {
		return fmt.Errorf("regular transaction must have inputs")
	}
	if len(tx.Outputs) == 0 {
		return fmt.Errorf("regular transaction must have outputs")
	}

	// Check for duplicate inputs (double-spend prevention)
	inputSet := make(map[string]bool)
	for _, input := range tx.Inputs {
		inputKey := fmt.Sprintf("%x:%d", input.PrevTxHash, input.PrevTxIndex)
		if inputSet[inputKey] {
			return fmt.Errorf("duplicate input: %s", inputKey)
		}
		inputSet[inputKey] = true
	}

	// Calculate total input value and verify signatures
	totalInput := uint64(0)
	for i, input := range tx.Inputs {
		// Validate input structure
		if err := input.IsValid(); err != nil {
			return fmt.Errorf("invalid input %d: %w", i, err)
		}

		// Check if UTXO exists and is not already spent
		utxo := us.GetUTXO(input.PrevTxHash, input.PrevTxIndex)
		if utxo == nil {
			return fmt.Errorf("input UTXO not found: %x:%d", input.PrevTxHash, input.PrevTxIndex)
		}

		// Check if UTXO is coinbase and has matured (if applicable)
		if utxo.IsCoinbase {
			// For now, we'll allow coinbase UTXOs to be spent immediately
			// In a real implementation, you might want to enforce maturity requirements
		}

		if err := us.verifyInputAuthorization(tx, i, utxo); err != nil {
			return err
		}

		if utxo.Value > math.MaxUint64-totalInput {
			return fmt.Errorf("input value overflow")
		}
		totalInput += utxo.Value
	}

	// Calculate total output value and validate outputs
	totalOutput := uint64(0)
	for i, output := range tx.Outputs {
		if err := output.IsValid(); err != nil {
			return fmt.Errorf("invalid output %d: %w", i, err)
		}
		totalOutput += output.Value
	}

	// Check if outputs exceed inputs (including fees)
	if totalOutput > totalInput {
		return fmt.Errorf("output value %d exceeds input value %d", totalOutput, totalInput)
	}

	// Validate that the fee is reasonable
	fee := totalInput - totalOutput
	if fee < tx.Fee {
		return fmt.Errorf("actual fee %d is less than specified fee %d", fee, tx.Fee)
	}

	// Additional security checks
	if fee > totalInput/2 {
		return fmt.Errorf("fee %d is unreasonably high (more than 50%% of input value %d)", fee, totalInput)
	}

	// Check for dust outputs (very small outputs that are uneconomical)
	const dustThreshold = 546 // Satoshis, equivalent to Bitcoin's dust threshold
	for i, output := range tx.Outputs {
		if output.Value < dustThreshold {
			return fmt.Errorf("output %d value %d is below dust threshold %d", i, output.Value, dustThreshold)
		}
	}

	return nil
}

// GetStats returns UTXO set statistics
func (us *UTXOSet) GetStats() map[string]interface{} {
	us.mu.RLock()
	defer us.mu.RUnlock()

	stats := make(map[string]interface{})
	stats["total_utxos"] = len(us.utxos)
	stats["total_addresses"] = len(us.balances)

	// Calculate total value
	totalValue := uint64(0)
	for _, balance := range us.balances {
		totalValue += balance
	}
	stats["total_value"] = totalValue

	return stats
}

// IsDoubleSpend checks if a transaction attempts to spend UTXOs that are already spent
func (us *UTXOSet) IsDoubleSpend(tx *block.Transaction) bool {
	for _, input := range tx.Inputs {
		utxo := us.GetUTXO(input.PrevTxHash, input.PrevTxIndex)
		if utxo == nil {
			// UTXO doesn't exist, which means it's already spent or never existed
			return true
		}
	}
	return false
}

// CalculateFee calculates the transaction fee based on input and output values
func (us *UTXOSet) CalculateFee(tx *block.Transaction) (uint64, error) {
	if err := validateAmounts(tx); err != nil {
		return 0, err
	}
	if len(tx.Inputs) == 0 {
		// Coinbase transaction has no fee
		return 0, nil
	}

	if len(tx.Outputs) == 0 {
		return 0, fmt.Errorf("transaction has no outputs")
	}
	seen := make(map[string]struct{}, len(tx.Inputs))
	totalInput := uint64(0)
	for _, input := range tx.Inputs {
		key := fmt.Sprintf("%x:%d", input.PrevTxHash, input.PrevTxIndex)
		if _, duplicate := seen[key]; duplicate {
			return 0, fmt.Errorf("duplicate input: %s", key)
		}
		seen[key] = struct{}{}
		utxo := us.GetUTXO(input.PrevTxHash, input.PrevTxIndex)
		if utxo == nil {
			return 0, fmt.Errorf("UTXO not found for input %x:%d", input.PrevTxHash, input.PrevTxIndex)
		}
		if utxo.Value > math.MaxUint64-totalInput {
			return 0, fmt.Errorf("input value overflow")
		}
		totalInput += utxo.Value
	}

	totalOutput := uint64(0)
	for _, output := range tx.Outputs {
		totalOutput += output.Value
	}

	if totalOutput > totalInput {
		return 0, fmt.Errorf("output value %d exceeds input value %d", totalOutput, totalInput)
	}

	return totalInput - totalOutput, nil
}

// ValidateFeeRate validates that the transaction fee meets minimum requirements
func (us *UTXOSet) ValidateFeeRate(tx *block.Transaction, minFeeRate uint64) error {
	if len(tx.Inputs) == 0 {
		// Coinbase transactions don't need fee validation
		return nil
	}

	// Calculate actual transaction size by serializing the transaction
	txSize := uint64(0)

	// Version (4 bytes)
	txSize += 4

	// Input count (varint, but we'll use 1 byte for simplicity in tests)
	txSize += 1

	// Inputs
	for _, input := range tx.Inputs {
		txSize += 32                           // PrevTxHash
		txSize += 4                            // PrevTxIndex
		txSize += uint64(len(input.ScriptSig)) // ScriptSig
		txSize += 4                            // Sequence
	}

	// Output count (varint, but we'll use 1 byte for simplicity in tests)
	txSize += 1

	// Outputs
	for _, output := range tx.Outputs {
		txSize += 8                                // Value
		txSize += uint64(len(output.ScriptPubKey)) // ScriptPubKey
	}

	// LockTime (8 bytes)
	txSize += 8

	// Fee (8 bytes)
	txSize += 8

	// Calculate minimum required fee
	minFee := txSize * minFeeRate / 1000 // Fee rate is in satoshis per kilobyte

	actualFee, err := us.CalculateFee(tx)
	if err != nil {
		return fmt.Errorf("failed to calculate fee: %w", err)
	}

	if actualFee < minFee {
		return fmt.Errorf("fee %d is below minimum required fee %d (size: %d bytes, rate: %d sat/kilobyte)",
			actualFee, minFee, txSize, minFeeRate)
	}

	return nil
}

// GetSpendableUTXOs returns all spendable UTXOs for a given address
// This is useful for wallet implementations to find available funds
func (us *UTXOSet) GetSpendableUTXOs(address string, minValue uint64) []*UTXO {
	us.mu.RLock()
	defer us.mu.RUnlock()

	var spendableUTXOs []*UTXO
	for _, utxo := range us.utxos {
		if utxo.Address == address && utxo.Value >= minValue {
			spendableUTXOs = append(spendableUTXOs, cloneUTXO(utxo))
		}
	}
	return spendableUTXOs
}

// GetUTXOCount returns the total number of UTXOs
func (us *UTXOSet) GetUTXOCount() int {
	us.mu.RLock()
	defer us.mu.RUnlock()

	return len(us.utxos)
}

// GetAddressCount returns the total number of addresses
func (us *UTXOSet) GetAddressCount() int {
	us.mu.RLock()
	defer us.mu.RUnlock()

	return len(us.balances)
}

// TotalValue sums every unspent output with checked addition.
func (us *UTXOSet) TotalValue() (uint64, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()
	var total uint64
	for _, output := range us.utxos {
		if output == nil {
			continue
		}
		if output.Value > math.MaxUint64-total {
			return 0, fmt.Errorf("utxo sum overflow")
		}
		total += output.Value
	}
	return total, nil
}

// String returns a string representation of the UTXO set
func (us *UTXOSet) String() string {
	stats := us.GetStats()
	return fmt.Sprintf("UTXOSet{UTXOs: %v, Addresses: %v, TotalValue: %v}",
		stats["total_utxos"], stats["total_addresses"], stats["total_value"])
}

func (us *UTXOSet) signingDigest(tx *block.Transaction, inputIndex int) ([]byte, error) {
	return block.SigningDigest(tx, inputIndex, us.NetworkID())
}

// verifyInputAuthorization checks the script, the public key, and the
// network-bound signature for one input. ScriptSig must be exactly 65 bytes
// of uncompressed public key followed by 64 bytes of signature.
func (us *UTXOSet) verifyInputAuthorization(tx *block.Transaction, index int, coin *UTXO) error {
	input := tx.Inputs[index]
	if input == nil {
		return fmt.Errorf("input %d is nil", index)
	}
	if len(input.ScriptSig) != 65+64 {
		return fmt.Errorf("input %d: invalid scriptSig length: %d (expected 129)", index, len(input.ScriptSig))
	}
	pubBytes := input.ScriptSig[:65]
	rsBytes := input.ScriptSig[65:]
	pubKey, err := btcec.ParsePubKey(pubBytes)
	if err != nil {
		return fmt.Errorf("input %d: failed to unmarshal public key from scriptSig: %v", index, err)
	}
	pub := pubKey.ToECDSA()
	pubKeyHash := sha256.Sum256(pubBytes)
	expectedAddress := hex.EncodeToString(pubKeyHash[len(pubKeyHash)-20:])
	if expectedAddress != hex.EncodeToString(coin.ScriptPubKey) {
		return fmt.Errorf("input %d: public key hash %s does not match UTXO scriptPubKey %s",
			index, expectedAddress, hex.EncodeToString(coin.ScriptPubKey))
	}
	r := new(big.Int).SetBytes(rsBytes[:32])
	s := new(big.Int).SetBytes(rsBytes[32:64])
	if r.Sign() <= 0 || s.Sign() <= 0 {
		return fmt.Errorf("input %d: invalid signature components (R or S <= 0)", index)
	}
	half := new(big.Int).Rsh(btcec.S256().N, 1)
	if s.Cmp(half) > 0 {
		return fmt.Errorf("input %d: signature is not low-S", index)
	}
	digest, err := us.signingDigest(tx, index)
	if err != nil {
		return fmt.Errorf("input %d: %w", index, err)
	}
	if !ecdsa.Verify(pub, digest, r, s) {
		return fmt.Errorf("input %d: invalid signature for UTXO %x:%d", index, input.PrevTxHash, input.PrevTxIndex)
	}
	return nil
}

func concatRS(r, s *big.Int) []byte {
	rb := r.Bytes()
	sb := s.Bytes()
	out := make([]byte, 64)
	copy(out[32-len(rb):32], rb)
	copy(out[64-len(sb):], sb)
	return out
}

// validateAmounts checks structure and sums before any signature or fee work.
func validateAmounts(tx *block.Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction is nil")
	}
	if tx.LockTime > math.MaxUint32 {
		return fmt.Errorf("lock time exceeds signature format range")
	}
	for i, input := range tx.Inputs {
		if input == nil {
			return fmt.Errorf("input %d is nil", i)
		}
	}
	var total uint64
	for i, output := range tx.Outputs {
		if output == nil {
			return fmt.Errorf("output %d is nil", i)
		}
		if output.Value == 0 && len(tx.Inputs) != 0 && !block.IsNativeV2DataScript(output.ScriptPubKey) {
			return fmt.Errorf("output %d has zero value", i)
		}
		if len(output.ScriptPubKey) == 0 {
			return fmt.Errorf("output %d has empty script public key", i)
		}
		if output.Value > math.MaxUint64-total {
			return fmt.Errorf("output value overflow")
		}
		total += output.Value
	}
	return nil
}

// RejectDuplicateIntents rejects two native-v2 transactions in one block that
// share an IntentID. It does not spend outputs. Callers run it before fee
// accounting so a repeated intent is not reported as a missing input.
func (us *UTXOSet) RejectDuplicateIntents(txs []*block.Transaction) error {
	if us == nil || !us.NativeV2() {
		return nil
	}
	seen := make(map[string]struct{}, len(txs))
	for i, tx := range txs {
		id, err := us.outputIdentity(tx)
		if err != nil {
			return fmt.Errorf("transaction %d: %w", i, err)
		}
		if _, ok := seen[string(id)]; ok {
			return fmt.Errorf("transaction %d: duplicate intent identifier", i)
		}
		seen[string(id)] = struct{}{}
	}
	return nil
}

// ValidateBlockTransactions checks transactions against a temporary state in block order.
// This permits spending an earlier output and rejects spending it twice in one block.
func (us *UTXOSet) ValidateBlockTransactions(b *block.Block) error {
	if b == nil || b.Header == nil {
		return fmt.Errorf("block or header is nil")
	}
	return us.validationSnapshot(b).validateTransactions(b)
}

func (staged *UTXOSet) validateTransactions(b *block.Block) error {
	if staged.profile == profileNativeV2 {
		if err := nativev2.BlockBudget(b.Transactions); err != nil {
			return err
		}
	}
	seen := make(map[string]bool)
	intents := make(map[string]bool)
	for i, tx := range b.Transactions {
		if err := tx.IsValid(); err != nil {
			return fmt.Errorf("transaction %d: %w", i, err)
		}
		key := string(tx.Hash)
		if seen[key] {
			return fmt.Errorf("duplicate transaction %x", tx.Hash)
		}
		seen[key] = true
		if staged.profile == profileNativeV2 {
			id, idErr := staged.outputIdentity(tx)
			if idErr != nil {
				return fmt.Errorf("transaction %d: %w", i, idErr)
			}
			if intents[string(id)] {
				return fmt.Errorf("transaction %d: duplicate intent identifier", i)
			}
			intents[string(id)] = true
		}
		if err := staged.ValidateTransactionInBlock(tx, b, i); err != nil {
			return fmt.Errorf("transaction %d: %w", i, err)
		}
		id, err := staged.outputIdentity(tx)
		if err != nil {
			return err
		}
		for j, output := range tx.Outputs {
			if staged.profile == profileNativeV2 && block.IsNativeV2DataScript(output.ScriptPubKey) {
				continue
			}
			if staged.GetUTXO(id, uint32(j)) != nil {
				return fmt.Errorf("transaction overwrites unspent output")
			}
		}
		if err := staged.processTransaction(tx, b.Header.Height); err != nil {
			return err
		}
	}
	return nil
}

// validationSnapshot projects the Native V1 state read by coinbase-only validation.
// Other blocks retain a full snapshot for ordered spends and authorization.
func (us *UTXOSet) validationSnapshot(b *block.Block) *UTXOSet {
	if len(b.Transactions) != 1 || b.Transactions[0] == nil || len(b.Transactions[0].Inputs) != 0 {
		return us.snapshot()
	}
	tx := b.Transactions[0]
	staged := NewUTXOSet()
	us.mu.RLock()
	if us.profile != 0 {
		us.mu.RUnlock()
		return us.snapshot()
	}
	defer us.mu.RUnlock()
	staged.networkID = append([]byte(nil), us.networkID...)
	for i, output := range tx.Outputs {
		if output == nil {
			continue // The common validator rejects malformed output before use.
		}
		key := us.makeKey(tx.Hash, uint32(i))
		if existing := us.utxos[key]; existing != nil {
			staged.utxos[key] = cloneUTXO(existing)
		}
		address := us.extractAddress(output.ScriptPubKey)
		staged.balances[address] = us.balances[address]
	}
	return staged
}

// Clone returns a deep copy of the set. Callers can replay or discard it
// without changing the authoritative set.
func (us *UTXOSet) Clone() *UTXOSet {
	return us.snapshot()
}

// Restore replaces the authoritative set with a previously cloned set.
func (us *UTXOSet) Restore(src *UTXOSet) {
	if us == nil || src == nil {
		return
	}
	us.mu.Lock()
	defer us.mu.Unlock()
	src.mu.RLock()
	defer src.mu.RUnlock()
	us.utxos = make(map[string]*UTXO, len(src.utxos))
	for key, value := range src.utxos {
		us.utxos[key] = cloneUTXO(value)
	}
	us.balances = make(map[string]uint64, len(src.balances))
	for key, value := range src.balances {
		us.balances[key] = value
	}
	us.networkID = append([]byte(nil), src.networkID...)
	us.profile = src.profile
}

func (us *UTXOSet) snapshot() *UTXOSet {
	us.mu.RLock()
	defer us.mu.RUnlock()
	copy := NewUTXOSet()
	for key, value := range us.utxos {
		copy.utxos[key] = cloneUTXO(value)
	}
	for key, value := range us.balances {
		copy.balances[key] = value
	}
	copy.networkID = append([]byte(nil), us.networkID...)
	copy.profile = us.profile
	return copy
}

func (us *UTXOSet) outputIdentity(tx *block.Transaction) ([]byte, error) {
	if tx == nil {
		return nil, fmt.Errorf("transaction is nil")
	}
	if us.profile != profileNativeV2 {
		if len(tx.Hash) == 0 {
			return nil, fmt.Errorf("transaction hash is empty")
		}
		return tx.Hash, nil
	}
	id, err := nativev2.IntentOf(us.networkID, tx)
	if err != nil {
		return nil, err
	}
	return id[:], nil
}

func (us *UTXOSet) validateNativeV2(tx *block.Transaction, coinbase bool) error {
	if tx == nil {
		return fmt.Errorf("transaction is nil")
	}
	if err := tx.IsValid(); err != nil {
		return err
	}
	if !bytes.Equal(tx.Hash, tx.CalculateHash()) {
		return fmt.Errorf("transaction hash is not canonical")
	}
	network := us.NetworkID()
	if coinbase {
		if len(tx.Inputs) != 0 {
			return fmt.Errorf("coinbase transaction should have no inputs")
		}
		return nativev2.ValidateCoinbase(network, tx)
	}
	if len(tx.Inputs) == 0 || len(tx.Outputs) == 0 {
		return fmt.Errorf("regular transaction must have inputs and outputs")
	}
	return nativev2.ValidateSpend(network, tx, func(prev []byte, index uint32) (nativev2.Coin, bool) {
		coin := us.GetUTXO(prev, index)
		if coin == nil {
			return nativev2.Coin{}, false
		}
		return nativev2.Coin{Value: coin.Value, Script: append([]byte(nil), coin.ScriptPubKey...)}, true
	})
}

// TransactionSignatureHash is the per-input signing digest.
// networkID must be the chain NetworkDigest. The legacy un-length-prefixed
// preimage is not accepted.
func TransactionSignatureHash(tx *block.Transaction, inputIndex int, networkID []byte) ([]byte, error) {
	return block.SigningDigest(tx, inputIndex, networkID)
}

// Entries returns every unspent output, cloned and ordered by transaction hash then index.
// The order is byte-wise and does not depend on map iteration.
func (us *UTXOSet) Entries() []*UTXO {
	if us == nil {
		return nil
	}
	us.mu.RLock()
	defer us.mu.RUnlock()
	out := make([]*UTXO, 0, len(us.utxos))
	for _, value := range us.utxos {
		out = append(out, cloneUTXO(value))
	}
	sort.Slice(out, func(i, j int) bool {
		cmp := bytes.Compare(out[i].TxHash, out[j].TxHash)
		if cmp == 0 {
			return out[i].TxIndex < out[j].TxIndex
		}
		return cmp < 0
	})
	return out
}

func cloneUTXO(value *UTXO) *UTXO {
	if value == nil {
		return nil
	}
	clone := *value
	clone.TxHash = append([]byte(nil), value.TxHash...)
	clone.ScriptPubKey = append([]byte(nil), value.ScriptPubKey...)
	return &clone
}
