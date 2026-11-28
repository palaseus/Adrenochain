package consensus

import (
	"encoding/hex"
	"testing"
)

// Source vector testdata/protocol/vectors-v1.json id devnet-observed.
const devnetDigest = "018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4"

// Qualified Native V2 nodes. The schedule numbers match devnet. The policy name is native-v2.
const nativeV2Digest = "cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c"

func TestNetworkDigestSeparatesDevnetFromNativeV2(t *testing.T) {
	cfg := DefaultConsensusConfig()
	dev, err := NetworkDigest(DevNetMonetaryPolicy(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(dev) != devnetDigest {
		t.Fatalf("devnet digest %x", dev)
	}
	native := DevNetMonetaryPolicy()
	native.Name = "native-v2"
	got, err := NetworkDigest(native, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(got) != nativeV2Digest {
		t.Fatalf("native-v2 digest %x", got)
	}
}
