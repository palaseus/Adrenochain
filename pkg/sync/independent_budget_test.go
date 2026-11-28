package sync

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Time windows release counters. They must not release streams that remain open.
func TestIndependentBudgetWindowAndDirections(t *testing.T) {
	relay := NewTxRelay(nil, nil)
	limits := relay.inbound.limits
	now := time.Unix(1, 0)
	relay.inbound.SetClock(func() time.Time { return now })
	relay.retransmit.SetClock(func() time.Time { return now })

	for _, peer := range []string{"one", "two", "three", "four"} {
		require.NoError(t, relay.inbound.Acquire(peer))
		require.NoError(t, relay.inbound.Charge(peer, limits.PeerBytesPerWindow))
	}
	require.ErrorIs(t, relay.inbound.Acquire("five"), ErrBudget)
	require.ErrorIs(t, relay.inbound.Charge("five", 4), ErrBudget)
	require.NoError(t, relay.retransmit.Acquire("one"))
	defer relay.retransmit.Release("one")
	require.NoError(t, relay.retransmit.Charge("one", limits.PeerBytesPerWindow))

	now = now.Add(limits.Window - time.Nanosecond)
	require.ErrorIs(t, relay.inbound.Charge("five", 4), ErrBudget)
	now = now.Add(time.Nanosecond)
	require.NoError(t, relay.inbound.Charge("five", 4))
	require.ErrorIs(t, relay.inbound.Acquire("five"), ErrBudget)
	for _, peer := range []string{"one", "two", "three", "four"} {
		relay.inbound.Release(peer)
	}
	require.Empty(t, relay.inbound.perPeer)
	require.Len(t, relay.inbound.peerN, 1)
}
