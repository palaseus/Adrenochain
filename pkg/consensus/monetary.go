package consensus

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

// Development-network issuance. These numbers are for reproducible tests.
// They are not production monetary policy. The digest of the policy is the
// genesis previous-hash, so a different parameter set is a different network.
const (
	monetaryDomain          = "ADRENOCHAIN_MONETARY_POLICY_V1"
	DevNetPolicyName        = "adrenochain-devnet-monetary-v1"
	DevNetGenesisAllocation = uint64(5)
	DevNetInitialSubsidy    = uint64(1_000_000)
)

// MonetaryPolicy is the consensus issuance schedule.
// HalvingInterval 0 keeps InitialSubsidy constant after genesis.
// MaxSupply 0 means there is no ceiling. A non-zero ceiling counts genesis
// allocation and scheduled subsidies, not fees. Fees move existing value.
type MonetaryPolicy struct {
	Name              string
	GenesisAllocation uint64
	InitialSubsidy    uint64
	HalvingInterval   uint64
	MaxSupply         uint64
}

// DevNetMonetaryPolicy returns the development-network schedule.
func DevNetMonetaryPolicy() MonetaryPolicy {
	return MonetaryPolicy{
		Name:              DevNetPolicyName,
		GenesisAllocation: DevNetGenesisAllocation,
		InitialSubsidy:    DevNetInitialSubsidy,
		HalvingInterval:   0,
		MaxSupply:         0,
	}
}

// CanonicalBytes is the length-prefixed encoding covered by Digest.
func (p MonetaryPolicy) CanonicalBytes() []byte {
	buf := append([]byte{}, monetaryDomain...)
	buf = appendUint64(buf, uint64(len(p.Name)))
	buf = append(buf, p.Name...)
	buf = appendUint64(buf, p.GenesisAllocation)
	buf = appendUint64(buf, p.InitialSubsidy)
	buf = appendUint64(buf, p.HalvingInterval)
	buf = appendUint64(buf, p.MaxSupply)
	return buf
}

// Digest is the 32-byte identity of this schedule alone.
// The genesis previous-hash is NetworkDigest, which also covers retarget parameters.
func (p MonetaryPolicy) Digest() []byte {
	sum := sha256.Sum256(p.CanonicalBytes())
	out := make([]byte, sha256.Size)
	copy(out, sum[:])
	return out
}

const networkDomain = "ADRENOCHAIN_NETWORK_V1"

// NetworkDigest binds the monetary schedule to the retarget parameters.
// Finality depth and checkpoints are local and are not included.
// A node that changes any committed parameter computes a different genesis
// and is not on this network. Existing chain files are not deleted when
// the stored genesis does not match.
func NetworkDigest(policy MonetaryPolicy, cfg *ConsensusConfig) ([]byte, error) {
	if policy.Name == "" {
		return nil, fmt.Errorf("monetary policy is unnamed")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	num, den := factorRational(cfg.DifficultyAdjustmentFactor)
	buf := appendUint64(nil, uint64(len(networkDomain)))
	buf = append(buf, networkDomain...)
	policyBytes := policy.CanonicalBytes()
	buf = appendUint64(buf, uint64(len(policyBytes)))
	buf = append(buf, policyBytes...)
	buf = appendUint64(buf, uint64(cfg.TargetBlockTime))
	buf = appendUint64(buf, cfg.DifficultyAdjustmentInterval)
	buf = appendUint64(buf, cfg.MinDifficulty)
	buf = appendUint64(buf, cfg.MaxDifficulty)
	buf = appendUint64(buf, uint64(num))
	buf = appendUint64(buf, uint64(den))
	sum := sha256.Sum256(buf)
	out := make([]byte, sha256.Size)
	copy(out, sum[:])
	return out, nil
}

// AuthorizedSubsidy is the new value this height may create.
// Height 0 is the genesis allocation and must be paid in full.
// Later heights may pay less. The unpaid remainder never enters circulation.
// A ceiling reduces the scheduled subsidy once the running issuance would pass it.
func (p MonetaryPolicy) AuthorizedSubsidy(height uint64) (uint64, error) {
	if p.Name == "" {
		return 0, fmt.Errorf("monetary policy is unnamed")
	}
	scheduled := p.scheduled(height)
	if height == 0 {
		if p.MaxSupply > 0 && p.GenesisAllocation > p.MaxSupply {
			return 0, fmt.Errorf("genesis allocation exceeds max supply")
		}
		return p.GenesisAllocation, nil
	}
	if p.MaxSupply == 0 {
		return scheduled, nil
	}
	issued, err := p.issuedBefore(height)
	if err != nil {
		return 0, err
	}
	if issued > p.MaxSupply {
		return 0, fmt.Errorf("issuance before height %d exceeds max supply", height)
	}
	room := p.MaxSupply - issued
	if scheduled > room {
		return room, nil
	}
	return scheduled, nil
}

func (p MonetaryPolicy) scheduled(height uint64) uint64 {
	if height == 0 {
		return p.GenesisAllocation
	}
	if p.HalvingInterval == 0 {
		return p.InitialSubsidy
	}
	era := (height - 1) / p.HalvingInterval
	if era >= 64 {
		return 0
	}
	return p.InitialSubsidy >> era
}

// issuedBefore is the scheduled issuance strictly before height, capped at MaxSupply.
// A height whose schedule would pass the ceiling contributes only the remaining room.
// Later heights therefore see a full ceiling and authorize zero. The loop is used
// only when a ceiling is configured. Development-network policy has no ceiling.
func (p MonetaryPolicy) issuedBefore(height uint64) (uint64, error) {
	var issued uint64
	for h := uint64(0); h < height; h++ {
		if p.MaxSupply > 0 && issued >= p.MaxSupply {
			return p.MaxSupply, nil
		}
		scheduled := p.scheduled(h)
		if p.MaxSupply > 0 && scheduled > p.MaxSupply-issued {
			if h == 0 {
				return 0, fmt.Errorf("genesis allocation exceeds max supply")
			}
			return p.MaxSupply, nil
		}
		next, err := AddUint64(issued, scheduled)
		if err != nil {
			return 0, fmt.Errorf("issuance sum overflows: %w", err)
		}
		issued = next
	}
	return issued, nil
}

// AddUint64 adds two amounts and reports overflow.
func AddUint64(left, right uint64) (uint64, error) {
	if left > math.MaxUint64-right {
		return 0, fmt.Errorf("uint64 overflow")
	}
	return left + right, nil
}

func appendUint64(dst []byte, value uint64) []byte {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], value)
	return append(dst, buf[:]...)
}
