//go:build go1.20

package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	stdnet "net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/palaseus/adrenochain/pkg/api"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/logger"
	"github.com/palaseus/adrenochain/pkg/mempool"
	"github.com/palaseus/adrenochain/pkg/miner"
	"github.com/palaseus/adrenochain/pkg/monitoring"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	netpkg "github.com/palaseus/adrenochain/pkg/net"
	proto_net "github.com/palaseus/adrenochain/pkg/proto/net"
	"github.com/palaseus/adrenochain/pkg/storage"
	nodesync "github.com/palaseus/adrenochain/pkg/sync"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/palaseus/adrenochain/pkg/version"
	"github.com/palaseus/adrenochain/pkg/wallet"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"google.golang.org/protobuf/proto"
)

var (
	configFile         string
	port               int
	listenIP           string
	mining             bool
	network            string
	walletFile         string
	passphrase         string
	dataDirFlag        string
	dataBudget         int64
	minFreeBytes       int64
	controlAddr        string
	txEventsPath       string
	noDiscovery        bool
	peerAddrs          []string
	advertiseAddresses []string
	coinbaseScriptHex  string
	mineInterval       time.Duration
	difficultyFactor   float64
	retargetInterval   uint64
	targetBlockTime    time.Duration
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "adrenochain",
		Short: "adrenochain - A modular blockchain implementation in Go",
		Long: `adrenochain is a modular blockchain implementation written in Go.
It features proof-of-work consensus, P2P networking, transaction mempool,
and wallet functionality.`,
		RunE: runNode,
	}

	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "config file (default is ./config.yaml)")
	rootCmd.PersistentFlags().IntVar(&port, "port", 0, "network port (0 for random)")
	rootCmd.PersistentFlags().StringVar(&listenIP, "listen-ip", "127.0.0.1", "P2P IPv4 bind address; 0.0.0.0 is an explicit public bind")
	rootCmd.PersistentFlags().BoolVar(&mining, "mining", false, "enable mining")
	rootCmd.PersistentFlags().StringVar(&network, "network", "devnet", "network profile: devnet, custom, or native-v2")
	rootCmd.PersistentFlags().StringVar(&walletFile, "wallet-file", "wallet.dat", "path to wallet file")
	rootCmd.PersistentFlags().StringVar(&passphrase, "passphrase", "", "passphrase for wallet encryption")
	rootCmd.PersistentFlags().StringVar(&dataDirFlag, "data-dir", "", "blockchain data directory")
	rootCmd.PersistentFlags().Int64Var(&dataBudget, "data-budget-bytes", 1<<30, "operational data-directory budget; 0 disables it; not a consensus rule")
	rootCmd.PersistentFlags().Int64Var(&minFreeBytes, "min-free-bytes", 64<<20, "refuse writes below this free space; 0 disables it; not a consensus rule")
	rootCmd.PersistentFlags().StringVar(&txEventsPath, "tx-events", "", "optional local experiment lifecycle journal; includes no private keys")
	rootCmd.PersistentFlags().StringVar(&controlAddr, "control", "", "loopback diagnostic and node control address")
	rootCmd.PersistentFlags().BoolVar(&noDiscovery, "no-discovery", false, "disable mDNS; the supported node has no Kademlia DHT")
	rootCmd.PersistentFlags().StringSliceVar(&advertiseAddresses, "advertise-address", nil, "explicit advertised P2P multiaddr, for controlled proxies or mapped deployment")
	rootCmd.PersistentFlags().StringSliceVar(&peerAddrs, "peer", nil, "explicit bootstrap multiaddr")
	rootCmd.PersistentFlags().StringVar(&coinbaseScriptHex, "coinbase-script-hex", "", "hex scriptPubKey for mined coinbase outputs")
	rootCmd.PersistentFlags().DurationVar(&mineInterval, "mine-interval", 0, "miner tick interval override")
	rootCmd.PersistentFlags().Float64Var(&difficultyFactor, "difficulty-factor", 0, "custom-network difficulty adjustment factor")
	rootCmd.PersistentFlags().Uint64Var(&retargetInterval, "retarget-interval", 0, "custom-network retarget interval in blocks")
	rootCmd.PersistentFlags().DurationVar(&targetBlockTime, "target-block-time", 0, "custom-network target block time")

	// Add subcommands
	rootCmd.AddCommand(createV2DevCmd())
	rootCmd.AddCommand(createWalletCmd())
	rootCmd.AddCommand(createTransactionCmd())
	rootCmd.AddCommand(getBalanceCmd())
	rootCmd.AddCommand(getBlockchainInfoCmd())
	rootCmd.AddCommand(getSafeInfoCmd()) // Add new safe command

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// selectedProtocolName reports the protocol for the selected network profile
// without changing any network identifier or consensus rule.
func selectedProtocolName(network string) string {
	if network == "native-v2" {
		return nativev2.ProtocolID
	}
	return version.Protocol
}

func runNode(cmd *cobra.Command, args []string) error {
	// Load configuration
	if err := loadConfig(); err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Println("Starting adrenochain node...")
	fmt.Printf("Software: %s\n", version.Software)
	// Report the selected protocol profile honestly. Native V2 is a separate
	// experimental network; do not mislabel it as native-v1. No network
	// identifier, encoding, genesis, or consensus rule is changed.
	fmt.Printf("Protocol: %s\n", selectedProtocolName(network))
	fmt.Printf("Release: %s\n", version.Release)
	fmt.Printf("Network profile: %s\n", network)
	fmt.Printf("Port: %d\n", port)
	fmt.Printf("Mining: %t\n", mining)
	fmt.Printf("Data budget bytes: %d\n", dataBudget)
	fmt.Printf("Min free bytes: %d\n", minFreeBytes)

	// Create blockchain components
	storageFactory := storage.NewStorageFactory()
	storageFactory.MaxDataBytes = dataBudget
	storageFactory.MinFreeBytes = minFreeBytes

	// Determine storage type from config or use default
	storageType := storage.StorageTypeFile // Default to file storage
	configDBType := viper.GetString("storage.db_type")

	if configDBType == "leveldb" {
		storageType = storage.StorageTypeLevelDB
	}

	dataDir := viper.GetString("storage.data_dir")
	if dataDirFlag != "" {
		dataDir = dataDirFlag
	}
	if dataDir == "" {
		dataDir = "./data"
	}

	nodeStorage, err := storageFactory.CreateStorage(storageType, dataDir)
	if err != nil {
		return fmt.Errorf("failed to create storage: %w", err)
	}
	defer nodeStorage.Close()

	chainConfig := chain.DefaultChainConfig()
	consensusConfig := consensus.DefaultConsensusConfig()
	switch network {
	case "devnet":
		if difficultyFactor != 0 || retargetInterval != 0 || targetBlockTime != 0 {
			return fmt.Errorf("devnet rejects consensus overrides; use --network custom")
		}
	case "custom":
		if difficultyFactor != 0 {
			consensusConfig.DifficultyAdjustmentFactor = difficultyFactor
		}
		if retargetInterval != 0 {
			consensusConfig.DifficultyAdjustmentInterval = retargetInterval
		}
		if targetBlockTime != 0 {
			consensusConfig.TargetBlockTime = targetBlockTime
		}
		if err := consensusConfig.Validate(); err != nil {
			return fmt.Errorf("custom network: %w", err)
		}
		fmt.Println("Custom network: consensus overrides change NetworkDigest and are not the devnet profile")
	case "native-v2":
		if difficultyFactor != 0 || retargetInterval != 0 || targetBlockTime != 0 {
			return fmt.Errorf("native-v2 rejects consensus overrides")
		}
		program, err := hex.DecodeString(coinbaseScriptHex)
		if err != nil || len(program) != txv2.LegacyScriptLen {
			return fmt.Errorf("native-v2 requires --coinbase-script-hex of 20 bytes")
		}
		chainConfig.MonetaryPolicy = nativev2.Policy()
		chainConfig.V2CoinbaseProgram = program
		fmt.Println("Native V2: experimental profile. It is not the frozen devnet and it is not a release.")
	default:
		return fmt.Errorf("network profile %q is not configured; use devnet, custom, or native-v2", network)
	}
	if err := refuseForeignStore(dataDir, network, chainConfig, consensusConfig); err != nil {
		return err
	}
	chain, err := chain.NewChain(chainConfig, consensusConfig, nodeStorage)
	if err != nil {
		return fmt.Errorf("failed to create chain: %w", err)
	}
	if err := writeStoreProfile(dataDir, network, chain.NetworkID()); err != nil {
		return err
	}
	fmt.Printf("NetworkDigest: %x\n", chain.NetworkID())
	fmt.Printf("Peer identity file: %s\n", filepath.Join(dataDir, "p2p.key"))

	mempoolConfig := mempool.DefaultMempoolConfig()
	txPool := mempool.NewMempool(mempoolConfig)
	if txEventsPath != "" {
		journal, err := os.OpenFile(txEventsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return fmt.Errorf("transaction journal: %w", err)
		}
		defer journal.Close()
		session := fmt.Sprintf("%d-%d", time.Now().UnixNano(), os.Getpid())
		txPool.SetLifecycleObserver(func(event mempool.LifecycleEvent) {
			record := struct {
				Session string `json:"session"`
				mempool.LifecycleEvent
			}{session, event}
			if err := json.NewEncoder(journal).Encode(record); err != nil {
				fmt.Fprintf(os.Stderr, "LIFECYCLE_WRITE_FAILED %v\n", err)
			}
		})
	}

	// Admission uses the chain UTXO set, including its network identity.
	txPool.SetUTXOSet(chain.UTXOSet)
	txPool.SetPublicationGuard(chain.PublicationError)
	var net *netpkg.Network
	var txRelay *nodesync.TxRelay
	announcements := make(chan []byte, 128)
	announceTx := func(raw []byte) {
		select {
		case announcements <- append([]byte(nil), raw...):
		default:
			fmt.Fprintln(os.Stderr, "TX_PROPAGATION_QUEUE_FULL; local acceptance retained")
		}
	}
	relay := &relayPool{pool: txPool, publish: announceTx}

	chain.SetCanonicalObserver(relay)

	minerConfig := miner.DefaultMinerConfig()
	minerConfig.MiningEnabled = mining
	minerConfig.CoinbaseAddress = "miner_reward"
	if coinbaseScriptHex != "" {
		script, err := hex.DecodeString(coinbaseScriptHex)
		if err != nil || len(script) == 0 {
			return fmt.Errorf("coinbase script hex is invalid")
		}
		minerConfig.CoinbaseAddress = string(script)
	}
	if mineInterval > 0 {
		minerConfig.BlockTime = mineInterval
	}
	miner := miner.NewMiner(chain, txPool, minerConfig, consensusConfig)

	if !cmd.Flags().Changed("listen-ip") {
		if configured := strings.TrimSpace(viper.GetString("network.listen_ip")); configured != "" {
			listenIP = configured
		}
	}
	networkConfig := netpkg.DefaultNetworkConfig()
	networkConfig.ListenPort = port
	networkConfig.AdvertiseAddresses = append([]string(nil), advertiseAddresses...)
	networkConfig.ListenIP = listenIP
	networkConfig.EnableMDNS = !noDiscovery
	networkConfig.DisableDiscovery = noDiscovery
	networkConfig.IdentityPath = filepath.Join(dataDir, "p2p.key")
	networkConfig.MaxPeers = 50
	if len(peerAddrs) > 0 {
		networkConfig.BootstrapPeers = append([]string(nil), peerAddrs...)
	}
	var workSync *nodesync.WorkSync
	var incremental *nodesync.Incremental
	networkConfig.BeforeBootstrap = func(h host.Host) {
		workSync = nodesync.NewWorkSync(h, chain)
		incremental = nodesync.NewIncremental(h, chain, nil, filepath.Join(dataDir, "sync-progress-v2.json"))
		txRelay = nodesync.NewTxRelay(h, func(raw []byte) error {
			if err := chain.PublicationError(); err != nil {
				return err
			}
			_, err := acceptNetworkTransaction(txPool, raw)
			return err
		})
	}

	net, err = netpkg.NewNetwork(networkConfig, chain, txPool)
	if err != nil {
		return fmt.Errorf("failed to create network: %w", err)
	}

	// Set up logging
	logger := setupLogger()

	// Set up monitoring service
	var monitoringService *monitoring.Service
	if viper.GetBool("monitoring.enabled") {
		monitoringConfig := createMonitoringConfig()
		monitoringService = monitoring.NewService(monitoringConfig, chain, txPool, net)

		// Start monitoring service
		if err := monitoringService.Start(); err != nil {
			logger.Error("Failed to start monitoring service: %v", err)
		} else {
			logger.Info("Monitoring service started")
			logger.Info("Metrics endpoint: %s", monitoringService.GetMetricsEndpoint())
			logger.Info("Health endpoint: %s", monitoringService.GetHealthEndpoint())
			if prometheusEndpoint := monitoringService.GetPrometheusEndpoint(); prometheusEndpoint != "" {
				logger.Info("Prometheus endpoint: %s", prometheusEndpoint)
			}
		}

		// Set up mining callback for monitoring
		miner.SetOnBlockMined(func(minedBlock *block.Block) {
			if raw, err := json.Marshal(minedBlock); err == nil {
				if err := net.PublishBlock(raw); err != nil {
					logger.Error("failed to publish mined block: %v", err)
				}
			}
			// Update mining metrics when a block is successfully mined
			monitoringService.GetMetrics().UpdateBlocksMined(1)
			monitoringService.GetMetrics().UpdateBlockHeight(int64(minedBlock.Header.Height))
			monitoringService.GetMetrics().UpdateLastBlockTime(minedBlock.Header.Timestamp)

			// Update difficulty metrics
			monitoringService.GetMetrics().UpdateChainDifficulty(float64(minedBlock.Header.Difficulty))

			// Update transaction metrics
			txnCount := len(minedBlock.Transactions)
			if txnCount > 0 {
				monitoringService.GetMetrics().UpdateTotalTxns(int64(txnCount))
				monitoringService.GetMetrics().UpdateAvgTxnPerBlock(float64(txnCount))
			}

			// Update block size metrics
			blockSize := int64(len(minedBlock.Transactions) * 256) // Rough estimate
			monitoringService.GetMetrics().UpdateAvgBlockSize(blockSize)

			// Log the successful mining
			logger.Info("Block successfully mined and added to chain: Height=%d, Hash=%x, Transactions=%d",
				minedBlock.Header.Height, minedBlock.CalculateHash(), txnCount)
		})
	}

	// Set up network message handlers
	blockSub, err := net.SubscribeToBlocks()
	if err != nil {
		logger.Error("Failed to subscribe to blocks: %v", err)
		return fmt.Errorf("failed to subscribe to blocks: %w", err)
	}
	defer blockSub.Cancel() // Ensure subscription is cancelled on shutdown

	// Create context for goroutines
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	propagationDone := make(chan struct{})
	go func() {
		defer close(propagationDone)
		for {
			select {
			case <-ctx.Done():
				return
			case raw := <-announcements:
				_ = net.PublishTransaction(raw)
				delivery, cancel := context.WithTimeout(ctx, 2*time.Second)
				for _, id := range net.ConnectedPeers() {
					if delivery.Err() != nil {
						break
					}
					_ = txRelay.Announce(delivery, id, raw)
				}
				cancel()
			}
		}
	}()

	// Enhanced block processing with better monitoring integration
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				msg, err := blockSub.Next(net.GetContext())
				if err != nil {
					if err == context.Canceled {
						return
					}
					logger.Error("Error receiving block: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementNetworkErrors()
					}
					continue
				}

				var networkMsg proto_net.Message
				if err := proto.Unmarshal(msg.Data, &networkMsg); err != nil {
					logger.Error("Failed to unmarshal network message for block: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}

				// Verify message signature
				sender, err := peer.IDFromBytes(networkMsg.FromPeerId)
				if err != nil {
					logger.Error("Error reading block sender: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
				pubKey, err := sender.ExtractPublicKey()
				if err != nil {
					logger.Error("Error extracting public key for block message: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
				tempMsg := proto.Clone(&networkMsg).(*proto_net.Message)
				tempMsg.Signature = nil // Clear the signature for verification
				dataToVerify, err := proto.Marshal(tempMsg)
				if err != nil {
					logger.Error("Error marshaling block message for verification: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
				verified, err := pubKey.Verify(dataToVerify, networkMsg.Signature)
				if err != nil {
					logger.Error("Error verifying block message signature: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
				if !verified {
					logger.Error("Invalid block message signature from %s", sender.String())
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}

				// Handle block message content
				switch content := networkMsg.Content.(type) {
				case *proto_net.Message_BlockMessage:
					// Record block processing start time for metrics
					startTime := time.Now()
					accepted, err := acceptNetworkBlock(chain, content.BlockMessage.BlockData)
					if err != nil {
						logger.Error("Failed to add received block: %v", err)
						if monitoringService != nil {
							if accepted == nil {
								monitoringService.GetMetrics().IncrementValidationErrors()
							} else {
								monitoringService.GetMetrics().IncrementRejectedBlocks()
								monitoringService.GetMetrics().IncrementErrors()
							}
						}
						continue
					}
					block := *accepted
					logger.Info("Received block from network: %s", block.String())
					if monitoringService != nil {
						monitoringService.GetMetrics().UpdateTotalBlocks(int64(chain.GetHeight() + 1))
						monitoringService.GetMetrics().UpdateBlockHeight(int64(chain.GetHeight()))
						monitoringService.GetMetrics().UpdateLastBlockTime(block.Header.Timestamp)

						processingTime := time.Since(startTime)
						monitoringService.GetMetrics().UpdateBlockProcessingTime(processingTime)

						txnCount := len(block.Transactions)
						if txnCount > 0 {
							monitoringService.GetMetrics().UpdateTotalTxns(int64(txnCount))
							monitoringService.GetMetrics().UpdateAvgTxnPerBlock(float64(txnCount))
						}

						blockSize := int64(len(block.Transactions) * 256)
						monitoringService.GetMetrics().UpdateAvgBlockSize(blockSize)
					}
				default:
					logger.Error("Received unknown message type for block subscription: %T", content)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
			}
		}
	}()

	txSub, err := net.SubscribeToTransactions()
	if err != nil {
		logger.Error("Failed to subscribe to transactions: %v", err)
		return fmt.Errorf("failed to subscribe to transactions: %w", err)
	}
	defer txSub.Cancel() // Ensure subscription is cancelled on shutdown

	// Enhanced transaction processing with better monitoring integration
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				msg, err := txSub.Next(net.GetContext())
				if err != nil {
					if err == context.Canceled {
						return
					}
					logger.Error("Error receiving transaction: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementNetworkErrors()
					}
					continue
				}

				var networkMsg proto_net.Message
				if err := proto.Unmarshal(msg.Data, &networkMsg); err != nil {
					logger.Error("Failed to unmarshal network message for transaction: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}

				// Verify message signature
				sender, err := peer.IDFromBytes(networkMsg.FromPeerId)
				if err != nil {
					logger.Error("Error reading transaction sender: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
				pubKey, err := sender.ExtractPublicKey()
				if err != nil {
					logger.Error("Error extracting public key for transaction message: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
				tempMsg := proto.Clone(&networkMsg).(*proto_net.Message)
				tempMsg.Signature = nil // Clear the signature for verification
				dataToVerify, err := proto.Marshal(tempMsg)
				if err != nil {
					logger.Error("Error marshaling transaction message for verification: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
				verified, err := pubKey.Verify(dataToVerify, networkMsg.Signature)
				if err != nil {
					logger.Error("Error verifying transaction message signature: %v", err)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
				if !verified {
					senderPeerID, err := peer.IDFromBytes(networkMsg.FromPeerId)
					if err != nil {
						logger.Error("Failed to get peer ID from bytes: %v", err)
						if monitoringService != nil {
							monitoringService.GetMetrics().IncrementValidationErrors()
						}
						continue
					}
					logger.Error("Invalid transaction message signature from %s", senderPeerID.String())
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}

				// Handle transaction message content
				switch content := networkMsg.Content.(type) {
				case *proto_net.Message_TransactionMessage:
					if chain.PublicationError() != nil {
						continue
					}
					startTime := time.Now()
					tx, err := acceptNetworkTransaction(txPool, content.TransactionMessage.TransactionData)
					if err != nil {
						logger.Error("Failed to add received transaction: %v", err)
						if monitoringService != nil {
							if tx == nil {
								monitoringService.GetMetrics().IncrementValidationErrors()
							} else {
								monitoringService.GetMetrics().IncrementRejectedTxns()
								monitoringService.GetMetrics().IncrementErrors()
							}
						}
					} else {
						logger.Info("Received transaction from network: %s", tx.String())
						if monitoringService != nil {
							// Update transaction metrics
							monitoringService.GetMetrics().UpdateTotalTxns(int64(txPool.GetTransactionCount()))
							monitoringService.GetMetrics().UpdatePendingTxns(int64(txPool.GetTransactionCount()))

							// Update transaction processing time
							processingTime := time.Since(startTime)
							monitoringService.GetMetrics().UpdateTxnProcessingTime(processingTime)
						}
					}
				default:
					logger.Error("Received unknown message type for transaction subscription: %T", content)
					if monitoringService != nil {
						monitoringService.GetMetrics().IncrementValidationErrors()
					}
					continue
				}
			}
		}
	}()

	if !viper.GetBool("monitoring.enabled") {
		miner.SetOnBlockMined(func(minedBlock *block.Block) {
			if raw, err := json.Marshal(minedBlock); err == nil && net != nil {
				if err := net.PublishBlock(raw); err != nil {
					logger.Error("failed to publish mined block: %v", err)
				}
			}
			logger.Info("Block mined: Height=%d Hash=%x", minedBlock.Header.Height, minedBlock.CalculateHash())
		})
	}
	if workSync != nil {
		var inflight sync.Map
		pullPeer := func(id peer.ID) {
			if _, loaded := inflight.LoadOrStore(id, struct{}{}); loaded {
				return
			}
			defer inflight.Delete(id)
			err := incremental.Pull(ctx, id)
			if nodesync.Unsupported(err) {
				err = workSync.Pull(ctx, id)
			}
			if err != nil && err != nodesync.ErrIncompatibleNetwork && err != nodesync.ErrBackoff {
				logger.Warn("work sync from %s: %v", id.String(), err)
			}
		}
		net.SetOnConnected(func(id peer.ID) {
			go pullPeer(id)
		})
		// Gossip can miss a block. One pull per peer runs at a time. A slow
		// peer must not block the others.
		go func() {
			// Each bidirectional idle poll consumes four frame charges.
			// Five seconds leaves headroom under the 64-charge peer window.
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					for _, id := range net.ConnectedPeers() {
						go pullPeer(id)
					}
				}
			}
		}()
	}
	if controlAddr != "" {
		bound, err := startControl(controlAddr, &controller{
			chain:      chain,
			pool:       txPool,
			miner:      miner,
			net:        net,
			announce:   announceTx,
			retransmit: txRelay.Retransmit,
		})
		if err != nil {
			return err
		}
		fmt.Printf("ADRENO_READY control=%s\n", bound)
		fmt.Printf("ADRENO_PEER %s\n", advertiseAddr(net.GetHost()))
		fmt.Printf("ADRENO_NETWORK %s\n", hex.EncodeToString(chain.NetworkID()))
	}

	// Start mining if enabled
	if mining {
		if err := miner.StartMining(); err != nil {
			return fmt.Errorf("failed to start mining: %w", err)
		}
		logger.Info("Mining started")

		// Update mining metrics
		if monitoringService != nil {
			monitoringService.GetMetrics().SetMiningEnabled(true)
		}
	}

	// Start API server if enabled
	var apiServer *api.Server
	if viper.GetBool("api.enabled") {
		apiAddr := controlBind(viper.GetString("api.listen_addr"), 8080)
		_, apiPortText, _ := stdnet.SplitHostPort(apiAddr)
		apiPort, _ := strconv.Atoi(apiPortText)

		// No supported wallet is connected to the diagnostic API. Leave Wallet nil
		// so wallet routes report service-unavailable instead of misleading empty
		// accounts or a zero authoritative balance. No signing route is exposed.
		apiConfig := &api.ServerConfig{
			Port:       apiPort,
			ListenAddr: apiAddr,
			Chain:      chain,
			Wallet:     nil,
		}

		apiServer = api.NewServer(apiConfig)

		// Start API server in background
		go func() {
			if err := apiServer.Start(); err != nil {
				logger.Error("API server error: %v", err)
			}
		}()

		logger.Info("API server started on %s", apiAddr)
	}

	// Start periodic status updates with enhanced monitoring
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				bestBlock := chain.GetBestBlock()
				peerCount := len(net.GetPeers())
				mempoolCount := txPool.GetTransactionCount()

				if bestBlock != nil && bestBlock.Header != nil {
					logger.Info("Status: Height=%d, Hash=%x, Peers=%d, Mempool=%d",
						chain.GetHeight(),
						bestBlock.CalculateHash(),
						peerCount,
						mempoolCount)
				} else {
					logger.Info("Status: Height=%d, Peers=%d, Mempool=%d",
						chain.GetHeight(),
						peerCount,
						mempoolCount)
				}

				// Update network metrics
				if monitoringService != nil {
					monitoringService.GetMetrics().UpdateConnectedPeers(int64(peerCount))
					monitoringService.GetMetrics().UpdatePendingTxns(int64(mempoolCount))

					// Update chain size metrics
					if bestBlock != nil {
						monitoringService.GetMetrics().UpdateChainSize(int64(chain.GetHeight() * 1024)) // Rough estimate
					}
				}
			}
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Shutting down adrenochain node...")

	// Cancel context to stop all goroutines
	cancel()

	// Cleanup
	if mining {
		miner.StopMining()
		// Update mining metrics on shutdown
		if monitoringService != nil {
			monitoringService.GetMetrics().SetMiningEnabled(false)
		}
	}
	miner.Close()
	net.Close()
	<-propagationDone

	// Stop monitoring service if it was started
	if monitoringService != nil {
		logger.Info("Stopping monitoring service...")
		if err := monitoringService.Stop(); err != nil {
			logger.Error("Failed to stop monitoring service: %v", err)
		} else {
			logger.Info("Monitoring service stopped successfully")
		}
	}

	// Close API server if it was started
	if apiServer != nil {
		// Note: The API server doesn't have a Close method yet, but we could add one if needed
		logger.Info("API server stopped")
	}

	logger.Info("adrenochain node stopped")
	return nil
}

func loadConfig() error {
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	return nil
}

func createWalletCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "wallet",
		Short: "Create or load a wallet",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Create storage for wallet
			walletStorageConfig := storage.DefaultStorageConfig().WithDataDir("./wallet_data")
			walletStorage, err := storage.NewStorage(walletStorageConfig)
			if err != nil {
				return fmt.Errorf("failed to create wallet storage: %w", err)
			}
			defer walletStorage.Close()

			walletConfig := wallet.DefaultWalletConfig()
			walletConfig.WalletFile = walletFile
			walletConfig.Passphrase = passphrase

			us := utxo.NewUTXOSet() // Still a dummy UTXOSet for CLI commands
			wallet, err := wallet.NewWallet(walletConfig, us, walletStorage)
			if err != nil {
				return fmt.Errorf("failed to create/load wallet: %w", err)
			}

			// Save the wallet after creation/loading (important for new wallets)
			if err := wallet.Save(); err != nil {
				return fmt.Errorf("failed to save wallet: %w", err)
			}

			account := wallet.GetDefaultAccount()
			fmt.Printf("Wallet created/loaded successfully!\n")
			fmt.Printf("Default account address: %s\n", account.Address)
			fmt.Printf("Public key: %x\n", account.PublicKey)
			fmt.Println("Development wallet only. It is not bound to a network until send is given --network-digest.")
			fmt.Println("Private key material stays in the local wallet file and is not printed.")

			return nil
		},
	}
}

func createTransactionCmd() *cobra.Command {
	var from, to, networkDigest string
	var amount, fee uint64

	cmd := &cobra.Command{
		Use:   "send",
		Short: "Construct a development transaction locally",
		RunE: func(cmd *cobra.Command, args []string) error {
			rawNetwork, err := hex.DecodeString(networkDigest)
			if err != nil || len(rawNetwork) != 32 {
				return fmt.Errorf("send requires --network-digest of the target development network")
			}
			// Create storage for wallet
			walletStorageConfig := storage.DefaultStorageConfig().WithDataDir("./wallet_data")
			walletStorage, err := storage.NewStorage(walletStorageConfig)
			if err != nil {
				return fmt.Errorf("failed to create wallet storage: %w", err)
			}
			defer walletStorage.Close()

			walletConfig := wallet.DefaultWalletConfig()
			walletConfig.WalletFile = walletFile
			walletConfig.Passphrase = passphrase

			us := utxo.NewUTXOSet()
			if err := us.BindNetwork(rawNetwork); err != nil {
				return fmt.Errorf("failed to bind development network: %w", err)
			}
			wallet, err := wallet.NewWallet(walletConfig, us, walletStorage)
			if err != nil {
				return fmt.Errorf("failed to load wallet: %w", err)
			}

			tx, err := wallet.CreateTransaction(from, to, amount, fee)
			if err != nil {
				return fmt.Errorf("failed to create transaction: %w", err)
			}

			// Save the wallet after transaction (to update nonce)
			if err := wallet.Save(); err != nil {
				return fmt.Errorf("failed to save wallet: %w", err)
			}

			fmt.Printf("Transaction constructed locally. It was not submitted.\n")
			fmt.Printf("Hash: %x\n", tx.Hash)
			fmt.Printf("From: %s\n", from)
			fmt.Printf("To: %s\n", to)
			fmt.Printf("Amount: %d\n", amount)
			fmt.Printf("Fee: %d\n", fee)
			fmt.Printf("NetworkDigest: %x\n", rawNetwork)
			fmt.Println("Submit it through the node that serves this NetworkDigest. This command does not broadcast.")

			return nil
		},
	}

	cmd.Flags().StringVar(&from, "from", "", "sender address")
	cmd.Flags().StringVar(&to, "to", "", "recipient address")
	cmd.Flags().StringVar(&networkDigest, "network-digest", "", "required 32-byte NetworkDigest hex of the target development network")
	cmd.Flags().Uint64Var(&amount, "amount", 0, "amount to send")
	cmd.Flags().Uint64Var(&fee, "fee", 0, "transaction fee")

	cmd.MarkFlagRequired("from")
	cmd.MarkFlagRequired("to")
	cmd.MarkFlagRequired("amount")

	return cmd
}

func getBalanceCmd() *cobra.Command {
	var address string

	cmd := &cobra.Command{
		Use:   "balance",
		Short: "Refuse a local balance that is not chain state",
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("balance does not read chain state; use devnet-txwork balance against the node diagnostic for this development network")
		},
	}

	cmd.Flags().StringVar(&address, "address", "", "account address")
	cmd.MarkFlagRequired("address")

	return cmd
}

func getBlockchainInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Get blockchain information",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load configuration to determine storage type
			if err := loadConfig(); err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			// Create storage using factory
			storageFactory := storage.NewStorageFactory()

			// Determine storage type from config or use default
			storageType := storage.StorageTypeFile // Default to file storage
			configDBType := viper.GetString("storage.db_type")
			if configDBType == "leveldb" {
				storageType = storage.StorageTypeLevelDB
			}

			dataDir := viper.GetString("storage.data_dir")
			if dataDir == "" {
				dataDir = "./data"
			}

			// Create storage
			nodeStorage, err := storageFactory.CreateStorage(storageType, dataDir)
			if err != nil {
				return fmt.Errorf("failed to create storage: %w", err)
			}

			// MINIMAL APPROACH: Read chainstate directly without loading full chain
			fmt.Printf("Blockchain Information:\n")

			// Read chainstate directly
			chainState, err := nodeStorage.GetChainState()
			if err != nil {
				fmt.Printf("Height: 0 (No chain state found)\n")
				fmt.Printf("Best Block Hash: Not available\n")
			} else {
				fmt.Printf("Height: %d\n", chainState.Height)
				if len(chainState.BestBlockHash) > 0 {
					fmt.Printf("Best Block Hash: %x\n", chainState.BestBlockHash)
				} else {
					fmt.Printf("Best Block Hash: Not available\n")
				}
			}

			// Count block files
			blockCount := 0
			if entries, err := os.ReadDir(dataDir); err == nil {
				for _, entry := range entries {
					if !entry.IsDir() && len(entry.Name()) == 64 { // Block files are 64 chars
						blockCount++
					}
				}
			}
			fmt.Printf("Block Files: %d\n", blockCount)

			// Storage information
			fmt.Printf("Storage Type: %s\n", storageType)
			fmt.Printf("Data Directory: %s\n", dataDir)

			return nil
		},
	}
}

func getSafeInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "safe-info",
		Short: "Get safe blockchain information",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load configuration to determine storage type
			if err := loadConfig(); err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			// Create storage using factory
			storageFactory := storage.NewStorageFactory()

			// Determine storage type from config or use default
			storageType := storage.StorageTypeFile // Default to file storage
			configDBType := viper.GetString("storage.db_type")
			if configDBType == "leveldb" {
				storageType = storage.StorageTypeLevelDB
			}

			dataDir := viper.GetString("storage.data_dir")
			if dataDir == "" {
				dataDir = "./data"
			}

			// Create storage
			nodeStorage, err := storageFactory.CreateStorage(storageType, dataDir)
			if err != nil {
				return fmt.Errorf("failed to create storage: %w", err)
			}

			// MINIMAL APPROACH: Read chainstate directly without loading full chain
			fmt.Printf("Safe Blockchain Information:\n")

			// Read chainstate directly
			chainState, err := nodeStorage.GetChainState()
			if err != nil {
				fmt.Printf("Height: 0 (No chain state found)\n")
				fmt.Printf("Best Block Hash: Not available\n")
			} else {
				fmt.Printf("Height: %d\n", chainState.Height)
				if len(chainState.BestBlockHash) > 0 {
					fmt.Printf("Best Block Hash: %x\n", chainState.BestBlockHash)
				} else {
					fmt.Printf("Best Block Hash: Not available\n")
				}
			}

			// Count block files
			blockCount := 0
			if entries, err := os.ReadDir(dataDir); err == nil {
				for _, entry := range entries {
					if !entry.IsDir() && len(entry.Name()) == 64 { // Block files are 64 chars
						blockCount++
					}
				}
			}
			fmt.Printf("Block Files: %d\n", blockCount)

			// Storage information
			fmt.Printf("Storage Type: %s\n", storageType)
			fmt.Printf("Data Directory: %s\n", dataDir)

			return nil
		},
	}
}

// setupLogger creates and configures the logger based on configuration
func setupLogger() *logger.Logger {
	logLevel := logger.INFO
	if levelStr := viper.GetString("logging.level"); levelStr != "" {
		switch strings.ToLower(levelStr) {
		case "debug":
			logLevel = logger.DEBUG
		case "info":
			logLevel = logger.INFO
		case "warn":
			logLevel = logger.WARN
		case "error":
			logLevel = logger.ERROR
		}
	}

	logFormat := viper.GetString("logging.format")
	useJSON := strings.ToLower(logFormat) == "json"

	logFile := viper.GetString("logging.log_file")
	maxSize := viper.GetInt64("logging.max_size")
	maxBackups := viper.GetInt("logging.max_backups")

	// Set defaults if not specified
	if maxSize == 0 {
		maxSize = 100 * 1024 * 1024 // 100MB
	}
	if maxBackups == 0 {
		maxBackups = 5
	}

	logConfig := &logger.Config{
		Level:      logLevel,
		Prefix:     "adrenochain",
		UseJSON:    useJSON,
		LogFile:    logFile,
		MaxSize:    maxSize,
		MaxBackups: maxBackups,
	}

	return logger.NewLogger(logConfig)
}

// createMonitoringConfig creates monitoring configuration from viper settings
func controlBind(addr string, fallbackPort int) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return fmt.Sprintf("127.0.0.1:%d", fallbackPort)
	}
	host, port, err := stdnet.SplitHostPort(addr)
	if err != nil {
		return fmt.Sprintf("127.0.0.1:%d", fallbackPort)
	}
	// API, metrics, and health use this helper. A configured public host is
	// pulled back to loopback. The P2P listener is separate and defaults to
	// 127.0.0.1 unless --listen-ip is set.
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		host = "127.0.0.1"
	}
	if port == "" {
		port = strconv.Itoa(fallbackPort)
	}
	return stdnet.JoinHostPort(host, port)
}

func createMonitoringConfig() *monitoring.Config {
	metricsAddr := controlBind(viper.GetString("monitoring.metrics.listen_addr"), 9090)
	healthAddr := controlBind(viper.GetString("monitoring.health.listen_addr"), 8081)
	metricsPort := 9090
	healthPort := 8081
	if _, port, err := stdnet.SplitHostPort(metricsAddr); err == nil {
		if parsed, convErr := strconv.Atoi(port); convErr == nil {
			metricsPort = parsed
		}
	}
	if _, port, err := stdnet.SplitHostPort(healthAddr); err == nil {
		if parsed, convErr := strconv.Atoi(port); convErr == nil {
			healthPort = parsed
		}
	}

	// Parse intervals
	collectInterval := viper.GetDuration("monitoring.metrics.collect_interval")
	if collectInterval == 0 {
		collectInterval = 15 * time.Second
	}

	healthCheckInterval := viper.GetDuration("monitoring.health.check_interval")
	if healthCheckInterval == 0 {
		healthCheckInterval = 15 * time.Second
	}

	// Parse log level for monitoring
	monitoringLogLevel := logger.INFO
	if levelStr := viper.GetString("monitoring.logging.level"); levelStr != "" {
		switch strings.ToLower(levelStr) {
		case "debug":
			monitoringLogLevel = logger.DEBUG
		case "info":
			monitoringLogLevel = logger.INFO
		case "warn":
			monitoringLogLevel = logger.WARN
		case "error":
			monitoringLogLevel = logger.ERROR
		}
	}

	monitoringLogFormat := viper.GetString("monitoring.logging.format")
	monitoringUseJSON := strings.ToLower(monitoringLogFormat) == "json"

	monitoringLogFile := viper.GetString("monitoring.logging.log_file")
	monitoringMaxSize := viper.GetInt64("monitoring.logging.max_size")
	monitoringMaxBackups := viper.GetInt("monitoring.logging.max_backups")

	// Set defaults if not specified
	if monitoringMaxSize == 0 {
		monitoringMaxSize = 50 * 1024 * 1024 // 50MB
	}
	if monitoringMaxBackups == 0 {
		monitoringMaxBackups = 3
	}

	return &monitoring.Config{
		MetricsPort:         metricsPort,
		HealthPort:          healthPort,
		MetricsListenAddr:   metricsAddr,
		HealthListenAddr:    healthAddr,
		LogLevel:            monitoringLogLevel,
		LogJSON:             monitoringUseJSON,
		LogFile:             monitoringLogFile,
		MetricsPath:         "/metrics",
		HealthPath:          "/health",
		PrometheusPath:      "/prometheus",
		CollectInterval:     collectInterval,
		HealthCheckInterval: healthCheckInterval,
		EnablePrometheus:    viper.GetBool("monitoring.metrics.prometheus_enabled"),
	}
}
