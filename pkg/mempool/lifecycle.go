package mempool

import (
	"encoding/hex"
	"github.com/palaseus/adrenochain/pkg/block"
	"time"
)

// LifecycleEvent is a local observation; it makes no global finality claim.
type LifecycleEvent struct {
	Sequence uint64    `json:"sequence"`
	At       time.Time `json:"at"`
	Tx       string    `json:"tx"`
	State    string    `json:"state"`
	Reason   string    `json:"reason,omitempty"`
}

// SetLifecycleObserver installs an optional experiment observer. It runs under
// the pool lock and must not call back into the pool. Set before node startup.
func (mp *Mempool) SetLifecycleObserver(observer func(LifecycleEvent)) {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	mp.lifecycle = observer
}
func (mp *Mempool) event(tx *block.Transaction, state, reason string) {
	if mp.lifecycle == nil || tx == nil || tx.IsCoinbase() {
		return
	}
	mp.lifecycleSequence++
	mp.lifecycle(LifecycleEvent{mp.lifecycleSequence, time.Now().UTC(), hex.EncodeToString(tx.CalculateHash()), state, reason})
}
