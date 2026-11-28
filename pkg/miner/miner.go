package miner

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/txv2"
)

// Miner represents a blockchain miner
type Miner struct {
	workMu             sync.Mutex
	mu                 sync.RWMutex
	startMu            sync.Mutex
	chain              *chain.Chain
	mempool            *mempool.Mempool
	config             *MinerConfig
	isMining           bool
	stopMining         chan struct{}
	done               chan struct{}
	currentBlock       *block.Block
	ctx                context.Context
	cancel             context.CancelFunc
	consensus          *consensus.Consensus
	onBlockMined       func(*block.Block) // Callback for when a block is successfully mined
	lastCapacityNotice time.Time
}

// MinerConfig holds configuration for the miner
type MinerConfig struct {
	MiningEnabled   bool
	MiningThreads   int
	BlockTime       time.Duration
	MaxBlockSize    uint64
	CoinbaseAddress string
	// CoinbaseReward is not consensus. The chain monetary policy sets the subsidy.
	CoinbaseReward uint64
}

// DefaultMinerConfig returns the default miner configuration
func DefaultMinerConfig() *MinerConfig {
	return &MinerConfig{
		MiningEnabled:   true,
		MiningThreads:   1,
		BlockTime:       10 * time.Second,
		MaxBlockSize:    1000000, // 1MB
		CoinbaseAddress: "",
		CoinbaseReward:  0, // Ignored. Subsidy comes from the chain policy.
	}
}

// NewMiner creates a new miner
func NewMiner(chain *chain.Chain, mempool *mempool.Mempool, config *MinerConfig, consensusConfig *consensus.ConsensusConfig) *Miner {
	ctx, cancel := context.WithCancel(context.Background())

	return &Miner{
		chain:      chain,
		mempool:    mempool,
		config:     config,
		stopMining: make(chan struct{}),
		ctx:        ctx,
		cancel:     cancel,
		consensus:  consensus.NewConsensus(consensusConfig, chain),
	}
}

// SetOnBlockMined sets the callback function for when a block is successfully mined
func (m *Miner) SetOnBlockMined(callback func(*block.Block)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onBlockMined = callback
}

func signalStop(stop chan struct{}) {
	if stop == nil {
		return
	}
	select {
	case <-stop:
	default:
		close(stop)
	}
}

// StartMining starts the mining process. A previous worker is stopped and
// joined before a new one starts, so block writes cannot outlive StopMining.
func (m *Miner) StartMining() error {
	m.startMu.Lock()
	defer m.startMu.Unlock()

	m.mu.Lock()
	if m.isMining {
		stop := m.stopMining
		done := m.done
		m.isMining = false
		signalStop(stop)
		m.mu.Unlock()
		if done != nil {
			<-done
		}
		m.mu.Lock()
	}
	m.isMining = true
	m.stopMining = make(chan struct{})
	m.done = make(chan struct{})
	stop := m.stopMining
	done := m.done
	m.mu.Unlock()

	go func() {
		defer close(done)
		m.mineBlocksWithStop(stop)
	}()
	return nil
}

// StopMining stops the mining process and waits until the worker returns.
func (m *Miner) StopMining() {
	m.startMu.Lock()
	defer m.startMu.Unlock()

	m.mu.Lock()
	if !m.isMining {
		m.mu.Unlock()
		return
	}
	stop := m.stopMining
	done := m.done
	m.isMining = false
	signalStop(stop)
	m.mu.Unlock()
	if done != nil {
		<-done
	}
}

// Cleanup ensures the miner is properly stopped and cleaned up.
func (m *Miner) Cleanup() {
	m.StopMining()
}

// IsMining returns whether the miner is currently mining
func (m *Miner) IsMining() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.isMining
}

// shouldContinueMining checks if the miner should continue mining
func (m *Miner) shouldContinueMining() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.isMining
}

// mineBlocks continuously mines new blocks
func (m *Miner) mineBlocks() {
	m.mineBlocksWithStop(m.miningStopChannel())
}

func (m *Miner) miningStopChannel() <-chan struct{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stopMining
}

func (m *Miner) mineBlocksWithStop(stop <-chan struct{}) {
	ticker := time.NewTicker(m.config.BlockTime)
	defer ticker.Stop()

	// Track if we're currently mining to prevent overlapping operations
	var isCurrentlyMining bool
	var miningMutex sync.Mutex

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-stop:
			return
		case <-ticker.C:
			// Check if we should still be mining
			if !m.shouldContinueMining() {
				return
			}

			// Check if we're already mining to prevent overlapping operations
			miningMutex.Lock()
			if isCurrentlyMining {
				miningMutex.Unlock()
				continue // Skip this tick if we're already mining
			}
			isCurrentlyMining = true
			miningMutex.Unlock()

			// Try to mine a new block. A full data budget is an operational limit.
			// The committed tip stays where it is, and mining keeps trying.
			if err := m.mineNextBlockWithStop(stop); err != nil && errors.Is(err, storage.ErrOperationalCapacity) {
				m.mu.Lock()
				if time.Since(m.lastCapacityNotice) > 5*time.Second {
					m.lastCapacityNotice = time.Now()
					log.Printf("operational storage capacity; committed tip unchanged: %v", err)
				}
				m.mu.Unlock()
			}

			// Mark mining as complete
			miningMutex.Lock()
			isCurrentlyMining = false
			miningMutex.Unlock()
		}
	}
}

// mineNextBlock mines the next block
func (m *Miner) mineNextBlock() error {
	return m.mineNextBlockWithStop(m.miningStopChannel())
}

func (m *Miner) mineNextBlockWithStop(stop <-chan struct{}) error {
	m.workMu.Lock()
	defer m.workMu.Unlock()
	select {
	case <-stop:
		return fmt.Errorf("mining stopped")
	default:
	}
	if err := m.chain.PublicationError(); err != nil {
		return err
	}
	// Get the current best block
	bestBlock := m.chain.GetBestBlock()
	if bestBlock == nil {
		return fmt.Errorf("no best block available")
	}

	// Check if the next block height already exists to prevent duplicate mining
	nextHeight := bestBlock.Header.Height + 1
	if existingBlock := m.chain.GetBlockByHeight(nextHeight); existingBlock != nil {
		return fmt.Errorf("block at height %d already exists", nextHeight)
	}

	// Create a new block
	newBlock := m.createNewBlock(bestBlock)
	if newBlock == nil {
		return fmt.Errorf("failed to create new block")
	}

	// Mine the block
	if err := m.consensus.MineBlock(newBlock, stop); err != nil {
		if err.Error() == "mining stopped" {
			// This is expected when stopping mining, don't log as error
			return err
		}
		return fmt.Errorf("failed to mine block: %w", err)
	}

	select {
	case <-stop:
		return fmt.Errorf("mining stopped")
	default:
	}
	return m.submitMinedBlock(newBlock)
}

func (m *Miner) submitMinedBlock(newBlock *block.Block) error {
	// Add the block to the chain
	if err := m.chain.AddBlock(newBlock); err != nil {
		if err.Error() == "block already exists" {
			// This can happen due to race conditions, log but don't treat as critical error

			return err
		}
		return fmt.Errorf("failed to add block to chain: %w", err)
	}

	// Reconcile against canonical state. A valid mined side block must not
	// delete pending transactions; a concurrent reorg may have recovered them.
	// This also supports embedders that have not installed a chain observer.
	if err := m.mempool.CanonicalCommitted(chain.CanonicalChange{}); err != nil {
		return fmt.Errorf("reconcile mined block: %w", err)
	}
	// Call the callback if set
	m.mu.RLock()
	callback := m.onBlockMined
	m.mu.RUnlock()
	if callback != nil {
		callback(newBlock)
	}

	return nil
}

// createNewBlock creates a new block for mining
func (m *Miner) createNewBlock(prevBlock *block.Block) *block.Block {
	// Get transactions from mempool
	transactions := m.mempool.GetTransactionsForBlock(m.config.MaxBlockSize)

	// Create new block
	newBlock := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: prevBlock.CalculateHash(),
			MerkleRoot:    make([]byte, 32), // Reserve the final commitment size.
			// The header commits Unix seconds. Drop nanoseconds and the monotonic
			// clock so two miners in the same second produce the same timestamp.
			Timestamp:  time.Unix(time.Now().Unix(), 0),
			Difficulty: m.chain.CalculateNextDifficulty(),
			Nonce:      0,
			Height:     prevBlock.Header.Height + 1,
		},
		Transactions: make([]*block.Transaction, 0),
	}

	if m.chain.NativeV2() {
		baseCoinbase, err := m.coinbaseFor(newBlock.Header.Height, nil)
		if err != nil {
			return nil
		}
		newBlock.Transactions = append(newBlock.Transactions, baseCoinbase)
		headerBytes := m.chain.GetBlockSize(&block.Block{Header: newBlock.Header})
		baseBytes := m.chain.GetBlockSize(newBlock)
		limits := min(m.config.MaxBlockSize, m.chain.MaxBlockBytes())
		if baseBytes > limits {
			return nil
		}
		var budget nativev2.VerificationBudget
		var selected int
		for _, tx := range transactions {
			newBlock.Transactions[0] = tx
			txBytes := m.chain.GetBlockSize(newBlock) - headerBytes
			if txBytes > limits-baseBytes || budget.Add(tx) != nil {
				break
			}
			baseBytes += txBytes
			selected++
		}
		transactions = transactions[:selected]
		newBlock.Transactions = newBlock.Transactions[:0]
	} else {
		transactions = m.fitChainBytes(newBlock.Header, transactions)
	}

	coinbaseTx, err := m.coinbaseFor(prevBlock.Header.Height+1, transactions)
	if err != nil {
		return nil
	}

	// Add coinbase transaction first
	newBlock.AddTransaction(coinbaseTx)

	// Add other transactions
	for _, tx := range transactions {
		newBlock.AddTransaction(tx)
	}
	if !m.chain.NativeV2() {
		if limit := m.templateLimit(); limit > 0 && m.chain.GetBlockSize(newBlock) > limit {
			return nil
		}
	}

	// Calculate Merkle root
	newBlock.Header.MerkleRoot = newBlock.CalculateMerkleRoot()

	// Publish the finished template under the miner lock.
	m.mu.Lock()
	m.currentBlock = newBlock
	m.mu.Unlock()
	return newBlock
}

func (m *Miner) templateLimit() uint64 {
	limit := m.config.MaxBlockSize
	if m.chain == nil {
		return limit
	}
	if capBytes := m.chain.MaxBlockBytes(); capBytes > 0 && (limit == 0 || capBytes < limit) {
		limit = capBytes
	}
	return limit
}

// fitChainBytes keeps a V1 template inside the chain's byte measurement.
// Mempool sizes omit the length prefix the chain counts, and they do not
// reserve the coinbase. A transaction that does not fit, or whose fee cannot
// be priced, is skipped. The validator is not relaxed.
func (m *Miner) fitChainBytes(header *block.Header, candidates []*block.Transaction) []*block.Transaction {
	limit := m.templateLimit()
	selected := make([]*block.Transaction, 0, len(candidates))
	for _, tx := range candidates {
		if tx == nil || len(tx.Inputs) == 0 {
			continue
		}
		trial := append(append([]*block.Transaction{}, selected...), tx)
		coinbase, err := m.coinbaseFor(header.Height, trial)
		if err != nil {
			continue
		}
		blk := &block.Block{Header: header, Transactions: append([]*block.Transaction{coinbase}, trial...)}
		if limit > 0 && m.chain.GetBlockSize(blk) > limit {
			continue
		}
		selected = trial
	}
	return selected
}

// createCoinbaseTransaction creates a coinbase transaction
func (m *Miner) createCoinbaseTransaction(height uint64) *block.Transaction {
	m.mu.RLock()
	var txs []*block.Transaction
	if m.currentBlock != nil {
		txs = append([]*block.Transaction(nil), m.currentBlock.Transactions...)
	}
	m.mu.RUnlock()
	tx, err := m.coinbaseFor(height, txs)
	if err != nil {
		return nil
	}
	return tx
}

func (m *Miner) coinbaseFor(height uint64, txs []*block.Transaction) (*block.Transaction, error) {
	if m.chain == nil {
		return nil, fmt.Errorf("miner has no chain")
	}
	subsidy, err := m.chain.BlockSubsidy(height)
	if err != nil {
		return nil, err
	}
	// Recoveries may include a parent and its child in the same candidate.
	// Calculate fees in the same dependency order as authoritative block replay.
	staged := m.chain.UTXOSet.Clone()
	var fees uint64
	for _, tx := range txs {
		if tx == nil || len(tx.Inputs) == 0 {
			continue
		}
		fee, feeErr := staged.CalculateFee(tx)
		if feeErr != nil {
			return nil, feeErr
		}
		fees, err = addMinerUint64(fees, fee)
		if err != nil {
			return nil, err
		}
		if err := staged.ApplyBlock(&block.Block{Header: &block.Header{Height: height}, Transactions: []*block.Transaction{tx}}); err != nil {
			return nil, err
		}
	}
	value, err := addMinerUint64(subsidy, fees)
	if err != nil {
		return nil, err
	}
	var scriptPubKey []byte
	if m.chain.NativeV2() {
		locked, lockErr := nativev2.LockScript(txv2.OutLegacy, m.chain.V2CoinbaseProgram())
		if lockErr != nil {
			return nil, lockErr
		}
		scriptPubKey = locked
	} else {
		scriptPubKey = []byte(m.config.CoinbaseAddress)
		if len(scriptPubKey) == 0 {
			scriptPubKey = []byte("coinbase")
		}
	}
	tx := &block.Transaction{
		Version: 1,
		Inputs:  make([]*block.TxInput, 0),
		Outputs: []*block.TxOutput{{
			Value:        value,
			ScriptPubKey: scriptPubKey,
		}},
		LockTime: height,
		Fee:      0,
	}
	tx.Hash = tx.CalculateHash()
	return tx, nil
}

func addMinerUint64(left, right uint64) (uint64, error) {
	if left > ^uint64(0)-right {
		return 0, fmt.Errorf("uint64 overflow")
	}
	return left + right, nil
}

// mineBlock performs proof-of-work mining on a block
func (m *Miner) mineBlock(block *block.Block) error {
	return m.consensus.MineBlock(block, m.miningStopChannel())
}

// calculateTransactionHash calculates the hash of a transaction
func (m *Miner) calculateTransactionHash(tx *block.Transaction) []byte {
	if tx == nil {
		return nil
	}
	return tx.CalculateHash()
}

// GetCurrentBlock returns the current block being mined
func (m *Miner) GetCurrentBlock() *block.Block {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.currentBlock
}

// GetMiningStats returns mining statistics
func (m *Miner) GetMiningStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[string]interface{})
	stats["isMining"] = m.isMining
	stats["currentBlock"] = m.currentBlock

	// Safely get chain information
	if bestBlock := m.chain.GetBestBlock(); bestBlock != nil {
		stats["difficulty"] = bestBlock.Header.Difficulty
		stats["height"] = bestBlock.Header.Height
		stats["bestBlockHash"] = fmt.Sprintf("%x", bestBlock.CalculateHash())
	} else {
		stats["difficulty"] = 0
		stats["height"] = 0
		stats["bestBlockHash"] = "none"
	}

	stats["config"] = map[string]interface{}{
		"miningEnabled":  m.config.MiningEnabled,
		"miningThreads":  m.config.MiningThreads,
		"blockTime":      m.config.BlockTime.String(),
		"maxBlockSize":   m.config.MaxBlockSize,
		"coinbaseReward": m.config.CoinbaseReward,
	}

	return stats
}

// Close closes the miner
func (m *Miner) Close() error {
	m.StopMining()
	m.cancel()
	return nil
}

// String returns a string representation of the miner
func (m *Miner) String() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return fmt.Sprintf("Miner{Mining: %t, Threads: %d, BlockTime: %v}",
		m.isMining, m.config.MiningThreads, m.config.BlockTime)
}
