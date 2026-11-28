package chain

import (
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/utxo"
)

const maxOrphans = 64

// maxSideBlocks is the steady-state cap on non-canonical blocks kept in memory.
// Evicted bodies stay on disk. A later heavier child reloads that branch.
// This is not a reorganization limit.
const maxSideBlocks = 128

// maxStoredReload bounds one reconstruction walk. Exceeding it returns an
// error. It does not treat the branch as a losing fork.
const maxStoredReload = 10000

// Commit-probe stages. They exist so tests can stop a process at a persistence
// boundary. Production code leaves the probe unset. A probe error is returned
// to the caller and does not publish a new canonical tip unless the stage is
// after the chain-state record has already been stored.
const (
	CommitBeforeStore      = "before-store"
	CommitAfterStore       = "after-store"
	CommitBeforePublish    = "before-publish"
	CommitAfterPublish     = "after-publish"
	CommitStartup          = "startup"
	CommitStartupHistory   = "startup-history"
	CommitStartupBranches  = "startup-branches"
	CommitStartupIntegrity = "startup-integrity"
)

// pendingProbe is installed by a test before NewChain. Production code never
// sets it, and NewChain does not read environment variables to find it.
var (
	pendingProbeStage string
	pendingProbe      func() error
)

// InstallPendingCommitProbe arms a one-shot probe that NewChain copies onto
// the chain before startup replay. The child process that wants to stop during
// startup must call this. The node binary does not.
func InstallPendingCommitProbe(stage string, probe func() error) {
	pendingProbeStage = stage
	pendingProbe = probe
}

func (c *Chain) takePendingProbe() {
	if c == nil || pendingProbe == nil {
		return
	}
	c.commitProbeStage = pendingProbeStage
	c.commitProbe = pendingProbe
	pendingProbe = nil
	pendingProbeStage = ""
}

// CanonicalChange is the committed canonical delta delivered after mutationMu
// is released. Connected transactions are now canonical. Disconnected
// transactions left the canonical chain. Coinbase transactions are included;
// the mempool decides which of them can be recovered.
type CanonicalChange struct {
	TipHash      []byte
	Height       uint64
	Connected    []*block.Transaction
	Disconnected []*block.Transaction
}

// CanonicalObserver is notified only after a canonical commit has been stored
// and published in memory. Implementations must not call AddBlock. A non-nil
// error is logged and does not roll the chain back. Reconciliation is synchronous
// before AddBlock returns to its caller, and it runs against the committed state.
type CanonicalObserver interface {
	CanonicalCommitted(change CanonicalChange) error
}

// SetCanonicalObserver registers the post-commit hook. The mempool is the
// production observer. A nil observer disables notification.
func (c *Chain) SetCanonicalObserver(observer CanonicalObserver) {
	if c == nil {
		return
	}
	c.mutationMu.Lock()
	c.observer = observer
	c.mutationMu.Unlock()
}

// SetCommitProbe installs a test hook invoked at one persistence stage.
// The hook is not a production control and is not reachable from configuration.
func (c *Chain) SetCommitProbe(stage string, probe func() error) {
	if c == nil {
		return
	}
	c.mutationMu.Lock()
	c.commitProbeStage = stage
	c.commitProbe = probe
	c.mutationMu.Unlock()
}

func (c *Chain) hitCommitProbe(stage string) error {
	if c == nil || c.commitProbe == nil || c.commitProbeStage != stage {
		return nil
	}
	return c.commitProbe()
}

// AddBlock validates a block and inserts it into the block tree.
// A block that extends the canonical tip is committed directly.
// A block whose branch has strictly greater chain work triggers a reorganization.
// Equal work leaves the canonical chain unchanged. The block is still retained.
// A nil return means the block is now in the tree. It does not by itself mean the block is canonical.
// Mempool reconciliation runs after the commit lock is released, and only when
// the canonical tip actually changed.
func (c *Chain) AddBlock(b *block.Block) error {
	// Keep notifications in commit order and prevent reconciliation against a
	// later tip's UTXO set. Readers and observer chain queries remain unlocked.
	c.commitObserverMu.Lock()
	defer c.commitObserverMu.Unlock()
	if b == nil {
		return fmt.Errorf("cannot add nil block")
	}
	if b.Header == nil {
		return fmt.Errorf("block header cannot be nil")
	}
	var observer CanonicalObserver
	var notice *CanonicalChange
	err := func() error {
		c.mutationMu.Lock()
		defer c.mutationMu.Unlock()
		if c.publicationErr != nil {
			return c.publicationErr
		}
		c.pendingNotice = nil
		err := c.insertBlockLocked(b)
		if err == nil {
			c.connectOrphansLocked(b.CalculateHash())
		}
		c.evictSideBlocks()
		notice = c.pendingNotice
		c.pendingNotice = nil
		observer = c.observer
		return err
	}()
	if notice != nil && observer != nil {
		if oerr := observer.CanonicalCommitted(*notice); oerr != nil && c.logger != nil {
			c.logger.Warn("canonical observer failed; chain commit was not rolled back: %v", oerr)
		}
	}
	return err
}

// PublicationError reports when block mutation must wait for a reopen.
func (c *Chain) PublicationError() error {
	c.mutationMu.Lock()
	defer c.mutationMu.Unlock()
	return c.publicationErr
}

// SetPublicationErrorForTest installs the reopen fence without a disk fault.
// Production code sets the fence only from storeCanonicalMarker.
func (c *Chain) SetPublicationErrorForTest(err error) {
	if c == nil {
		return
	}
	c.mutationMu.Lock()
	defer c.mutationMu.Unlock()
	c.publicationErr = err
}

// ChainWork returns the cumulative expected proof-of-work of the branch ending at hash.
func (c *Chain) ChainWork(hash []byte) *big.Int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	work := c.chainWork[string(hash)]
	if work == nil {
		return big.NewInt(0)
	}
	return new(big.Int).Set(work)
}

func (c *Chain) insertBlockLocked(b *block.Block) error {
	if c.publicationErr != nil {
		return c.publicationErr
	}
	hash := b.CalculateHash()
	key := string(hash)
	c.mu.RLock()
	_, indexed := c.blocks[key]
	_, worked := c.chainWork[key]
	canonical := indexed && worked && c.canonicalLocked(b.Header.Height, hash)
	c.mu.RUnlock()
	if indexed && worked && canonical {
		return fmt.Errorf("block already exists")
	}
	if b.Header.Height == 0 {
		return fmt.Errorf("genesis block is created with the chain")
	}
	if c.GetBlockSize(b) > c.config.MaxBlockSize {
		return fmt.Errorf("block size %d exceeds maximum %d", c.GetBlockSize(b), c.config.MaxBlockSize)
	}

	// Disk presence is not acceptance. A parent must be in the validated block
	// tree, with cumulative work. An evicted side branch is loaded and checked
	// again. GetBlock alone does not make a record a consensus parent.
	parent := c.indexedBlock(b.Header.PrevBlockHash)
	if parent == nil {
		restored, err := c.restoreStoredBranch(b.Header.PrevBlockHash)
		if err != nil {
			return err
		}
		parent = restored
	}
	if parent == nil || parent.Header == nil {
		return c.holdOrphan(b)
	}
	if parent.Header.Height+1 != b.Header.Height {
		return fmt.Errorf("height discontinuity: expected %d, got %d", parent.Header.Height+1, b.Header.Height)
	}
	if err := c.consensus.ValidateBlock(b, parent); err != nil {
		return fmt.Errorf("consensus validation failed: %w", err)
	}

	parentWork := c.ChainWork(parent.CalculateHash())
	blockWork := consensus.BlockWork(b.Header.Difficulty)
	if blockWork.Sign() == 0 {
		return fmt.Errorf("block difficulty %d has no representable proof-of-work", b.Header.Difficulty)
	}
	totalWork := new(big.Int).Add(parentWork, blockWork)
	tipWork := c.ChainWork(c.GetTipHash())
	extendsTip := constantTimeEqual(b.Header.PrevBlockHash, c.GetTipHash())
	if indexed && worked && !extendsTip && totalWork.Cmp(tipWork) <= 0 {
		return fmt.Errorf("block already exists")
	}
	if extendsTip {
		return c.commitExtension(b, hash, totalWork, parent)
	}
	if totalWork.Cmp(tipWork) > 0 {
		return c.reorganizeTo(b, hash, totalWork)
	}
	return c.storeSideBranch(b, hash, totalWork, parent)
}

func (c *Chain) canonicalLocked(height uint64, hash []byte) bool {
	current := c.blockByHeight[height]
	return current != nil && constantTimeEqual(current.CalculateHash(), hash)
}

func (c *Chain) holdOrphan(b *block.Block) error {
	if c.orphanCount >= maxOrphans {
		return fmt.Errorf("parent block unknown")
	}
	key := string(b.Header.PrevBlockHash)
	hash := b.CalculateHash()
	for _, existing := range c.orphans[key] {
		if constantTimeEqual(existing.CalculateHash(), hash) {
			return fmt.Errorf("parent block unknown")
		}
	}
	c.orphans[key] = append(c.orphans[key], b)
	c.orphanCount++
	return fmt.Errorf("parent block unknown")
}

func (c *Chain) connectOrphansLocked(parentHash []byte) {
	key := string(parentHash)
	pending := c.orphans[key]
	if len(pending) == 0 {
		return
	}
	delete(c.orphans, key)
	c.orphanCount -= len(pending)
	for _, child := range pending {
		if err := c.insertBlockLocked(child); err != nil {
			if c.logger != nil {
				c.logger.Warn("orphan block was not connected: %v", err)
			}
			continue
		}
		c.connectOrphansLocked(child.CalculateHash())
	}
}

// commitExtension applies one block on top of the current tip.
// The chain-state record is the commit marker. The UTXO set is derived and is
// replaced only after that record is stored. A failure before the marker leaves
// the previous tip and the previous UTXO set in place.
func (c *Chain) commitExtension(b *block.Block, hash []byte, totalWork *big.Int, parent *block.Block) error {
	staged := c.UTXOSet.Clone()
	if err := c.applyBlock(staged, b); err != nil {
		return fmt.Errorf("chain validation failed: %w", err)
	}
	if err := c.hitCommitProbe(CommitBeforeStore); err != nil {
		return err
	}
	if err := c.storeBlockOperational(b, true); err != nil {
		return err
	}
	if err := c.hitCommitProbe(CommitAfterStore); err != nil {
		return err
	}
	if err := c.storeCanonicalMarker(hash, b.Header.Height); err != nil {
		return err
	}
	if err := c.hitCommitProbe(CommitBeforePublish); err != nil && c.publicationErr == nil {
		return err
	}
	c.publishCanonical(b, hash, totalWork, staged)
	if err := c.hitCommitProbe(CommitAfterPublish); err != nil {
		return err
	}
	if parent != nil && parent.Header != nil {
		c.consensus.UpdateDifficulty(b.Header.Timestamp.Sub(parent.Header.Timestamp))
	}
	return c.publicationErr
}

// storeCanonicalMarker records the visible generation. If its durability is
// uncertain, the caller still publishes that generation in memory and the
// chain refuses further block mutations until it is reopened.
func (c *Chain) storeCanonicalMarker(hash []byte, height uint64) error {
	err := c.storage.StoreChainState(&storage.ChainState{BestBlockHash: hash, Height: height})
	if errors.Is(err, storage.ErrReplacementDurabilityUnknown) {
		c.publicationErr = fmt.Errorf("canonical marker requires reopen: %w", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to store chain state: %w", err)
	}
	return nil
}

func (c *Chain) storeSideBranch(b *block.Block, hash []byte, totalWork *big.Int, parent *block.Block) error {
	parentState, err := c.utxoThrough(parent)
	if err != nil {
		return err
	}
	if err := c.applyBlock(parentState, b); err != nil {
		return fmt.Errorf("chain validation failed: %w", err)
	}
	if err := c.storeBlockOperational(b, false); err != nil {
		return err
	}
	c.mu.Lock()
	c.blocks[string(hash)] = b
	c.chainWork[string(hash)] = new(big.Int).Set(totalWork)
	c.mu.Unlock()
	return nil
}

// storeBlockOperational persists a validated block. A full disk or a full
// data budget returns an operational error and does not publish a new tip.
// Canonical history is never deleted. Non-canonical bodies may be removed to
// make room; a peer can send those blocks again.
func (c *Chain) storeBlockOperational(b *block.Block, canonical bool) error {
	err := c.storage.StoreBlock(b)
	if err == nil {
		return nil
	}
	if !errors.Is(err, storage.ErrOperationalCapacity) {
		return fmt.Errorf("failed to store block: %w", err)
	}
	// A canonical extension may drop side-branch files. Those bodies can be
	// requested again. A side-branch store only drops files already evicted
	// from memory, so a retained competing tip is not deleted to admit another.
	if recErr := c.reclaimSideFiles(!canonical); recErr != nil && c.logger != nil {
		c.logger.Warn("side-branch reclaim failed: %v", recErr)
	}
	if retry := c.storage.StoreBlock(b); retry != nil {
		return fmt.Errorf("operational storage capacity: %w", retry)
	}
	return nil
}

func (c *Chain) reclaimSideFiles(keepIndexed bool) error {
	files, ok := c.storage.(*storage.Storage)
	if !ok || files == nil {
		return nil
	}
	sizes, err := files.BlockFileSizes()
	if err != nil {
		return err
	}
	c.mu.RLock()
	canonicalRaw, _ := c.canonicalSetLocked()
	canonical := make(map[string]struct{}, len(canonicalRaw))
	for key := range canonicalRaw {
		canonical[hex.EncodeToString([]byte(key))] = struct{}{}
	}
	indexed := make(map[string]struct{}, len(c.blocks))
	for key := range c.blocks {
		indexed[hex.EncodeToString([]byte(key))] = struct{}{}
	}
	c.mu.RUnlock()
	for name := range sizes {
		if _, keep := canonical[name]; keep {
			continue
		}
		if keepIndexed {
			if _, live := indexed[name]; live {
				continue
			}
		}
		if err := files.RemoveBlockFile(name); err != nil {
			return err
		}
	}
	return nil
}

// evictSideBlocks drops the lowest-work non-canonical tips until the in-memory
// side-branch set fits maxSideBlocks. Canonical blocks stay. Disk records stay.
func (c *Chain) evictSideBlocks() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for {
		canonical, reachedGenesis := c.canonicalSetLocked()
		if !reachedGenesis {
			return
		}
		referenced := make(map[string]struct{})
		side := make([]string, 0)
		for key, current := range c.blocks {
			if _, ok := canonical[key]; ok {
				continue
			}
			side = append(side, key)
			if current != nil && current.Header != nil {
				referenced[string(current.Header.PrevBlockHash)] = struct{}{}
			}
		}
		if len(side) <= maxSideBlocks {
			return
		}
		tips := make([]string, 0)
		for _, key := range side {
			if _, ok := referenced[key]; !ok {
				tips = append(tips, key)
			}
		}
		if len(tips) == 0 {
			return
		}
		worst := tips[0]
		worstWork := c.chainWork[worst]
		for _, key := range tips[1:] {
			work := c.chainWork[key]
			if worstWork == nil || (work != nil && work.Cmp(worstWork) < 0) {
				worst = key
				worstWork = work
			}
		}
		delete(c.blocks, worst)
		delete(c.chainWork, worst)
	}
}

func (c *Chain) canonicalSetLocked() (map[string]struct{}, bool) {
	canonical := make(map[string]struct{})
	if c.bestBlock == nil {
		return canonical, false
	}
	for current := c.bestBlock; current != nil; {
		if current.Header == nil {
			return canonical, false
		}
		canonical[string(current.CalculateHash())] = struct{}{}
		if current.Header.Height == 0 {
			return canonical, true
		}
		current = c.blocks[string(current.Header.PrevBlockHash)]
	}
	return canonical, false
}

// restoreStoredBranch loads a persisted branch ending at hash and indexes it
// after the same checks used at startup. A missing record returns a nil block.
func (c *Chain) restoreStoredBranch(hash []byte) (*block.Block, error) {
	if len(hash) == 0 {
		return nil, nil
	}
	if indexed := c.indexedBlock(hash); indexed != nil {
		return indexed, nil
	}
	reversed := make([]*block.Block, 0)
	current := append([]byte(nil), hash...)
	for len(reversed) < maxStoredReload {
		if c.indexedBlock(current) != nil {
			break
		}
		stored, err := c.storage.GetBlock(current)
		if err != nil || stored == nil || stored.Header == nil {
			if len(reversed) == 0 {
				return nil, nil
			}
			return nil, fmt.Errorf("stored branch is missing an ancestor")
		}
		reversed = append(reversed, stored)
		if stored.Header.Height == 0 {
			break
		}
		current = append([]byte(nil), stored.Header.PrevBlockHash...)
	}
	if len(reversed) == maxStoredReload && c.indexedBlock(current) == nil {
		return nil, fmt.Errorf("stored branch exceeds reload budget of %d blocks", maxStoredReload)
	}
	for i := len(reversed) - 1; i >= 0; i-- {
		candidate := reversed[i]
		key := string(candidate.CalculateHash())
		if c.indexedBlock(candidate.CalculateHash()) != nil {
			continue
		}
		if candidate.Header.Height == 0 {
			continue
		}
		parent := c.indexedBlock(candidate.Header.PrevBlockHash)
		if parent == nil || parent.Header == nil {
			return nil, fmt.Errorf("stored branch does not connect to an indexed ancestor")
		}
		if parent.Header.Height+1 != candidate.Header.Height {
			return nil, fmt.Errorf("stored branch height discontinuity")
		}
		if err := c.consensus.ValidateBlock(candidate, parent); err != nil {
			return nil, fmt.Errorf("stored branch failed validation: %w", err)
		}
		parentState, err := c.utxoThrough(parent)
		if err != nil {
			return nil, err
		}
		if err := c.applyBlock(parentState, candidate); err != nil {
			return nil, fmt.Errorf("stored branch failed chain validation: %w", err)
		}
		c.mu.RLock()
		parentWork := c.chainWork[string(parent.CalculateHash())]
		c.mu.RUnlock()
		if parentWork == nil {
			return nil, fmt.Errorf("indexed ancestor has no chain work")
		}
		total := new(big.Int).Add(parentWork, consensus.BlockWork(candidate.Header.Difficulty))
		c.mu.Lock()
		c.blocks[key] = candidate
		c.chainWork[key] = total
		c.mu.Unlock()
	}
	return c.indexedBlock(hash), nil
}

func (c *Chain) publishCanonical(b *block.Block, hash []byte, totalWork *big.Int, state *utxo.UTXOSet) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.UTXOSet.Restore(state)
	c.bestBlock = b
	c.tipHash = append([]byte(nil), hash...)
	c.height = b.Header.Height
	c.blocks[string(hash)] = b
	c.blockByHeight[b.Header.Height] = b
	c.chainWork[string(hash)] = new(big.Int).Set(totalWork)
	c.updateAccumulatedDifficulty(b)
	c.appendNoticeLocked([]*block.Block{b}, nil)
}

// reorganizeTo adopts the branch ending at b. The live UTXO set and canonical
// indexes change only after the new chain state has been stored. A failed
// reorganization returns the node to the state observed on entry.
func (c *Chain) reorganizeTo(b *block.Block, hash []byte, totalWork *big.Int) error {
	ancestor, connect, err := c.branchTo(b)
	if err != nil {
		return err
	}
	canon, err := c.canonicalThrough(ancestor)
	if err != nil {
		return err
	}
	replay := make([]*block.Block, 0, len(canon)+len(connect))
	replay = append(replay, canon...)
	replay = append(replay, connect...)
	fresh := c.newUTXOSet()
	for _, block := range replay {
		if err := c.applyBlock(fresh, block); err != nil {
			return fmt.Errorf("reorganization rejected: %w", err)
		}
	}
	if err := c.hitCommitProbe(CommitBeforeStore); err != nil {
		return err
	}
	for _, block := range connect {
		if err := c.storeBlockOperational(block, true); err != nil {
			return err
		}
	}
	if err := c.hitCommitProbe(CommitAfterStore); err != nil {
		return err
	}
	if err := c.storeCanonicalMarker(hash, b.Header.Height); err != nil {
		return err
	}
	if err := c.hitCommitProbe(CommitBeforePublish); err != nil && c.publicationErr == nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	oldHeight := c.height
	disconnected := make([]*block.Block, 0)
	c.UTXOSet.Restore(fresh)
	for height := ancestor.Header.Height + 1; height <= oldHeight; height++ {
		if old := c.blockByHeight[height]; old != nil {
			disconnected = append(disconnected, old)
		}
		delete(c.blockByHeight, height)
		delete(c.accumulatedDifficulty, height)
	}
	running := c.chainWork[string(ancestor.CalculateHash())]
	if running == nil {
		running = big.NewInt(0)
	}
	running = new(big.Int).Set(running)
	for _, block := range connect {
		blockHash := block.CalculateHash()
		running = new(big.Int).Add(running, consensus.BlockWork(block.Header.Difficulty))
		c.blocks[string(blockHash)] = block
		c.blockByHeight[block.Header.Height] = block
		c.chainWork[string(blockHash)] = new(big.Int).Set(running)
		c.updateAccumulatedDifficulty(block)
	}
	c.bestBlock = b
	c.tipHash = append([]byte(nil), hash...)
	c.height = b.Header.Height
	c.chainWork[string(hash)] = new(big.Int).Set(totalWork)
	c.appendNoticeLocked(connect, disconnected)
	if err := c.hitCommitProbe(CommitAfterPublish); err != nil {
		return err
	}
	return c.publicationErr
}

func (c *Chain) appendNoticeLocked(connected, disconnected []*block.Block) {
	if c.pendingNotice == nil {
		c.pendingNotice = &CanonicalChange{}
	}
	for _, current := range disconnected {
		if current == nil {
			continue
		}
		c.pendingNotice.Disconnected = append(c.pendingNotice.Disconnected, current.Transactions...)
	}
	for _, current := range connected {
		if current == nil {
			continue
		}
		c.pendingNotice.Connected = append(c.pendingNotice.Connected, current.Transactions...)
	}
	c.pendingNotice.TipHash = append([]byte(nil), c.tipHash...)
	c.pendingNotice.Height = c.height
}

func (c *Chain) branchTo(tip *block.Block) (ancestor *block.Block, connect []*block.Block, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	canonical := make(map[string]struct{})
	for current := c.bestBlock; current != nil; {
		canonical[string(current.CalculateHash())] = struct{}{}
		if current.Header.Height == 0 {
			break
		}
		prev := c.blocks[string(current.Header.PrevBlockHash)]
		if prev == nil || c.chainWork[string(current.Header.PrevBlockHash)] == nil {
			return nil, nil, fmt.Errorf("missing ancestor while organizing a fork")
		}
		current = prev
	}
	var reversed []*block.Block
	for current := tip; current != nil; {
		blockHash := string(current.CalculateHash())
		if _, ok := canonical[blockHash]; ok {
			ancestor = current
			break
		}
		reversed = append(reversed, current)
		if current.Header.Height == 0 {
			break
		}
		prevHash := current.Header.PrevBlockHash
		next := c.blocks[string(prevHash)]
		if next == nil || c.chainWork[string(prevHash)] == nil {
			return nil, nil, fmt.Errorf("missing ancestor while organizing a fork")
		}
		current = next
	}
	if ancestor == nil {
		return nil, nil, fmt.Errorf("fork does not connect to genesis")
	}
	connect = make([]*block.Block, len(reversed))
	for i := range reversed {
		connect[i] = reversed[len(reversed)-1-i]
	}
	return ancestor, connect, nil
}

func (c *Chain) canonicalThrough(ancestor *block.Block) ([]*block.Block, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	blocks := make([]*block.Block, 0, ancestor.Header.Height+1)
	for height := uint64(0); height <= ancestor.Header.Height; height++ {
		current := c.getBlockByHeightLocked(height)
		if current == nil {
			return nil, fmt.Errorf("canonical block missing at height %d", height)
		}
		blocks = append(blocks, current)
	}
	if !constantTimeEqual(blocks[len(blocks)-1].CalculateHash(), ancestor.CalculateHash()) {
		return nil, fmt.Errorf("fork ancestor is not on the canonical chain")
	}
	return blocks, nil
}
