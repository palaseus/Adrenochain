// Package config provides application configuration management.
package config

import (
	"os"
	"strconv"
	"time"
)

// Storage holds the storage configuration.
type Storage struct {
	DataDir         string
	Permissions     os.FileMode
	FieldName       string
	FilePermissions os.FileMode
}

// Consensus holds the consensus configuration.
type Consensus struct {
	TargetBlockTime              time.Duration
	DifficultyAdjustmentInterval uint64
	MaxDifficulty                uint64
	MinDifficulty                uint64
	DifficultyAdjustmentFactor   float64
	FinalityDepth                uint64
	CheckpointInterval           uint64
}

// Network holds the network configuration.
type Network struct {
	ListenPort        int
	BootstrapPeers    []string
	EnableMDNS        bool
	EnableRelay       bool
	MaxPeers          int
	ConnectionTimeout time.Duration
}

// Blockchain holds the blockchain configuration.
type Blockchain struct {
	GenesisBlockReward uint64
	MaxBlockSize       uint64
	MaxReorgDepth      uint64
}

// Config holds the application configuration.
type Config struct {
	AdminAPIAddress        string `mapstructure:"admin_api_address"`
	WebsocketsAdminAddress string `mapstructure:"websockets_admin_address"`
	RewardAddress          string `mapstructure:"reward_address"`
	ServerURL              string `mapstructure:"server_url,omitempty"`
	NodeKey                string `mapstructure:"node_key,omitempty"`
	SyncMode               string `mapstructure:"sync_mode,omitempty"`
	LogLevel               string `mapstructure:"log_level"`
	MetricsEnabled         bool   `mapstructure:"metrics_enabled"`
	AdminAPIEnabled        bool   `mapstructure:"admin_api_enabled"`
	DBPath                 string `mapstructure:"db_path"`
	DataDir                string `mapstructure:"data_dir"`
	LogFile                string `mapstructure:"log_file,omitempty"`
	RPCListenAddr          string `mapstructure:"rpc_listen_addr"`
	TxIndexerEnabled       bool   `mapstructure:"tx_indexer_enabled"`
	PruningEnabled         bool   `mapstructure:"pruning_enabled"`
	PruneEvery             uint64 `mapstructure:"prune_every_blocks"`
	GasPriceOracleURL      string `mapstructure:"gas_price_oracle_url"`
	ChainID                uint64 `mapstructure:"chain_id"`
	MinerEnabled           bool   `mapstructure:"miner_enabled"`
	MaxPending             int    `mapstructure:"max_pending_transactions"`
	MempoolSize            int    `mapstructure:"mempool_size"`

	// Storage configuration (embedded for convenience)
	Storage    Storage
	Consensus  Consensus
	Network    Network
	Blockchain Blockchain
}

// LoadEnvironmentVars loads configuration from environment variables.
func LoadEnvironmentVars(cfg *Config) error {
	if v := os.Getenv("ADMIN_API_ADDRESS"); v != "" {
		cfg.AdminAPIAddress = v
	}
	if v := os.Getenv("WEBSOCKETS_ADMIN_ADDRESS"); v != "" {
		cfg.WebsocketsAdminAddress = v
	}
	if v := os.Getenv("REWARD_ADDRESS"); v != "" {
		cfg.RewardAddress = v
	}
	if v := os.Getenv("SERVER_URL"); v != "" {
		cfg.ServerURL = v
	}
	if v := os.Getenv("NODE_KEY"); v != "" {
		cfg.NodeKey = v
	}
	if v := os.Getenv("SYNC_MODE"); v != "" {
		cfg.SyncMode = v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := os.Getenv("METRICS_ENABLED"); v != "" {
		cfg.MetricsEnabled = parseBool(v)
	}
	if v := os.Getenv("ADMIN_API_ENABLED"); v != "" {
		cfg.AdminAPIEnabled = parseBool(v)
	}
	if v := os.Getenv("DB_PATH"); v != "" {
		cfg.DBPath = v
	}
	if v := os.Getenv("DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv("LOG_FILE"); v != "" {
		cfg.LogFile = v
	}
	if v := os.Getenv("RPC_LISTEN_ADDR"); v != "" {
		cfg.RPCListenAddr = v
	}
	if v := os.Getenv("TX_INDEXER_ENABLED"); v != "" {
		cfg.TxIndexerEnabled = parseBool(v)
	}
	if v := os.Getenv("PRUNING_ENABLED"); v != "" {
		cfg.PruningEnabled = parseBool(v)
	}
	if v := os.Getenv("PRUNE_EVERY_BLOCKS"); v != "" {
		cfg.PruneEvery = parseUint64(v)
	}
	if v := os.Getenv("GAS_PRICE_ORACLE_URL"); v != "" {
		cfg.GasPriceOracleURL = v
	}
	if v := os.Getenv("CHAIN_ID"); v != "" {
		cfg.ChainID = parseUint64(v)
	}
	if v := os.Getenv("MINER_ENABLED"); v != "" {
		cfg.MinerEnabled = parseBool(v)
	}
	if v := os.Getenv("MAX_PENDING_TRANSACTIONS"); v != "" {
		cfg.MaxPending = parseInt(v)
	}
	if v := os.Getenv("MEMPOOL_SIZE"); v != "" {
		cfg.MempoolSize = parseInt(v)
	}

	// Set from environment variables if not already configured
	if cfg.Storage.DataDir == "" {
		cfg.Storage.DataDir = "/var/lib/gochain/data"
	}
	if cfg.Storage.Permissions == 0 {
		cfg.Storage.Permissions = 0755
	}
	if cfg.Network.ListenPort == 0 {
		cfg.Network.ListenPort = -1
	}
	if cfg.Network.BootstrapPeers == nil {
		cfg.Network.BootstrapPeers = []string{}
	}
	if cfg.Network.EnableMDNS == false && os.Getenv("ENABLE_MDNS") == "true" {
		cfg.Network.EnableMDNS = true
	}
	if cfg.Network.EnableRelay == false && os.Getenv("ENABLE_RELAY") == "true" {
		cfg.Network.EnableRelay = true
	}
	if cfg.Network.MaxPeers == 0 {
		cfg.Network.MaxPeers = parseInt("50")
	}
	if cfg.Network.ConnectionTimeout == 0 {
		cfg.Network.ConnectionTimeout = 30 * time.Second
	}

	return nil
}

func parseBool(v string) bool {
	if v == "true" || v == "True" || v == "TRUE" || v == "1" {
		return true
	}
	return false
}

func parseInt(v string) int {
	i, _ := strconv.Atoi(v)
	return i
}

func parseUint64(v string) uint64 {
	u, _ := strconv.ParseUint(v, 10, 64)
	return u
}

// DefaultSystemConfig provides default configuration values.
func DefaultSystemConfig() Config {
	return Config{
		ServerURL:         "ws://mainnet.infura.io/v3/your-api-key",
		SyncMode:          "full",
		LogLevel:          "info",
		MetricsEnabled:    true,
		AdminAPIEnabled:   true,
		DBPath:            "/var/lib/gochain/db",
		DataDir:           "/var/lib/gochain/data",
		LogFile:           "/var/log/gochain.log",
		RPCListenAddr:     ":8545",
		TxIndexerEnabled:  true,
		PruningEnabled:    true,
		PruneEvery:        100000,
		GasPriceOracleURL: "https://api.etherscan.io/api",
		ChainID:           1,
		MinerEnabled:      true,
		MaxPending:        10000,
		MempoolSize:       1000,

		// Embedded storage configuration
		Storage: Storage{
			DataDir:         "/var/lib/gochain/data",
			Permissions:     0755,
			FilePermissions: 0755,
			FieldName:       "",
		},
		Consensus: Consensus{
			TargetBlockTime:              12 * time.Second,
			DifficultyAdjustmentInterval: 2016,
			MaxDifficulty:                256,
			MinDifficulty:                1,
			// Integer exponents move only when the clamped time ratio reaches 2.
			// 1.1 keeps every adjustment at zero. 2 permits one doubling or halving.
			DifficultyAdjustmentFactor: 2,
			FinalityDepth:              10,
			CheckpointInterval:         262974,
		},
		Network: Network{
			ListenPort:        -1,
			BootstrapPeers:    []string{},
			EnableMDNS:        true,
			EnableRelay:       false,
			MaxPeers:          50,
			ConnectionTimeout: 30 * time.Second,
		},
		Blockchain: Blockchain{
			GenesisBlockReward: 5,
			MaxBlockSize:       1048576,
			MaxReorgDepth:      10,
		},
	}
}
