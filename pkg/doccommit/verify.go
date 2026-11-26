package doccommit

import (
	"crypto/sha256"
	"fmt"
)

const (
	// StatusValid means the named cryptographic check succeeded.
	StatusValid = "valid"
	// StatusInvalid means the named check failed.
	StatusInvalid = "invalid"
	// StatusAbsent means the bundle did not carry that section.
	StatusAbsent = "absent"
	// StatusNotAnchored means no consensus rule binds the commitment to a transaction.
	StatusNotAnchored = "not_anchored"
	// StatusMember means the block is on the canonical chain of the supplied history.
	StatusMember = "member"
	// StatusDisplaced means the block is in the validated tree and is not canonical.
	StatusDisplaced = "displaced"
	// StatusUnknown means the history does not contain the block.
	StatusUnknown = "unknown"
	// StatusWrongNetwork means the bundle network is not the history network.
	StatusWrongNetwork = "wrong_network"
	// StatusUnavailable means canonical state was requested and could not be read.
	StatusUnavailable = "unavailable"
	// StatusNotClaimed means this verification does not make that claim.
	StatusNotClaimed = "not_claimed"
	// StatusSufficient means canonical depth meets the caller's minimum.
	StatusSufficient = "sufficient"
	// StatusInsufficient means the block is canonical and shallower than requested.
	StatusInsufficient = "insufficient"
	// StatusNotApplicable means depth is not defined for this outcome.
	StatusNotApplicable = "not_applicable"
)

// BlockInfo is one validated block as reported by a local history.
// Known is false when the block is absent from the validated tree.
// A storage record that was not validated does not set Known.
type BlockInfo struct {
	Height    uint64
	Canonical bool
	Known     bool
}

// History is a local validated chain. A peer-supplied tip is not an
// implementation of this interface. Available is false when the caller could
// not open a validated chain.
type History interface {
	Network() [32]byte
	Available() bool
	TipHeight() uint64
	Block(hash [32]byte) BlockInfo
}

// Input is everything Verify needs. The document, salt, and metadata are
// local. They are not read from the bundle.
type Input struct {
	Document         []byte
	HaveDocument     bool
	Salt             []byte
	Metadata         []byte
	MetadataPresent  bool
	Bundle           []byte
	History          History
	MinConfirmations uint64
}

// Report is the machine-readable verification outcome.
// Finality is always not_claimed. Confirmations is -1 when depth does not apply.
// Confirmations count blocks built after the inclusion block. The tip itself is 0.
type Report struct {
	DocumentCommitment  string `json:"document_commitment"`
	BatchInclusion      string `json:"batch_inclusion"`
	TransactionBinding  string `json:"transaction_binding"`
	BlockInclusion      string `json:"block_inclusion"`
	HeaderLink          string `json:"header_link"`
	GenesisReached      bool   `json:"genesis_reached"`
	CanonicalMembership string `json:"canonical_membership"`
	Depth               string `json:"depth"`
	Confirmations       int64  `json:"confirmations"`
	Finality            string `json:"finality"`
	Commitment          string `json:"commitment,omitempty"`
	BlockHash           string `json:"block_hash,omitempty"`
	Network             string `json:"network,omitempty"`
}

// Verify checks a document against a bundle and, when History is set, against
// that local chain. A nil History leaves canonical membership not_claimed.
// A valid inclusion in a displaced block stays a valid block inclusion and is
// not reported as canonical membership.
func Verify(in Input) (Report, error) {
	rep := Report{
		DocumentCommitment:  StatusAbsent,
		BatchInclusion:      StatusAbsent,
		TransactionBinding:  StatusNotAnchored,
		BlockInclusion:      StatusAbsent,
		HeaderLink:          StatusAbsent,
		CanonicalMembership: StatusNotClaimed,
		Depth:               StatusNotApplicable,
		Confirmations:       -1,
		Finality:            StatusNotClaimed,
	}
	b, err := Parse(in.Bundle)
	if err != nil {
		rep.DocumentCommitment = StatusInvalid
		rep.BatchInclusion = StatusInvalid
		rep.TransactionBinding = StatusInvalid
		rep.BlockInclusion = StatusInvalid
		rep.HeaderLink = StatusInvalid
		return rep, err
	}
	rep.Commitment = fmt.Sprintf("%x", b.Commitment[:])
	rep.Network = fmt.Sprintf("%x", b.Network[:])
	if in.HaveDocument {
		got, cerr := Commit(in.Document, in.Salt, in.Metadata, in.MetadataPresent)
		if cerr != nil || got != b.Commitment {
			rep.DocumentCommitment = StatusInvalid
		} else {
			rep.DocumentCommitment = StatusValid
		}
	}
	if b.Batch != nil {
		if err := VerifyDocumentProof(b.Commitment[:], int(b.Batch.Index), int(b.Batch.Count), b.Batch.Steps, b.Batch.Root[:]); err != nil {
			rep.BatchInclusion = StatusInvalid
		} else {
			rep.BatchInclusion = StatusValid
		}
	}
	var blockHash [32]byte
	var haveBlock bool
	if b.Chain != nil {
		leaf := sha256.Sum256(b.Chain.TxCanonical)
		if err := VerifyTransactionProof(leaf[:], int(b.Chain.TxIndex), int(b.Chain.TxCount), b.Chain.Steps, b.Chain.Header.Merkle[:]); err != nil {
			rep.BlockInclusion = StatusInvalid
			rep.TransactionBinding = StatusInvalid
		} else {
			rep.BlockInclusion = StatusValid
			rep.TransactionBinding = bindStatus(b.Chain.TxCanonical, b.Commitment)
			blockHash = HeaderHash(b.Chain.Header)
			haveBlock = true
			rep.BlockHash = fmt.Sprintf("%x", blockHash[:])
		}
	}
	if len(b.Ancestors) > 0 {
		if !haveBlock {
			rep.HeaderLink = StatusInvalid
		} else if err := linkHeaders(b.Chain.Header, b.Ancestors); err != nil {
			rep.HeaderLink = StatusInvalid
		} else {
			rep.HeaderLink = StatusValid
			last := b.Ancestors[len(b.Ancestors)-1]
			rep.GenesisReached = last.Height == 0 && last.Prev == b.Network
		}
	}
	if in.History == nil || !haveBlock {
		return rep, nil
	}
	if !in.History.Available() {
		rep.CanonicalMembership = StatusUnavailable
		return rep, nil
	}
	if in.History.Network() != b.Network {
		rep.CanonicalMembership = StatusWrongNetwork
		return rep, nil
	}
	info := in.History.Block(blockHash)
	if !info.Known {
		rep.CanonicalMembership = StatusUnknown
		return rep, nil
	}
	if !info.Canonical {
		rep.CanonicalMembership = StatusDisplaced
		return rep, nil
	}
	tip := in.History.TipHeight()
	if info.Height > tip {
		rep.CanonicalMembership = StatusUnavailable
		return rep, nil
	}
	rep.CanonicalMembership = StatusMember
	rep.Confirmations = int64(tip - info.Height)
	if uint64(rep.Confirmations) >= in.MinConfirmations {
		rep.Depth = StatusSufficient
	} else {
		rep.Depth = StatusInsufficient
	}
	return rep, nil
}

func linkHeaders(first Header, ancestors []Header) error {
	prevHash := first.Prev
	prevHeight := first.Height
	for _, h := range ancestors {
		if HeaderHash(h) != prevHash {
			return fmt.Errorf("%w: header link", errProof)
		}
		if h.Height >= prevHeight || h.Height+1 != prevHeight {
			return fmt.Errorf("%w: header height", errProof)
		}
		prevHash = h.Prev
		prevHeight = h.Height
	}
	return nil
}
