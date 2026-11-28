package pqauth

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/palaseus/adrenochain/pkg/block"
)

// Dust is the native dust threshold, copied so this box does not invent a smaller output.
const Dust uint64 = 546

// Coin is an experimental output. It is not a native UTXO.
type Coin struct {
	TxHash     []byte
	Index      uint32
	Value      uint64
	Commitment []byte
}

// Box is an in-memory experimental ledger.
// Accept does not call the native chain, mempool, or UTXO set.
type Box struct {
	coins map[string]Coin
}

// NewBox returns an empty experimental ledger.
func NewBox() *Box {
	return &Box{coins: make(map[string]Coin)}
}

// CreditDevelopment inserts a disposable test output.
// It does not create a coinbase and it does not touch a native store.
func (b *Box) CreditDevelopment(c Coin) error {
	if b == nil {
		return fmt.Errorf("%w: ledger", ErrMalformed)
	}
	if len(c.TxHash) != 32 || len(c.Commitment) != 32 {
		return fmt.Errorf("%w: outpoint", ErrMalformed)
	}
	if c.Value < Dust {
		return fmt.Errorf("%w: dust", ErrAccount)
	}
	k := coinKey(c.TxHash, c.Index)
	if _, ok := b.coins[k]; ok {
		return fmt.Errorf("%w: duplicate", ErrAccount)
	}
	b.coins[k] = cloneCoin(c)
	return nil
}

// Get returns a copy of one coin.
func (b *Box) Get(txHash []byte, index uint32) (Coin, bool) {
	if b == nil {
		return Coin{}, false
	}
	c, ok := b.coins[coinKey(txHash, index)]
	if !ok {
		return Coin{}, false
	}
	return cloneCoin(c), true
}

// Total returns the sum of unspent experimental coins.
func (b *Box) Total() (uint64, error) {
	if b == nil {
		return 0, fmt.Errorf("%w: ledger", ErrMalformed)
	}
	var total uint64
	for _, c := range b.coins {
		if c.Value > ^uint64(0)-total {
			return 0, fmt.Errorf("%w: overflow", ErrAccount)
		}
		total += c.Value
	}
	return total, nil
}

// Accept spends the inputs and creates the outputs if every check passes.
// On failure the box is unchanged. The fee leaves the box and is not minted
// to a miner. This is not the native coinbase rule.
func (b *Box) Accept(tx *block.Transaction, network []byte) error {
	if b == nil || tx == nil || tx.Hash == nil {
		return fmt.Errorf("%w: transaction", ErrMalformed)
	}
	if len(network) != 32 {
		return fmt.Errorf("%w: network", ErrMalformed)
	}
	if !bytes.Equal(tx.Hash, tx.CalculateHash()) {
		return fmt.Errorf("%w: transaction commitment", ErrUnauthorized)
	}
	if len(tx.Inputs) == 0 {
		return fmt.Errorf("%w: no inputs", ErrAccount)
	}
	for i, output := range tx.Outputs {
		if output == nil || len(output.ScriptPubKey) != 32 {
			return fmt.Errorf("%w: output %d", ErrMalformed, i)
		}
		if output.Value < Dust {
			return fmt.Errorf("%w: dust", ErrAccount)
		}
	}
	seen := make(map[string]struct{}, len(tx.Inputs))
	spent := make([]Coin, len(tx.Inputs))
	var totalIn uint64
	for i, input := range tx.Inputs {
		if input == nil || len(input.PrevTxHash) != 32 {
			return fmt.Errorf("%w: input %d", ErrMalformed, i)
		}
		k := coinKey(input.PrevTxHash, input.PrevTxIndex)
		if _, ok := seen[k]; ok {
			return fmt.Errorf("%w: double spend", ErrAccount)
		}
		seen[k] = struct{}{}
		coin, ok := b.coins[k]
		if !ok {
			return fmt.Errorf("%w: missing output", ErrUnauthorized)
		}
		if err := VerifyInput(tx, i, network, input.ScriptSig, coin.Commitment); err != nil {
			return err
		}
		if coin.Value > ^uint64(0)-totalIn {
			return fmt.Errorf("%w: overflow", ErrAccount)
		}
		totalIn += coin.Value
		spent[i] = coin
	}
	var totalOut uint64
	for _, output := range tx.Outputs {
		if output.Value > ^uint64(0)-totalOut {
			return fmt.Errorf("%w: overflow", ErrAccount)
		}
		totalOut += output.Value
	}
	if totalOut > totalIn {
		return fmt.Errorf("%w: outputs exceed inputs", ErrAccount)
	}
	fee := totalIn - totalOut
	if fee < tx.Fee {
		return fmt.Errorf("%w: fee", ErrAccount)
	}
	if fee > totalIn/2 {
		return fmt.Errorf("%w: fee", ErrAccount)
	}
	next := make(map[string]Coin, len(b.coins)-len(spent)+len(tx.Outputs))
	for k, c := range b.coins {
		if _, drop := seen[k]; drop {
			continue
		}
		next[k] = c
	}
	for i, output := range tx.Outputs {
		k := coinKey(tx.Hash, uint32(i))
		if _, ok := next[k]; ok {
			return fmt.Errorf("%w: duplicate output", ErrAccount)
		}
		next[k] = Coin{
			TxHash:     append([]byte(nil), tx.Hash...),
			Index:      uint32(i),
			Value:      output.Value,
			Commitment: append([]byte(nil), output.ScriptPubKey...),
		}
	}
	b.coins = next
	return nil
}

func coinKey(txHash []byte, index uint32) string {
	return hex.EncodeToString(txHash) + ":" + strconv.FormatUint(uint64(index), 10)
}

func cloneCoin(c Coin) Coin {
	return Coin{
		TxHash:     append([]byte(nil), c.TxHash...),
		Index:      c.Index,
		Value:      c.Value,
		Commitment: append([]byte(nil), c.Commitment...),
	}
}
