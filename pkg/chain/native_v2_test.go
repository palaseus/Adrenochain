package chain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/doccommit"
	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/pqauth"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/palaseus/adrenochain/pkg/txauth"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"github.com/stretchr/testify/require"
)

func TestNativeV2DevnetDigestStaysFrozen(t *testing.T) {
	store := tempStore(t)
	chain, err := NewChain(DefaultChainConfig(), consensus.DefaultConsensusConfig(), store)
	require.NoError(t, err)
	require.False(t, chain.UTXOSet.NativeV2())
	require.Equal(t, "018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4", hex.EncodeToString(chain.NetworkID()))
	genesis := chain.GetGenesisBlock()
	require.Equal(t, []byte("COINBASE_0"), genesis.Transactions[0].Outputs[0].ScriptPubKey)
}

func TestNativeV2IntraBlockMoneyAndRestart(t *testing.T) {
	priv, pub := mustSecp(t)
	program := hash160(pub)
	cons := easyConsensus()
	dir := t.TempDir()
	chain, store := openV2(t, cons, program, dir)
	defer store.Close()
	genesis := chain.GetGenesisBlock()
	require.NotEqual(t, "018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4", hex.EncodeToString(chain.NetworkID()))
	require.True(t, chain.UTXOSet.NativeV2())

	subsidy, err := chain.BlockSubsidy(1)
	require.NoError(t, err)
	coinbase := v2Coinbase(t, 1, subsidy, txv2.OutLegacy, program)
	block1 := mustMine(t, chain, genesis, genesis.Header.Timestamp.Add(time.Second), coinbase)
	require.NoError(t, chain.AddBlock(block1))
	parentIntent := mustIntent(t, chain, coinbase)
	require.NotNil(t, chain.UTXOSet.GetUTXO(parentIntent, 0))
	require.NotEqual(t, parentIntent, coinbase.Hash)

	pay, err := chain.BlockSubsidy(2)
	require.NoError(t, err)
	coin2 := v2Coinbase(t, 2, pay, txv2.OutLegacy, program)
	first := signOne(t, chain, parentIntent, 0, coinOut(program, subsidy), txauth.Secrets{Secp: priv}, 400_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 600_000, Body: program})
	secondIntent := mustIntent(t, chain, first)
	second := signOne(t, chain, secondIntent, 0, coinOut(program, 600_000), txauth.Secrets{Secp: priv}, 100_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 500_000, Body: program})
	block2 := mustMine(t, chain, block1, block1.Header.Timestamp.Add(time.Second), coin2, first, second)
	require.NoError(t, chain.AddBlock(block2))
	require.Nil(t, chain.UTXOSet.GetUTXO(parentIntent, 0))
	require.Nil(t, chain.UTXOSet.GetUTXO(secondIntent, 0))
	require.Equal(t, uint64(500_000), chain.UTXOSet.GetUTXO(mustIntent(t, chain, second), 0).Value)

	before := chain.UTXOSet.GetStats()
	tip := append([]byte(nil), chain.GetTipHash()...)
	dup := signOne(t, chain, mustIntent(t, chain, second), 0, coinOut(program, 500_000), txauth.Secrets{Secp: priv}, 100_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 400_000, Body: program})
	again := signOne(t, chain, mustIntent(t, chain, second), 0, coinOut(program, 500_000), txauth.Secrets{Secp: priv}, 100_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 400_000, Body: bytes.Repeat([]byte{0x22}, 20)})
	bad := mustMine(t, chain, block2, block2.Header.Timestamp.Add(time.Second), v2Coinbase(t, 3, pay, txv2.OutLegacy, program), dup, again)
	require.Error(t, chain.AddBlock(bad))
	require.Equal(t, tip, chain.GetTipHash())
	require.Equal(t, before, chain.UTXOSet.GetStats())

	flipped := cloneNative(first)
	flipped.Inputs[0].ScriptSig[len(flipped.Inputs[0].ScriptSig)-1] ^= 1
	flipped.Hash = flipped.CalculateHash()
	rejected := mustMine(t, chain, block2, block2.Header.Timestamp.Add(2*time.Second), v2Coinbase(t, 3, pay, txv2.OutLegacy, program), flipped)
	require.Error(t, chain.AddBlock(rejected))
	require.Equal(t, tip, chain.GetTipHash())

	supply, err := chain.TotalValue()
	require.NoError(t, err)
	// Genesis 5 plus two subsidies, minus the 400_000 and 100_000 that the
	// coinbases did not collect.
	require.Equal(t, consensus.DevNetGenesisAllocation+2*subsidy-500_000, supply)

	restarted, err := NewChain(chain.config, cons, store)
	require.NoError(t, err)
	require.Equal(t, chain.GetTipHash(), restarted.GetTipHash())
	require.Equal(t, supply, mustTotal(t, restarted))
	require.Equal(t, uint64(500_000), restarted.UTXOSet.GetUTXO(mustIntent(t, restarted, second), 0).Value)
}

func TestNativeV2SpendsDocumentMLDSAAndHybrid(t *testing.T) {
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

	cons := easyConsensus()
	chain, store := openV2(t, cons, program, t.TempDir())
	defer store.Close()
	network := chain.NetworkID()
	genesis := chain.GetGenesisBlock()
	subsidy, err := chain.BlockSubsidy(1)
	require.NoError(t, err)
	coinbase := v2Coinbase(t, 1, subsidy, txv2.OutLegacy, program)
	block1 := mustMine(t, chain, genesis, genesis.Header.Timestamp.Add(40*time.Second), coinbase)
	require.NoError(t, chain.AddBlock(block1))
	coinID := mustIntent(t, chain, coinbase)

	doc := []byte("adrenochain native-v2 development anchor\n")
	salt := bytes.Repeat([]byte{0x42}, 32)
	commitment, err := doccommit.Commit(doc, salt, nil, false)
	require.NoError(t, err)
	outputs := []txv2.Output{
		{Type: txv2.OutLegacy, Value: 200_000, Body: program},
		{Type: txv2.OutMLDSA, Value: 200_000, Body: mlLock},
		{Type: txv2.OutHybrid, Value: 200_000, Body: hyLock},
		{Type: txv2.OutData, Value: 0, Body: commitment[:]},
	}
	created := signOne(t, chain, coinID, 0, coinOut(program, subsidy), txauth.Secrets{Secp: priv}, 400_000, outputs...)
	pay, err := chain.BlockSubsidy(2)
	require.NoError(t, err)
	block2 := mustMine(t, chain, block1, block1.Header.Timestamp.Add(40*time.Second),
		v2Coinbase(t, 2, pay, txv2.OutLegacy, program), created)
	require.NoError(t, chain.AddBlock(block2))
	createdID := mustIntent(t, chain, created)
	require.NotNil(t, chain.UTXOSet.GetUTXO(createdID, 0))
	require.NotNil(t, chain.UTXOSet.GetUTXO(createdID, 1))
	require.NotNil(t, chain.UTXOSet.GetUTXO(createdID, 2))
	require.Nil(t, chain.UTXOSet.GetUTXO(createdID, 3))
	require.NotEqual(t, created.CalculateHash(), createdID)

	tip := append([]byte(nil), chain.GetTipHash()...)
	stats := chain.UTXOSet.GetStats()
	reject := func(tx *block.Transaction) {
		t.Helper()
		next, err := chain.BlockSubsidy(3)
		require.NoError(t, err)
		bad := mustMine(t, chain, chain.GetBestBlock(), chain.GetBestBlock().Header.Timestamp.Add(time.Second),
			v2Coinbase(t, 3, next, txv2.OutLegacy, program), tx)
		require.Error(t, chain.AddBlock(bad))
		require.Equal(t, tip, chain.GetTipHash())
		require.Equal(t, stats, chain.UTXOSet.GetStats())
	}

	flipped := cloneNative(created)
	flipped.Inputs[0].ScriptSig[len(flipped.Inputs[0].ScriptSig)-1] ^= 1
	flipped.Hash = flipped.CalculateHash()
	// The creating transaction is already accepted. Build a bad spend instead.
	badML := signOne(t, chain, createdID, 1, coinOut(mlLock, 200_000), txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}, 10_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 190_000, Body: program})
	badML.Inputs[0].ScriptSig[len(badML.Inputs[0].ScriptSig)-1] ^= 1
	badML.Hash = badML.CalculateHash()
	reject(badML)

	legacyBody := bytes.Repeat([]byte{0x33}, txv2.LegacyWitLen)
	legacyWit, err := txv2.WitnessScript(txv2.Witness{Type: txv2.WitLegacy, Body: legacyBody})
	require.NoError(t, err)
	downgrade := cloneNative(badML)
	downgrade.Inputs[0].ScriptSig = legacyWit
	downgrade.Hash = downgrade.CalculateHash()
	reject(downgrade)

	dataSpend := cloneNative(badML)
	dataSpend.Inputs[0].PrevTxIndex = 3
	dataSpend.Hash = dataSpend.CalculateHash()
	reject(dataSpend)

	wrongNet := signWithNetwork(t, bytes.Repeat([]byte{0x11}, 32), createdID, 1, coinOut(mlLock, 200_000), txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}, 10_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 190_000, Body: program})
	reject(wrongNet)

	rich := signOne(t, chain, createdID, 1, coinOut(mlLock, 200_000), txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}, 100,
		txv2.Output{Type: txv2.OutLegacy, Value: txv2.Dust, Body: program})
	logical := mustLogical(t, network, rich)
	require.NoError(t, txauth.Authorize(logical, 0, coinOut(mlLock, 200_000)))
	reject(rich)

	change := bytes.Repeat([]byte{0x7e}, 20)
	spend := signMany(t, chain, []nativeInput{
		{prev: createdID, index: 0, prevOut: coinOut(program, 200_000), sec: txauth.Secrets{Secp: priv}},
		{prev: createdID, index: 1, prevOut: coinOut(mlLock, 200_000), sec: txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}},
		{prev: createdID, index: 2, prevOut: txv2.Output{Type: txv2.OutHybrid, Value: 200_000, Body: hyLock}, sec: txauth.Secrets{Secp: hySec, ML: hyMLPriv, Descriptor: hyDesc}},
	}, 100_000, txv2.Output{Type: txv2.OutLegacy, Value: 500_000, Body: change})
	swapped := cloneNative(spend)
	swapped.Inputs[0].ScriptSig, swapped.Inputs[1].ScriptSig = swapped.Inputs[1].ScriptSig, swapped.Inputs[0].ScriptSig
	swapped.Hash = swapped.CalculateHash()
	reject(swapped)

	next, err := chain.BlockSubsidy(3)
	require.NoError(t, err)
	block3 := mustMine(t, chain, block2, block2.Header.Timestamp.Add(40*time.Second),
		v2Coinbase(t, 3, next, txv2.OutLegacy, program), spend)
	require.NoError(t, chain.AddBlock(block3))
	require.Nil(t, chain.UTXOSet.GetUTXO(createdID, 0))
	require.Nil(t, chain.UTXOSet.GetUTXO(createdID, 1))
	require.Nil(t, chain.UTXOSet.GetUTXO(createdID, 2))
	got := chain.UTXOSet.GetUTXO(mustIntent(t, chain, spend), 0)
	require.NotNil(t, got)
	require.Equal(t, uint64(500_000), got.Value)
	require.Equal(t, nativeLock(t, txv2.OutLegacy, change), got.ScriptPubKey)

	confirmPay, err := chain.BlockSubsidy(4)
	require.NoError(t, err)
	block4 := mustMine(t, chain, block3, block3.Header.Timestamp.Add(40*time.Second),
		v2Coinbase(t, 4, confirmPay, txv2.OutLegacy, program))
	require.NoError(t, chain.AddBlock(block4))

	raw, rep := proveDocument(t, chain, block2, 1, commitment, doc, salt)
	require.Equal(t, doccommit.StatusValid, rep.DocumentCommitment)
	require.Equal(t, doccommit.StatusValid, rep.TransactionBinding)
	require.Equal(t, doccommit.StatusValid, rep.BlockInclusion)
	require.Equal(t, doccommit.StatusMember, rep.CanonicalMembership)
	require.Equal(t, doccommit.StatusNotClaimed, rep.Finality)
	require.GreaterOrEqual(t, rep.Confirmations, int64(1))
	require.Equal(t, doccommit.StatusSufficient, rep.Depth)

	wrongDoc := append([]byte(nil), doc...)
	wrongDoc[0] ^= 1
	_, badRep := proveInput(t, chain, raw, wrongDoc, salt, commitment)
	require.Equal(t, doccommit.StatusInvalid, badRep.DocumentCommitment)

	falseBundle := *bundleOf(t, chain, block2, 1, commitment, created)
	falseBundle.Commitment[0] ^= 1
	falseRaw, err := doccommit.Marshal(falseBundle)
	require.NoError(t, err)
	falseRep, err := doccommit.Verify(doccommit.Input{Bundle: falseRaw, History: DocumentHistory(chain)})
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusInvalid, falseRep.TransactionBinding)
	require.Equal(t, doccommit.StatusValid, falseRep.BlockInclusion)

	steps := append([][]byte(nil), falseBundle.Chain.Steps...)
	if len(steps) == 0 {
		steps = [][]byte{bytes.Repeat([]byte{0x01}, 32)}
	} else {
		steps[0] = append([]byte(nil), steps[0]...)
		steps[0][0] ^= 1
	}
	leaf := sha256.Sum256(created.CanonicalBytes())
	require.Error(t, doccommit.VerifyTransactionProof(leaf[:], 1, len(block2.Transactions), steps, block2.Header.MerkleRoot))

	otherNet := falseBundle
	otherNet.Network[0] ^= 0xff
	otherRaw, err := doccommit.Marshal(otherNet)
	require.NoError(t, err)
	otherRep, err := doccommit.Verify(doccommit.Input{Bundle: otherRaw, History: DocumentHistory(chain)})
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusWrongNetwork, otherRep.CanonicalMembership)

	unknown := falseBundle
	unknown.Chain.Header.Nonce ^= 1
	unknownRaw, err := doccommit.Marshal(unknown)
	require.NoError(t, err)
	unknownRep, err := doccommit.Verify(doccommit.Input{Bundle: unknownRaw, History: DocumentHistory(chain)})
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusUnknown, unknownRep.CanonicalMembership)

	restarted, err := NewChain(chain.config, cons, store)
	require.NoError(t, err)
	require.Equal(t, chain.GetTipHash(), restarted.GetTipHash())
	require.Equal(t, mustTotal(t, chain), mustTotal(t, restarted))
	again, err := doccommit.Verify(doccommit.Input{
		Document: doc, HaveDocument: true, Salt: salt, Bundle: raw,
		History: DocumentHistory(restarted), MinConfirmations: 1,
	})
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusMember, again.CanonicalMembership)
	require.Equal(t, doccommit.StatusValid, again.TransactionBinding)
}

func TestNativeV2ReorgRestoresAndDisplaces(t *testing.T) {
	priv, pub := mustSecp(t)
	program := hash160(pub)
	mlPub, mlPriv := mustML(t)
	mlDesc := mustDesc(t, pqauth.SuiteMLDSA65, pqauth.Key{Alg: pqauth.AlgMLDSA65, Public: mlPub})
	mlLock := mustCommit(t, mlDesc)
	cons := retargetConsensus()
	chain, store := openV2(t, cons, program, t.TempDir())
	defer store.Close()
	genesis := chain.GetGenesisBlock()
	subsidy, err := chain.BlockSubsidy(1)
	require.NoError(t, err)
	block1Coin := v2Coinbase(t, 1, subsidy, txv2.OutLegacy, program)
	block1 := mustMine(t, chain, genesis, genesis.Header.Timestamp.Add(time.Second), block1Coin)
	require.NoError(t, chain.AddBlock(block1))
	coinID := mustIntent(t, chain, block1Coin)

	doc := []byte("branch anchor\n")
	salt := bytes.Repeat([]byte{0x24}, 32)
	commitment, err := doccommit.Commit(doc, salt, nil, false)
	require.NoError(t, err)
	light2Coin := v2Coinbase(t, 2, subsidy, txv2.OutLegacy, program)
	created := signOne(t, chain, coinID, 0, coinOut(program, subsidy), txauth.Secrets{Secp: priv}, 100_000,
		txv2.Output{Type: txv2.OutMLDSA, Value: 600_000, Body: mlLock},
		txv2.Output{Type: txv2.OutData, Value: 0, Body: commitment[:]},
		txv2.Output{Type: txv2.OutLegacy, Value: 300_000, Body: program})
	light2 := mustMine(t, chain, block1, block1.Header.Timestamp.Add(40*time.Second), light2Coin, created)
	require.NoError(t, chain.AddBlock(light2))
	mlID := mustIntent(t, chain, created)
	spent := signOne(t, chain, mlID, 0, coinOut(mlLock, 600_000), txauth.Secrets{ML: mlPriv, Descriptor: mlDesc}, 100_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 500_000, Body: program})
	parent := light2
	var lightTip *block.Block
	for height := uint64(3); height <= 5; height++ {
		when := parent.Header.Timestamp.Add(40 * time.Second)
		var txs []*block.Transaction
		txs = append(txs, v2Coinbase(t, height, subsidy, txv2.OutLegacy, program))
		if height == 3 {
			txs = append(txs, spent)
		}
		next := mustMine(t, chain, parent, when, txs...)
		if height == 4 {
			require.Equal(t, uint64(1), next.Header.Difficulty)
		}
		require.NoError(t, chain.AddBlock(next))
		parent = next
		lightTip = next
	}
	require.Equal(t, uint64(5), chain.GetHeight())
	require.Nil(t, chain.UTXOSet.GetUTXO(coinID, 0))
	require.Nil(t, chain.UTXOSet.GetUTXO(mlID, 0))
	require.NotNil(t, chain.UTXOSet.GetUTXO(mustIntent(t, chain, spent), 0))
	raw, member := proveDocument(t, chain, light2, 1, commitment, doc, salt)
	require.Equal(t, doccommit.StatusMember, member.CanonicalMembership)
	require.Equal(t, doccommit.StatusValid, member.BlockInclusion)

	equal := mustMine(t, chain, block1, block1.Header.Timestamp.Add(2*time.Second), v2Coinbase(t, 2, subsidy, txv2.OutLegacy, bytes.Repeat([]byte{0x91}, 20)))
	require.NoError(t, chain.AddBlock(equal))
	require.Equal(t, lightTip.CalculateHash(), chain.GetTipHash())
	equalParent := equal
	for height := uint64(3); height <= 5; height++ {
		when := equalParent.Header.Timestamp.Add(40 * time.Second)
		next := mustMine(t, chain, equalParent, when, v2Coinbase(t, height, subsidy, txv2.OutLegacy, bytes.Repeat([]byte{0x91}, 20)))
		require.Equal(t, uint64(1), next.Header.Difficulty)
		require.NoError(t, chain.AddBlock(next))
		equalParent = next
	}
	require.Equal(t, chain.ChainWork(lightTip.CalculateHash()).Int64(), chain.ChainWork(equalParent.CalculateHash()).Int64())
	require.Equal(t, lightTip.CalculateHash(), chain.GetTipHash())

	heavyParent := block1
	var heavyTip *block.Block
	for height := uint64(2); height <= 4; height++ {
		when := heavyParent.Header.Timestamp.Add(time.Second)
		next := mustMine(t, chain, heavyParent, when, v2Coinbase(t, height, subsidy, txv2.OutLegacy, bytes.Repeat([]byte{0x92}, 20)))
		if height == 4 {
			require.Equal(t, uint64(3), next.Header.Difficulty)
		}
		require.NoError(t, chain.AddBlock(next))
		heavyParent = next
		heavyTip = next
	}
	require.Equal(t, heavyTip.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(4), chain.GetHeight())
	require.Greater(t, chain.ChainWork(chain.GetTipHash()).Int64(), chain.ChainWork(lightTip.CalculateHash()).Int64())
	restored := chain.UTXOSet.GetUTXO(coinID, 0)
	require.NotNil(t, restored)
	require.Equal(t, subsidy, restored.Value)
	require.Nil(t, chain.UTXOSet.GetUTXO(mlID, 0))
	require.Nil(t, chain.UTXOSet.GetUTXO(mustIntent(t, chain, spent), 0))
	displaced, err := doccommit.Verify(doccommit.Input{
		Document: doc, HaveDocument: true, Salt: salt, Bundle: raw, History: DocumentHistory(chain),
	})
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusValid, displaced.BlockInclusion)
	require.Equal(t, doccommit.StatusValid, displaced.TransactionBinding)
	require.Equal(t, doccommit.StatusDisplaced, displaced.CanonicalMembership)
	require.Equal(t, doccommit.StatusNotClaimed, displaced.Finality)
	require.NotNil(t, chain.GetBlock(light2.CalculateHash()))
}

func TestNativeV2RejectsTheOtherProfile(t *testing.T) {
	v1Dir := t.TempDir()
	v1Store, err := storage.NewStorage(&storage.StorageConfig{DataDir: v1Dir})
	require.NoError(t, err)
	v1, err := NewChain(DefaultChainConfig(), easyConsensus(), v1Store)
	require.NoError(t, err)
	priv, pub := mustSecp(t)
	program := hash160(pub)
	genesis := v1.GetGenesisBlock()
	coin := &block.Transaction{
		Version: 1, LockTime: 1, Fee: 0,
		Outputs: []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: program}},
	}
	coin.Hash = coin.CalculateHash()
	block1 := mustMine(t, v1, genesis, genesis.Header.Timestamp.Add(time.Second), coin)
	require.NoError(t, v1.AddBlock(block1))
	v2ish := signWithNetwork(t, v1.NetworkID(), coin.Hash, 0, coinOut(program, consensus.DevNetInitialSubsidy), txauth.Secrets{Secp: priv}, 1000,
		txv2.Output{Type: txv2.OutLegacy, Value: consensus.DevNetInitialSubsidy - 1000, Body: program})
	rejected := mustMine(t, v1, block1, block1.Header.Timestamp.Add(time.Second),
		&block.Transaction{Version: 1, LockTime: 2, Outputs: []*block.TxOutput{{Value: consensus.DevNetInitialSubsidy, ScriptPubKey: []byte("COINBASE_2")}}, Hash: nil},
	)
	cb := rejected.Transactions[0]
	cb.Hash = cb.CalculateHash()
	rejected.Transactions = []*block.Transaction{cb, v2ish}
	rejected.Header.MerkleRoot = rejected.CalculateMerkleRoot()
	mineTestBlock(rejected, rejected.Header.Difficulty)
	require.Error(t, v1.AddBlock(rejected))
	good := v1Spend(t, v1, coin, priv, program, consensus.DevNetInitialSubsidy-1000, 1000)
	accepted := mustMine(t, v1, block1, block1.Header.Timestamp.Add(2*time.Second),
		v1Coinbase(2, consensus.DevNetInitialSubsidy), good)
	require.NoError(t, v1.AddBlock(accepted))
	require.Nil(t, v1.UTXOSet.GetUTXO(coin.Hash, 0))
	v1Store.Close()

	v2Dir := t.TempDir()
	v2Chain, v2Store := openV2(t, easyConsensus(), program, v2Dir)
	v2Genesis := v2Chain.GetGenesisBlock()
	foreign := mustMine(t, v2Chain, v2Genesis, v2Genesis.Header.Timestamp.Add(time.Second), v1Coinbase(1, consensus.DevNetInitialSubsidy))
	require.Error(t, v2Chain.AddBlock(foreign))
	v2Store.Close()

	reopen, err := storage.NewStorage(&storage.StorageConfig{DataDir: v2Dir})
	require.NoError(t, err)
	defer reopen.Close()
	_, err = NewChain(DefaultChainConfig(), easyConsensus(), reopen)
	require.Error(t, err)

	v1Again, err := storage.NewStorage(&storage.StorageConfig{DataDir: v1Dir})
	require.NoError(t, err)
	defer v1Again.Close()
	cfg := DefaultChainConfig()
	cfg.MonetaryPolicy = nativev2.Policy()
	cfg.V2CoinbaseProgram = program
	_, err = NewChain(cfg, easyConsensus(), v1Again)
	require.Error(t, err)
}

// Two hedged ML-DSA witnesses are one intent. A child that spends that intent
// stays valid under either witness. A second copy of the intent in one block,
// a stale merkle commitment, and an unauthorized witness are rejected without
// publishing state. No historical intent index is required: IntentID commits
// the inputs, so a repeated intent cannot recreate an outpoint while those
// inputs remain spent. Competing branches may carry different witnesses.
// Canonical state keeps one of them.
func TestNativeV2DependentIntentSurvivesWitnessChange(t *testing.T) {
	priv, pub := mustSecp(t)
	program := hash160(pub)
	mlPub, mlPriv := mustML(t)
	desc := mustDesc(t, pqauth.SuiteMLDSA65, pqauth.Key{Alg: pqauth.AlgMLDSA65, Public: mlPub})
	lock := mustCommit(t, desc)
	cons := easyConsensus()
	chain, store := openV2(t, cons, program, t.TempDir())
	defer store.Close()
	network := chain.NetworkID()
	genesis := chain.GetGenesisBlock()
	subsidy, err := chain.BlockSubsidy(1)
	require.NoError(t, err)
	coinbase := v2Coinbase(t, 1, subsidy, txv2.OutLegacy, program)
	block1 := mustMine(t, chain, genesis, genesis.Header.Timestamp.Add(time.Second), coinbase)
	require.NoError(t, chain.AddBlock(block1))
	coinID := mustIntent(t, chain, coinbase)
	require.NotEqual(t, coinID, coinbase.CalculateHash())

	fund := signOne(t, chain, coinID, 0, coinOut(program, subsidy), txauth.Secrets{Secp: priv}, 400_000,
		txv2.Output{Type: txv2.OutMLDSA, Value: 600_000, Body: lock})
	pay, err := chain.BlockSubsidy(2)
	require.NoError(t, err)
	fundBlock := mustMine(t, chain, block1, block1.Header.Timestamp.Add(time.Second),
		v2Coinbase(t, 2, pay, txv2.OutLegacy, program), fund)
	require.NoError(t, chain.AddBlock(fundBlock))
	fundID := mustIntent(t, chain, fund)

	prev := coinOut(lock, 600_000)
	sec := txauth.Secrets{ML: mlPriv, Descriptor: desc}
	parentOut := txv2.Output{Type: txv2.OutLegacy, Value: 500_000, Body: program}
	parentA := signOne(t, chain, fundID, 0, prev, sec, 100_000, parentOut)
	parentB := signOne(t, chain, fundID, 0, prev, sec, 100_000, parentOut)
	intentA, envA, err := nativev2.Classify(network, parentA)
	require.NoError(t, err)
	intentB, envB, err := nativev2.Classify(network, parentB)
	require.NoError(t, err)
	require.Equal(t, intentA, intentB)
	require.NotEqual(t, envA, envB)
	require.NotEqual(t, parentA.Inputs[0].ScriptSig, parentB.Inputs[0].ScriptSig)
	idA := mustSignedID(t, network, parentA)
	idB := mustSignedID(t, network, parentB)
	require.NotEqual(t, idA, idB)
	require.NotEqual(t, idA[:], intentA[:])
	require.Equal(t, envA[:], parentA.CalculateHash())
	parentIntent := append([]byte(nil), intentA[:]...)

	change := bytes.Repeat([]byte{0x44}, 20)
	child := signOne(t, chain, parentIntent, 0, coinOut(program, 500_000), txauth.Secrets{Secp: priv}, 100_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 400_000, Body: change})
	require.Equal(t, parentIntent, child.Inputs[0].PrevTxHash)
	require.NotEqual(t, parentA.CalculateHash(), child.Inputs[0].PrevTxHash)
	require.NotEqual(t, parentB.CalculateHash(), child.Inputs[0].PrevTxHash)

	nextPay, err := chain.BlockSubsidy(3)
	require.NoError(t, err)
	reject := func(b *block.Block) {
		t.Helper()
		tip := append([]byte(nil), chain.GetTipHash()...)
		stats := chain.UTXOSet.GetStats()
		err := chain.AddBlock(b)
		require.Error(t, err)
		require.Equal(t, tip, chain.GetTipHash())
		require.Equal(t, stats, chain.UTXOSet.GetStats())
	}

	dup := mustMine(t, chain, fundBlock, fundBlock.Header.Timestamp.Add(time.Second),
		v2Coinbase(t, 3, nextPay, txv2.OutLegacy, program), parentA, parentB)
	err = chain.AddBlock(dup)
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate intent identifier")
	require.Equal(t, fundBlock.CalculateHash(), chain.GetTipHash())

	changed := signOne(t, chain, fundID, 0, prev, sec, 110_000,
		txv2.Output{Type: txv2.OutLegacy, Value: 490_000, Body: program})
	require.NotEqual(t, parentIntent, mustIntent(t, chain, changed))
	reject(mustMine(t, chain, fundBlock, fundBlock.Header.Timestamp.Add(2*time.Second),
		v2Coinbase(t, 3, nextPay, txv2.OutLegacy, program), changed, child))
	reject(mustMine(t, chain, fundBlock, fundBlock.Header.Timestamp.Add(3*time.Second),
		v2Coinbase(t, 3, nextPay, txv2.OutLegacy, program), child))

	badParent := cloneNative(parentA)
	badParent.Inputs[0].ScriptSig[len(badParent.Inputs[0].ScriptSig)-1] ^= 1
	badParent.Hash = badParent.CalculateHash()
	reject(mustMine(t, chain, fundBlock, fundBlock.Header.Timestamp.Add(4*time.Second),
		v2Coinbase(t, 3, nextPay, txv2.OutLegacy, program), badParent, child))

	same := mustMine(t, chain, fundBlock, fundBlock.Header.Timestamp.Add(5*time.Second),
		v2Coinbase(t, 3, nextPay, txv2.OutLegacy, program), parentA, child)
	require.Equal(t, uint64(1), same.Header.Difficulty)
	stale := cloneNativeBlock(same)
	stale.Transactions[1].Inputs[0].ScriptSig[len(stale.Transactions[1].Inputs[0].ScriptSig)-1] ^= 1
	stale.Transactions[1].Hash = stale.Transactions[1].CalculateHash()
	stale.Header.Timestamp = stale.Header.Timestamp.Add(time.Second)
	stale.Header.Nonce = 0
	mineTestBlock(stale, stale.Header.Difficulty)
	err = chain.AddBlock(stale)
	require.Error(t, err)
	require.Contains(t, err.Error(), "merkle")
	require.Equal(t, fundBlock.CalculateHash(), chain.GetTipHash())

	require.NoError(t, chain.AddBlock(same))
	childID := mustIntent(t, chain, child)
	require.NotNil(t, chain.UTXOSet.GetUTXO(childID, 0))
	require.Nil(t, chain.UTXOSet.GetUTXO(parentIntent, 0))
	require.Nil(t, chain.UTXOSet.GetUTXO(fundID, 0))

	side := mustMine(t, chain, fundBlock, fundBlock.Header.Timestamp.Add(6*time.Second),
		v2Coinbase(t, 3, nextPay, txv2.OutLegacy, program), parentB)
	require.Equal(t, uint64(1), side.Header.Difficulty)
	require.NoError(t, chain.AddBlock(side))
	require.Equal(t, same.CalculateHash(), chain.GetTipHash())
	require.Equal(t, 0, chain.ChainWork(same.CalculateHash()).Cmp(chain.ChainWork(side.CalculateHash())))
	require.NotNil(t, chain.UTXOSet.GetUTXO(childID, 0))

	later, err := chain.BlockSubsidy(4)
	require.NoError(t, err)
	heavy := mustMine(t, chain, side, side.Header.Timestamp.Add(time.Second),
		v2Coinbase(t, 4, later, txv2.OutLegacy, program), child)
	require.NoError(t, chain.AddBlock(heavy))
	require.Equal(t, heavy.CalculateHash(), chain.GetTipHash())
	require.Equal(t, uint64(4), chain.GetHeight())
	require.Greater(t, chain.ChainWork(heavy.CalculateHash()).Cmp(chain.ChainWork(same.CalculateHash())), 0)
	got := chain.UTXOSet.GetUTXO(childID, 0)
	require.NotNil(t, got)
	require.Equal(t, uint64(400_000), got.Value)
	require.Nil(t, chain.UTXOSet.GetUTXO(parentIntent, 0))

	restarted, err := NewChain(chain.config, cons, store)
	require.NoError(t, err)
	require.Equal(t, heavy.CalculateHash(), restarted.GetTipHash())
	require.Equal(t, uint64(400_000), restarted.UTXOSet.GetUTXO(childID, 0).Value)
	require.Nil(t, restarted.UTXOSet.GetUTXO(parentIntent, 0))

	chain2, store2 := openV2(t, cons, program, t.TempDir())
	defer store2.Close()
	require.Equal(t, network, chain2.NetworkID())
	require.NoError(t, chain2.AddBlock(block1))
	require.NoError(t, chain2.AddBlock(fundBlock))
	separate := mustMine(t, chain2, fundBlock, fundBlock.Header.Timestamp.Add(7*time.Second),
		v2Coinbase(t, 3, nextPay, txv2.OutLegacy, program), parentB)
	require.NoError(t, chain2.AddBlock(separate))
	require.NotNil(t, chain2.UTXOSet.GetUTXO(parentIntent, 0))
	childBlock := mustMine(t, chain2, separate, separate.Header.Timestamp.Add(time.Second),
		v2Coinbase(t, 4, later, txv2.OutLegacy, program), child)
	require.NoError(t, chain2.AddBlock(childBlock))
	require.Nil(t, chain2.UTXOSet.GetUTXO(parentIntent, 0))
	require.Equal(t, uint64(400_000), chain2.UTXOSet.GetUTXO(childID, 0).Value)
	require.Equal(t, child.CalculateHash(), childBlock.Transactions[1].CalculateHash())
}

func TestNativeV2StateDigestBindsAuthorization(t *testing.T) {
	cons := easyConsensus()
	left, leftStore := openV2(t, cons, bytes.Repeat([]byte{0x11}, 20), t.TempDir())
	defer leftStore.Close()
	right, rightStore := openV2(t, cons, bytes.Repeat([]byte{0x22}, 20), t.TempDir())
	defer rightStore.Close()
	require.Equal(t, left.NetworkID(), right.NetworkID())
	require.Equal(t, mustTotal(t, left), mustTotal(t, right))
	leftDigest, err := left.StateDigest()
	require.NoError(t, err)
	rightDigest, err := right.StateDigest()
	require.NoError(t, err)
	require.NotEqual(t, leftDigest, rightDigest)
	again, err := left.StateDigest()
	require.NoError(t, err)
	require.Equal(t, leftDigest, again)
}

type nativeInput struct {
	prev    []byte
	index   uint32
	prevOut txv2.Output
	sec     txauth.Secrets
}

func easyConsensus() *consensus.ConsensusConfig {
	cfg := consensus.DefaultConsensusConfig()
	cfg.DifficultyAdjustmentInterval = 100000
	cfg.MinDifficulty = 1
	cfg.MaxDifficulty = 256
	cfg.TargetBlockTime = 10 * time.Second
	return cfg
}

func retargetConsensus() *consensus.ConsensusConfig {
	cfg := easyConsensus()
	cfg.DifficultyAdjustmentInterval = 4
	cfg.DifficultyAdjustmentFactor = 4
	return cfg
}

func openV2(t *testing.T, cons *consensus.ConsensusConfig, program []byte, dir string) (*Chain, storage.StorageInterface) {
	t.Helper()
	store, err := storage.NewStorage(&storage.StorageConfig{DataDir: dir})
	require.NoError(t, err)
	cfg := DefaultChainConfig()
	cfg.MonetaryPolicy = nativev2.Policy()
	cfg.V2CoinbaseProgram = append([]byte(nil), program...)
	cfg.MaxReorgDepth = 64
	chain, err := NewChain(cfg, cons, store)
	require.NoError(t, err)
	return chain, store
}

func mustMine(t *testing.T, chain *Chain, parent *block.Block, when time.Time, txs ...*block.Transaction) *block.Block {
	t.Helper()
	diff := difficultyAfter(t, chain, parent)
	b := &block.Block{
		Header: &block.Header{
			Version:       1,
			PrevBlockHash: append([]byte(nil), parent.CalculateHash()...),
			Timestamp:     when,
			Difficulty:    diff,
			Height:        parent.Header.Height + 1,
		},
		Transactions: txs,
	}
	b.Header.MerkleRoot = b.CalculateMerkleRoot()
	require.NotNil(t, b.Header.MerkleRoot)
	mineTestBlock(b, diff)
	return b
}

func v2Coinbase(t *testing.T, height, value uint64, kind uint16, body []byte) *block.Transaction {
	t.Helper()
	lock := nativeLock(t, kind, body)
	tx := &block.Transaction{
		Version: 1, LockTime: height, Fee: 0,
		Outputs: []*block.TxOutput{{Value: value, ScriptPubKey: lock}},
	}
	tx.Hash = tx.CalculateHash()
	return tx
}

func v1Coinbase(height, value uint64) *block.Transaction {
	tx := &block.Transaction{
		Version: 1, LockTime: height,
		Outputs: []*block.TxOutput{{Value: value, ScriptPubKey: []byte(fmt.Sprintf("COINBASE_%d", height))}},
	}
	tx.Hash = tx.CalculateHash()
	return tx
}

func signOne(t *testing.T, chain *Chain, prev []byte, index uint32, prevOut txv2.Output, sec txauth.Secrets, fee uint64, outs ...txv2.Output) *block.Transaction {
	t.Helper()
	return signMany(t, chain, []nativeInput{{prev: prev, index: index, prevOut: prevOut, sec: sec}}, fee, outs...)
}

func signWithNetwork(t *testing.T, network []byte, prev []byte, index uint32, prevOut txv2.Output, sec txauth.Secrets, fee uint64, outs ...txv2.Output) *block.Transaction {
	t.Helper()
	return finishSign(t, network, []nativeInput{{prev: prev, index: index, prevOut: prevOut, sec: sec}}, fee, outs...)
}

func finishSign(t *testing.T, network []byte, inputs []nativeInput, fee uint64, outs ...txv2.Output) *block.Transaction {
	t.Helper()
	logical := &txv2.Tx{Fee: fee, Outputs: outs}
	copy(logical.Network[:], network)
	logical.Inputs = make([]txv2.Input, len(inputs))
	for i, in := range inputs {
		copy(logical.Inputs[i].Prev[:], in.prev)
		logical.Inputs[i].Index = in.index
	}
	nativeIns := make([]*block.TxInput, len(inputs))
	for i, in := range inputs {
		wit, err := txauth.Sign(logical, i, in.prevOut, in.sec)
		require.NoError(t, err)
		logical.Inputs[i].Witness = wit
		script, err := txv2.WitnessScript(wit)
		require.NoError(t, err)
		nativeIns[i] = &block.TxInput{PrevTxHash: append([]byte(nil), in.prev...), PrevTxIndex: in.index, ScriptSig: script}
	}
	nativeOuts := make([]*block.TxOutput, len(outs))
	for i, out := range outs {
		nativeOuts[i] = &block.TxOutput{Value: out.Value, ScriptPubKey: nativeLock(t, out.Type, out.Body)}
	}
	tx := &block.Transaction{Version: 1, Fee: fee, Inputs: nativeIns, Outputs: nativeOuts}
	tx.Hash = tx.CalculateHash()
	return tx
}

func signMany(t *testing.T, chain *Chain, inputs []nativeInput, fee uint64, outs ...txv2.Output) *block.Transaction {
	t.Helper()
	return finishSign(t, chain.NetworkID(), inputs, fee, outs...)
}

func mustIntent(t *testing.T, node *Chain, tx *block.Transaction) []byte {
	t.Helper()
	id, err := nativev2.IntentOf(node.NetworkID(), tx)
	require.NoError(t, err)
	return append([]byte(nil), id[:]...)
}

func mustLogical(t *testing.T, network []byte, tx *block.Transaction) *txv2.Tx {
	t.Helper()
	logical, err := nativev2.Logical(network, tx)
	require.NoError(t, err)
	return logical
}

func coinOut(body []byte, value uint64) txv2.Output {
	kind := txv2.OutLegacy
	if len(body) == 32 {
		kind = txv2.OutMLDSA
	}
	return txv2.Output{Type: kind, Value: value, Body: append([]byte(nil), body...)}
}

func nativeLock(t *testing.T, kind uint16, body []byte) []byte {
	t.Helper()
	lock, err := nativev2.LockScript(kind, body)
	require.NoError(t, err)
	return lock
}

func mustSignedID(t *testing.T, network []byte, tx *block.Transaction) [32]byte {
	t.Helper()
	id, err := txv2.ID(mustLogical(t, network, tx))
	require.NoError(t, err)
	return id
}

func cloneNativeBlock(b *block.Block) *block.Block {
	out := &block.Block{Header: &block.Header{
		Version:       b.Header.Version,
		PrevBlockHash: append([]byte(nil), b.Header.PrevBlockHash...),
		MerkleRoot:    append([]byte(nil), b.Header.MerkleRoot...),
		Timestamp:     b.Header.Timestamp,
		Difficulty:    b.Header.Difficulty,
		Nonce:         b.Header.Nonce,
		Height:        b.Header.Height,
	}}
	out.Transactions = make([]*block.Transaction, len(b.Transactions))
	for i, tx := range b.Transactions {
		out.Transactions[i] = cloneNative(tx)
	}
	return out
}

func cloneNative(tx *block.Transaction) *block.Transaction {
	out := *tx
	out.Inputs = make([]*block.TxInput, len(tx.Inputs))
	for i, in := range tx.Inputs {
		cp := *in
		cp.PrevTxHash = append([]byte(nil), in.PrevTxHash...)
		cp.ScriptSig = append([]byte(nil), in.ScriptSig...)
		out.Inputs[i] = &cp
	}
	out.Outputs = make([]*block.TxOutput, len(tx.Outputs))
	for i, output := range tx.Outputs {
		cp := *output
		cp.ScriptPubKey = append([]byte(nil), output.ScriptPubKey...)
		out.Outputs[i] = &cp
	}
	out.Hash = append([]byte(nil), tx.Hash...)
	return &out
}

func mustSecp(t *testing.T) (priv, pub []byte) {
	t.Helper()
	key, err := btcec.NewPrivateKey()
	require.NoError(t, err)
	return key.Serialize(), key.PubKey().SerializeUncompressed()
}

func mustML(t *testing.T) (pub, priv []byte) {
	t.Helper()
	pub, priv, err := pqauth.GenerateMLDSA()
	require.NoError(t, err)
	return pub, priv
}

func mustDesc(t *testing.T, suite uint16, keys ...pqauth.Key) []byte {
	t.Helper()
	raw, err := (pqauth.Descriptor{Suite: suite, Keys: keys}).Marshal()
	require.NoError(t, err)
	return raw
}

func mustCommit(t *testing.T, descriptor []byte) []byte {
	t.Helper()
	sum, err := pqauth.Commitment(descriptor)
	require.NoError(t, err)
	return sum[:]
}

func hash160(pub []byte) []byte {
	sum := sha256.Sum256(pub)
	return append([]byte(nil), sum[12:]...)
}

func proveDocument(t *testing.T, chain *Chain, b *block.Block, index int, commitment [32]byte, doc, salt []byte) ([]byte, doccommit.Report) {
	t.Helper()
	bundle := bundleOf(t, chain, b, index, commitment, b.Transactions[index])
	raw, err := doccommit.Marshal(*bundle)
	require.NoError(t, err)
	return proveInput(t, chain, raw, doc, salt, commitment)
}

func proveInput(t *testing.T, chain *Chain, raw, doc, salt []byte, _ [32]byte) ([]byte, doccommit.Report) {
	t.Helper()
	rep, err := doccommit.Verify(doccommit.Input{
		Document: doc, HaveDocument: true, Salt: salt, Bundle: raw,
		History: DocumentHistory(chain), MinConfirmations: 1,
	})
	require.NoError(t, err)
	return raw, rep
}

func bundleOf(t *testing.T, chain *Chain, b *block.Block, index int, commitment [32]byte, tx *block.Transaction) *doccommit.Bundle {
	t.Helper()
	leaves := make([][]byte, len(b.Transactions))
	for i, item := range b.Transactions {
		leaves[i] = item.CalculateHash()
	}
	steps, root, err := doccommit.TransactionProof(leaves, index)
	require.NoError(t, err)
	require.Equal(t, b.Header.MerkleRoot, root)
	var network, prev, merkle [32]byte
	copy(network[:], chain.NetworkID())
	copy(prev[:], b.Header.PrevBlockHash)
	copy(merkle[:], b.Header.MerkleRoot)
	return &doccommit.Bundle{
		Network:    network,
		Commitment: commitment,
		Chain: &doccommit.ChainInclusion{
			TxIndex:     uint32(index),
			TxCount:     uint32(len(leaves)),
			Steps:       steps,
			TxCanonical: tx.CanonicalBytes(),
			Header: doccommit.Header{
				Version:    b.Header.Version,
				Prev:       prev,
				Merkle:     merkle,
				Unix:       uint64(b.Header.Timestamp.Unix()),
				Difficulty: b.Header.Difficulty,
				Nonce:      b.Header.Nonce,
				Height:     b.Header.Height,
			},
		},
	}
}

func v1Spend(t *testing.T, chain *Chain, prev *block.Transaction, priv, program []byte, value, fee uint64) *block.Transaction {
	t.Helper()
	tx := &block.Transaction{
		Version: 1,
		Fee:     fee,
		Inputs:  []*block.TxInput{{PrevTxHash: append([]byte(nil), prev.Hash...), PrevTxIndex: 0}},
		Outputs: []*block.TxOutput{{Value: value, ScriptPubKey: append([]byte(nil), program...)}},
	}
	digest, err := block.SigningDigest(tx, 0, chain.NetworkID())
	require.NoError(t, err)
	sig, err := pqauth.SignSecp256k1(priv, digest)
	require.NoError(t, err)
	key, _ := btcec.PrivKeyFromBytes(priv)
	tx.Inputs[0].ScriptSig = append(key.PubKey().SerializeUncompressed(), sig...)
	tx.Hash = tx.CalculateHash()
	return tx
}
