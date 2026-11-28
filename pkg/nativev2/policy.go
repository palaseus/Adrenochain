package nativev2

import "github.com/palaseus/adrenochain/pkg/consensus"

// PolicyName is the monetary-policy name that selects this profile.
// The subsidy numbers are the development schedule. The name is committed
// by NetworkDigest, so this profile cannot share a genesis with devnet.
const PolicyName = "native-v2"

// ProtocolID is the candidate protocol name. It is not a header version
// and it is not a peer magic that V1 nodes parse.
const ProtocolID = "adrenochain-native-v2"

// Policy returns the experimental schedule. The numbers match the frozen
// development schedule. Only the name differs.
func Policy() consensus.MonetaryPolicy {
	p := consensus.DevNetMonetaryPolicy()
	p.Name = PolicyName
	return p
}
