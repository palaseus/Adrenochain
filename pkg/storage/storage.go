package storage

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex" // Added import
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"unicode"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/config"
)

// ErrOperationalCapacity means the node cannot persist the record.
// It is not a consensus rejection. The previous committed file is left in place.
var ErrOperationalCapacity = errors.New("operational storage capacity")

// ErrReplacementDurabilityUnknown means the replacement is visible but its directory sync failed.
var ErrReplacementDurabilityUnknown = errors.New("replacement durability unknown")

// Storage implements a file-based storage for blocks and chain state.
type Storage struct {
	dataDir string

	// SECURITY FIX: Encryption support
	encryptionKey    []byte
	enableEncryption bool
	maxDataBytes     int64
	minFreeBytes     int64
}

// StorageConfig holds configuration for storage.
type StorageConfig struct {
	DataDir string

	// SECURITY FIX: Encryption configuration
	EnableEncryption bool
	EncryptionKey    []byte

	// MaxDataBytes limits the data directory. Zero means no extra quota.
	// MinFreeBytes refuses a write when the filesystem has less free space.
	// Zero skips that check. Neither value is a consensus rule.
	MaxDataBytes int64
	MinFreeBytes int64
}

// DefaultStorageConfig returns the default storage configuration.
func DefaultStorageConfig() *StorageConfig {
	systemConfig := config.DefaultSystemConfig()
	return &StorageConfig{DataDir: systemConfig.Storage.DataDir}
}

// WithDataDir sets the data directory for the storage config.
func (c *StorageConfig) WithDataDir(dataDir string) *StorageConfig {
	next := StorageConfig{}
	if c != nil {
		next = *c
	}
	next.DataDir = dataDir
	return &next
}

// NewStorage creates a new file-based storage.
func NewStorage(storageConfig *StorageConfig) (*Storage, error) {
	// SECURITY FIX: Use secure file permissions (owner read/write only)
	filePerms := os.FileMode(0700) // Owner read/write/execute only
	if err := os.MkdirAll(storageConfig.DataDir, filePerms); err != nil {
		return nil, err
	}

	// SECURITY FIX: Generate encryption key if not provided
	encryptionKey := storageConfig.EncryptionKey
	if storageConfig.EnableEncryption && len(encryptionKey) == 0 {
		encryptionKey = make([]byte, 32) // 256-bit key
		if _, err := rand.Read(encryptionKey); err != nil {
			return nil, fmt.Errorf("failed to generate encryption key: %w", err)
		}
	}

	return &Storage{
		dataDir:          storageConfig.DataDir,
		encryptionKey:    encryptionKey,
		enableEncryption: storageConfig.EnableEncryption,
		maxDataBytes:     storageConfig.MaxDataBytes,
		minFreeBytes:     storageConfig.MinFreeBytes,
	}, nil
}

// SetCapacity changes the operational quota. Zero disables that check.
func (s *Storage) SetCapacity(maxDataBytes, minFreeBytes int64) {
	if s == nil {
		return
	}
	s.maxDataBytes = maxDataBytes
	s.minFreeBytes = minFreeBytes
}

// StoreBlock stores a block to a file.
func (s *Storage) StoreBlock(b *block.Block) error {
	if b == nil {
		return fmt.Errorf("cannot store nil block")
	}

	if b.Header == nil {
		return fmt.Errorf("cannot store block with nil header")
	}
	return s.writeJSONAtomic(b.HexHash(), b)
}

// GetBlock retrieves a block from a file.
func (s *Storage) GetBlock(hash []byte) (*block.Block, error) {
	if hash == nil || len(hash) == 0 {
		return nil, fmt.Errorf("invalid hash: cannot be nil or empty")
	}

	file, err := os.Open(filepath.Join(s.dataDir, fmt.Sprintf("%x", hash)))
	if err != nil {
		return nil, fmt.Errorf("failed to open block file: %w", err)
	}
	defer file.Close()

	var b block.Block
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&b); err != nil {
		return nil, fmt.Errorf("failed to decode block: %w", err)
	}
	return &b, nil
}

// ChainState represents the state of the blockchain.
type ChainState struct {
	BestBlockHash []byte `json:"best_block_hash"`
	Height        uint64 `json:"height"`
}

// StoreChainState stores the chain state to a file.
func (s *Storage) StoreChainState(state *ChainState) error {
	if state == nil {
		return fmt.Errorf("cannot store nil chain state")
	}

	return s.writeJSONAtomic("chainstate", state)
}

// GetChainState retrieves the chain state from a file.
func (s *Storage) GetChainState() (*ChainState, error) {
	file, err := os.Open(filepath.Join(s.dataDir, "chainstate"))
	if err != nil {
		if os.IsNotExist(err) {
			return &ChainState{}, nil
		}
		return nil, fmt.Errorf("failed to open chain state file: %w", err)
	}
	defer file.Close()

	var state ChainState
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&state); err != nil {
		return nil, fmt.Errorf("failed to decode chain state: %w", err)
	}
	return &state, nil
}

// Write writes a key-value pair to storage.
func (s *Storage) Write(key []byte, value []byte) error {
	if key == nil || len(key) == 0 {
		return fmt.Errorf("invalid key: cannot be nil or empty")
	}
	if value == nil {
		return fmt.Errorf("invalid value: cannot be nil")
	}

	filename := filepath.Join(s.dataDir, hex.EncodeToString(key))

	// SECURITY FIX: Encrypt data if encryption is enabled
	dataToWrite := value
	if s.enableEncryption && len(s.encryptionKey) > 0 {
		encryptedData, err := s.encryptData(value)
		if err != nil {
			return fmt.Errorf("failed to encrypt data: %w", err)
		}
		dataToWrite = encryptedData
	}

	// SECURITY FIX: Use secure file permissions (owner read/write only)
	if err := os.WriteFile(filename, dataToWrite, 0600); err != nil {
		return fmt.Errorf("failed to write key-value pair: %w", err)
	}
	return nil
}

// Read reads a value from storage given a key.
func (s *Storage) Read(key []byte) ([]byte, error) {
	if key == nil || len(key) == 0 {
		return nil, fmt.Errorf("invalid key: cannot be nil or empty")
	}

	filename := filepath.Join(s.dataDir, hex.EncodeToString(key))
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, err // Return the original os.IsNotExist error
		}
		return nil, fmt.Errorf("failed to read key-value pair: %w", err)
	}

	// SECURITY FIX: Decrypt data if encryption is enabled
	if s.enableEncryption && len(s.encryptionKey) > 0 {
		decryptedData, err := s.decryptData(data)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt data: %w", err)
		}
		return decryptedData, nil
	}

	return data, nil
}

// SECURITY FIX: encryptData encrypts data using AES-256-GCM
func (s *Storage) encryptData(data []byte) ([]byte, error) {
	// Create AES cipher
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return nil, err
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// Generate random nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Encrypt data
	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// SECURITY FIX: decryptData decrypts data using AES-256-GCM
func (s *Storage) decryptData(encryptedData []byte) ([]byte, error) {
	// Create AES cipher
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return nil, err
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// Extract nonce
	nonceSize := gcm.NonceSize()
	if len(encryptedData) < nonceSize {
		return nil, fmt.Errorf("encrypted data too short")
	}

	nonce, ciphertext := encryptedData[:nonceSize], encryptedData[nonceSize:]

	// Decrypt data
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// Delete deletes a key-value pair from storage.
func (s *Storage) Delete(key []byte) error {
	if key == nil || len(key) == 0 {
		return fmt.Errorf("invalid key: cannot be nil or empty")
	}

	filename := filepath.Join(s.dataDir, hex.EncodeToString(key))
	if err := os.Remove(filename); err != nil {
		return fmt.Errorf("failed to delete key-value pair: %w", err)
	}
	return nil
}

// Has checks if a key exists in storage.
func (s *Storage) Has(key []byte) (bool, error) {
	if key == nil || len(key) == 0 {
		return false, fmt.Errorf("invalid key: cannot be nil or empty")
	}

	filename := filepath.Join(s.dataDir, hex.EncodeToString(key))
	_, err := os.Stat(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check if key exists: %w", err)
	}
	return true, nil
}

// Close is a no-op for file-based storage.
func (s *Storage) Close() error {
	return nil
}

// ListBlocks returns persisted block records whose file name is the hex hash
// of the decoded block. chainstate, pending writes, and non-hash names are
// skipped. A file that does not decode, or whose hash does not match its name,
// is left on disk and omitted. Encryption is not a block inventory: those
// stores return no side-branch records rather than treating ciphertext as blocks.
func (s *Storage) ListBlocks() ([]*block.Block, error) {
	if s == nil {
		return nil, fmt.Errorf("storage is nil")
	}
	if s.enableEncryption {
		return nil, nil
	}
	entries, err := os.ReadDir(s.dataDir)
	if err != nil {
		return nil, fmt.Errorf("list block directory: %w", err)
	}
	blocks := make([]*block.Block, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !hexBlockName(name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dataDir, name))
		if err != nil {
			continue
		}
		var decoded block.Block
		if err := json.Unmarshal(data, &decoded); err != nil {
			continue
		}
		if decoded.Header == nil || hex.EncodeToString(decoded.CalculateHash()) != name {
			continue
		}
		blocks = append(blocks, &decoded)
	}
	return blocks, nil
}

func hexBlockName(name string) bool {
	if len(name) != 64 {
		return false
	}
	for _, r := range name {
		if !unicode.Is(unicode.ASCII_Hex_Digit, r) {
			return false
		}
	}
	return true
}

// RemoveBlockFile deletes one block body. It refuses chainstate and pending files.
func (s *Storage) RemoveBlockFile(hexName string) error {
	if !hexBlockName(hexName) {
		return fmt.Errorf("refusing to remove %q", hexName)
	}
	err := os.Remove(filepath.Join(s.dataDir, hexName))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// BlockFileSizes returns persisted block bodies. Pending files are excluded.
func (s *Storage) BlockFileSizes() (map[string]int64, error) {
	entries, err := os.ReadDir(s.dataDir)
	if err != nil {
		return nil, err
	}
	sizes := make(map[string]int64)
	for _, entry := range entries {
		name := entry.Name()
		if !hexBlockName(name) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		sizes[name] = info.Size()
	}
	return sizes, nil
}

func (s *Storage) admitBytes(name string, newSize int64) error {
	if s.maxDataBytes <= 0 && s.minFreeBytes <= 0 {
		return nil
	}
	entries, err := os.ReadDir(s.dataDir)
	if err != nil {
		return err
	}
	var used int64
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if entry.Name() == name || len(entry.Name()) >= 9 && entry.Name()[:9] == ".pending-" {
			continue
		}
		used += info.Size()
	}
	if s.maxDataBytes > 0 && used+newSize > s.maxDataBytes {
		return fmt.Errorf("%w: data directory would exceed %d bytes", ErrOperationalCapacity, s.maxDataBytes)
	}
	if s.minFreeBytes > 0 {
		var stat syscall.Statfs_t
		if err := syscall.Statfs(s.dataDir, &stat); err != nil {
			return err
		}
		free := int64(stat.Bavail) * int64(stat.Bsize)
		if free < s.minFreeBytes {
			return fmt.Errorf("%w: filesystem has %d bytes free, minimum %d", ErrOperationalCapacity, free, s.minFreeBytes)
		}
	}
	return nil
}

// writeJSONAtomic leaves the previous committed file intact if encoding or writing fails.
func (s *Storage) writeJSONAtomic(name string, value interface{}) error {
	file, err := os.CreateTemp(s.dataDir, ".pending-*")
	if err != nil {
		return err
	}
	path := file.Name()
	defer os.Remove(path)
	defer file.Close()
	if err := json.NewEncoder(file).Encode(value); err != nil {
		return fmt.Errorf("encode %s: %w", name, err)
	}
	if err := file.Sync(); err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if err := s.admitBytes(name, info.Size()); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	dir, err := os.Open(s.dataDir)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := os.Rename(path, filepath.Join(s.dataDir, name)); err != nil {
		return err
	}
	if err := dir.Sync(); err != nil {
		return fmt.Errorf("%w: %v", ErrReplacementDurabilityUnknown, err)
	}
	return nil
}

// CountBlockRecords includes corrupt records so missing metadata cannot reset history.
func (s *Storage) CountBlockRecords() (int, error) {
	sizes, err := s.BlockFileSizes()
	return len(sizes), err
}

// CheckCapacity reports local write capacity without mutating storage.
func (s *Storage) CheckCapacity() error { return s.admitBytes("", 1) }
