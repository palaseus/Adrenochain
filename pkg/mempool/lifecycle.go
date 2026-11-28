package mempool

import (
	"encoding/hex"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"time"
)

// LifecycleEvent is a local observation; it makes no global finality claim.
type LifecycleEvent struct {
	Sequence uint64    `json:"sequence"`
	At       time.Time `json:"at"`
	Tx       string    `json:"tx"`
	State    string    `json:"state"`
	IntentID string    `json:"intent_id,omitempty"`
	SignedID string    `json:"signed_id,omitempty"`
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
	event := LifecycleEvent{Sequence: mp.lifecycleSequence, At: time.Now().UTC(), Tx: hex.EncodeToString(tx.CalculateHash()), State: state, Reason: reason}
	if mp.utxoSet != nil && mp.utxoSet.NativeV2() {
		if logical, err := nativev2.Logical(mp.utxoSet.NetworkID(), tx); err == nil {
			if id, err := txv2.IntentID(logical); err == nil {
				event.IntentID = hex.EncodeToString(id[:])
			}
			if id, err := txv2.ID(logical); err == nil {
				event.SignedID = hex.EncodeToString(id[:])
			}
		}
	}
	mp.lifecycle(event)
}
