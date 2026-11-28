package utxo

import (
	"fmt"
	"github.com/palaseus/adrenochain/pkg/block"
)

// AdmissionView snapshots the canonical records used by a caller's bounded
// pending package. It copies collision keys and the complete balance for each
// touched address, even when most coins for the address are outside the view.
// Use it only to validate or stage the supplied transactions in private.
func (us *UTXOSet) AdmissionView(txs []*block.Transaction) (*UTXOSet, error) {
	view := NewUTXOSet()
	us.mu.RLock()
	defer us.mu.RUnlock()
	view.profile = us.profile
	view.networkID = append([]byte(nil), us.networkID...)
	copyCoin := func(hash []byte, index uint32) {
		key := us.makeKey(hash, index)
		if coin := us.utxos[key]; coin != nil {
			view.utxos[key] = cloneUTXO(coin)
			view.balances[coin.Address] = us.balances[coin.Address]
		}
	}
	for _, tx := range txs {
		id, err := us.outputIdentity(tx)
		if err != nil {
			return nil, err
		}
		for _, in := range tx.Inputs {
			if in == nil {
				return nil, fmt.Errorf("nil package input")
			}
			copyCoin(in.PrevTxHash, in.PrevTxIndex)
		}
		for i, out := range tx.Outputs {
			if out == nil {
				return nil, fmt.Errorf("nil package output")
			}
			if us.profile == profileNativeV2 && block.IsNativeV2DataScript(out.ScriptPubKey) {
				continue
			}
			copyCoin(id, uint32(i))
			address := us.extractAddress(out.ScriptPubKey)
			view.balances[address] = us.balances[address]
		}
	}
	return view, nil
}
