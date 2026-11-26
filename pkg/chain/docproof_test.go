package chain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/crypto_utils"
	"github.com/palaseus/adrenochain/pkg/doccommit"
	"github.com/stretchr/testify/require"
)

func TestDocumentProofFollowsReorg(t *testing.T) {
	node, doc, salt, raw, light := documentChain(t)
	hist := DocumentHistory(node)
	base := doccommit.Input{
		Document: doc, HaveDocument: true, Salt: salt, Bundle: raw,
		History: hist, MinConfirmations: 1,
	}
	rep, err := doccommit.Verify(base)
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusValid, rep.DocumentCommitment)
	require.Equal(t, doccommit.StatusAbsent, rep.BatchInclusion)
	require.Equal(t, doccommit.StatusNotAnchored, rep.TransactionBinding)
	require.Equal(t, doccommit.StatusValid, rep.BlockInclusion)
	require.Equal(t, doccommit.StatusValid, rep.HeaderLink)
	require.True(t, rep.GenesisReached)
	require.Equal(t, doccommit.StatusMember, rep.CanonicalMembership)
	require.Equal(t, int64(0), rep.Confirmations)
	require.Equal(t, doccommit.StatusInsufficient, rep.Depth)
	require.Equal(t, doccommit.StatusNotClaimed, rep.Finality)
	require.NotContains(t, raw, doc)

	base.MinConfirmations = 0
	rep, err = doccommit.Verify(base)
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusSufficient, rep.Depth)

	wrong := base
	wrong.Document = []byte("alpha\r\n")
	rep, err = doccommit.Verify(wrong)
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusInvalid, rep.DocumentCommitment)
	require.Equal(t, doccommit.StatusValid, rep.BlockInclusion)

	reorgDocumentChain(t, node)
	base.MinConfirmations = 0
	rep, err = doccommit.Verify(base)
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusValid, rep.BlockInclusion)
	require.Equal(t, doccommit.StatusNotAnchored, rep.TransactionBinding)
	require.Equal(t, doccommit.StatusDisplaced, rep.CanonicalMembership)
	require.Equal(t, doccommit.StatusNotApplicable, rep.Depth)
	require.Equal(t, int64(-1), rep.Confirmations)
	require.Equal(t, doccommit.StatusNotClaimed, rep.Finality)
	require.NotNil(t, node.indexedBlock(light.CalculateHash()))
	canonicalAtHeight := node.GetBlockByHeight(light.Header.Height)
	require.NotNil(t, canonicalAtHeight)
	require.False(t, bytes.Equal(canonicalAtHeight.CalculateHash(), light.CalculateHash()))

	flipped := flippedHeader(t, raw)
	rep, err = doccommit.Verify(doccommit.Input{
		Document: doc, HaveDocument: true, Salt: salt, Bundle: flipped,
		History: hist, MinConfirmations: 0,
	})
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusValid, rep.BlockInclusion)
	require.Equal(t, doccommit.StatusUnknown, rep.CanonicalMembership)

	rep, err = doccommit.Verify(doccommit.Input{
		Document: doc, HaveDocument: true, Salt: salt, Bundle: raw,
		History: flippedNet{inner: hist}, MinConfirmations: 0,
	})
	require.NoError(t, err)
	require.Equal(t, doccommit.StatusWrongNetwork, rep.CanonicalMembership)
}

func TestDocumentProofTwoChains(t *testing.T) {
	node, doc, salt, raw, light := documentChain(t)
	other := newTestChain(t, testConsensusConfig(), tempStore(t))
	require.Equal(t, node.GetGenesisBlock().CalculateHash(), other.GetGenesisBlock().CalculateHash())
	require.NoError(t, other.AddBlock(cloneBlock(lightParent(t, node, light))))
	require.NoError(t, other.AddBlock(cloneBlock(light)))

	check := func(c *Chain, want string) {
		t.Helper()
		rep, err := doccommit.Verify(doccommit.Input{
			Document: doc, HaveDocument: true, Salt: salt, Bundle: raw,
			History: DocumentHistory(c), MinConfirmations: 0,
		})
		require.NoError(t, err)
		require.Equal(t, doccommit.StatusValid, rep.BlockInclusion)
		require.Equal(t, doccommit.StatusNotAnchored, rep.TransactionBinding)
		require.Equal(t, want, rep.CanonicalMembership)
	}
	check(node, doccommit.StatusMember)
	check(other, doccommit.StatusMember)
	reorgDocumentChain(t, node)
	check(node, doccommit.StatusDisplaced)
	check(other, doccommit.StatusMember)
}

type flippedNet struct{ inner doccommit.History }

func (f flippedNet) Network() [32]byte { return [32]byte{9} }
func (f flippedNet) Available() bool   { return f.inner.Available() }
func (f flippedNet) TipHeight() uint64 { return f.inner.TipHeight() }
func (f flippedNet) Block(h [32]byte) doccommit.BlockInfo {
	return f.inner.Block(h)
}

func documentChain(t *testing.T) (*Chain, []byte, []byte, []byte, *block.Block) {
	t.Helper()
	node := newTestChain(t, testConsensusConfig(), tempStore(t))
	keys := crypto_utils.NewCryptoTestUtils(t)
	keys.SetNetworkID(node.NetworkID())
	alice := keys.GenerateTestKeyPair()
	script, err := hex.DecodeString(alice.Address)
	require.NoError(t, err)
	genesis := node.GetGenesisBlock()
	funded := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(40*time.Second), "doc-fund", consensus.DevNetInitialSubsidy)
	funded.Transactions[0].Outputs[0].ScriptPubKey = append([]byte(nil), script...)
	funded.Transactions[0].Hash = funded.Transactions[0].CalculateHash()
	funded.Header.MerkleRoot = funded.CalculateMerkleRoot()
	mineTestBlock(funded, 1)
	require.NoError(t, node.AddBlock(funded))

	const fee = uint64(1000)
	spend := signedSpend(t, keys, alice, funded.Transactions[0].Hash, script, consensus.DevNetInitialSubsidy-fee, fee)
	diff := difficultyAfter(t, node, funded)
	require.Equal(t, uint64(1), diff)
	light := blockWithSpend(t, funded, 2, diff, funded.Header.Timestamp.Add(time.Second), consensus.DevNetInitialSubsidy+fee, spend)
	require.NoError(t, node.AddBlock(light))
	require.Len(t, light.Transactions, 2)

	doc := []byte("alpha\n")
	salt := bytes.Repeat([]byte{0x07}, doccommit.SaltSize)
	commitment, err := doccommit.Commit(doc, salt, nil, false)
	require.NoError(t, err)
	leaves := make([][]byte, len(light.Transactions))
	for i, tx := range light.Transactions {
		leaves[i] = tx.CalculateHash()
	}
	steps, root, err := doccommit.TransactionProof(leaves, 1)
	require.NoError(t, err)
	require.Len(t, steps, 1)
	require.Equal(t, root, light.Header.MerkleRoot)
	native, err := block.MerkleRoot(light.Transactions)
	require.NoError(t, err)
	require.Equal(t, native, root)
	inc := proofHeader(light.Header)
	require.Equal(t, light.Header.CanonicalBytes(), doccommit.HeaderBytes(inc))
	incHash := doccommit.HeaderHash(inc)
	require.Equal(t, light.CalculateHash(), incHash[:])
	var network [32]byte
	copy(network[:], node.NetworkID())
	require.Len(t, node.NetworkID(), 32)
	raw, err := doccommit.Marshal(doccommit.Bundle{
		Network:    network,
		Commitment: commitment,
		Chain: &doccommit.ChainInclusion{
			TxIndex: 1, TxCount: uint32(len(light.Transactions)),
			Steps: steps, TxCanonical: append([]byte(nil), light.Transactions[1].CanonicalBytes()...),
			Header: inc,
		},
		Ancestors: []doccommit.Header{proofHeader(funded.Header), proofHeader(genesis.Header)},
	})
	require.NoError(t, err)
	sum := sha256.Sum256(light.Transactions[1].CanonicalBytes())
	require.Equal(t, light.Transactions[1].CalculateHash(), sum[:])
	return node, doc, salt, raw, light
}

func reorgDocumentChain(t *testing.T, node *Chain) {
	t.Helper()
	genesis := node.GetGenesisBlock()
	heavyFund := minedValueBlock(genesis, 1, 1, genesis.Header.Timestamp.Add(time.Second), "doc-heavy", consensus.DevNetInitialSubsidy)
	heavyFund.Transactions[0].Fee = 1
	heavyFund.Transactions[0].Hash = heavyFund.Transactions[0].CalculateHash()
	heavyFund.Header.MerkleRoot = heavyFund.CalculateMerkleRoot()
	mineTestBlock(heavyFund, 1)
	lightTip := append([]byte(nil), node.GetTipHash()...)
	require.NoError(t, node.AddBlock(heavyFund))
	require.Equal(t, lightTip, node.GetTipHash())
	heavyDiff := difficultyAfter(t, node, heavyFund)
	require.Equal(t, uint64(3), heavyDiff)
	heavy := minedValueBlock(heavyFund, 2, heavyDiff, heavyFund.Header.Timestamp.Add(time.Second), "doc-heavy-2", consensus.DevNetInitialSubsidy)
	require.NoError(t, node.AddBlock(heavy))
	require.Equal(t, heavy.CalculateHash(), node.GetTipHash())
}

func proofHeader(h *block.Header) doccommit.Header {
	var prev, merkle [32]byte
	copy(prev[:], h.PrevBlockHash)
	copy(merkle[:], h.MerkleRoot)
	unix := uint64(0)
	if !h.Timestamp.IsZero() {
		unix = uint64(h.Timestamp.Unix())
	}
	return doccommit.Header{
		Version: h.Version, Prev: prev, Merkle: merkle, Unix: unix,
		Difficulty: h.Difficulty, Nonce: h.Nonce, Height: h.Height,
	}
}

func flippedHeader(t *testing.T, raw []byte) []byte {
	t.Helper()
	b, err := doccommit.Parse(raw)
	require.NoError(t, err)
	b.Chain.Header.Nonce ^= 0x01
	out, err := doccommit.Marshal(b)
	require.NoError(t, err)
	return out
}

func lightParent(t *testing.T, node *Chain, light *block.Block) *block.Block {
	t.Helper()
	parent := node.ValidatedBlock(light.Header.PrevBlockHash)
	require.NotNil(t, parent)
	return parent
}

func cloneBlock(b *block.Block) *block.Block {
	raw, err := b.Serialize()
	if err != nil {
		panic(err)
	}
	out := &block.Block{}
	if err := out.Deserialize(raw); err != nil {
		panic(err)
	}
	return out
}
