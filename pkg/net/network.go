package net

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"

	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/palaseus/adrenochain/pkg/chain"
	"github.com/palaseus/adrenochain/pkg/config"
	"github.com/palaseus/adrenochain/pkg/logger"
	"github.com/palaseus/adrenochain/pkg/mempool"
	proto_net "github.com/palaseus/adrenochain/pkg/proto/net"

	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
	"github.com/libp2p/go-libp2p/p2p/security/noise"
	"github.com/libp2p/go-libp2p/p2p/transport/tcp"
	"github.com/libp2p/go-libp2p/p2p/transport/websocket"
	"github.com/multiformats/go-multiaddr"
	"google.golang.org/protobuf/proto"
)

// Notifiee methods for network.Notifiee interface
func (n *Network) Connected(net network.Network, conn network.Conn) {
	peerID := conn.RemotePeer()

	// SECURITY FIX: Check if peer is blocked or blacklisted
	if n.isPeerBlocked(peerID) {
		if n.logger != nil {
			n.logger.Warn("Blocked peer attempted connection: %s", peerID.String())
		}
		conn.Close()
		return
	}

	// SECURITY FIX: Initialize or update peer reputation
	n.initializePeerReputation(peerID)

	if n.logger != nil {
		n.logger.Info("Connected to peer: %s at %s", peerID.String(), conn.RemoteMultiaddr().String())
	}
	n.mu.RLock()
	notify := n.onConnected
	n.mu.RUnlock()
	if notify != nil {
		go notify(peerID)
	}
}

// SetOnConnected registers a callback for a newly connected remote peer.
// The callback runs outside the notifier and must not block the host.
func (n *Network) SetOnConnected(fn func(peer.ID)) {
	if n == nil {
		return
	}
	n.mu.Lock()
	n.onConnected = fn
	n.mu.Unlock()
}

func (n *Network) Disconnected(net network.Network, conn network.Conn) {
	if n.logger != nil {
		n.logger.Info("Disconnected from peer: %s at %s", conn.RemotePeer().String(), conn.RemoteMultiaddr().String())
	}
}

func (n *Network) OpenedStream(net network.Network, s network.Stream) {
	if s != nil && s.Conn() != nil && n.logger != nil {
		n.logger.Debug("Opened stream from peer: %s", s.Conn().RemotePeer().String())
	}
}

func (n *Network) ClosedStream(net network.Network, s network.Stream) {
	if s != nil && s.Conn() != nil && n.logger != nil {
		n.logger.Debug("Closed stream from peer: %s", s.Conn().RemotePeer().String())
	}
}

func (n *Network) OpenedConn(net network.Network, conn network.Conn) {
	if conn != nil && n.logger != nil {
		n.logger.Debug("Opened connection to peer: %s", conn.RemotePeer().String())
	}
}

func (n *Network) ClosedConn(net network.Network, conn network.Conn) {
	if conn != nil && n.logger != nil {
		n.logger.Debug("Closed connection to peer: %s", conn.RemotePeer().String())
	}
}

func (n *Network) Listen(net network.Network, multiaddr multiaddr.Multiaddr) {
	if multiaddr != nil && n.logger != nil {
		n.logger.Info("Network listening on: %s", multiaddr.String())
	}
}

func (n *Network) ListenClose(net network.Network, multiaddr multiaddr.Multiaddr) {
	if multiaddr != nil && n.logger != nil {
		n.logger.Info("Network stopped listening on: %s", multiaddr.String())
	}
}

// HandlePeerFound is called when a new peer is found via mDNS
func (n *Network) HandlePeerFound(peerInfo peer.AddrInfo) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if _, found := n.peers[peerInfo.ID]; !found {
		if n.logger != nil {
			n.logger.Info("Discovered new peer: %s", peerInfo.ID.String())
		}

		// Check peer limit before adding
		if len(n.peers) >= n.config.MaxPeers {
			if n.logger != nil {
				n.logger.Warn("Skipping connection due to peer limit, peer: %s, max_peers: %d", peerInfo.ID.String(), n.config.MaxPeers)
			}
			return
		}

		n.peers[peerInfo.ID] = &PeerInfo{
			ID:        peerInfo.ID,
			Addrs:     peerInfo.Addrs,
			Connected: time.Now(),
			LastSeen:  time.Now(),
		}

		// Attempt to connect to the discovered peer
		go func() {
			if err := n.host.Connect(n.ctx, peerInfo); err != nil {
				if n.logger != nil {
					n.logger.Error("Failed to connect to discovered peer %s: %v", peerInfo.ID.String(), err)
				}
			}
		}()
	}
}

// Network represents the P2P network layer
type Network struct {
	mu             sync.RWMutex
	host           host.Host
	pubsub         *pubsub.PubSub
	blockTopic     *pubsub.Topic
	txTopic        *pubsub.Topic
	peers          map[peer.ID]*PeerInfo
	bootstrapPeers []multiaddr.Multiaddr
	config         *NetworkConfig
	ctx            context.Context
	cancel         context.CancelFunc
	chain          *chain.Chain
	mempool        *mempool.Mempool
	privKey        crypto.PrivKey // Private key of the host
	logger         *logger.Logger // Logger for structured logging

	// Performance improvements
	connectionPool   map[peer.ID]*ConnectionPool
	bandwidthLimiter *BandwidthLimiter
	messageQueue     chan *Message

	// SECURITY FIX: Peer reputation system
	peerReputation map[peer.ID]*PeerReputation
	blockedPeers   map[peer.ID]time.Time
	peerBlacklist  map[peer.ID]bool
	onConnected    func(peer.ID)

	bootstrapPaused atomic.Bool
	bootstrapDials  atomic.Uint64
}

// ConnectionPool manages connections to a peer
type ConnectionPool struct {
	connections []network.Conn
	maxConns    int
	mu          sync.RWMutex
}

// BandwidthLimiter controls bandwidth usage
type BandwidthLimiter struct {
	bytesPerSecond int64
	lastUpdate     time.Time
	bytesUsed      int64
	mu             sync.Mutex
}

// SECURITY FIX: PeerReputation tracks peer behavior and reputation
type PeerReputation struct {
	Score           float64   // Overall reputation score (0-100)
	GoodActions     int       // Number of good actions
	BadActions      int       // Number of bad actions
	LastSeen        time.Time // Last time peer was seen
	ConnectionCount int       // Number of connections
	MessageCount    int       // Total messages received
	InvalidMessages int       // Invalid messages received
	SpamCount       int       // Spam messages detected
	LastUpdate      time.Time // Last reputation update
	mu              sync.RWMutex
}

// SECURITY FIX: NewPeerReputation creates a new peer reputation tracker
func NewPeerReputation() *PeerReputation {
	return &PeerReputation{
		Score:      50.0, // Start with neutral reputation
		LastSeen:   time.Now(),
		LastUpdate: time.Now(),
	}
}

// SECURITY FIX: UpdateReputation updates peer reputation based on action
func (pr *PeerReputation) UpdateReputation(action string, isGood bool) {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.LastSeen = time.Now()
	pr.LastUpdate = time.Now()

	if isGood {
		pr.GoodActions++
		// Increase score for good actions
		pr.Score = pr.Score + 1.0
		if pr.Score > 100.0 {
			pr.Score = 100.0
		}
	} else {
		pr.BadActions++
		// Decrease score for bad actions
		pr.Score = pr.Score - 2.0 // Bad actions have more impact
		if pr.Score < 0.0 {
			pr.Score = 0.0
		}
	}

	// Update specific counters
	switch action {
	case "invalid_message":
		pr.InvalidMessages++
	case "spam":
		pr.SpamCount++
	case "valid_message":
		pr.MessageCount++
	}
}

// SECURITY FIX: GetReputationScore returns the current reputation score
func (pr *PeerReputation) GetReputationScore() float64 {
	pr.mu.RLock()
	defer pr.mu.RUnlock()
	return pr.Score
}

// SECURITY FIX: IsTrusted checks if peer is trusted based on reputation
func (pr *PeerReputation) IsTrusted() bool {
	pr.mu.RLock()
	defer pr.mu.RUnlock()
	return pr.Score >= 70.0 // Trust threshold
}

// SECURITY FIX: IsBlocked checks if peer should be blocked
func (pr *PeerReputation) IsBlocked() bool {
	pr.mu.RLock()
	defer pr.mu.RUnlock()
	return pr.Score <= 10.0 // Block threshold
}

// SECURITY FIX: isPeerBlocked checks if a peer is blocked or blacklisted
func (n *Network) isPeerBlocked(peerID peer.ID) bool {
	n.mu.RLock()
	defer n.mu.RUnlock()

	// Check blacklist
	if n.peerBlacklist[peerID] {
		return true
	}

	// Check temporary block
	if blockTime, exists := n.blockedPeers[peerID]; exists {
		if time.Since(blockTime) < 24*time.Hour { // 24 hour block
			return true
		}
		// Remove expired block
		delete(n.blockedPeers, peerID)
	}

	return false
}

// SECURITY FIX: initializePeerReputation initializes reputation for a new peer
func (n *Network) initializePeerReputation(peerID peer.ID) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if _, exists := n.peerReputation[peerID]; !exists {
		n.peerReputation[peerID] = NewPeerReputation()
	}
}

// SECURITY FIX: updatePeerReputation updates peer reputation based on behavior
func (n *Network) updatePeerReputation(peerID peer.ID, action string, isGood bool) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if reputation, exists := n.peerReputation[peerID]; exists {
		reputation.UpdateReputation(action, isGood)

		// Check if peer should be blocked
		if reputation.IsBlocked() {
			n.peerBlacklist[peerID] = true
			if n.logger != nil {
				n.logger.Warn("Peer blacklisted due to poor reputation: %s", peerID.String())
			}
		}
	}
}

// SECURITY FIX: getPeerReputation returns peer reputation score
func (n *Network) getPeerReputation(peerID peer.ID) float64 {
	n.mu.RLock()
	defer n.mu.RUnlock()

	if reputation, exists := n.peerReputation[peerID]; exists {
		return reputation.GetReputationScore()
	}
	return 50.0 // Default neutral score
}

// Message represents a network message
type Message struct {
	Type    string
	Data    []byte
	PeerID  peer.ID
	Timeout time.Duration
}

// PeerInfo holds information about a connected peer
type PeerInfo struct {
	ID        peer.ID
	Addrs     []multiaddr.Multiaddr
	Protocols []string
	Connected time.Time
	LastSeen  time.Time
}

// NetworkConfig holds configuration for the network
type NetworkConfig struct {
	ListenPort int
	// ListenIP is the IPv4 address for the TCP and websocket listeners.
	// Empty means 127.0.0.1. 0.0.0.0 is an explicit public bind.
	ListenIP           string
	BootstrapPeers     []string
	AdvertiseAddresses []string
	EnableMDNS         bool
	EnableRelay        bool
	MaxPeers           int
	ConnectionTimeout  time.Duration
	// DisableDiscovery turns off mDNS. The supported node does not run a
	// Kademlia DHT. Explicit bootstrap dials still run.
	DisableDiscovery bool
	// IdentityPath persists the libp2p key. Empty generates an ephemeral key.
	// Copying this file copies the peer identity.
	IdentityPath string
	// BootstrapInitialBackoff is the delay after a dial pass. Empty uses 2s.
	BootstrapInitialBackoff time.Duration
	// BootstrapMaxBackoff caps the retry delay. Empty uses 30s.
	BootstrapMaxBackoff time.Duration
	// BootstrapDialTimeout bounds one dial. Empty uses 3s.
	BootstrapDialTimeout time.Duration
	// BeforeBootstrap runs after the host exists and before any bootstrap dial.
	BeforeBootstrap func(host.Host)
}

// DefaultNetworkConfig returns the default network configuration
func DefaultNetworkConfig() *NetworkConfig {
	systemConfig := config.DefaultSystemConfig()
	return &NetworkConfig{
		ListenPort:        0, // Random port
		BootstrapPeers:    []string{},
		EnableMDNS:        true,
		EnableRelay:       false,
		MaxPeers:          systemConfig.Network.MaxPeers,
		ConnectionTimeout: systemConfig.Network.ConnectionTimeout,
	}
}

// NewNetwork creates a new P2P network
func NewNetwork(config *NetworkConfig, chain *chain.Chain, mempool *mempool.Mempool) (*Network, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Initialize logger
	networkLogger := logger.NewLogger(&logger.Config{
		Prefix: "network",
		Level:  logger.INFO,
	})

	priv, err := identityFromConfig(config.IdentityPath)
	if err != nil {
		cancel()
		return nil, err
	}

	listenIP := "127.0.0.1"
	if config.ListenIP != "" {
		listenIP = config.ListenIP
	}
	// Create libp2p host options
	hostOpts := []libp2p.Option{
		libp2p.Identity(priv),
		libp2p.ListenAddrStrings(fmt.Sprintf("/ip4/%s/tcp/%d", listenIP, config.ListenPort)),
		libp2p.ListenAddrStrings(fmt.Sprintf("/ip4/%s/tcp/%d/ws", listenIP, config.ListenPort)),
		libp2p.Security(noise.ID, noise.New),
		libp2p.Transport(tcp.NewTCPTransport),
		libp2p.Transport(websocket.New),
		libp2p.EnableHolePunching(),
	}

	if len(config.AdvertiseAddresses) > 0 {
		advertised := make([]multiaddr.Multiaddr, 0, len(config.AdvertiseAddresses))
		for _, text := range config.AdvertiseAddresses {
			addr, err := multiaddr.NewMultiaddr(text)
			if err != nil {
				cancel()
				return nil, fmt.Errorf("advertise address: %w", err)
			}
			advertised = append(advertised, addr)
		}
		hostOpts = append(hostOpts, libp2p.AddrsFactory(func(_ []multiaddr.Multiaddr) []multiaddr.Multiaddr {
			return append([]multiaddr.Multiaddr(nil), advertised...)
		}))
	}

	// Only enable NAT port mapping if not in test mode
	if !isTestEnvironment() {
		hostOpts = append(hostOpts, libp2p.NATPortMap())
	}

	// Create libp2p host
	host, err := libp2p.New(hostOpts...)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create host: %w", err)
	}

	// Create pubsub. Peer discovery for the supported node is mDNS or an
	// explicit multiaddr. Kademlia DHT is not constructed and is not linked
	// from this package.
	pubsub, err := pubsub.NewGossipSub(ctx, host, pubsub.WithMessageSigning(true))
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create pubsub: %w", err)
	}

	blockTopic, err := pubsub.Join("blocks")
	if err != nil {
		cancel()
		host.Close()
		return nil, err
	}
	txTopic, err := pubsub.Join("transactions")
	if err != nil {
		cancel()
		host.Close()
		return nil, err
	}

	// Parse bootstrap peers
	var bootstrapPeers []multiaddr.Multiaddr
	for _, addr := range config.BootstrapPeers {
		ma, err := multiaddr.NewMultiaddr(addr)
		if err != nil {
			continue
		}
		bootstrapPeers = append(bootstrapPeers, ma)
	}

	network := &Network{
		host:       host,
		pubsub:     pubsub,
		blockTopic: blockTopic, txTopic: txTopic,
		peers:          make(map[peer.ID]*PeerInfo),
		bootstrapPeers: bootstrapPeers,
		config:         config,
		ctx:            ctx,
		cancel:         cancel,
		chain:          chain,
		mempool:        mempool,
		privKey:        priv,
		logger:         networkLogger,

		// SECURITY FIX: Initialize peer reputation system
		peerReputation: make(map[peer.ID]*PeerReputation),
		blockedPeers:   make(map[peer.ID]time.Time),
		peerBlacklist:  make(map[peer.ID]bool),
	}

	// Set up event handlers
	host.Network().Notify(network)

	if config.BeforeBootstrap != nil {
		config.BeforeBootstrap(host)
	}

	// Start peer discovery
	if err := network.startPeerDiscovery(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to start peer discovery: %w", err)
	}

	// Retry configured peers until the process stops. DisconnectAll pauses the
	// loop so an explicit partition is not healed by the retry.
	go network.runBootstrap()

	return network, nil
}

// startPeerDiscovery starts the peer discovery process
func (n *Network) startPeerDiscovery() error {
	if n.config != nil && n.config.DisableDiscovery {
		return nil
	}
	// Start mDNS discovery if enabled. This is link-local. It is not a DHT.
	if n.config.EnableMDNS {
		service := mdns.NewMdnsService(n.host, "adrenochain-discovery", n)
		if err := service.Start(); err != nil {
			return fmt.Errorf("failed to start mDNS service: %w", err)
		}
	}

	return nil
}

// connectToBootstrapPeers connects to the bootstrap peers
func (n *Network) connectToBootstrapPeers() {
	var wg sync.WaitGroup
	for _, peerAddr := range n.bootstrapPeers {
		peerinfo, err := peer.AddrInfoFromP2pAddr(peerAddr)
		if err != nil || peerinfo == nil {

			continue
		}

		wg.Add(1)
		go func() {
			defer wg.Done()

			n.mu.RLock()
			currentPeers := len(n.host.Network().Peers())
			maxPeers := n.config.MaxPeers
			n.mu.RUnlock()

			if currentPeers >= maxPeers {

				return
			}

			if err := n.host.Connect(n.ctx, *peerinfo); err != nil {

			} else {

			}
		}()
	}
	wg.Wait()
}

// Close closes the network host.
func (n *Network) Close() error {
	n.cancel()
	if err := n.host.Close(); err != nil {
		return fmt.Errorf("failed to close host: %w", err)
	}
	return nil
}

// GetHost returns the libp2p host
func (n *Network) GetHost() host.Host {
	return n.host
}

// Connect dials one explicit peer multiaddr. It does not enable discovery.
func (n *Network) Connect(ctx context.Context, addr string) error {
	if n == nil || n.host == nil {
		return fmt.Errorf("network is not started")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	parsed, err := multiaddr.NewMultiaddr(addr)
	if err != nil {
		return fmt.Errorf("parse peer address: %w", err)
	}
	peerinfo, err := peer.AddrInfoFromP2pAddr(parsed)
	if err != nil {
		return fmt.Errorf("parse peer address: %w", err)
	}
	if peerinfo == nil {
		return fmt.Errorf("peer address is empty")
	}
	if err := n.host.Connect(ctx, *peerinfo); err != nil {
		return fmt.Errorf("connect peer: %w", err)
	}
	return nil
}

// DisconnectAll closes every current remote connection and pauses bootstrap
// retries. Stored blocks and the canonical chain are unchanged. Call
// ResumeBootstrap to allow configured peers to be dialed again.
func (n *Network) DisconnectAll() {
	if n == nil || n.host == nil {
		return
	}
	n.bootstrapPaused.Store(true)
	for _, id := range n.host.Network().Peers() {
		_ = n.host.Network().ClosePeer(id)
	}
}

// PauseBootstrap stops automatic dials to configured peers.
func (n *Network) PauseBootstrap() {
	if n != nil {
		n.bootstrapPaused.Store(true)
	}
}

// ResumeBootstrap allows automatic dials after PauseBootstrap or DisconnectAll.
func (n *Network) ResumeBootstrap() {
	if n != nil {
		n.bootstrapPaused.Store(false)
	}
}

// BootstrapPaused reports whether automatic bootstrap dials are suspended.
func (n *Network) BootstrapPaused() bool {
	return n != nil && n.bootstrapPaused.Load()
}

// BootstrapDials is the number of automatic dial attempts since startup.
func (n *Network) BootstrapDials() uint64 {
	if n == nil {
		return 0
	}
	return n.bootstrapDials.Load()
}

func (n *Network) runBootstrap() {
	if n == nil || n.config == nil || len(n.bootstrapPeers) == 0 {
		return
	}
	initial := n.config.BootstrapInitialBackoff
	if initial <= 0 {
		initial = 2 * time.Second
	}
	maxBackoff := n.config.BootstrapMaxBackoff
	if maxBackoff < initial {
		maxBackoff = 30 * time.Second
	}
	dialTimeout := n.config.BootstrapDialTimeout
	if dialTimeout <= 0 {
		dialTimeout = 3 * time.Second
	}
	backoff := initial
	for {
		if n.ctx.Err() != nil {
			return
		}
		if n.BootstrapPaused() {
			if !sleepContext(n.ctx, 50*time.Millisecond) {
				return
			}
			continue
		}
		progressed := false
		seen := map[peer.ID]struct{}{}
		for _, addr := range n.bootstrapPeers {
			if n.ctx.Err() != nil || n.BootstrapPaused() {
				break
			}
			info, err := peer.AddrInfoFromP2pAddr(addr)
			if err != nil || info == nil || info.ID == "" {
				continue
			}
			if _, ok := seen[info.ID]; ok {
				continue
			}
			seen[info.ID] = struct{}{}
			if n.host.Network().Connectedness(info.ID) == network.Connected {
				progressed = true
				continue
			}
			n.bootstrapDials.Add(1)
			dialCtx, cancel := context.WithTimeout(n.ctx, dialTimeout)
			err = n.host.Connect(dialCtx, *info)
			cancel()
			if err == nil {
				progressed = true
			}
		}
		if progressed {
			backoff = initial
		} else if backoff < maxBackoff {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
		if !sleepContext(n.ctx, backoff) {
			return
		}
	}
}

func sleepContext(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// ConnectedPeers returns peers with a live connection. Peerstore entries that
// are not connected are omitted.
func (n *Network) ConnectedPeers() []peer.ID {
	if n == nil || n.host == nil {
		return nil
	}
	return n.host.Network().Peers()
}

// GetPeers returns a list of connected peers as strings
func (n *Network) GetPeers() []string {
	peerIDs := n.host.Peerstore().Peers()
	peers := make([]string, len(peerIDs))
	for i, peerID := range peerIDs {
		peers[i] = peerID.String()
	}
	return peers
}

// GetPeerCount returns the number of connected peers
func (n *Network) GetPeerCount() int {
	return len(n.host.Peerstore().Peers())
}

// GetContext returns the network's context
func (n *Network) GetContext() context.Context {
	return n.ctx
}

// SubscribeToBlocks subscribes to the blocks topic
func (n *Network) SubscribeToBlocks() (*pubsub.Subscription, error) {
	return n.blockTopic.Subscribe()
}

// SubscribeToTransactions subscribes to the transactions topic
func (n *Network) SubscribeToTransactions() (*pubsub.Subscription, error) {
	return n.txTopic.Subscribe()
}

// PublishBlock publishes a block to the network
func (n *Network) PublishBlock(blockData []byte) error {
	pubKey := n.host.Peerstore().PubKey(n.host.ID())
	if pubKey == nil {
		return fmt.Errorf("public key not found for host ID: %s", n.host.ID().String())
	}

	peerID, err := peer.IDFromPublicKey(pubKey)
	if err != nil {
		return fmt.Errorf("failed to get peer ID from public key: %w", err)
	}

	peerIDBytes, err := peerID.MarshalBinary()
	if err != nil {
		return fmt.Errorf("failed to marshal peer ID: %w", err)
	}

	msg := &proto_net.Message{
		TimestampUnixNano: time.Now().UnixNano(),
		FromPeerId:        peerIDBytes,
		Content: &proto_net.Message_BlockMessage{
			BlockMessage: &proto_net.BlockMessage{
				BlockData: blockData,
			},
		},
	}

	// Sign the message
	dataToSign, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message for signing: %w", err)
	}
	signature, err := n.privKey.Sign(dataToSign)
	if err != nil {
		return fmt.Errorf("failed to sign message: %w", err)
	}
	msg.Signature = signature

	data, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal block message: %w", err)
	}

	ctx, cancel := context.WithTimeout(n.ctx, 2*time.Second)
	defer cancel()
	return n.blockTopic.Publish(ctx, data)
}

// PublishTransaction publishes a transaction to the network
func (n *Network) PublishTransaction(txData []byte) error {
	pubKey := n.host.Peerstore().PubKey(n.host.ID())
	if pubKey == nil {
		return fmt.Errorf("public key not found for host ID: %s", n.host.ID().String())
	}

	peerID, err := peer.IDFromPublicKey(pubKey)
	if err != nil {
		return fmt.Errorf("failed to get peer ID from public key: %w", err)
	}

	peerIDBytes, err := peerID.MarshalBinary()
	if err != nil {
		return fmt.Errorf("failed to marshal peer ID: %w", err)
	}

	msg := &proto_net.Message{
		TimestampUnixNano: time.Now().UnixNano(),
		FromPeerId:        peerIDBytes,
		Content: &proto_net.Message_TransactionMessage{
			TransactionMessage: &proto_net.TransactionMessage{
				TransactionData: txData,
			},
		},
	}

	// Sign the message
	dataToSign, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message for signing: %w", err)
	}
	signature, err := n.privKey.Sign(dataToSign)
	if err != nil {
		return fmt.Errorf("failed to sign message: %w", err)
	}
	msg.Signature = signature

	data, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal transaction message: %w", err)
	}

	ctx, cancel := context.WithTimeout(n.ctx, 2*time.Second)
	defer cancel()
	return n.txTopic.Publish(ctx, data)
}

// isTestEnvironment checks if the code is running in a test environment
func isTestEnvironment() bool {
	return strings.Contains(os.Args[0], "test") ||
		strings.Contains(os.Args[0], "_test") ||
		testing.Testing()
}
