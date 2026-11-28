package sync

import (
	"sync"
	"time"
)

// Limits are operational. Exhausting one does not make a block invalid.
type Limits struct {
	MaxFrameBytes         int
	MaxPageBytes          int
	MaxPageBlocks         int
	MaxLocators           int
	MaxStreamsGlobal      int
	MaxStreamsPerPeer     int
	PeerBytesPerWindow    int
	GlobalBytesPerWindow  int
	PeerRequestsPerWindow int
	Window                time.Duration
}

// DefaultLimits bound a work-sync page without imposing a chain-height ceiling.
// The native max block size is 1 MiB, which fits in one frame and one page.
func DefaultLimits() Limits {
	return Limits{
		MaxFrameBytes:         8 << 20,
		MaxPageBytes:          16 << 20,
		MaxPageBlocks:         64,
		MaxLocators:           65,
		MaxStreamsGlobal:      4,
		MaxStreamsPerPeer:     1,
		PeerBytesPerWindow:    64 << 20,
		GlobalBytesPerWindow:  256 << 20,
		PeerRequestsPerWindow: 64,
		Window:                time.Minute,
	}
}

// Limiter accounts for streams, requests, and bytes across peers.
// A frame that is individually legal still fails when the window is spent.
type Limiter struct {
	limits  Limits
	now     func() time.Time
	mu      sync.Mutex
	start   time.Time
	global  int
	peerB   map[string]int
	peerN   map[string]int
	streams int
	perPeer map[string]int
}

// NewLimiter uses time.Now. Tests replace the clock with SetClock.
func NewLimiter(limits Limits) *Limiter {
	if limits.Window <= 0 {
		limits.Window = time.Minute
	}
	return &Limiter{
		limits:  limits,
		now:     time.Now,
		peerB:   map[string]int{},
		peerN:   map[string]int{},
		perPeer: map[string]int{},
	}
}

// SetClock replaces the window clock. It is for tests.
func (l *Limiter) SetClock(now func() time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.now = now
}

// Acquire reserves one stream. Release returns it.
func (l *Limiter) Acquire(peer string) error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.streams >= l.limits.MaxStreamsGlobal || l.perPeer[peer] >= l.limits.MaxStreamsPerPeer {
		return ErrBudget
	}
	l.streams++
	l.perPeer[peer]++
	return nil
}

// Release returns a stream reservation. Extra releases are ignored.
func (l *Limiter) Release(peer string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.perPeer[peer] > 0 {
		if l.perPeer[peer] == 1 {
			delete(l.perPeer, peer)
		} else {
			l.perPeer[peer]--
		}
		if l.streams > 0 {
			l.streams--
		}
	}
}

// Charge counts one request and n bytes against the peer and the process.
// The caller must invoke it before allocating for those bytes.
func (l *Limiter) Charge(peer string, n int) error {
	return l.charge(peer, n, true)
}

// ChargeBytes extends an existing request reservation without counting a second request.
func (l *Limiter) ChargeBytes(peer string, n int) error {
	return l.charge(peer, n, false)
}

func (l *Limiter) charge(peer string, n int, request bool) error {
	if l == nil {
		return nil
	}
	if n < 0 {
		return ErrMalformed
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll()
	if request && l.peerN[peer] >= l.limits.PeerRequestsPerWindow {
		return ErrBudget
	}
	if l.peerB[peer] > l.limits.PeerBytesPerWindow-n || l.global > l.limits.GlobalBytesPerWindow-n {
		return ErrBudget
	}
	if request {
		l.peerN[peer]++
	}
	l.peerB[peer] += n
	l.global += n
	return nil
}

func (l *Limiter) roll() {
	now := l.now()
	if l.start.IsZero() {
		l.start = now
		return
	}
	if now.Sub(l.start) >= l.limits.Window {
		l.start = now
		l.global = 0
		l.peerB = map[string]int{}
		l.peerN = map[string]int{}
	}
}
