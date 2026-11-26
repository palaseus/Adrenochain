package storage

import (
	"fmt"
	"github.com/palaseus/adrenochain/pkg/block"
)

// StorageInterface defines the common interface for all storage implementations
type StorageInterface interface {
	// Block operations
	StoreBlock(b *block.Block) error
	GetBlock(hash []byte) (*block.Block, error)

	// Chain state operations
	StoreChainState(state *ChainState) error
	GetChainState() (*ChainState, error)

	// Key-value operations
	Write(key []byte, value []byte) error
	Read(key []byte) ([]byte, error)
	Delete(key []byte) error
	Has(key []byte) (bool, error)

	// Utility operations
	Close() error
}

// StorageType represents the type of storage backend
type StorageType string

const (
	StorageTypeFile    StorageType = "file"
	StorageTypeLevelDB StorageType = "leveldb"
)

// StorageFactory creates storage instances based on configuration
type StorageFactory struct {
	// MaxDataBytes and MinFreeBytes apply to file storage. Zero disables the check.
	MaxDataBytes int64
	MinFreeBytes int64
}

// NewStorageFactory creates a new storage factory
func NewStorageFactory() *StorageFactory {
	return &StorageFactory{}
}

// CreateStorage creates a storage instance based on the specified type
func (f *StorageFactory) CreateStorage(storageType StorageType, dataDir string) (StorageInterface, error) {
	switch storageType {
	case StorageTypeLevelDB:
		if f.MaxDataBytes > 0 || f.MinFreeBytes > 0 {
			return nil, fmt.Errorf("LevelDB is experimental: operational capacity limits are unsupported; select file storage")
		}
		config := DefaultLevelDBStorageConfig().WithDataDir(dataDir)
		return NewLevelDBStorage(config)
	case StorageTypeFile:
		fallthrough
	default:
		config := DefaultStorageConfig().WithDataDir(dataDir)
		config.MaxDataBytes = f.MaxDataBytes
		config.MinFreeBytes = f.MinFreeBytes
		return NewStorage(config)
	}
}
