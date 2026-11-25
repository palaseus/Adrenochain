package chain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type recordingObserver struct {
	notices []CanonicalChange
	fail    bool
}

func (r *recordingObserver) CanonicalCommitted(change CanonicalChange) error {
	r.notices = append(r.notices, change)
	if r.fail {
		return probeError{}
	}
	return nil
}

func TestCanonicalNoticeFollowsCommitOnly(t *testing.T) {
	node := newTestChain(t, testConsensusConfig(), tempStore(t))
	obs := &recordingObserver{}
	node.SetCanonicalObserver(obs)
	genesis := node.GetGenesisBlock()
	first := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "notice-a")
	require.NoError(t, node.AddBlock(first))
	require.Len(t, obs.notices, 1)
	require.Equal(t, first.CalculateHash(), obs.notices[0].TipHash)
	require.Empty(t, obs.notices[0].Disconnected)
	require.Equal(t, first.Transactions[0].Hash, obs.notices[0].Connected[0].Hash)

	side := minedBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(41*time.Second), "notice-side")
	require.NoError(t, node.AddBlock(side))
	require.Len(t, obs.notices, 1, "equal work must not notify")

	node.SetCommitProbe(CommitAfterStore, func() error { return probeError{} })
	failed := minedBlock(first, 2, 1, first.Header.Timestamp.Add(40*time.Second), "notice-fail")
	require.Error(t, node.AddBlock(failed))
	require.Len(t, obs.notices, 1)
	require.Equal(t, first.CalculateHash(), node.GetTipHash())
	node.SetCommitProbe("", nil)

	second := minedBlock(first, 2, 1, first.Header.Timestamp.Add(40*time.Second), "notice-b")
	require.NoError(t, node.AddBlock(second))
	require.Len(t, obs.notices, 2)

	obs.fail = true
	third := minedBlock(second, 3, 1, second.Header.Timestamp.Add(40*time.Second), "notice-c")
	require.NoError(t, node.AddBlock(third))
	require.Equal(t, third.CalculateHash(), node.GetTipHash(), "observer failure must not roll back the commit")
	require.NotNil(t, node.GetBlock(third.CalculateHash()))
}
