package chain

import (
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/config"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/logger"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"github.com/palaseus/adrenochain/pkg/utxo"
)

// Chain represents the blockchain, managing blocks, chain state, and interactions with storage, UTXO set, and consensus.
type Chain struct {
	mutationMu     sync.Mutex
	publicationErr error                    // guarded by mutationMu
	mu             sync.RWMutex             // mu protects concurrent access to chain fields.
	blocks         map[string]*block.Block  // blocks is an in-memory cache of hash -> block.
	blockByHeight  map[uint64]*block.Block  // blockByHeight is an in-memory cache of height -> block.
	bestBlock      *block.Block             // bestBlock is the current tip of the longest chain.
	genesisBlock   *block.Block             // genesisBlock is the first block in the chain.
	tipHash        []byte                   // tipHash is the hash of the current best block.
	height         uint64                   // height is the current height of the chain (number of blocks).
	config         *ChainConfig             // config holds the chain's configuration parameters.
	storage        storage.StorageInterface // storage provides persistent storage for blocks and chain state.
	UTXOSet        *utxo.UTXOSet            // UTXOSet manages the unspent transaction outputs.
	consensus      *consensus.Consensus     // consensus handles the blockchain's consensus rules.
	logger         *logger.Logger           // logger provides structured logging.

	// Fork choice and finality fields.
	// accumulatedDifficulty is the legacy sum of header difficulty values, kept for the
	// existing height API. Fork choice uses chainWork, the sum of 2^difficulty.
	accumulatedDifficulty map[uint64]*big.Int
	chainWork             map[string]*big.Int
	policy                consensus.MonetaryPolicy
	networkID             []byte
	orphans               map[string][]*block.Block
	orphanCount           int
	reorgDepth            uint64 // local memory-pruning hint, not a consensus rejection limit
	observer              CanonicalObserver
	commitObserverMu      sync.Mutex
	pendingNotice         *CanonicalChange
	commitProbeStage      string
	commitProbe           func() error
	// v2CoinbaseProgram is set only for the native-v2 policy. V1 coinbase
	// scripts stay COINBASE_%d.
	v2CoinbaseProgram []byte
}

// ChainConfig holds configuration parameters for the blockchain.
// MonetaryPolicy is the consensus issuance schedule. An empty name selects
// DevNetMonetaryPolicy. GenesisBlockReward must be 0 or equal to that policy's
// genesis allocation. It is not a second subsidy.
type ChainConfig struct {
	GenesisBlockReward uint64 // Must match MonetaryPolicy.GenesisAllocation when set.
	MaxBlockSize       uint64 // MaxBlockSize is the maximum allowed size for a block in bytes.
	MaxReorgDepth      uint64 // MaxReorgDepth is the maximum depth for chain reorganizations
	MonetaryPolicy     consensus.MonetaryPolicy
	// V2CoinbaseProgram is the 20-byte classical lock paid by coinbase on the
	// native-v2 profile. The V1 profile ignores it. An empty program pays
	// the all-zero lock, which has no known key.
	V2CoinbaseProgram []byte
}

// DefaultChainConfig returns the default configuration for the blockchain.
func DefaultChainConfig() *ChainConfig {
	systemConfig := config.DefaultSystemConfig()
	return &ChainConfig{
		GenesisBlockReward: systemConfig.Blockchain.GenesisBlockReward,
		MaxBlockSize:       systemConfig.Blockchain.MaxBlockSize,
		MaxReorgDepth:      systemConfig.Blockchain.MaxReorgDepth,
	}
}

// NewChain creates a new blockchain instance.
// It initializes the chain from storage or creates a new genesis block if no chain state is found.
func NewChain(config *ChainConfig, consensusConfig *consensus.ConsensusConfig, s storage.StorageInterface) (*Chain, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}
	if consensusConfig == nil {
		return nil, fmt.Errorf("consensusConfig cannot be nil")
	}
	if s == nil {
		return nil, fmt.Errorf("storage cannot be nil")
	}
	policy, err := resolveMonetaryPolicy(config)
	if err != nil {
		return nil, err
	}

	// Initialize logger
	chainLogger := logger.NewLogger(&logger.Config{
		Prefix: "chain",
		Level:  logger.INFO,
	})

	chain := &Chain{
		blocks:                make(map[string]*block.Block, 1000), // Pre-allocate with capacity
		blockByHeight:         make(map[uint64]*block.Block, 1000), // Pre-allocate with capacity
		config:                config,
		storage:               s,
		UTXOSet:               utxo.NewUTXOSet(),               // Initialize UTXOSet
		accumulatedDifficulty: make(map[uint64]*big.Int, 1000), // Pre-allocate with capacity
		chainWork:             make(map[string]*big.Int, 1000),
		orphans:               make(map[string][]*block.Block),
		reorgDepth:            config.MaxReorgDepth,
		logger:                chainLogger,
		policy:                policy,
		networkID:             nil,
	}
	networkID, err := consensus.NetworkDigest(policy, consensusConfig)
	if err != nil {
		return nil, err
	}
	chain.networkID = networkID
	if err := chain.UTXOSet.BindNetwork(networkID); err != nil {
		return nil, err
	}
	if policy.Name == nativev2.PolicyName {
		prog := config.V2CoinbaseProgram
		if len(prog) == 0 {
			prog = make([]byte, txv2.LegacyScriptLen)
		}
		if len(prog) != txv2.LegacyScriptLen {
			return nil, fmt.Errorf("native v2 coinbase program must be %d bytes", txv2.LegacyScriptLen)
		}
		chain.v2CoinbaseProgram = append([]byte(nil), prog...)
		chain.UTXOSet.EnableNativeV2()
	}
	// Direct ProcessBlock on the live set still has to pass issuance. The guard
	// sees canonical state, so it does not validate a side-branch parent. AddBlock
	// does that itself through applyBlock on the parent state.
	chain.UTXOSet.SetBlockGuard(func(b *block.Block) error {
		return chain.checkEconomy(chain.UTXOSet, b)
	})
	chain.UTXOSet.Seal()

	chain.consensus = consensus.NewConsensus(consensusConfig, chain)
	chain.takePendingProbe()

	// Load chain state from storage
	chainState, err := chain.storage.GetChainState()
	if err != nil {
		return nil, fmt.Errorf("failed to load chain state: %w", err)
	}

	if chainState == nil {
		return nil, fmt.Errorf("storage returned nil chain state")
	}
	if len(chainState.BestBlockHash) == 0 {
		if chainState.Height != 0 {
			return nil, fmt.Errorf("chain state has height without a tip")
		}
		// A missing tip with block files already on disk is an incomplete or
		// incompatible directory. Creating a new genesis would write over that
		// history's interpretation. Leave the files untouched.
		existing, err := existingBlockFiles(chain.storage)
		if err != nil {
			return nil, err
		}
		if existing > 0 {
			return nil, fmt.Errorf("data directory already contains %d block files but no chain tip; refusing to create a new genesis", existing)
		}
		chain.createGenesisBlock()
		if err := chain.storage.StoreBlock(chain.genesisBlock); err != nil {
			return nil, fmt.Errorf("failed to store genesis block: %w", err)
		}
		if err := chain.storage.StoreChainState(&storage.ChainState{BestBlockHash: chain.tipHash, Height: 0}); err != nil {
			return nil, fmt.Errorf("failed to store chain state: %w", err)
		}
	} else {
		// Follow parent hashes from the persisted tip. Never reset persisted funds on a read error.
		hash := chainState.BestBlockHash
		for height := chainState.Height; ; height-- {
			current, err := chain.storage.GetBlock(hash)
			if err != nil {
				return nil, fmt.Errorf("failed to restore block at height %d: %w", height, err)
			}
			if current == nil || current.Header == nil {
				return nil, fmt.Errorf("invalid stored block at height %d", height)
			}
			current.Header.SetCanonicalTimestamp()
			if current.Header.Height != height || !constantTimeEqual(current.CalculateHash(), hash) {
				return nil, fmt.Errorf("invalid stored block at height %d", height)
			}
			chain.blocks[string(hash)] = current
			chain.blockByHeight[height] = current
			if height == chainState.Height {
				chain.bestBlock = current
			}
			if height == 0 {
				chain.genesisBlock = current
				if !constantTimeEqual(current.Header.PrevBlockHash, chain.networkID) {
					return nil, fmt.Errorf("stored genesis does not commit network %s; chain data was not modified", chain.policy.Name)
				}
				break
			}
			hash = current.Header.PrevBlockHash
		}
		chain.height = chainState.Height
		chain.tipHash = append([]byte(nil), chainState.BestBlockHash...)
	}
	// History is loaded. UTXO, work, and side-branch indexing have not started.
	if err := chain.hitCommitProbe(CommitStartupHistory); err != nil {
		return nil, err
	}
	// Rebuild balances and work from the complete canonical history, including genesis.
	chain.accumulatedDifficulty[0] = big.NewInt(0)
	work := big.NewInt(0)
	for height := uint64(0); ; height++ {
		current := chain.blockByHeight[height]
		if err := chain.recheckStoredBlock(height, current); err != nil {
			return nil, err
		}
		if err := chain.applyBlock(chain.UTXOSet, current); err != nil {
			return nil, fmt.Errorf("failed to restore UTXOs at height %d: %w", height, err)
		}
		chain.updateAccumulatedDifficulty(current)
		work = new(big.Int).Add(work, consensus.BlockWork(current.Header.Difficulty))
		chain.chainWork[string(current.CalculateHash())] = new(big.Int).Set(work)
		if height == chain.height {
			break
		}
	}
	if err := chain.hitCommitProbe(CommitStartup); err != nil {
		return nil, err
	}
	// Side branches stay candidates. Chain state, not cumulative work, selects the tip.
	if err := chain.indexSideBranches(); err != nil {
		return nil, err
	}
	if err := chain.validateChainState(); err != nil {
		return nil, err
	}

	return chain, nil
}

// existingBlockFiles reports how many hash-named block files a file store already
// holds. Backends without that inventory report zero. The caller must not treat
// zero as proof that a non-file backend is empty.
func existingBlockFiles(s storage.StorageInterface) (int, error) {
	type inventory interface {
		CountBlockRecords() (int, error)
	}
	listed, ok := s.(inventory)
	if !ok {
		return 0, nil
	}
	return listed.CountBlockRecords()
}

// NetworkID returns a copy of the consensus identity committed in the genesis previous hash.
func (c *Chain) NetworkID() []byte {
	if c == nil {
		return nil
	}
	return append([]byte(nil), c.networkID...)
}

// NativeV2 reports whether this chain uses the experimental native-v2 profile.
func (c *Chain) NativeV2() bool {
	return c != nil && c.UTXOSet != nil && c.UTXOSet.NativeV2()
}

// V2CoinbaseProgram returns the 20-byte classical program paid by native-v2 coinbase.
// The V1 profile returns nil. The bytes are a copy.
func (c *Chain) V2CoinbaseProgram() []byte {
	if c == nil || len(c.v2CoinbaseProgram) == 0 {
		return nil
	}
	return append([]byte(nil), c.v2CoinbaseProgram...)
}

func (c *Chain) newUTXOSet() *utxo.UTXOSet {
	state := utxo.NewUTXOSet()
	_ = state.BindNetwork(c.networkID)
	if c.policy.Name == nativev2.PolicyName {
		state.EnableNativeV2()
	}
	return state
}

// expectedGenesisBlock is the only block that may skip proof of work.
// Its previous hash is this chain's network digest. Nonce 0 is stored as
// constructed. Callers compare CalculateHash with a stored header before
// applying the exemption. A header that merely says height 0 is not enough.
func (c *Chain) expectedGenesisBlock() *block.Block {
	genesis := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: append([]byte(nil), c.networkID...),
			MerkleRoot:    make([]byte, 32),
			Timestamp:     time.Unix(1231006505, 0),
			Difficulty:    1,
			Nonce:         0,
			Height:        0,
		},
		Transactions: make([]*block.Transaction, 0),
	}
	genesis.AddTransaction(c.createCoinbaseTransaction(0, c.policy.GenesisAllocation))
	genesis.Header.MerkleRoot = genesis.CalculateMerkleRoot()
	return genesis
}

// createGenesisBlock creates the genesis block
// createGenesisBlock creates the very first block in the blockchain.
// It initializes the genesis block with predefined values and a coinbase transaction.
func (c *Chain) createGenesisBlock() {
	genesis := c.expectedGenesisBlock()
	hash := genesis.CalculateHash()

	// Store genesis block
	c.blocks[string(hash)] = genesis
	c.blockByHeight[0] = genesis
	c.genesisBlock = genesis
	c.bestBlock = genesis
	c.tipHash = hash
	c.height = 0
	if c.chainWork == nil {
		c.chainWork = make(map[string]*big.Int)
	}
	c.chainWork[string(hash)] = consensus.BlockWork(genesis.Header.Difficulty)
}

// createCoinbaseTransaction creates a coinbase transaction
// createCoinbaseTransaction creates a special transaction that rewards the miner for creating a new block.
// Coinbase transactions have no inputs and are the first transaction in a block.
func (c *Chain) createCoinbaseTransaction(height uint64, reward uint64) *block.Transaction {
	script := []byte(fmt.Sprintf("COINBASE_%d", height))
	if len(c.v2CoinbaseProgram) == txv2.LegacyScriptLen {
		locked, err := nativev2.LockScript(txv2.OutLegacy, c.v2CoinbaseProgram)
		if err == nil {
			script = locked
		}
	}
	// Create a simple coinbase transaction
	output := &block.TxOutput{
		Value:        reward,
		ScriptPubKey: script,
	}

	tx := &block.Transaction{
		Version:  1,
		Inputs:   make([]*block.TxInput, 0), // Coinbase has no inputs
		Outputs:  []*block.TxOutput{output},
		LockTime: height,
		Fee:      0,
	}

	tx.Hash = tx.CalculateHash()

	return tx
}

// calculateTransactionHash calculates the hash of a transaction
// calculateTransactionHash calculates the SHA256 hash of a transaction.
// This hash serves as the transaction's unique identifier.
func (c *Chain) calculateTransactionHash(tx *block.Transaction) []byte {
	if tx == nil {
		return nil
	}
	return tx.CalculateHash()
}

// validateBlock is a test helper. AddBlock, restart replay, and reorganization
// do not call it. It checks signatures against the canonical UTXO set, so a
// valid side branch can fail here and an invalid one can pass. Authoritative
// acceptance is applyBlock, which checks the parent state.
func (c *Chain) validateBlock(block *block.Block) error {
	if block == nil {
		return fmt.Errorf("block cannot be nil")
	}
	if block.Header == nil {
		return fmt.Errorf("block header cannot be nil")
	}

	// Basic block validation
	if err := block.IsValid(); err != nil {
		return fmt.Errorf("block validation failed: %w", err)
	}

	// Check block size
	blockSize := c.GetBlockSize(block)
	if blockSize > c.config.MaxBlockSize {
		return fmt.Errorf("block size %d exceeds maximum %d",
			blockSize, c.config.MaxBlockSize)
	}

	// Check if previous block exists (except for genesis)
	if block.Header.Height > 0 {
		prevBlock, err := c.storage.GetBlock(block.Header.PrevBlockHash)
		if err != nil || prevBlock == nil {
			return fmt.Errorf("previous block not found")
		}

		// Check height continuity
		if prevBlock.Header.Height+1 != block.Header.Height {
			return fmt.Errorf("height discontinuity: expected %d, got %d",
				prevBlock.Header.Height+1, block.Header.Height)
		}

		// Same clock as Consensus.ValidateBlock: the header commits Unix seconds.
		block.Header.SetCanonicalTimestamp()
		if block.Header.Timestamp.Unix() < prevBlock.Header.Timestamp.Unix() {
			return fmt.Errorf("block timestamp unix %d is before previous block unix %d",
				block.Header.Timestamp.Unix(), prevBlock.Header.Timestamp.Unix())
		}
		if err := consensus.FutureTimestamp(block.Header.Timestamp.Unix(), time.Now().Unix()); err != nil {
			return err
		}
	}

	// Validate proof of work
	if !c.consensus.ValidateProofOfWork(block) {
		return fmt.Errorf("invalid proof of work")
	}

	if err := c.UTXOSet.ValidateBlockTransactions(block); err != nil {
		return fmt.Errorf("transaction validation failed: %w", err)
	}

	return nil
}

// MaxBlockBytes returns the configured native block size cap.
func (c *Chain) MaxBlockBytes() uint64 { return c.config.MaxBlockSize }

// GetBlockSize calculates the approximate size of a block
// GetBlockSize calculates the approximate size of a block in bytes.
func (c *Chain) GetBlockSize(b *block.Block) uint64 {
	if b == nil || b.Header == nil {
		return 0
	}
	// Header fields, header length, and transaction count.
	size := uint64(44 + len(b.Header.PrevBlockHash) + len(b.Header.MerkleRoot))
	for _, tx := range b.Transactions {
		size += 4 + c.getTransactionSize(tx)
	}
	return size
}

// getTransactionSize matches the length-prefixed binary transaction encoding.
func (c *Chain) getTransactionSize(tx *block.Transaction) uint64 {
	if tx == nil {
		return 0
	}
	size := uint64(28 + len(tx.Hash))
	for _, input := range tx.Inputs {
		if input != nil {
			size += uint64(16 + len(input.PrevTxHash) + len(input.ScriptSig))
		}
	}
	for _, output := range tx.Outputs {
		if output != nil {
			size += uint64(16 + len(output.ScriptPubKey))
		}
	}
	return size
}

// isBetterChain reports whether block's branch has strictly more chain work than the canonical tip.
// Equal work does not displace the canonical chain. MaxReorgDepth is not consulted.
func (c *Chain) isBetterChain(b *block.Block) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if b == nil || b.Header == nil || c.bestBlock == nil {
		return false
	}
	blockWork := consensus.BlockWork(b.Header.Difficulty)
	if blockWork.Sign() == 0 {
		return false
	}
	if constantTimeEqual(b.Header.PrevBlockHash, c.bestBlock.CalculateHash()) {
		return true
	}
	parent := c.blocks[string(b.Header.PrevBlockHash)]
	parentWork := c.chainWork[string(b.Header.PrevBlockHash)]
	tipWork := c.chainWork[string(c.tipHash)]
	if parent == nil || parentWork == nil || tipWork == nil {
		return false
	}
	total := new(big.Int).Add(parentWork, blockWork)
	return total.Cmp(tipWork) > 0
}

// indexedBlock returns a block that has been accepted into the block tree.
// A persisted record with no cumulative-work entry has not been validated.
func (c *Chain) indexedBlock(hash []byte) *block.Block {
	if c == nil || len(hash) == 0 {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	candidate := c.blocks[string(hash)]
	if candidate == nil || c.chainWork[string(hash)] == nil {
		return nil
	}
	return candidate
}

// GetBlock returns a block by its hash.
// It checks the validated in-memory tree, then loads a raw record from storage.
// A storage hit is not inserted into the block tree and is not a consensus parent.
func (c *Chain) GetBlock(hash []byte) *block.Block {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getBlockLocked(hash)
}

func (c *Chain) getBlockLocked(hash []byte) *block.Block {
	if hash == nil {
		return nil
	}

	if block, exists := c.blocks[string(hash)]; exists {
		return block
	}

	block, err := c.storage.GetBlock(hash)
	if err != nil {
		return nil
	}
	return block
}

// GetBlockByHeight returns a block by its height.
// It first checks the in-memory cache, then iterates through blocks (less efficient) if not found.
func (c *Chain) GetBlockByHeight(height uint64) *block.Block {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getBlockByHeightLocked(height)
}

func (c *Chain) getBlockByHeightLocked(height uint64) *block.Block {
	// Try to get from in-memory cache first
	if block, exists := c.blockByHeight[height]; exists {
		return block
	}

	if height > c.height {
		return nil
	}
	current := c.bestBlock
	for current != nil && current.Header.Height > height {
		current = c.getBlockLocked(current.Header.PrevBlockHash)
	}
	if current != nil && current.Header.Height == height {
		c.blockByHeight[height] = current
		return current
	}

	return nil
}

// GetBestBlock returns the current best block (tip) of the chain.
func (c *Chain) GetBestBlock() *block.Block {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.bestBlock
}

// TipDifficulty returns the accepted difficulty of the canonical tip header.
func (c *Chain) TipDifficulty() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.bestBlock == nil || c.bestBlock.Header == nil {
		return 0
	}
	return c.bestBlock.Header.Difficulty
}

// GetHeight returns the current height of the chain.
func (c *Chain) GetHeight() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.height
}

// GetTipHash returns the hash of the current best block (tip) of the chain.
func (c *Chain) GetTipHash() []byte {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return append([]byte(nil), c.tipHash...)
}

// GetGenesisBlock returns the genesis block of the chain.
func (c *Chain) GetGenesisBlock() *block.Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.genesisBlock
}

// CalculateNextDifficulty calculates the difficulty for the next block to be mined.
// This is delegated to the consensus module.
func (c *Chain) CalculateNextDifficulty() uint64 {
	return c.consensus.GetDifficulty()
}

// GetConsensus returns the consensus instance for testing purposes.
func (c *Chain) GetConsensus() *consensus.Consensus {
	return c.consensus
}

// GetAccumulatedDifficulty returns the legacy sum of header difficulty exponents
// from height 1 through height. Genesis contributes 0. This is not expected
// computational work and must not be used for fork choice. Fork choice reads
// ChainWork, which is the sum of 2^difficulty. IsBlockFinal still consults this
// legacy sum; that check is not the canonical chain selector.
func (c *Chain) GetAccumulatedDifficulty(height uint64) (*big.Int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if diff, exists := c.accumulatedDifficulty[height]; exists {
		return new(big.Int).Set(diff), nil
	}

	// Calculate if not cached
	return c.calculateAccumulatedDifficulty(height)
}

// calculateAccumulatedDifficulty calculates the accumulated difficulty up to the given height.
func (c *Chain) calculateAccumulatedDifficulty(height uint64) (*big.Int, error) {
	accumulated := big.NewInt(0)

	for h := uint64(1); h <= height; h++ {
		block := c.getBlockByHeightLocked(h)
		if block == nil {
			return nil, fmt.Errorf("block not found at height %d", h)
		}

		blockDiff := new(big.Int).SetUint64(block.Header.Difficulty)
		accumulated.Add(accumulated, blockDiff)
	}

	return accumulated, nil
}

// rebuildAccumulatedDifficulty rebuilds the accumulated difficulty cache from storage.
func (c *Chain) rebuildAccumulatedDifficulty() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Clear existing cache
	c.accumulatedDifficulty = make(map[uint64]*big.Int)

	// Initialize genesis
	c.accumulatedDifficulty[0] = big.NewInt(0)

	// Only rebuild for heights that actually have blocks
	if c.height > 0 {
		for h := uint64(1); h <= c.height; h++ {
			// Check if we actually have a block at this height before calculating difficulty
			block := c.getBlockByHeightLocked(h)
			if block == nil {
				// Skip this height if no block exists
				// This can happen if the chain state is inconsistent
				continue
			}

			// Calculate accumulated difficulty up to this height
			accumulated := big.NewInt(0)
			for height := uint64(1); height <= h; height++ {
				blockAtHeight := c.getBlockByHeightLocked(height)
				if blockAtHeight == nil {
					// Skip this height if no block exists
					continue
				}
				blockDiff := big.NewInt(int64(blockAtHeight.Header.Difficulty))
				accumulated.Add(accumulated, blockDiff)
			}
			c.accumulatedDifficulty[h] = accumulated
		}
	}

	return nil
}

// loadBlocksFromStorage loads all blocks from storage into memory
func (c *Chain) loadBlocksFromStorage() error {
	// Load genesis block first (height 0)
	if c.genesisBlock != nil {
		c.blocks[string(c.genesisBlock.CalculateHash())] = c.genesisBlock
		c.blockByHeight[0] = c.genesisBlock
	}

	// For now, we'll just ensure the chain state is correct
	// The actual block loading can be done lazily when needed
	// This prevents the "block not found" errors during initialization

	// If we have a best block, make sure it's in our caches
	if c.bestBlock != nil {
		bestHash := c.bestBlock.CalculateHash()
		c.blocks[string(bestHash)] = c.bestBlock
		c.blockByHeight[c.bestBlock.Header.Height] = c.bestBlock
	}

	return nil
}

// updateAccumulatedDifficulty updates the accumulated difficulty cache when a new block is added.
// This method assumes the caller already holds the lock.
func (c *Chain) updateAccumulatedDifficulty(block *block.Block) {
	if block == nil || block.Header == nil {
		return
	}

	height := block.Header.Height
	if height == 0 {
		c.accumulatedDifficulty[0] = big.NewInt(0)
		return
	}

	// Get previous accumulated difficulty
	prevDiff := big.NewInt(0)
	if prev, exists := c.accumulatedDifficulty[height-1]; exists {
		prevDiff = prev
	}

	// Add current block difficulty
	blockDiff := new(big.Int).SetUint64(block.Header.Difficulty)
	newDiff := new(big.Int).Add(prevDiff, blockDiff)
	c.accumulatedDifficulty[height] = newDiff
}

// ForkChoice implements the fork choice rules to determine the canonical chain.
// It uses accumulated difficulty to choose the best chain.
func (c *Chain) ForkChoice(newBlock *block.Block) error {
	if newBlock == nil {
		return fmt.Errorf("cannot perform fork choice on nil block")
	}

	return c.AddBlock(newBlock)
}

// Close closes the chain's underlying storage.
func (c *Chain) Close() error {
	return c.storage.Close()
}

// String returns a human-readable string representation of the chain.
func (c *Chain) String() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return fmt.Sprintf("Chain{Height: %d, BestBlock: %s, TipHash: %x}",
		c.height, c.bestBlock, c.tipHash)
}

// validateChainState performs internal consistency checks on the chain's state.
func (c *Chain) validateChainState() error {
	if err := c.hitCommitProbe(CommitStartupIntegrity); err != nil {
		return err
	}
	// Check if genesis block exists and is correct
	if c.genesisBlock == nil {
		return fmt.Errorf("genesis block not found")
	}
	if c.genesisBlock.Header == nil {
		return fmt.Errorf("genesis block header is nil")
	}
	if c.genesisBlock.Header.Height != 0 {
		return fmt.Errorf("genesis block height is not 0")
	}

	// Check if best block is set and consistent
	if c.bestBlock == nil {
		return fmt.Errorf("best block not set")
	}
	if c.bestBlock.Header == nil {
		return fmt.Errorf("best block header is nil")
	}
	if c.bestBlock.Header.Height != c.height {
		return fmt.Errorf("best block height (%d) does not match chain height (%d)",
			c.bestBlock.Header.Height, c.height)
	}
	if !constantTimeEqual(c.bestBlock.CalculateHash(), c.tipHash) {
		return fmt.Errorf("best block hash (%x) does not match tip hash (%x)",
			c.bestBlock.CalculateHash(), c.tipHash)
	}

	// Check if UTXO set is initialized
	if c.UTXOSet == nil {
		return fmt.Errorf("UTXO set is not initialized")
	}

	// Check if accumulated difficulty is initialized and correct for genesis
	if c.accumulatedDifficulty == nil {
		return fmt.Errorf("accumulated difficulty cache is not initialized")
	}
	if c.accumulatedDifficulty[0] == nil {
		return fmt.Errorf("accumulated difficulty for height 0 is not initialized")
	}
	if c.accumulatedDifficulty[0].Cmp(big.NewInt(0)) != 0 {
		return fmt.Errorf("accumulated difficulty for height 0 is not 0")
	}

	// Check if consensus is initialized
	if c.consensus == nil {
		return fmt.Errorf("consensus module is not initialized")
	}

	// Check if storage is initialized
	if c.storage == nil {
		return fmt.Errorf("storage is not initialized")
	}

	return nil
}

// CleanupMemory is disabled. The previous implementation deleted in-memory
// block, height, and legacy-difficulty indexes below height-reorgDepth while
// leaving chainWork and the files on disk. That can drop a side-branch parent
// that fork choice still needs. AddBlock evicts disposable side blocks and
// reloads them from disk. No configuration calls CleanupMemory. It deletes nothing.
func (c *Chain) CleanupMemory() error {
	return fmt.Errorf("CleanupMemory is disabled: it dropped fork-choice indexes")
}

// constantTimeEqual performs constant-time comparison to prevent timing attacks
func constantTimeEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	result := byte(0)
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}

	return result == 0
}

// OperationalCapacity reports local storage capacity, independently of consensus.
func (c *Chain) OperationalCapacity() error {
	if checked, ok := c.storage.(interface{ CheckCapacity() error }); ok {
		return checked.CheckCapacity()
	}
	return fmt.Errorf("storage capacity monitoring unsupported")
}
