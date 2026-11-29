package chain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/palaseus/adrenochain/pkg/doccommit"
	"github.com/palaseus/adrenochain/pkg/pqauth"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/txauth"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"github.com/palaseus/adrenochain/pkg/utxo"
	"github.com/stretchr/testify/require"
)

// blockFeesFullCopyReference is the exact baseline full-state-clone blockFees
// implementation from commit 01cc085821cd360bb4f6e4685f19b4d9ba2ce828.
func blockFeesFullCopyReference(state *utxo.UTXOSet, b *block.Block) (uint64, error) {
	if len(b.Transactions) <= 1 {
		return 0, nil
	}
	snap := state.Clone()
	var fees uint64
	for i, tx := range b.Transactions {
		if i == 0 {
			continue
		}
		fee, err := snap.CalculateFee(tx)
		if err != nil {
			return 0, err
		}
		// The declared Fee field is not an input to the subsidy cap.
		fees, err = consensus.AddUint64(fees, fee)
		if err != nil {
			return 0, fmt.Errorf("fee accumulation overflow: %w", err)
		}
		one := &block.Block{Header: b.Header, Transactions: []*block.Transaction{tx}}
		// The clone is discarded after the fee sum. Authorization runs on the real block.
		if err := snap.ApplyBlock(one); err != nil {
			return 0, err
		}
	}
	return fees, nil
}

type utxoStateSnapshot struct {
	entries    []*utxo.UTXO
	balances   map[string]uint64
	utxoCount  int
	addrCount  int
	nativeV2   bool
	networkID  []byte
}

func captureUTXOSnapshot(us *utxo.UTXOSet) utxoStateSnapshot {
	entries := us.Entries()
	balances := make(map[string]uint64, len(entries))
	for _, entry := range entries {
		balances[entry.Address] = us.GetBalance(entry.Address)
	}
	return utxoStateSnapshot{
		entries:   entries,
		balances:  balances,
		utxoCount: us.GetUTXOCount(),
		addrCount: us.GetAddressCount(),
		nativeV2:  us.NativeV2(),
		networkID: append([]byte(nil), us.NetworkID()...),
	}
}

func assertUTXOStateUnchanged(t *testing.T, label string, before utxoStateSnapshot, us *utxo.UTXOSet) {
	t.Helper()
	require.Equal(t, before.utxoCount, us.GetUTXOCount(), "%s: parent UTXO count mutated", label)
	require.Equal(t, before.addrCount, us.GetAddressCount(), "%s: parent address count mutated", label)
	require.Equal(t, before.nativeV2, us.NativeV2(), "%s: parent profile mutated", label)
	require.Equal(t, before.networkID, us.NetworkID(), "%s: parent network ID mutated", label)
	afterEntries := us.Entries()
	require.Equal(t, len(before.entries), len(afterEntries), "%s: parent entry count mutated", label)
	for i := range before.entries {
		require.Equal(t, before.entries[i], afterEntries[i], "%s: parent entry %d mutated", label, i)
	}
	for addr, bal := range before.balances {
		require.Equal(t, bal, us.GetBalance(addr), "%s: parent balance for %s mutated", label, addr)
	}
}

func deterministicKeyPair(t *testing.T, seedByte byte) *crypto_utils.TestKeyPair {
	t.Helper()
	seed := bytes.Repeat([]byte{seedByte}, 32)
	priv, pub := btcec.PrivKeyFromBytes(seed)
	h := sha256.Sum256(pub.SerializeUncompressed())
	addr := hex.EncodeToString(h[len(h)-20:])
	return &crypto_utils.TestKeyPair{
		PrivateKey: priv,
		PublicKey:  pub,
		Address:    addr,
	}
}

func TestBlockFeesDifferentialParity(t *testing.T) {
	type diffCase struct {
		name       string
		chain      *Chain
		state      *utxo.UTXOSet
		block      *block.Block
		wantReject bool
		wantFees   uint64
	}

	var cases []diffCase

	// --- Native V1 setup ---
	v1Store, err := storage.NewStorage(&storage.StorageConfig{DataDir: t.TempDir()})
	require.NoError(t, err)
	defer v1Store.Close()
	v1Chain, err := NewChain(DefaultChainConfig(), testConsensusConfig(), v1Store)
	require.NoError(t, err)
	v1Keys := crypto_utils.NewCryptoTestUtils(t)
	v1Keys.SetNetworkID(v1Chain.NetworkID())
	alice := deterministicKeyPair(t, 0x11)
	bob := deterministicKeyPair(t, 0x22)
	aliceScript, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)
	bobScript, err := hex.DecodeString(bob.Address)
	require.NoError(t, err)

	v1Genesis := v1Chain.GetGenesisBlock()
	v1Diff1 := difficultyAfter(t, v1Chain, v1Genesis)
	v1Block1 := minedValueBlock(v1Genesis, 1, v1Diff1, v1Genesis.Header.Timestamp.Add(time.Second), "cb1", consensus.DevNetInitialSubsidy)
	v1Block1.Transactions[0].Outputs[0].ScriptPubKey = append([]byte(nil), aliceScript...)
	v1Block1.Transactions[0].Hash = v1Block1.Transactions[0].CalculateHash()
	v1Block1.Header.MerkleRoot = v1Block1.CalculateMerkleRoot()
	require.NoError(t, v1Chain.GetConsensus().MineBlock(v1Block1, nil))
	require.NoError(t, v1Chain.AddBlock(v1Block1))

	v1Diff2 := difficultyAfter(t, v1Chain, v1Block1)
	v1Block2 := minedValueBlock(v1Block1, 2, v1Diff2, v1Block1.Header.Timestamp.Add(time.Second), "cb2", consensus.DevNetInitialSubsidy)
	v1Block2.Transactions[0].Outputs[0].ScriptPubKey = append([]byte(nil), bobScript...)
	v1Block2.Transactions[0].Hash = v1Block2.Transactions[0].CalculateHash()
	v1Block2.Header.MerkleRoot = v1Block2.CalculateMerkleRoot()
	require.NoError(t, v1Chain.GetConsensus().MineBlock(v1Block2, nil))
	require.NoError(t, v1Chain.AddBlock(v1Block2))

	v1Parent := v1Chain.GetBestBlock()
	v1NextDiff := difficultyAfter(t, v1Chain, v1Parent)
	v1Coin1 := v1Block1.Transactions[0].Hash
	v1Coin2 := v1Block2.Transactions[0].Hash
	v1Sub3, err := v1Chain.BlockSubsidy(3)
	require.NoError(t, err)

	makeV1Block := func(txs ...*block.Transaction) *block.Block {
		cb := v1Coinbase(3, v1Sub3)
		cb.Outputs[0].ScriptPubKey = append([]byte(nil), aliceScript...)
		cb.Hash = cb.CalculateHash()
		all := append([]*block.Transaction{cb}, txs...)
		b := &block.Block{
			Header: &block.Header{
				Version:       1,
				PrevBlockHash: v1Parent.CalculateHash(),
				Timestamp:     v1Parent.Header.Timestamp.Add(time.Second),
				Difficulty:    v1NextDiff,
				Height:        3,
			},
			Transactions: all,
		}
		return b
	}

	// 1. v1/coinbase_only
	cases = append(cases, diffCase{
		name:     "v1/coinbase_only",
		chain:    v1Chain,
		state:    v1Chain.UTXOSet,
		block:    makeV1Block(),
		wantFees: 0,
	})

	// 2. v1/single_signed_spend
	v1Spend1 := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, consensus.DevNetInitialSubsidy-1000, 1000)
	cases = append(cases, diffCase{
		name:     "v1/single_signed_spend",
		chain:    v1Chain,
		state:    v1Chain.UTXOSet,
		block:    makeV1Block(v1Spend1),
		wantFees: 1000,
	})

	// 3. v1/multi_independent_spends
	v1Spend2 := signedSpend(t, v1Keys, bob, v1Coin2, aliceScript, consensus.DevNetInitialSubsidy-2500, 2500)
	cases = append(cases, diffCase{
		name:     "v1/multi_independent_spends",
		chain:    v1Chain,
		state:    v1Chain.UTXOSet,
		block:    makeV1Block(v1Spend1, v1Spend2),
		wantFees: 3500,
	})

	// 4. v1/dependent_chain_same_block (tx1 -> tx2 -> tx3)
	v1Dep1 := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, 999_000, 1000)
	v1Dep2 := signedSpend(t, v1Keys, bob, v1Dep1.Hash, aliceScript, 997_000, 2000)
	v1Dep3 := signedSpend(t, v1Keys, alice, v1Dep2.Hash, bobScript, 994_000, 3000)
	cases = append(cases, diffCase{
		name:     "v1/dependent_chain_same_block",
		chain:    v1Chain,
		state:    v1Chain.UTXOSet,
		block:    makeV1Block(v1Dep1, v1Dep2, v1Dep3),
		wantFees: 6000,
	})

	// 5. v1/actual_vs_declared_fee_higher
	v1DeclHigh := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, 999_000, 999_999)
	cases = append(cases, diffCase{
		name:     "v1/actual_vs_declared_fee_higher",
		chain:    v1Chain,
		state:    v1Chain.UTXOSet,
		block:    makeV1Block(v1DeclHigh),
		wantFees: 1000,
	})

	// 6. v1/actual_vs_declared_fee_lower
	v1DeclLow := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, 999_000, 0)
	cases = append(cases, diffCase{
		name:     "v1/actual_vs_declared_fee_lower",
		chain:    v1Chain,
		state:    v1Chain.UTXOSet,
		block:    makeV1Block(v1DeclLow),
		wantFees: 1000,
	})

	// 7. v1/changed_witness_mutated_sig
	v1MutWitness := cloneTx(v1Spend1)
	v1MutWitness.Inputs[0].ScriptSig[len(v1MutWitness.Inputs[0].ScriptSig)-1] ^= 0xff
	require.NotEqual(t, v1Spend1.Inputs[0].ScriptSig, v1MutWitness.Inputs[0].ScriptSig,
		"v1/changed_witness_mutated_sig: witness must actually differ")
	v1MutWitness.Hash = v1MutWitness.CalculateHash()
	cases = append(cases, diffCase{
		name:     "v1/changed_witness_mutated_sig",
		chain:    v1Chain,
		state:    v1Chain.UTXOSet,
		block:    makeV1Block(v1MutWitness),
		wantFees: 1000,
	})

	// 8. v1/duplicate_spend_intra_tx
	v1DupIntra := v1Keys.CreateSignedTransaction(
		[]*block.TxInput{
			{PrevTxHash: append([]byte(nil), v1Coin1...), PrevTxIndex: 0, Sequence: 0xffffffff},
			{PrevTxHash: append([]byte(nil), v1Coin1...), PrevTxIndex: 0, Sequence: 0xffffffff},
		},
		[]*block.TxOutput{{Value: 999_000, ScriptPubKey: append([]byte(nil), bobScript...)}},
		map[string]*crypto_utils.TestKeyPair{alice.Address: alice},
		1000,
	)
	v1DupIntra.Hash = v1DupIntra.CalculateHash()
	cases = append(cases, diffCase{
		name:       "v1/duplicate_spend_intra_tx",
		chain:      v1Chain,
		state:      v1Chain.UTXOSet,
		block:      makeV1Block(v1DupIntra),
		wantReject: true,
	})

	// 9. v1/duplicate_spend_inter_tx
	v1Spend1Alt := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, 998_000, 2000)
	cases = append(cases, diffCase{
		name:       "v1/duplicate_spend_inter_tx",
		chain:      v1Chain,
		state:      v1Chain.UTXOSet,
		block:      makeV1Block(v1Spend1, v1Spend1Alt),
		wantReject: true,
	})

	// 10. v1/unknown_spend
	v1Unknown := signedSpend(t, v1Keys, alice, bytes.Repeat([]byte{0x99}, 32), bobScript, 999_000, 1000)
	cases = append(cases, diffCase{
		name:       "v1/unknown_spend",
		chain:      v1Chain,
		state:      v1Chain.UTXOSet,
		block:      makeV1Block(v1Unknown),
		wantReject: true,
	})

	// 11. v1/output_collision_same_address
	v1ColSameState := v1Chain.UTXOSet.Clone()
	v1ColSameTx := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, 999_000, 1000)
	v1ColSameState.AddUTXO(utxo.NewUTXO(v1ColSameTx.Hash, 0, 500, bobScript, bob.Address, false, 2))
	cases = append(cases, diffCase{
		name:     "v1/output_collision_same_address",
		chain:    v1Chain,
		state:    v1ColSameState,
		block:    makeV1Block(v1ColSameTx),
		wantFees: 1000,
	})

	// 12. v1/output_collision_diff_address
	v1ColDiffState := v1Chain.UTXOSet.Clone()
	v1ColDiffTx := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, 999_000, 1000)
	v1ColDiffState.AddUTXO(utxo.NewUTXO(v1ColDiffTx.Hash, 0, 500, aliceScript, alice.Address, false, 2))
	cases = append(cases, diffCase{
		name:     "v1/output_collision_diff_address",
		chain:    v1Chain,
		state:    v1ColDiffState,
		block:    makeV1Block(v1ColDiffTx),
		wantFees: 1000,
	})

	// 13-21. v1/malformed_*
	v1NilInputTx := cloneTx(v1Spend1)
	v1NilInputTx.Inputs = append(v1NilInputTx.Inputs, nil)
	v1NilOutputTx := cloneTx(v1Spend1)
	v1NilOutputTx.Outputs = append(v1NilOutputTx.Outputs, nil)
	v1EmptyHashTx := cloneTx(v1Spend1)
	v1EmptyHashTx.Hash = nil
	v1NoOutTx := cloneTx(v1Spend1)
	v1NoOutTx.Outputs = nil
	v1NoOutTx.Hash = v1NoOutTx.CalculateHash()
	v1ZeroValTx := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, 0, consensus.DevNetInitialSubsidy)
	v1EmptyScriptTx := signedSpend(t, v1Keys, alice, v1Coin1, []byte{}, 999_000, 1000)
	v1BadLockTimeTx := cloneTx(v1Spend1)
	v1BadLockTimeTx.LockTime = uint64(math.MaxUint32) + 1
	v1BadLockTimeTx.Hash = v1BadLockTimeTx.CalculateHash()
	v1OverSpendTx := signedSpend(t, v1Keys, alice, v1Coin1, bobScript, consensus.DevNetInitialSubsidy+1, 0)

	cases = append(cases,
		diffCase{name: "v1/malformed_nil_tx", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(nil), wantReject: true},
		diffCase{name: "v1/malformed_nil_input", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(v1NilInputTx), wantReject: true},
		diffCase{name: "v1/malformed_nil_output", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(v1NilOutputTx), wantReject: true},
		diffCase{name: "v1/malformed_empty_hash", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(v1EmptyHashTx), wantReject: true},
		diffCase{name: "v1/malformed_no_outputs", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(v1NoOutTx), wantReject: true},
		diffCase{name: "v1/malformed_zero_value_output", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(v1ZeroValTx), wantReject: true},
		diffCase{name: "v1/malformed_empty_script", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(v1EmptyScriptTx), wantReject: true},
		diffCase{name: "v1/malformed_locktime_overflow", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(v1BadLockTimeTx), wantReject: true},
		diffCase{name: "v1/malformed_output_exceeds_input", chain: v1Chain, state: v1Chain.UTXOSet, block: makeV1Block(v1OverSpendTx), wantReject: true},
	)

	// 22. v1/monetary_input_sum_overflow
	v1OverflowState := v1Chain.UTXOSet.Clone()
	hMaxA := bytes.Repeat([]byte{0xa1}, 32)
	hMaxB := bytes.Repeat([]byte{0xa2}, 32)
	v1OverflowState.AddUTXO(utxo.NewUTXO(hMaxA, 0, math.MaxUint64-10, aliceScript, alice.Address, false, 2))
	v1OverflowState.AddUTXO(utxo.NewUTXO(hMaxB, 0, 20, bobScript, bob.Address, false, 2))
	_, ovfErr := consensus.AddUint64(math.MaxUint64-10, 20)
	require.Error(t, ovfErr, "v1/monetary_input_sum_overflow: checked input sum must overflow")
	v1InOverflowTx := &block.Transaction{
		Version: 1,
		Inputs: []*block.TxInput{
			{PrevTxHash: hMaxA, PrevTxIndex: 0, Sequence: 0xffffffff},
			{PrevTxHash: hMaxB, PrevTxIndex: 0, Sequence: 0xffffffff},
		},
		Outputs: []*block.TxOutput{{Value: 100, ScriptPubKey: bobScript}},
	}
	v1InOverflowTx.Hash = v1InOverflowTx.CalculateHash()
	cases = append(cases, diffCase{
		name:       "v1/monetary_input_sum_overflow",
		chain:      v1Chain,
		state:      v1OverflowState,
		block:      makeV1Block(v1InOverflowTx),
		wantReject: true,
	})

	// 23. v1/monetary_fee_accumulation_overflow
	v1FeeOvfState := v1Chain.UTXOSet.Clone()
	hFeeA := bytes.Repeat([]byte{0xb1}, 32)
	hFeeB := bytes.Repeat([]byte{0xb2}, 32)
	v1FeeOvfState.AddUTXO(utxo.NewUTXO(hFeeA, 0, math.MaxUint64-4, aliceScript, alice.Address, false, 2))
	v1FeeOvfState.AddUTXO(utxo.NewUTXO(hFeeB, 0, 20, bobScript, bob.Address, false, 2))
	_, feeOvfErr := consensus.AddUint64(math.MaxUint64-5, 10)
	require.Error(t, feeOvfErr, "v1/monetary_fee_accumulation_overflow: checked fee sum must overflow")
	v1FeeTx1 := signedSpend(t, v1Keys, alice, hFeeA, bobScript, 1, math.MaxUint64-5)
	v1FeeTx2 := signedSpend(t, v1Keys, bob, hFeeB, aliceScript, 10, 10)
	cases = append(cases, diffCase{
		name:       "v1/monetary_fee_accumulation_overflow",
		chain:      v1Chain,
		state:      v1FeeOvfState,
		block:      makeV1Block(v1FeeTx1, v1FeeTx2),
		wantReject: true,
	})

	// 24. v1/address_balance_overflow (untouched UTXO gives bob MaxUint64-50; tx adds 100 to bob)
	carol := deterministicKeyPair(t, 0x33)
	carolScript, err := hex.DecodeString(carol.Address)
	require.NoError(t, err)
	v1AddrOvfState := v1Chain.UTXOSet.Clone()
	hCarolBig := bytes.Repeat([]byte{0xc1}, 32)
	v1AddrOvfState.AddUTXO(utxo.NewUTXO(hCarolBig, 0, math.MaxUint64-50, carolScript, carol.Address, false, 2))
	_, addrOvfErr := consensus.AddUint64(math.MaxUint64-50, 100)
	require.Error(t, addrOvfErr, "v1/address_balance_overflow: checked address balance must overflow")
	v1ToCarol := signedSpend(t, v1Keys, alice, v1Coin1, carolScript, 100, consensus.DevNetInitialSubsidy-100)
	cases = append(cases, diffCase{
		name:       "v1/address_balance_overflow",
		chain:      v1Chain,
		state:      v1AddrOvfState,
		block:      makeV1Block(v1ToCarol),
		wantReject: true,
	})

	// 25. v1/address_balance_near_max_no_overflow (spends 100 from carol, sends 100 to carol)
	v1AddrSafeState := v1Chain.UTXOSet.Clone()
	hCarolSpend := bytes.Repeat([]byte{0xc2}, 32)
	v1AddrSafeState.AddUTXO(utxo.NewUTXO(hCarolBig, 0, math.MaxUint64-150, carolScript, carol.Address, false, 2))
	v1AddrSafeState.AddUTXO(utxo.NewUTXO(hCarolSpend, 0, 100, carolScript, carol.Address, false, 2))
	_, nearMaxErr := consensus.AddUint64(math.MaxUint64-150, 100)
	require.NoError(t, nearMaxErr, "v1/address_balance_near_max_no_overflow: checked address balance must not overflow")
	v1CarolSelf := signedSpend(t, v1Keys, carol, hCarolSpend, carolScript, 90, 10)
	cases = append(cases, diffCase{
		name:     "v1/address_balance_near_max_no_overflow",
		chain:    v1Chain,
		state:    v1AddrSafeState,
		block:    makeV1Block(v1CarolSelf),
		wantFees: 10,
	})

	// --- Native V2 setup ---
	priv, pub := mustSecp(t)
	program := hash160(pub)
	mlPub, mlPriv := mustML(t)
	hySec, hyPub := mustSecp(t)
	hyMLPub, hyMLPriv := mustML(t)
	mlDesc := mustDesc(t, pqauth.SuiteMLDSA65, pqauth.Key{Alg: pqauth.AlgMLDSA65, Public: mlPub})
	hyDesc := mustDesc(t, pqauth.SuiteHybridAND,
		pqauth.Key{Alg: pqauth.AlgSecp256k1, Public: hyPub},
		pqauth.Key{Alg: pqauth.AlgMLDSA65, Public: hyMLPub})
	mlLock := mustCommit(t, mlDesc)
	hyLock := mustCommit(t, hyDesc)

	v2Chain, v2Store := openV2(t, easyConsensus(), program, t.TempDir())
	defer v2Store.Close()
	v2Gen := v2Chain.GetGenesisBlock()
	v2Sub1, err := v2Chain.BlockSubsidy(1)
	require.NoError(t, err)
	v2CB1 := v2Coinbase(t, 1, v2Sub1, txv2.OutLegacy, program)
	v2B1 := mustMine(t, v2Chain, v2Gen, v2Gen.Header.Timestamp.Add(40*time.Second), v2CB1)
	require.NoError(t, v2Chain.AddBlock(v2B1))
	v2CB1ID := mustIntent(t, v2Chain, v2CB1)

	doc := []byte("adrenochain gate1 differential doc commitment")
	salt := bytes.Repeat([]byte{0x42}, 32)
	commitment, err := doccommit.Commit(doc, salt, nil, false)
	require.NoError(t, err)

	v2Split := signOne(t, v2Chain, v2CB1ID, 0, coinOut(program, v2Sub1), txauth.Secrets{Secp: priv}, 100_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 300_000, Body: program},
		txv2.Output{Type: txv2.OutMLDSA, Value: 300_000, Body: mlLock},
		txv2.Output{Type: txv2.OutHybrid, Value: 300_000, Body: hyLock},
	)
	v2Sub2, err := v2Chain.BlockSubsidy(2)
	require.NoError(t, err)
	v2B2 := mustMine(t, v2Chain, v2B1, v2B1.Header.Timestamp.Add(40*time.Second),
		v2Coinbase(t, 2, v2Sub2, txv2.OutLegacy, program), v2Split)
	require.NoError(t, v2Chain.AddBlock(v2B2))
	v2SplitID := mustIntent(t, v2Chain, v2Split)

	v2Sub3, err := v2Chain.BlockSubsidy(3)
	require.NoError(t, err)
	makeV2BlockWithCB := func(cb *block.Transaction, txs ...*block.Transaction) *block.Block {
		all := append([]*block.Transaction{cb}, txs...)
		return &block.Block{
			Header: &block.Header{
				Version:       1,
				PrevBlockHash: v2B2.CalculateHash(),
				Timestamp:     v2B2.Header.Timestamp.Add(40 * time.Second),
				Difficulty:    1,
				Height:        3,
			},
			Transactions: all,
		}
	}
	makeV2Block := func(txs ...*block.Transaction) *block.Block {
		return makeV2BlockWithCB(v2Coinbase(t, 3, v2Sub3, txv2.OutLegacy, program), txs...)
	}

	// 26. v2/coinbase_only
	cases = append(cases, diffCase{
		name:     "v2/coinbase_only",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(),
		wantFees: 0,
	})

	// 27. v2/classical_signed
	v2ClassicSpend := signOne(t, v2Chain, v2SplitID, 0, coinOut(program, 300_000), txauth.Secrets{Secp: priv}, 10_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 290_000, Body: program})
	cases = append(cases, diffCase{
		name:     "v2/classical_signed",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2ClassicSpend),
		wantFees: 10_000,
	})

	// 28. v2/mldsa65_signed
	v2MLSpend := signOne(t, v2Chain, v2SplitID, 1, coinOut(mlLock, 300_000), txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}, 15_000,
		txv2.Output{Type: txv2.OutMLDSA, Value: 285_000, Body: mlLock})
	cases = append(cases, diffCase{
		name:     "v2/mldsa65_signed",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2MLSpend),
		wantFees: 15_000,
	})

	// 29. v2/hybrid_signed
	v2HySpend := signOne(t, v2Chain, v2SplitID, 2, txv2.Output{Type: txv2.OutHybrid, Value: 300_000, Body: hyLock},
		txauth.Secrets{Secp: hySec, ML: hyMLPriv, Descriptor: hyDesc}, 20_000,
		txv2.Output{Type: txv2.OutHybrid, Value: 280_000, Body: hyLock})
	cases = append(cases, diffCase{
		name:     "v2/hybrid_signed",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2HySpend),
		wantFees: 20_000,
	})

	// 30. v2/mixed_authorization_multi_tx
	cases = append(cases, diffCase{
		name:     "v2/mixed_authorization_multi_tx",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2ClassicSpend, v2MLSpend, v2HySpend),
		wantFees: 45_000,
	})

	// 31. v2/mixed_authorization_single_tx
	v2MultiIn := signMany(t, v2Chain, []nativeInput{
		{prev: v2SplitID, index: 0, prevOut: coinOut(program, 300_000), sec: txauth.Secrets{Secp: priv}},
		{prev: v2SplitID, index: 1, prevOut: coinOut(mlLock, 300_000), sec: txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}},
		{prev: v2SplitID, index: 2, prevOut: txv2.Output{Type: txv2.OutHybrid, Value: 300_000, Body: hyLock}, sec: txauth.Secrets{Secp: hySec, ML: hyMLPriv, Descriptor: hyDesc}},
	}, 50_000, txv2.Output{Type: txv2.OutLegacy, Value: 850_000, Body: program})
	cases = append(cases, diffCase{
		name:     "v2/mixed_authorization_single_tx",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2MultiIn),
		wantFees: 50_000,
	})

	// 32. v2/dependent_chain_mixed_auth (classical -> ML-DSA-65 -> hybrid)
	v2Dep1 := signOne(t, v2Chain, v2SplitID, 0, coinOut(program, 300_000), txauth.Secrets{Secp: priv}, 10_000,
		txv2.Output{Type: txv2.OutMLDSA, Value: 290_000, Body: mlLock})
	v2Dep1ID := mustIntent(t, v2Chain, v2Dep1)
	v2Dep2 := signOne(t, v2Chain, v2Dep1ID, 0, coinOut(mlLock, 290_000), txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}, 20_000,
		txv2.Output{Type: txv2.OutHybrid, Value: 270_000, Body: hyLock})
	v2Dep2ID := mustIntent(t, v2Chain, v2Dep2)
	v2Dep3 := signOne(t, v2Chain, v2Dep2ID, 0, txv2.Output{Type: txv2.OutHybrid, Value: 270_000, Body: hyLock},
		txauth.Secrets{Secp: hySec, ML: hyMLPriv, Descriptor: hyDesc}, 30_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 240_000, Body: program})
	cases = append(cases, diffCase{
		name:     "v2/dependent_chain_mixed_auth",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2Dep1, v2Dep2, v2Dep3),
		wantFees: 60_000,
	})

	// 33. v2/changed_witness_re_signed_dependent (re-signed ML-DSA-65 witness preserves IntentID)
	v2ParentA := signOne(t, v2Chain, v2SplitID, 1, coinOut(mlLock, 300_000), txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}, 15_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 285_000, Body: program})
	v2ParentB := signOne(t, v2Chain, v2SplitID, 1, coinOut(mlLock, 300_000), txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}, 15_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 285_000, Body: program})
	v2ParentIntent := mustIntent(t, v2Chain, v2ParentA)
	require.Equal(t, v2ParentIntent, mustIntent(t, v2Chain, v2ParentB))
	v2Child := signOne(t, v2Chain, v2ParentIntent, 0, coinOut(program, 285_000), txauth.Secrets{Secp: priv}, 5_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 280_000, Body: program})
	cases = append(cases, diffCase{
		name:     "v2/changed_witness_re_signed_dependent",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2ParentB, v2Child),
		wantFees: 20_000,
	})

	// 34. v2/changed_witness_corrupted (corrupted ML-DSA-65 signature byte inside witness)
	v2BadMLWit := cloneNative(v2MLSpend)
	v2BadMLWit.Inputs[0].ScriptSig[len(v2BadMLWit.Inputs[0].ScriptSig)-1] ^= 1
	require.NotEqual(t, v2MLSpend.Inputs[0].ScriptSig, v2BadMLWit.Inputs[0].ScriptSig,
		"v2/changed_witness_corrupted: witness must actually differ")
	v2BadMLWit.Hash = v2BadMLWit.CalculateHash()
	cases = append(cases, diffCase{
		name:     "v2/changed_witness_corrupted",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2BadMLWit),
		wantFees: 15_000,
	})

	// 35. v2/document_carrier_with_change
	v2DocSpend := signOne(t, v2Chain, v2SplitID, 0, coinOut(program, 300_000), txauth.Secrets{Secp: priv}, 12_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 288_000, Body: program},
		txv2.Output{Type: txv2.OutData, Value: 0, Body: commitment[:]})
	cases = append(cases, diffCase{
		name:     "v2/document_carrier_with_change",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2DocSpend),
		wantFees: 12_000,
	})

	// 36. v2/document_carrier_only_output
	v2DocOnly := signOne(t, v2Chain, v2SplitID, 0, coinOut(program, 300_000), txauth.Secrets{Secp: priv}, 300_000,
		txv2.Output{Type: txv2.OutData, Value: 0, Body: commitment[:]})
	cases = append(cases, diffCase{
		name:     "v2/document_carrier_only_output",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2DocOnly),
		wantFees: 300_000,
	})

	// 37. v2/coinbase_with_document_carrier
	v2CBDoc := &block.Transaction{
		Version:  1,
		LockTime: 3,
		Outputs: []*block.TxOutput{
			{Value: v2Sub3, ScriptPubKey: nativeLock(t, txv2.OutLegacy, program)},
			{Value: 0, ScriptPubKey: nativeLock(t, txv2.OutData, commitment[:])},
		},
	}
	v2CBDoc.Hash = v2CBDoc.CalculateHash()
	cases = append(cases, diffCase{
		name:     "v2/coinbase_with_document_carrier",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2BlockWithCB(v2CBDoc, v2DocSpend),
		wantFees: 12_000,
	})

	// 38. v2/actual_vs_declared_fee_diff
	v2DeclDiff := signOne(t, v2Chain, v2SplitID, 0, coinOut(program, 300_000), txauth.Secrets{Secp: priv}, 999_999,
		txv2.Output{Type: txv2.OutLegacy, Value: 290_000, Body: program})
	cases = append(cases, diffCase{
		name:     "v2/actual_vs_declared_fee_diff",
		chain:    v2Chain,
		state:    v2Chain.UTXOSet,
		block:    makeV2Block(v2DeclDiff),
		wantFees: 10_000,
	})

	// 39. v2/duplicate_spend_intra_tx
	v2DupIntra := signMany(t, v2Chain, []nativeInput{
		{prev: v2SplitID, index: 0, prevOut: coinOut(program, 300_000), sec: txauth.Secrets{Secp: priv}},
		{prev: v2SplitID, index: 0, prevOut: coinOut(program, 300_000), sec: txauth.Secrets{Secp: priv}},
	}, 10_000, txv2.Output{Type: txv2.OutLegacy, Value: 290_000, Body: program})
	cases = append(cases, diffCase{
		name:       "v2/duplicate_spend_intra_tx",
		chain:      v2Chain,
		state:      v2Chain.UTXOSet,
		block:      makeV2Block(v2DupIntra),
		wantReject: true,
	})

	// 40. v2/duplicate_spend_inter_tx
	v2ClassicSpend2 := signOne(t, v2Chain, v2SplitID, 0, coinOut(program, 300_000), txauth.Secrets{Secp: priv}, 20_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 280_000, Body: program})
	cases = append(cases, diffCase{
		name:       "v2/duplicate_spend_inter_tx",
		chain:      v2Chain,
		state:      v2Chain.UTXOSet,
		block:      makeV2Block(v2ClassicSpend, v2ClassicSpend2),
		wantReject: true,
	})

	// 41. v2/unknown_spend
	v2Unknown := signOne(t, v2Chain, bytes.Repeat([]byte{0x55}, 32), 0, coinOut(program, 300_000), txauth.Secrets{Secp: priv}, 10_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 290_000, Body: program})
	cases = append(cases, diffCase{
		name:       "v2/unknown_spend",
		chain:      v2Chain,
		state:      v2Chain.UTXOSet,
		block:      makeV2Block(v2Unknown),
		wantReject: true,
	})

	// 42. v2/output_collision_intent_exists (add v2ClassicSpend's IntentID to parent state)
	v2ColState := v2Chain.UTXOSet.Clone()
	v2ClassicID := mustIntent(t, v2Chain, v2ClassicSpend)
	v2ColLock := nativeLock(t, txv2.OutLegacy, program)
	v2ColState.AddUTXO(utxo.NewUTXO(v2ClassicID, 0, 500, v2ColLock, hex.EncodeToString(v2ColLock), false, 2))
	cases = append(cases, diffCase{
		name:       "v2/output_collision_intent_exists",
		chain:      v2Chain,
		state:      v2ColState,
		block:      makeV2Block(v2ClassicSpend),
		wantReject: true,
	})

	// 43-48. v2/malformed_*
	v2BadVer := cloneNative(v2ClassicSpend)
	v2BadVer.Version = 99
	v2BadWit := cloneNative(v2ClassicSpend)
	v2BadWit.Inputs[0].ScriptSig = []byte{0xff, 0x00, 0x01}
	v2BadLock := cloneNative(v2ClassicSpend)
	v2BadLock.Outputs[0].ScriptPubKey = []byte{0x01, 0x02, 0x03}
	v2ZeroVal := cloneNative(v2ClassicSpend)
	v2ZeroVal.Outputs[0].Value = 0
	v2ZeroVal.Hash = v2ZeroVal.CalculateHash()
	v2OverSpend := cloneNative(v2ClassicSpend)
	v2OverSpend.Outputs[0].Value = 300_001
	v2OverSpend.Hash = v2OverSpend.CalculateHash()

	cases = append(cases,
		diffCase{name: "v2/malformed_nil_tx", chain: v2Chain, state: v2Chain.UTXOSet, block: makeV2Block(nil), wantReject: true},
		diffCase{name: "v2/malformed_bad_version", chain: v2Chain, state: v2Chain.UTXOSet, block: makeV2Block(v2BadVer), wantReject: true},
		diffCase{name: "v2/malformed_bad_witness_script", chain: v2Chain, state: v2Chain.UTXOSet, block: makeV2Block(v2BadWit), wantReject: true},
		diffCase{name: "v2/malformed_bad_lock_script", chain: v2Chain, state: v2Chain.UTXOSet, block: makeV2Block(v2BadLock), wantReject: true},
		diffCase{name: "v2/malformed_zero_value_non_data", chain: v2Chain, state: v2Chain.UTXOSet, block: makeV2Block(v2ZeroVal), wantReject: true},
		diffCase{name: "v2/malformed_output_exceeds_input", chain: v2Chain, state: v2Chain.UTXOSet, block: makeV2Block(v2OverSpend), wantReject: true},
	)

	// 49. v2/monetary_input_sum_overflow
	v2OvfState := v2Chain.UTXOSet.Clone()
	v2HMaxA := bytes.Repeat([]byte{0xd1}, 32)
	v2HMaxB := bytes.Repeat([]byte{0xd2}, 32)
	v2OvfLock := nativeLock(t, txv2.OutLegacy, program)
	v2OvfAddr := hex.EncodeToString(v2OvfLock)
	v2OvfState.AddUTXO(utxo.NewUTXO(v2HMaxA, 0, math.MaxUint64-10, v2OvfLock, v2OvfAddr, false, 2))
	v2OvfState.AddUTXO(utxo.NewUTXO(v2HMaxB, 0, 20, v2OvfLock, v2OvfAddr, false, 2))
	_, v2OvfErr := consensus.AddUint64(math.MaxUint64-10, 20)
	require.Error(t, v2OvfErr, "v2/monetary_input_sum_overflow: checked input sum must overflow")
	v2InOvfTx := signMany(t, v2Chain, []nativeInput{
		{prev: v2HMaxA, index: 0, prevOut: coinOut(program, 1000), sec: txauth.Secrets{Secp: priv}},
		{prev: v2HMaxB, index: 0, prevOut: coinOut(program, 1000), sec: txauth.Secrets{Secp: priv}},
	}, 100, txv2.Output{Type: txv2.OutLegacy, Value: 1000, Body: program})
	cases = append(cases, diffCase{
		name:       "v2/monetary_input_sum_overflow",
		chain:      v2Chain,
		state:      v2OvfState,
		block:      makeV2Block(v2InOvfTx),
		wantReject: true,
	})

	// 50. v2/monetary_fee_accumulation_overflow
	// tx1 drains addrA from MaxUint64-4 to 0 (fee MaxUint64-1004); tx2 spends from a
	// DIFFERENT addrB (balance 2005, fee 1005); AddUint64(MaxUint64-1004, 1005) overflows
	// uint64 -> the checked arithmetic boundary is exercised, not an incidental ApplyBlock
	// balance failure (the two UTXOs no longer share an address).
	v2FeeOvfState := v2Chain.UTXOSet.Clone()
	v2HFeeA := bytes.Repeat([]byte{0xe1}, 32)
	v2HFeeB := bytes.Repeat([]byte{0xe2}, 32)
	v2OvfLock2 := nativeLock(t, txv2.OutLegacy, bytes.Repeat([]byte{0x78}, 20))
	v2OvfAddr2 := hex.EncodeToString(v2OvfLock2)
	v2FeeOvfState.AddUTXO(utxo.NewUTXO(v2HFeeA, 0, math.MaxUint64-4, v2OvfLock, v2OvfAddr, false, 2))
	v2FeeOvfState.AddUTXO(utxo.NewUTXO(v2HFeeB, 0, 2005, v2OvfLock2, v2OvfAddr2, false, 2))
	v2FeeTx1 := signOne(t, v2Chain, v2HFeeA, 0, coinOut(program, math.MaxUint64-4), txauth.Secrets{Secp: priv}, math.MaxUint64-1004,
		txv2.Output{Type: txv2.OutLegacy, Value: 1000, Body: program})
	v2FeeTx2 := signOne(t, v2Chain, v2HFeeB, 0, coinOut(program, 2005), txauth.Secrets{Secp: priv}, 1005,
		txv2.Output{Type: txv2.OutLegacy, Value: 1000, Body: program})
	cases = append(cases, diffCase{
		name:       "v2/monetary_fee_accumulation_overflow",
		chain:      v2Chain,
		state:      v2FeeOvfState,
		block:      makeV2Block(v2FeeTx1, v2FeeTx2),
		wantReject: true,
	})

	// 51. v2/address_balance_overflow
	v2AddrOvfState := v2Chain.UTXOSet.Clone()
	otherProg := bytes.Repeat([]byte{0x77}, 20)
	otherLock := nativeLock(t, txv2.OutLegacy, otherProg)
	otherAddr := hex.EncodeToString(otherLock)
	v2AddrOvfState.AddUTXO(utxo.NewUTXO(bytes.Repeat([]byte{0xf1}, 32), 0, math.MaxUint64-50, otherLock, otherAddr, false, 2))
	_, v2AddrOvfErr := consensus.AddUint64(math.MaxUint64-50, 1000)
	require.Error(t, v2AddrOvfErr, "v2/address_balance_overflow: checked address balance must overflow")
	v2ToOther := signOne(t, v2Chain, v2SplitID, 0, coinOut(program, 300_000), txauth.Secrets{Secp: priv}, 299_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 1000, Body: otherProg})
	cases = append(cases, diffCase{
		name:       "v2/address_balance_overflow",
		chain:      v2Chain,
		state:      v2AddrOvfState,
		block:      makeV2Block(v2ToOther),
		wantReject: true,
	})

	t.Logf("paired_differential_cases=%d", len(cases))
	for idx, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			before := captureUTXOSnapshot(tc.state)

			refFees, refErr := blockFeesFullCopyReference(tc.state, tc.block)
			assertUTXOStateUnchanged(t, "reference", before, tc.state)

			modFees, modErr := tc.chain.blockFees(tc.state, tc.block)
			assertUTXOStateUnchanged(t, "modified", before, tc.state)

			require.Equal(t, refErr == nil, modErr == nil,
				"case %d (%s): parity mismatch refErr=%v modErr=%v", idx+1, tc.name, refErr, modErr)
			require.Equal(t, tc.wantReject, refErr != nil,
				"case %d (%s): unexpected outcome refErr=%v", idx+1, tc.name, refErr)
			if refErr == nil {
				require.Equal(t, tc.wantFees, refFees, "case %d (%s): reference fee mismatch", idx+1, tc.name)
				require.Equal(t, refFees, modFees, "case %d (%s): modified fee %d != reference fee %d", idx+1, tc.name, modFees, refFees)
			}
			t.Logf("case=%d name=%s reject=%t ref_fees=%d mod_fees=%d parity=OK", idx+1, tc.name, refErr != nil, refFees, modFees)
		})
	}
}
