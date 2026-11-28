package sync

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/palaseus/adrenochain/pkg/chain"
)

// IncrementalProtocolID is the resumable native history protocol.
// It replaces the one-shot /adrenochain/work/1.0.0 exchange for peers that
// negotiate it. Legacy peers keep the old protocol, including its height cap.
const IncrementalProtocolID = "/adrenochain/work/2.0.0"

// Incremental serves and pulls one bounded canonical page per call.
type Incremental struct {
	host host.Host
	hist History
	lim  *Limiter
	path string

	cursorMu sync.Mutex
	mu       sync.Mutex
	next     map[string]time.Time
	fails    map[string]int
	rng      *rand.Rand
}

// NewIncremental registers the v2 stream handler.
// path stores a resume hint. An empty path keeps the hint in memory only
// through the validated chain, which remains the source of truth.
func NewIncremental(h host.Host, node *chain.Chain, lim *Limiter, path string) *Incremental {
	inc := newIncremental(h, newChainHistory(node), lim, path)
	return inc
}

func newIncremental(h host.Host, hist History, lim *Limiter, path string) *Incremental {
	if lim == nil {
		lim = NewLimiter(DefaultLimits())
	}
	inc := &Incremental{
		host:  h,
		hist:  hist,
		lim:   lim,
		path:  path,
		next:  map[string]time.Time{},
		fails: map[string]int{},
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	if h != nil {
		h.SetStreamHandler(protocol.ID(IncrementalProtocolID), inc.handle)
	}
	return inc
}

// Pull exchanges one page with an already connected peer. It does not dial.
// A full catch-up is a sequence of calls. Progress is the last validated hash.
func (s *Incremental) Pull(ctx context.Context, id peer.ID) error {
	if s == nil || s.host == nil || s.hist == nil {
		return errors.New("incremental sync is not configured")
	}
	peerKey := id.String()
	if err := s.ready(peerKey); err != nil {
		return err
	}
	if err := s.lim.Acquire(peerKey); err != nil {
		s.fail(peerKey)
		return err
	}
	defer s.lim.Release(peerKey)
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	ctx = network.WithNoDial(ctx, "incremental sync does not dial")
	stream, err := s.host.NewStream(ctx, id, protocol.ID(IncrementalProtocolID))
	if err != nil {
		if unsupported(err) {
			return err
		}
		s.fail(peerKey)
		return err
	}
	defer stream.Close()
	resume, err := cursorFromHistory(s.hist, s.path)
	if err != nil {
		resume = nil
	}
	locators, err := buildLocators(s.hist, resume, s.lim.limits.MaxLocators)
	if err != nil {
		s.fail(peerKey)
		return err
	}
	networkID, err := s.hist.Network()
	if err != nil {
		return err
	}
	var resumeHash [32]byte
	if resume != nil {
		resumeHash = resume.Hash
	}
	req := Request{
		Network:   networkID,
		Locators:  locators,
		Resume:    resumeHash,
		MaxBlocks: s.lim.limits.MaxPageBlocks,
		MaxBytes:  s.lim.limits.MaxPageBytes,
	}
	payload, err := EncodeRequest(req, s.lim.limits.MaxFrameBytes)
	if err != nil {
		return err
	}
	if err := s.lim.Charge(peerKey, len(payload)); err != nil {
		s.fail(peerKey)
		return err
	}
	_ = stream.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if _, err := stream.Write(payload); err != nil {
		s.fail(peerKey)
		return err
	}
	_ = stream.SetReadDeadline(time.Now().Add(20 * time.Second))
	kind, body, err := readCharged(stream, s.lim.limits.MaxFrameBytes, func(n int) error {
		return s.lim.Charge(peerKey, n)
	})
	if err != nil {
		s.fail(peerKey)
		return err
	}
	switch kind {
	case frameIncomplete:
		reason, decErr := DecodeIncomplete(body)
		if decErr != nil {
			s.fail(peerKey)
			return decErr
		}
		s.fail(peerKey)
		return incompleteError(reason)
	case framePage:
		page, decErr := decodePageBody(body, s.lim.limits.MaxFrameBytes, s.lim.limits.MaxPageBlocks)
		if decErr != nil {
			s.fail(peerKey)
			return decErr
		}
		progress, changed, applyErr := applyPage(s.hist, locators, page, s.lim.limits)
		if err := s.saveProgress(resume, page.Anchor, progress, changed); err != nil {
			applyErr = errors.Join(applyErr, fmt.Errorf("persist validated sync cursor: %w", err))
		}
		if applyErr != nil {
			s.fail(peerKey)
			return applyErr
		}
		if changed {
			resumed := resume != nil && *resume == page.Anchor
			log.Printf("XIII_PAGE peer=%s anchor=%x height=%d progress=%x progress_height=%d saved_anchor=%t wire_bytes=%d", peerKey, page.Anchor.Hash, page.Anchor.Height, progress.Hash, progress.Height, resumed, len(body)+4)
		}
		s.success(peerKey)
		if !changed {
			// A matching local canonical hash proves this tip is already covered.
			// Poll again soon because the peer can extend or switch histories.
			point, known, lookupErr := s.hist.HashAt(page.Snapshot.Height)
			if lookupErr == nil && known && point == page.Snapshot {
				local, tipErr := s.hist.Tip()
				if tipErr == nil && local.Height > point.Height {
					s.deferCoveredPeer(peerKey)
				}
			}
		}
		return nil
	default:
		s.fail(peerKey)
		return ErrMalformed
	}
}

func (s *Incremental) handle(stream network.Stream) {
	defer stream.Close()
	if s == nil || s.hist == nil {
		return
	}
	peerKey := stream.Conn().RemotePeer().String()
	if err := s.lim.Acquire(peerKey); err != nil {
		return
	}
	defer s.lim.Release(peerKey)
	_ = stream.SetReadDeadline(time.Now().Add(10 * time.Second))
	kind, body, err := readCharged(stream, s.lim.limits.MaxFrameBytes, func(n int) error {
		return s.lim.Charge(peerKey, n)
	})
	if err != nil || kind != frameRequest {
		_ = writeIncomplete(stream, s, peerKey, reasonMalformed)
		return
	}
	req, err := decodeRequestBody(body)
	if err != nil {
		_ = writeIncomplete(stream, s, peerKey, reasonMalformed)
		return
	}
	page, err := ServePage(s.hist, req, s.lim.limits)
	if err != nil {
		_ = writeIncomplete(stream, s, peerKey, reasonCode(err))
		return
	}
	// Local cumulative work may be attached as a hint. Receivers must ignore it.
	if view, ok := s.hist.(*chainHistory); ok {
		if snap, snapErr := view.node.SyncView(); snapErr == nil && snap.Work != nil {
			page.AdvertisedWork = snap.Work
		}
	}
	payload, err := EncodePage(page, s.lim.limits.MaxFrameBytes)
	if err != nil {
		_ = writeIncomplete(stream, s, peerKey, reasonOversized)
		return
	}
	if err := s.lim.Charge(peerKey, len(payload)); err != nil {
		_ = writeIncomplete(stream, s, peerKey, reasonBudget)
		return
	}
	_ = stream.SetWriteDeadline(time.Now().Add(20 * time.Second))
	_, _ = stream.Write(payload)
}

func writeIncomplete(stream network.Stream, s *Incremental, peerKey string, reason byte) error {
	payload, err := EncodeIncomplete(reason, s.lim.limits.MaxFrameBytes)
	if err != nil {
		return err
	}
	if err := s.lim.Charge(peerKey, len(payload)); err != nil {
		return err
	}
	_ = stream.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err = stream.Write(payload)
	return err
}

func readCharged(r io.Reader, max int, charge func(int) error) (byte, []byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return 0, nil, err
		}
		return 0, nil, ErrStalled
	}
	n := int(uint32(hdr[0])<<24 | uint32(hdr[1])<<16 | uint32(hdr[2])<<8 | uint32(hdr[3]))
	if n == 0 || n > max {
		return 0, nil, ErrMalformed
	}
	if charge != nil {
		if err := charge(n + 4); err != nil {
			return 0, nil, err
		}
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return 0, nil, err
		}
		return 0, nil, ErrStalled
	}
	if len(buf) == 0 {
		return 0, nil, ErrMalformed
	}
	return buf[0], buf, nil
}

func (s *Incremental) ready(peerKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	due, ok := s.next[peerKey]
	if ok && time.Now().Before(due) {
		return ErrBackoff
	}
	return nil
}

func (s *Incremental) success(peerKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.next, peerKey)
	delete(s.fails, peerKey)
}

func (s *Incremental) deferCoveredPeer(peerKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.next) < 1024 {
		s.next[peerKey] = time.Now().Add(15 * time.Second)
	}
}

func (s *Incremental) fail(peerKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	const maxBackoffPeers = 1024
	now := time.Now()
	if len(s.next) >= maxBackoffPeers {
		var oldest string
		var earliest time.Time
		for key, due := range s.next {
			if earliest.IsZero() || due.Before(earliest) {
				oldest, earliest = key, due
			}
		}
		if _, tracked := s.next[peerKey]; !tracked {
			delete(s.next, oldest)
			delete(s.fails, oldest)
		}
	}
	n := s.fails[peerKey] + 1
	if n > 8 {
		n = 8
	}
	s.fails[peerKey] = n
	delay := 200 * time.Millisecond
	for i := 1; i < n; i++ {
		delay *= 2
	}
	if delay > 30*time.Second {
		delay = 30 * time.Second
	}
	spread := int64(delay / 5)
	if spread < 1 {
		spread = 1
	}
	delay += time.Duration(s.rng.Int63n(spread))
	s.next[peerKey] = now.Add(delay)
}

func unsupported(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "not supported") || strings.Contains(text, "no protocol")
}

func reasonCode(err error) byte {
	switch {
	case errors.Is(err, ErrIncompatibleNetwork):
		return reasonNetwork
	case errors.Is(err, ErrNoAncestor):
		return reasonAncestor
	case errors.Is(err, ErrBudget):
		return reasonBudget
	case errors.Is(err, ErrIncomplete):
		return reasonOversized
	default:
		return reasonMalformed
	}
}

func incompleteError(reason byte) error {
	switch reason {
	case reasonNetwork:
		return ErrIncompatibleNetwork
	case reasonAncestor:
		return ErrNoAncestor
	case reasonBudget:
		return ErrBudget
	case reasonOversized:
		return ErrIncomplete
	default:
		return fmt.Errorf("%w: reason %d", ErrIncomplete, reason)
	}
}

// Unsupported reports whether err means the peer has no v2 handler.
func Unsupported(err error) bool {
	return unsupported(err)
}

// NetworkHex is the cursor encoding of a 32-byte digest.
func NetworkHex(network [32]byte) string {
	return hex.EncodeToString(network[:])
}
