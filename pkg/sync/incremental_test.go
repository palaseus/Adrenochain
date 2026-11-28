package sync

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"
)

func TestRequestFrameMatchesIndependentVector(t *testing.T) {
	var network, hash, resume [32]byte
	for i := range network {
		network[i] = 0x11
		hash[i] = 0x22
	}
	raw, err := EncodeRequest(Request{
		Network:   network,
		Locators:  []BlockPoint{{Height: 0, Hash: hash}},
		Resume:    resume,
		MaxBlocks: 64,
		MaxBytes:  16 << 20,
	}, 8<<20)
	require.NoError(t, err)
	const want = "000000770101111111111111111111111111111111111111111111111111111111111111111101000000000000000022222222222222222222222222222222222222222222222222222222222222220000000000000000000000000000000000000000000000000000000000000000000000000000004001000000"
	require.Equal(t, want, hexOf(raw))
	decoded, err := DecodeRequest(bytes.NewReader(raw), 8<<20)
	require.NoError(t, err)
	require.Equal(t, network, decoded.Network)
	require.Equal(t, hash, decoded.Locators[0].Hash)
	require.Equal(t, 64, decoded.MaxBlocks)
}

func TestOversizedFrameIsRejectedBeforeTheBody(t *testing.T) {
	charged := false
	_, _, err := readCharged(bytes.NewReader([]byte{0xff, 0xff, 0xff, 0xff}), 8<<20, func(int) error {
		charged = true
		return nil
	})
	require.ErrorIs(t, err, ErrMalformed)
	require.False(t, charged)
}

func TestAggregateBudgetStopsALegalSecondRequest(t *testing.T) {
	lim := NewLimiter(Limits{
		MaxStreamsGlobal:      2,
		MaxStreamsPerPeer:     1,
		PeerBytesPerWindow:    1000,
		GlobalBytesPerWindow:  100,
		PeerRequestsPerWindow: 2,
		Window:                time.Minute,
	})
	require.NoError(t, lim.Charge("a", 60))
	require.ErrorIs(t, lim.Charge("a", 60), ErrBudget)
	require.NoError(t, lim.Charge("b", 30))
	require.ErrorIs(t, lim.Charge("b", 20), ErrBudget, "20 bytes fits one peer window but not the remaining global budget")
	require.NoError(t, lim.Acquire("a"))
	require.ErrorIs(t, lim.Acquire("a"), ErrBudget)
	require.NoError(t, lim.Acquire("b"))
	require.ErrorIs(t, lim.Acquire("c"), ErrBudget)
	lim.Release("a")
	require.NoError(t, lim.Acquire("c"))

	requests := NewLimiter(Limits{
		PeerBytesPerWindow:    1000,
		GlobalBytesPerWindow:  1000,
		PeerRequestsPerWindow: 2,
		MaxStreamsGlobal:      1,
		MaxStreamsPerPeer:     1,
		Window:                time.Minute,
	})
	require.NoError(t, requests.Charge("c", 1))
	require.NoError(t, requests.Charge("c", 1))
	require.ErrorIs(t, requests.Charge("c", 1), ErrBudget)
}

func TestV2PageIsNotHeightCapped(t *testing.T) {
	server := tallHistory(10001)
	var resume [32]byte
	page, err := ServePage(server, Request{
		Network:   server.network,
		Locators:  []BlockPoint{{Height: 10000, Hash: server.hashAt[10000]}, {Height: 0, Hash: server.hashAt[0]}},
		Resume:    resume,
		MaxBlocks: 64,
		MaxBytes:  16 << 20,
	}, DefaultLimits())
	require.NoError(t, err)
	require.Len(t, page.Blocks, 1)
	require.Equal(t, uint64(10001), page.Blocks[0].Point.Height)
	require.True(t, page.TipReached)
	page.AdvertisedWork = new(big.Int).Lsh(big.NewInt(1), 10000)
	client := server.prefix(10000)
	progress, err := ApplyPage(client, []BlockPoint{{Height: 10000, Hash: server.hashAt[10000]}}, page, DefaultLimits())
	require.NoError(t, err)
	require.Equal(t, uint64(10001), progress.Height)
	require.Equal(t, 1, client.accepted)
}

func TestInvalidBlockKeepsValidatedPrefix(t *testing.T) {
	server := chainHistoryFixture(3)
	client := server.prefix(0)
	page, err := ServePage(server, requestFor(server, client), DefaultLimits())
	require.NoError(t, err)
	require.Len(t, page.Blocks, 3)
	client.bad = page.Blocks[1].Point.Hash
	progress, err := ApplyPage(client, requestFor(server, client).Locators, page, DefaultLimits())
	require.ErrorIs(t, err, ErrInvalidBlock)
	require.Equal(t, page.Blocks[0].Point, progress)
	require.Equal(t, 1, client.accepted)
	client.bad = [32]byte{}
	again, err := ApplyPage(client, requestFor(server, client).Locators, page, DefaultLimits())
	require.NoError(t, err)
	require.Equal(t, uint64(3), again.Height)
	require.Equal(t, 3, client.accepted)
}

func TestWrongNetworkAndMissingAncestor(t *testing.T) {
	server := chainHistoryFixture(2)
	req := requestFor(server, server.prefix(0))
	req.Network[0] ^= 0xff
	_, err := ServePage(server, req, DefaultLimits())
	require.ErrorIs(t, err, ErrIncompatibleNetwork)
	req = requestFor(server, server.prefix(0))
	req.Locators = []BlockPoint{{Height: 1, Hash: [32]byte{9}}}
	_, err = ServePage(server, req, DefaultLimits())
	require.ErrorIs(t, err, ErrNoAncestor)
}

func TestServePageFallsBackWhenAnchorMoves(t *testing.T) {
	before := chainHistoryFixture(2)
	after := chainHistoryFixture(2)
	oldTip := before.hashAt[2]
	newTip := oldTip
	newTip[0] = 1
	after.hashAt[2] = newTip
	server := &movingHistory{memHist: before, next: after}
	parent := BlockPoint{Height: 1, Hash: before.hashAt[1]}
	page, err := ServePage(server, Request{Network: before.network, Locators: []BlockPoint{
		{Height: 2, Hash: oldTip}, parent,
	}}, DefaultLimits())
	require.NoError(t, err)
	require.Equal(t, parent, page.Anchor)
	require.Equal(t, BlockPoint{Height: 2, Hash: newTip}, page.Snapshot)
}

type movingHistory struct {
	*memHist
	next *memHist
}

func (m *movingHistory) CanonicalSpan(anchor BlockPoint, maxBlocks, maxBytes int) (BlockPoint, []PageBlock, error) {
	if m.next != nil {
		m.memHist, m.next = m.next, nil
		return BlockPoint{}, nil, ErrNoAncestor
	}
	return m.memHist.CanonicalSpan(anchor, maxBlocks, maxBytes)
}

func TestResumeCursorIsPeerAgnosticAndRejectsCorruption(t *testing.T) {
	server := chainHistoryFixture(4)
	dir := t.TempDir()
	path := filepath.Join(dir, "sync-progress-v2.json")
	point := BlockPoint{Height: 2, Hash: server.hashAt[2]}
	require.NoError(t, rememberCursor(server, path, point))
	loaded, err := cursorFromHistory(server, path)
	require.NoError(t, err)
	require.Equal(t, point, *loaded)
	locators, err := buildLocators(server, loaded, 65)
	require.NoError(t, err)
	require.Equal(t, BlockPoint{Height: 4, Hash: server.hashAt[4]}, locators[0])
	require.Contains(t, locators, point)
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	_, err = loadCursor(path)
	require.Error(t, err)
	inc := newIncremental(nil, server, NewLimiter(DefaultLimits()), path)
	require.NoError(t, inc.ready("peer-a"))
	inc.fail("peer-a")
	require.ErrorIs(t, inc.ready("peer-a"), ErrBackoff)
	require.NoError(t, inc.ready("peer-b"))
}

func TestStalledReadAndLegacyCeiling(t *testing.T) {
	_, _, err := readCharged(timeoutReader{}, 32, nil)
	require.ErrorIs(t, err, ErrStalled)
	require.Equal(t, 10000, maxWorkSyncHeight)
	require.NotEqual(t, WorkProtocolID, IncrementalProtocolID)
}

func TestLocatorSamplesGenesisAndRecentTip(t *testing.T) {
	heights := LocatorHeights(10001, 65)
	require.Equal(t, uint64(10001), heights[0])
	require.Equal(t, uint64(0), heights[len(heights)-1])
	require.LessOrEqual(t, len(heights), 65)
	require.Equal(t, []uint64{10001, 10000, 9999, 0}, LocatorHeights(10001, 4))
	const highest = ^uint64(0)
	require.Equal(t, []uint64{highest, highest - 1, 0}, LocatorHeights(highest, 3))
}

type timeoutReader struct{}

func (timeoutReader) Read([]byte) (int, error) {
	return 0, errors.New("i/o timeout")
}

func hexOf(raw []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(raw)*2)
	for i, b := range raw {
		out[i*2] = digits[b>>4]
		out[i*2+1] = digits[b&0x0f]
	}
	return string(out)
}

type memHist struct {
	network  [32]byte
	height   uint64
	hashAt   map[uint64][32]byte
	parent   map[uint64][32]byte
	raw      map[uint64][]byte
	have     map[[32]byte]uint64
	bad      [32]byte
	accepted int
}

func (m *memHist) Network() ([32]byte, error) { return m.network, nil }

func (m *memHist) Tip() (BlockPoint, error) {
	return BlockPoint{Height: m.height, Hash: m.hashAt[m.height]}, nil
}

func (m *memHist) HashAt(height uint64) (BlockPoint, bool, error) {
	hash, ok := m.hashAt[height]
	if !ok {
		return BlockPoint{}, false, nil
	}
	return BlockPoint{Height: height, Hash: hash}, true, nil
}

func (m *memHist) CanonicalSpan(anchor BlockPoint, maxBlocks, maxBytes int) (BlockPoint, []PageBlock, error) {
	tip, _ := m.Tip()
	blocks := make([]PageBlock, 0, maxBlocks)
	used := 0
	for height := anchor.Height + 1; height <= m.height && len(blocks) < maxBlocks; height++ {
		raw := m.raw[height]
		if len(raw) == 0 || used+len(raw) > maxBytes {
			break
		}
		blocks = append(blocks, PageBlock{
			Point:  BlockPoint{Height: height, Hash: m.hashAt[height]},
			Parent: m.parent[height],
			Raw:    raw,
		})
		used += len(raw)
	}
	return tip, blocks, nil
}

func (m *memHist) Has(hash [32]byte) (uint64, bool) {
	height, ok := m.have[hash]
	return height, ok
}

func (m *memHist) Accept(raw []byte, expect [32]byte) (bool, error) {
	if len(raw) == 0 {
		return false, errors.New("empty")
	}
	if expect == m.bad {
		return false, errors.New("invalid block")
	}
	if _, ok := m.have[expect]; ok {
		return true, nil
	}
	m.have[expect] = uint64(len(m.have))
	m.accepted++
	return false, nil
}

func (m *memHist) prefix(height uint64) *memHist {
	out := &memHist{
		network: m.network,
		height:  height,
		hashAt:  map[uint64][32]byte{},
		parent:  map[uint64][32]byte{},
		raw:     map[uint64][]byte{},
		have:    map[[32]byte]uint64{},
	}
	for h := uint64(0); h <= height; h++ {
		hash, ok := m.hashAt[h]
		if !ok {
			continue
		}
		out.hashAt[h] = hash
		out.parent[h] = m.parent[h]
		out.raw[h] = m.raw[h]
		out.have[hash] = h
	}
	return out
}

func chainHistoryFixture(height uint64) *memHist {
	m := &memHist{
		height: height,
		hashAt: map[uint64][32]byte{},
		parent: map[uint64][32]byte{},
		raw:    map[uint64][]byte{},
		have:   map[[32]byte]uint64{},
	}
	m.network[0] = 7
	var previous [32]byte
	previous[31] = 1
	m.hashAt[0] = previous
	m.have[previous] = 0
	for h := uint64(1); h <= height; h++ {
		var hash [32]byte
		hash[31] = byte(h + 1)
		m.hashAt[h] = hash
		m.parent[h] = previous
		m.raw[h] = []byte{byte(h)}
		m.have[hash] = h
		previous = hash
	}
	return m
}

func tallHistory(height uint64) *memHist {
	m := chainHistoryFixture(0)
	m.height = height
	var parent [32]byte
	parent[31] = 1
	var hash [32]byte
	hash[31] = 2
	m.hashAt[height-1] = parent
	m.hashAt[height] = hash
	m.parent[height] = parent
	m.raw[height] = []byte{9}
	m.have[parent] = height - 1
	return m
}

func requestFor(server, client *memHist) Request {
	locators, err := buildLocators(client, nil, 65)
	if err != nil {
		panic(err)
	}
	return Request{Network: server.network, Locators: locators, MaxBlocks: 64, MaxBytes: 1 << 20}
}

func TestPartialPageThenResume(t *testing.T) {
	server := chainHistoryFixture(3)
	client := server.prefix(0)
	req := requestFor(server, client)
	req.MaxBlocks = 1
	page, err := ServePage(server, req, DefaultLimits())
	require.NoError(t, err)
	require.Len(t, page.Blocks, 1)
	require.False(t, page.TipReached)
	progress, err := ApplyPage(client, req.Locators, page, DefaultLimits())
	require.NoError(t, err)
	client.height = progress.Height
	client.hashAt[progress.Height] = progress.Hash
	req = requestFor(server, client)
	page, err = ServePage(server, req, DefaultLimits())
	require.NoError(t, err)
	require.Equal(t, uint64(2), page.Blocks[0].Point.Height)
	_, err = ApplyPage(client, req.Locators, page, DefaultLimits())
	require.NoError(t, err)
	require.Equal(t, 3, client.accepted)
}

func TestIncrementalExchangeOnePage(t *testing.T) {
	serverHost := createTestHost(t)
	clientHost := createTestHost(t)
	defer serverHost.Close()
	defer clientHost.Close()
	server := chainHistoryFixture(2)
	client := server.prefix(0)
	_ = newIncremental(serverHost, server, NewLimiter(DefaultLimits()), "")
	inc := newIncremental(clientHost, client, NewLimiter(DefaultLimits()), filepath.Join(t.TempDir(), "cursor.json"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	require.NoError(t, clientHost.Connect(ctx, peer.AddrInfo{ID: serverHost.ID(), Addrs: serverHost.Addrs()}))
	require.NoError(t, inc.Pull(ctx, serverHost.ID()))
	require.Equal(t, 2, client.accepted)
	_, err := os.Stat(filepath.Join(filepath.Dir(inc.path), "cursor.json"))
	require.NoError(t, err)
}

func TestServePageFitsFrameWithWorkHint(t *testing.T) {
	server := chainHistoryFixture(3)
	client := server.prefix(0)
	limits := DefaultLimits()
	limits.MaxFrameBytes = 1024
	limits.MaxPageBytes = 2048
	limits.MaxPageBlocks = 3
	for height := uint64(1); height <= 3; height++ {
		server.raw[height] = make([]byte, 220)
	}

	page, err := ServePage(server, requestFor(server, client), limits)
	require.NoError(t, err)
	require.Len(t, page.Blocks, 2)
	require.False(t, page.TipReached)
	page.AdvertisedWork = new(big.Int).Lsh(big.NewInt(1), 527)
	raw, err := EncodePage(page, limits.MaxFrameBytes)
	require.NoError(t, err)
	decoded, err := DecodePage(bytes.NewReader(raw), limits.MaxFrameBytes)
	require.NoError(t, err)
	require.Len(t, decoded.Blocks, 2)
}

func TestSideResumePreservesGenesisLocator(t *testing.T) {
	hist := chainHistoryFixture(100)
	var hash [32]byte
	hash[0] = 255
	hist.have[hash] = 50
	points, err := buildLocators(hist, &BlockPoint{Height: 50, Hash: hash}, 4)
	require.NoError(t, err)
	require.Len(t, points, 4)
	require.Equal(t, hash, points[0].Hash)
	require.Equal(t, BlockPoint{Hash: hist.hashAt[0]}, points[3])
}

func TestPageFrameExactBoundaryAndSingleBlockProgress(t *testing.T) {
	const limit = 1024
	server := chainHistoryFixture(1)
	client := server.prefix(0)
	limits := DefaultLimits()
	limits.MaxFrameBytes = limit
	server.raw[1] = make([]byte, limit-pageFixedSize-pageWorkHintMax-pageRecordSize)
	req := requestFor(server, client)

	page, err := ServePage(server, req, limits)
	require.NoError(t, err)
	require.True(t, page.TipReached)
	page.AdvertisedWork = new(big.Int).Lsh(big.NewInt(1), 527)
	raw, err := EncodePage(page, limit)
	require.NoError(t, err)
	require.Len(t, raw, limit+4)
	_, err = DecodePage(bytes.NewReader(raw[:len(raw)-1]), limit)
	require.Error(t, err)

	page.Blocks[0].Raw = append(page.Blocks[0].Raw, 0)
	_, err = EncodePage(page, limit)
	require.Error(t, err)
	server.raw[1] = page.Blocks[0].Raw
	_, err = ServePage(server, req, limits)
	require.ErrorIs(t, err, ErrIncomplete)
}

func TestPageRejectsInconsistentTipMetadata(t *testing.T) {
	server := chainHistoryFixture(1)
	client := server.prefix(0)
	req := requestFor(server, client)
	page, err := ServePage(server, req, DefaultLimits())
	require.NoError(t, err)
	page.TipReached = false
	_, err = ApplyPage(client, req.Locators, page, DefaultLimits())
	require.ErrorIs(t, err, ErrMalformed)
	require.Zero(t, client.accepted)
}

func TestKnownPrefixDoesNotPublishCursor(t *testing.T) {
	serverHost := createTestHost(t)
	clientHost := createTestHost(t)
	defer serverHost.Close()
	defer clientHost.Close()
	client := chainHistoryFixture(4)
	server := client.prefix(2)
	_ = newIncremental(serverHost, server, NewLimiter(DefaultLimits()), "")
	inc := newIncremental(clientHost, client, NewLimiter(DefaultLimits()), filepath.Join(t.TempDir(), "cursor.json"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	require.NoError(t, clientHost.Connect(ctx, peer.AddrInfo{ID: serverHost.ID(), Addrs: serverHost.Addrs()}))
	require.NoError(t, inc.Pull(ctx, serverHost.ID()))
	_, err := os.Stat(inc.path)
	require.True(t, os.IsNotExist(err))
	require.ErrorIs(t, inc.Pull(ctx, serverHost.ID()), ErrBackoff)
}

func TestIncrementalPrefersNewerCanonicalTipToSavedCursor(t *testing.T) {
	server := chainHistoryFixture(66)
	client := server.prefix(65)
	inc, publisher := connectIncrementalFixtures(t, server, client)
	require.NoError(t, rememberCursor(client, inc.path, BlockPoint{Height: 1, Hash: client.hashAt[1]}))
	require.NoError(t, inc.Pull(context.Background(), publisher))
	require.Equal(t, 1, client.accepted)
	_, known := client.Has(server.hashAt[66])
	require.True(t, known)
}

func TestIncrementalAdvancesPastKnownSidePrefix(t *testing.T) {
	for _, name := range []string{"missing-cursor", "canonical-cursor", "side-cursor"} {
		t.Run(name, func(t *testing.T) {
			server := chainHistoryFixture(65)
			client := server.prefix(64)
			client.height = 0 // The validated prefix belongs to an unadopted branch.
			for height := uint64(1); height <= 64; height++ {
				delete(client.hashAt, height)
			}
			inc, publisher := connectIncrementalFixtures(t, server, client)
			switch name {
			case "canonical-cursor":
				point := BlockPoint{Height: 1, Hash: [32]byte{1}}
				client.height = point.Height
				client.hashAt[point.Height] = point.Hash
				client.have[point.Hash] = point.Height
				require.NoError(t, rememberCursor(client, inc.path, point))
			case "side-cursor":
				inc.lim.limits.MaxPageBlocks = 63
				require.NoError(t, rememberCursor(client, inc.path, BlockPoint{Height: 1, Hash: server.hashAt[1]}))
			}
			require.NoError(t, inc.Pull(context.Background(), publisher))
			require.Zero(t, client.accepted)
			cursor, err := cursorFromHistory(client, inc.path)
			require.NoError(t, err)
			require.Equal(t, &BlockPoint{Height: 64, Hash: server.hashAt[64]}, cursor)
			require.NoError(t, inc.Pull(context.Background(), publisher))
			require.Equal(t, 1, client.accepted)
		})
	}
}

func connectIncrementalFixtures(t *testing.T, server, client *memHist) (*Incremental, peer.ID) {
	t.Helper()
	serverHost := createTestHost(t)
	clientHost := createTestHost(t)
	t.Cleanup(func() { _ = clientHost.Close() })
	t.Cleanup(func() { _ = serverHost.Close() })
	newIncremental(serverHost, server, nil, "")
	inc := newIncremental(clientHost, client, nil, filepath.Join(t.TempDir(), "cursor.json"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	require.NoError(t, clientHost.Connect(ctx, peer.AddrInfo{ID: serverHost.ID(), Addrs: serverHost.Addrs()}))
	return inc, serverHost.ID()
}
