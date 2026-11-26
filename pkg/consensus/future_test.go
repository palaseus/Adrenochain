package consensus

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFutureRejectionIsTemporary(t *testing.T) {
	const now int64 = 1_800_000_000
	blockUnix := now + maxFutureSeconds + 1
	require.Error(t, FutureTimestamp(blockUnix, now))
	require.NoError(t, FutureTimestamp(now+maxFutureSeconds, now))
	// The same header is inside the window once the local clock advances.
	require.NoError(t, FutureTimestamp(blockUnix, now+1))
}

func TestConsensusClockIsLocal(t *testing.T) {
	cfg := DefaultConsensusConfig()
	engine := NewConsensus(cfg, nil)
	engine.now = func() time.Time { return time.Unix(1_800_000_000, 0) }
	require.Equal(t, time.Unix(1_800_000_000, 0), engine.wall())
	engine.now = nil
	require.InDelta(t, time.Now().Unix(), engine.wall().Unix(), 2)
}
