package doccommit

// AnchorBlocker is the result of asking this candidate to anchor a commitment.
// Version 1 does not create a transaction. A spendable output's ScriptPubKey
// is the 20-byte hash of the recipient key. Any other script is unspendable,
// and a non-coinbase output of value 0 is rejected. Putting the commitment in
// an unspendable output would burn funds and grow the UTXO set. The PDF
// commitment object is not part of the transaction preimage, so storing it
// beside a transaction does not authenticate it.
type AnchorBlocker struct {
	Status          string `json:"status"`
	Reason          string `json:"reason"`
	ConsensusChange string `json:"consensus_change"`
	Proposal        string `json:"proposal"`
	Detail          string `json:"detail"`
}

// AnchorBlocked reports that native anchoring is not available.
func AnchorBlocked() AnchorBlocker {
	return AnchorBlocker{
		Status:          "ANCHOR_BLOCKED",
		Reason:          "no_consensus_carrier",
		ConsensusChange: "not_activated",
		Proposal:        "docs/hardening/DATA_CARRIER_PROPOSAL.md",
		Detail:          "No existing consensus field carries a 32-byte document commitment without a permanently unspendable output. ScriptPubKey must be the 20-byte pubkey hash to be spendable. ScriptSig is fixed at 129 bytes. A non-coinbase output of value 0 is rejected. This command does not create a transaction.",
	}
}
