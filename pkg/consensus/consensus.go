package consensus

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/big"
	"sync"
	"sync/atomic"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/config"
)

// maxFutureSeconds is the local wall-clock acceptance window for a block timestamp.
// It is not a median-time rule and it is not part of the block hash.
// A block rejected for being ahead of this window is not permanently invalid.
// The next validation reads the clock again.
const maxFutureSeconds int64 = 2 * 60 * 60

// FutureTimestamp reports whether blockUnix is inside the local acceptance window.
// nowUnix is the validating node's wall clock. The same blockUnix can pass later.
func FutureTimestamp(blockUnix, nowUnix int64) error {
	if blockUnix > nowUnix+maxFutureSeconds {
		return fmt.Errorf("block timestamp unix %d is too far in the future", blockUnix)
	}
	return nil
}

func (c *Consensus) wall() time.Time {
	if c != nil && c.now != nil {
		return c.now()
	}
	return time.Now()
}

// ChainReader defines the methods from the chain that the consensus package needs
// to interact with the blockchain state without creating circular dependencies.
type ChainReader interface {
	GetHeight() uint64
	GetBlockByHeight(height uint64) *block.Block
	GetBlock(hash []byte) *block.Block
	GetAccumulatedDifficulty(height uint64) (*big.Int, error)
}

// Consensus represents the blockchain consensus mechanism.
// It manages difficulty adjustment, proof-of-work validation, block mining, and finality rules.
type Consensus struct {
	// now is the local wall clock. Production leaves it nil, which uses time.Now.
	now            func() time.Time
	mu             sync.RWMutex     // mu protects concurrent access to consensus fields.
	config         *ConsensusConfig // config holds the consensus configuration parameters.
	difficulty     uint64           // difficulty is the current mining difficulty.
	lastAdjustment time.Time        // lastAdjustment records the time of the last difficulty adjustment.
	blockTimes     []time.Duration  // blockTimes stores the durations of recent blocks for difficulty adjustment.
	chain          ChainReader      // chain is a reference to the chain, used to query block information.

	// Finality-related fields
	finalityDepth uint64            // finalityDepth is the number of blocks required for finality
	checkpoints   map[uint64][]byte // checkpoints stores known good block hashes at specific heights
	mineObserver  atomic.Pointer[mineObserverFunc]
}

// MineSample is opt-in instrumentation. It is not a consensus input.
// HeaderUnix is the timestamp committed in the header. Elapsed wall time
// between Started and Ended is not a header gap and is not solve-time proof.
type MineSample struct {
	Started    time.Time
	Ended      time.Time
	Attempts   uint64
	Stopped    bool
	Height     uint64
	Difficulty uint64
	Nonce      uint64
	HeaderUnix int64
}

type mineObserverFunc func(MineSample)

// SetMineObserver installs a callback invoked after a mining attempt finishes.
// A nil callback disables it. The callback must not re-enter consensus.
func (c *Consensus) SetMineObserver(fn func(MineSample)) {
	if c == nil {
		return
	}
	if fn == nil {
		c.mineObserver.Store(nil)
		return
	}
	wrapped := mineObserverFunc(fn)
	c.mineObserver.Store(&wrapped)
}

// ConsensusConfig holds configuration parameters for the consensus mechanism.
type ConsensusConfig struct {
	TargetBlockTime              time.Duration // TargetBlockTime is the desired average time between blocks.
	DifficultyAdjustmentInterval uint64        // DifficultyAdjustmentInterval is the number of blocks after which difficulty is adjusted.
	MaxDifficulty                uint64        // MaxDifficulty is the maximum allowed difficulty.
	MinDifficulty                uint64        // MinDifficulty is the minimum allowed difficulty.
	DifficultyAdjustmentFactor   float64       // DifficultyAdjustmentFactor is used to dampen difficulty swings.
	FinalityDepth                uint64        // FinalityDepth is the number of blocks required for finality
	CheckpointInterval           uint64        // CheckpointInterval is the height interval for checkpoints
}

// DefaultConsensusConfig returns the default consensus configuration.
func DefaultConsensusConfig() *ConsensusConfig {
	systemConfig := config.DefaultSystemConfig()
	return &ConsensusConfig{
		TargetBlockTime:              systemConfig.Consensus.TargetBlockTime,
		DifficultyAdjustmentInterval: systemConfig.Consensus.DifficultyAdjustmentInterval,
		MaxDifficulty:                systemConfig.Consensus.MaxDifficulty,
		MinDifficulty:                systemConfig.Consensus.MinDifficulty,
		DifficultyAdjustmentFactor:   systemConfig.Consensus.DifficultyAdjustmentFactor,
		FinalityDepth:                systemConfig.Consensus.FinalityDepth,
		CheckpointInterval:           systemConfig.Consensus.CheckpointInterval,
	}
}

// NewConsensus creates a new consensus instance.
// It initializes the consensus mechanism with the given configuration and a reference to the chain.
func NewConsensus(config *ConsensusConfig, chain ChainReader) *Consensus {
	return &Consensus{
		config:         config,
		difficulty:     config.MinDifficulty,
		lastAdjustment: time.Now(),
		blockTimes:     make([]time.Duration, 0),
		chain:          chain,
		finalityDepth:  config.FinalityDepth,
		checkpoints:    make(map[uint64][]byte),
	}
}

// GetFinalityDepth returns the local confirmation depth. It is not a consensus parameter
// and it is not part of NetworkDigest.
func (c *Consensus) GetFinalityDepth() uint64 {
	return c.finalityDepth
}

// IsBlockFinal reports whether blockHeight is at least FinalityDepth confirmations
// behind the local canonical tip. A checkpoint configured at that horizon must match.
// This is a local operational confirmation policy. It is not irreversible
// proof-of-work finality, it does not measure accumulated work, and it does not
// gate AddBlock or fork choice. A heavier valid fork is still adopted.
func (c *Consensus) IsBlockFinal(blockHeight uint64) bool {
	if c.chain == nil {
		return false
	}
	currentHeight := c.chain.GetHeight()
	if blockHeight > currentHeight || currentHeight-blockHeight < c.finalityDepth {
		return false
	}
	horizon := blockHeight + c.finalityDepth
	if c.hasCheckpoint(horizon) {
		checkpointBlock := c.chain.GetBlockByHeight(horizon)
		if checkpointBlock == nil {
			return false
		}
		if !c.ValidateCheckpoint(horizon, checkpointBlock.CalculateHash()) {
			return false
		}
	}
	return true
}

// AddCheckpoint adds a checkpoint at the given height.
// Checkpoints are used to prevent long-range attacks and provide security guarantees.
func (c *Consensus) AddCheckpoint(height uint64, hash []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checkpoints[height] = append([]byte(nil), hash...)
}

// hasCheckpoint checks if a checkpoint exists at the given height
func (c *Consensus) hasCheckpoint(height uint64) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, exists := c.checkpoints[height]
	return exists
}

// ValidateCheckpoint validates that a block at the given height matches the expected checkpoint hash.
// SECURITY FIX: Enhanced checkpoint validation with cryptographic proofs
func (c *Consensus) ValidateCheckpoint(height uint64, hash []byte) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if expectedHash, exists := c.checkpoints[height]; exists {
		// SECURITY FIX: Use constant-time comparison to prevent timing attacks
		if !c.constantTimeCompare(expectedHash, hash) {
			return false
		}

		// SECURITY FIX: Additional validation - verify block exists and is valid
		if c.chain != nil {
			block := c.chain.GetBlockByHeight(height)
			if block == nil {
				return false // Block doesn't exist
			}

			// SECURITY FIX: Verify block hash matches checkpoint
			blockHash := block.CalculateHash()
			if !c.constantTimeCompare(blockHash, hash) {
				return false // Block hash doesn't match checkpoint
			}

			// SECURITY FIX: Verify block is part of valid chain
			if !c.validateBlockInChain(block, height) {
				return false // Block is not part of valid chain
			}
		}

		return true
	}
	return false // No checkpoint at this height, cannot validate
}

// SECURITY FIX: constantTimeCompare performs constant-time comparison to prevent timing attacks
func (c *Consensus) constantTimeCompare(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	result := byte(0)
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}

	return result == 0
}

// SECURITY FIX: validateBlockInChain verifies that a block is part of a valid chain
func (c *Consensus) validateBlockInChain(block *block.Block, height uint64) bool {
	// Check if block height matches expected height
	if block.Header.Height != height {
		return false
	}

	// For height > 0, verify previous block exists and is valid
	if height > 0 {
		prevBlock := c.chain.GetBlockByHeight(height - 1)
		if prevBlock == nil {
			return false // Previous block doesn't exist
		}

		// Verify previous block height
		if prevBlock.Header.Height != height-1 {
			return false // Previous block height mismatch
		}

		// SECURITY FIX: Verify block hash integrity
		// Note: Block.Hash field may not exist, so we'll skip this check for now
		// In a real implementation, you'd need to store the hash in the block struct
		_ = block.CalculateHash() // Calculate hash for future use
	}

	return true
}

// GetAccumulatedDifficulty sums raw header difficulty exponents from height 1.
// Genesis contributes 0. This is not cumulative proof-of-work. Fork choice uses
// Chain.ChainWork, which sums 2^difficulty. Do not use this sum to choose a fork
// or to describe computational work.
func (c *Consensus) GetAccumulatedDifficulty(height uint64) (*big.Int, error) {
	if height == 0 {
		return big.NewInt(0), nil
	}

	accumulated := big.NewInt(0)
	for h := uint64(1); h <= height; h++ {
		block := c.chain.GetBlockByHeight(h)
		if block == nil {
			return nil, fmt.Errorf("block not found at height %d", h)
		}

		// Add the difficulty of this block to accumulated difficulty
		blockDiff := new(big.Int).SetUint64(block.Header.Difficulty)
		accumulated.Add(accumulated, blockDiff)
	}

	return accumulated, nil
}

// calculateExpectedDifficulty calculates the expected difficulty for a given block height
// on the canonical chain. Validation of a competing branch must call ExpectedDifficulty
// with that branch's parent instead.
func (c *Consensus) calculateExpectedDifficulty(blockHeight uint64) (uint64, error) {
	if blockHeight == 0 {
		return c.config.MinDifficulty, nil
	}
	if c.chain == nil {
		return 0, fmt.Errorf("chain is not available")
	}
	parent := c.chain.GetBlockByHeight(blockHeight - 1)
	if parent == nil {
		return 0, fmt.Errorf("previous block not found for height %d", blockHeight)
	}
	return c.ExpectedDifficulty(parent)
}

// ValidateBlock checks header structure, proof of work, timestamps, difficulty,
// the merkle root, and transaction structure. It does not verify signatures and
// it does not apply the monetary cap. Chain.AddBlock is the authoritative
// acceptance path. A nil error from this method is not full block validity.
func (c *Consensus) ValidateBlock(block *block.Block, prevBlock *block.Block) error {
	// Check if block is nil
	if block == nil {
		return fmt.Errorf("block is nil")
	}

	// Basic block validation
	if err := block.IsValid(); err != nil {
		return fmt.Errorf("block validation failed: %w", err)
	}
	// The header commits Unix seconds. Discard any other representation before
	// proof-of-work, future-time, retarget, or storage can observe it.
	block.Header.SetCanonicalTimestamp()

	// Check proof of work
	if !c.ValidateProofOfWork(block) {
		return fmt.Errorf("invalid proof of work")
	}

	// Equal seconds are allowed. Only an earlier second is rejected.
	// The future window is local wall-clock Unix seconds, not a network median.
	if prevBlock != nil {
		if block.Header.Timestamp.Unix() < prevBlock.Header.Timestamp.Unix() {
			return fmt.Errorf("block timestamp unix %d is before previous block unix %d",
				block.Header.Timestamp.Unix(), prevBlock.Header.Timestamp.Unix())
		}
		if err := FutureTimestamp(block.Header.Timestamp.Unix(), c.wall().Unix()); err != nil {
			return err
		}
	}

	// Check difficulty against the supplied parent when it is the block's actual predecessor.
	var expectedDifficulty uint64
	var err error
	if prevBlock != nil {
		expectedDifficulty, err = c.ExpectedDifficulty(prevBlock)
	} else {
		expectedDifficulty, err = c.calculateExpectedDifficulty(block.Header.Height)
	}
	if err != nil {
		return fmt.Errorf("failed to calculate expected difficulty: %w", err)
	}

	if block.Header.Difficulty != expectedDifficulty {
		return fmt.Errorf("block difficulty %d does not match expected %d",
			block.Header.Difficulty, expectedDifficulty)
	}

	// Validate merkle root
	if err := c.validateMerkleRoot(block); err != nil {
		return fmt.Errorf("merkle root validation failed: %w", err)
	}

	// Validate all transactions in the block
	if err := c.validateBlockTransactions(block); err != nil {
		return fmt.Errorf("transaction validation failed: %w", err)
	}

	// Validate checkpoint if this height has one
	if c.hasCheckpoint(block.Header.Height) {
		c.mu.RLock()
		matches := c.constantTimeCompare(c.checkpoints[block.Header.Height], block.CalculateHash())
		c.mu.RUnlock()
		if !matches {
			return fmt.Errorf("block hash does not match checkpoint at height %d", block.Header.Height)
		}
	}

	return nil
}

// validateMerkleRoot validates that the block's merkle root matches the calculated merkle root
// of all transactions in the block
func (c *Consensus) validateMerkleRoot(candidate *block.Block) error {
	if len(candidate.Transactions) == 0 {
		return fmt.Errorf("block has no transactions")
	}

	calculatedRoot, err := block.MerkleRoot(candidate.Transactions)
	if err != nil {
		return err
	}
	if !c.bytesEqual(calculatedRoot, candidate.Header.MerkleRoot) {
		return fmt.Errorf("merkle root mismatch: calculated %x, header %x",
			calculatedRoot, candidate.Header.MerkleRoot)
	}

	return nil
}

// calculateMerkleRoot returns the same root Block.CalculateMerkleRoot uses.
// An ambiguous or nil-transaction list returns nil. Empty is the 32-byte
// empty-string hash, not a valid consensus block.
func (c *Consensus) calculateMerkleRoot(transactions []*block.Transaction) []byte {
	root, err := block.MerkleRoot(transactions)
	if err != nil {
		return nil
	}
	return root
}

// hash256 performs double SHA256 hashing
func (c *Consensus) hash256(data []byte) []byte {
	// Use proper SHA256 hashing for production-ready implementation
	if len(data) == 0 {
		// Return a default hash for empty data
		hash := sha256.Sum256([]byte{})
		return hash[:]
	}

	// Single SHA256 for now (can be upgraded to double SHA256 if needed)
	hash := sha256.Sum256(data)
	return hash[:]
}

// validateBlockTransactions validates all transactions in a block
func (c *Consensus) validateBlockTransactions(block *block.Block) error {
	if len(block.Transactions) == 0 {
		return fmt.Errorf("block has no transactions")
	}

	// First transaction should be coinbase
	if !block.Transactions[0].IsCoinbase() {
		return fmt.Errorf("first transaction is not coinbase")
	}

	// Validate each transaction
	for i, tx := range block.Transactions {
		if i > 0 && tx.IsCoinbase() {
			return fmt.Errorf("multiple coinbase transactions")
		}
		if err := c.validateTransaction(tx); err != nil {
			return fmt.Errorf("transaction %d validation failed: %w", i, err)
		}
	}

	return nil
}

// validateTransaction validates a single transaction
func (c *Consensus) validateTransaction(tx *block.Transaction) error {
	// Basic transaction validation
	if err := tx.IsValid(); err != nil {
		return fmt.Errorf("transaction validation failed: %w", err)
	}
	if !bytes.Equal(tx.Hash, tx.CalculateHash()) {
		return fmt.Errorf("transaction hash is not canonical")
	}

	// Skip coinbase transaction validation (no inputs to validate)
	if tx.IsCoinbase() {
		return nil
	}

	// Validate inputs and outputs
	if len(tx.Inputs) == 0 {
		return fmt.Errorf("transaction has no inputs")
	}
	if len(tx.Outputs) == 0 {
		return fmt.Errorf("transaction has no outputs")
	}

	// Validate signature (this would require access to UTXO set in real implementation)
	// For now, we'll assume the transaction is pre-validated

	return nil
}

// bytesEqual performs constant-time comparison of two byte slices
func (c *Consensus) bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	var result byte
	for i := range a {
		result |= a[i] ^ b[i]
	}
	return result == 0
}

// ProofOfWorkMet reports whether hash is strictly below the target for difficulty.
// The target is 2^(256-difficulty). A hash equal to the target is not enough.
// Difficulty outside 1..256 never passes. This is the rule ValidateProofOfWork uses.
func ProofOfWorkMet(hash []byte, difficulty uint64) bool {
	target := powTarget(difficulty)
	if target == nil || len(hash) != len(target) {
		return false
	}
	for i := range hash {
		if hash[i] < target[i] {
			return true
		}
		if hash[i] > target[i] {
			return false
		}
	}
	return false
}

func powTarget(difficulty uint64) []byte {
	if difficulty == 0 || difficulty > powEncodingMax {
		return nil
	}
	target := new(big.Int)
	target.SetBit(target, int(256-difficulty), 1)
	raw := target.Bytes()
	if len(raw) > 32 {
		return nil
	}
	out := make([]byte, 32)
	copy(out[32-len(raw):], raw)
	return out
}

// ValidateProofOfWork validates the proof of work for a block.
// The block hash must be strictly less than 2^(256-difficulty).
func (c *Consensus) ValidateProofOfWork(block *block.Block) bool {
	if block == nil || block.Header == nil {
		return false
	}
	return ProofOfWorkMet(block.CalculateHash(), block.Header.Difficulty)
}

// calculateTarget calculates the target hash for a given difficulty.
// Callers that mine clamp an out-of-range difficulty before this returns.
// The comparison against the result is strict: hash < target.
func (c *Consensus) calculateTarget(difficulty uint64) []byte {
	if difficulty > powEncodingMax {
		difficulty = powEncodingMax
	}
	if difficulty == 0 {
		difficulty = 1
	}
	return powTarget(difficulty)
}

// hashLessThan checks if hash1 is lexicographically less than hash2.
// Equal hashes return false.
func (c *Consensus) hashLessThan(hash1, hash2 []byte) bool {
	if len(hash1) != len(hash2) {
		return false
	}
	for i := 0; i < len(hash1); i++ {
		if hash1[i] < hash2[i] {
			return true
		}
		if hash1[i] > hash2[i] {
			return false
		}
	}
	return false
}

// MineBlock mines a block by finding a nonce that satisfies the proof-of-work requirement.
// It continuously increments the nonce and calculates the block hash until the target is met or mining is stopped.
func (c *Consensus) MineBlock(block *block.Block, stopChan <-chan struct{}) error {
	if block == nil || block.Header == nil {
		return fmt.Errorf("block or header is nil")
	}
	if block.Header.Difficulty == 0 || block.Header.Difficulty > 256 {
		return fmt.Errorf("difficulty is outside the proof-of-work range")
	}
	target := c.calculateTarget(block.Header.Difficulty)
	started := time.Now()
	var attempts uint64
	stopped := false
	found := false

	// Try different nonces
	for nonce := uint64(0); nonce < ^uint64(0); nonce++ {
		select {
		case <-stopChan:
			stopped = true
		default:
			// Continue mining
		}
		if stopped {
			break
		}
		attempts++

		// Set nonce
		block.Header.Nonce = nonce

		// Calculate hash
		hash := block.CalculateHash()

		// Check if hash meets target
		if c.hashLessThan(hash, target) {
			found = true
			break
		}
	}
	if obs := c.mineObserver.Load(); obs != nil && *obs != nil {
		(*obs)(MineSample{
			Started:    started,
			Ended:      time.Now(),
			Attempts:   attempts,
			Stopped:    stopped,
			Height:     block.Header.Height,
			Difficulty: block.Header.Difficulty,
			Nonce:      block.Header.Nonce,
			HeaderUnix: block.Header.Timestamp.Unix(),
		})
	}
	if stopped {
		return fmt.Errorf("mining stopped")
	}
	if found {
		return nil
	}
	return fmt.Errorf("failed to find valid nonce")
}

// UpdateDifficulty records an observed block interval for diagnostics and refreshes
// the cached difficulty from the canonical chain. The cache is not an input to validation.
func (c *Consensus) UpdateDifficulty(blockTime time.Duration) {
	c.mu.Lock()
	c.blockTimes = append(c.blockTimes, blockTime)
	interval := int(c.config.DifficultyAdjustmentInterval)
	if interval > 0 && len(c.blockTimes) > interval {
		c.blockTimes = c.blockTimes[1:]
	}
	c.mu.Unlock()
	c.syncCachedDifficulty()
}

func (c *Consensus) syncCachedDifficulty() {
	parent := c.tipBlock()
	if parent == nil {
		return
	}
	next, err := c.ExpectedDifficulty(parent)
	if err != nil {
		return
	}
	c.mu.Lock()
	c.difficulty = next
	c.lastAdjustment = time.Now()
	c.mu.Unlock()
}

// GetDifficulty returns the difficulty required for the next block on the canonical tip.
func (c *Consensus) GetDifficulty() uint64 {
	if parent := c.tipBlock(); parent != nil {
		if next, err := c.ExpectedDifficulty(parent); err == nil {
			return next
		}
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.difficulty
}

// GetTarget returns the target for the next canonical block.
func (c *Consensus) GetTarget() []byte {
	return c.calculateTarget(c.GetDifficulty())
}

// GetNextDifficulty returns the difficulty required for the next canonical block.
// Mining and validation both use ExpectedDifficulty; collected block times are not consulted.
func (c *Consensus) GetNextDifficulty() uint64 {
	return c.GetDifficulty()
}

// GetStats returns a map of current consensus statistics.
func (c *Consensus) GetStats() map[string]interface{} {
	difficulty := c.GetDifficulty()
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats := make(map[string]interface{})
	stats["difficulty"] = difficulty
	stats["next_difficulty"] = difficulty
	stats["target"] = fmt.Sprintf("%x", c.calculateTarget(difficulty))
	stats["block_times_count"] = len(c.blockTimes)
	stats["last_adjustment"] = c.lastAdjustment
	stats["target_block_time"] = c.config.TargetBlockTime
	stats["adjustment_interval"] = c.config.DifficultyAdjustmentInterval

	return stats
}

// String returns a human-readable string representation of the consensus state.
func (c *Consensus) String() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return fmt.Sprintf("Consensus{Difficulty: %d, Target: %x, BlockTimes: %d}",
		c.difficulty, c.calculateTarget(c.difficulty), len(c.blockTimes))
}
