# Monetary policy

Status: development-network rule, implemented in this working tree. This is not production tokenomics and not a finalized public-network schedule.

## Parameters

`consensus.DevNetMonetaryPolicy` is named `adrenochain-devnet-monetary-v1`.

| Field | Devnet value | Meaning |
| --- | --- | --- |
| GenesisAllocation | 5 | Exact coinbase total at height 0 |
| InitialSubsidy | 1000000 | Post-genesis scheduled subsidy |
| HalvingInterval | 0 | Subsidy stays at InitialSubsidy |
| MaxSupply | 0 | No issuance ceiling |

`InitialSubsidy` is not `GenesisBlockReward`. An empty policy name on `ChainConfig` selects this devnet policy. If `GenesisBlockReward` is non-zero and differs from `GenesisAllocation`, `NewChain` returns an error containing `GenesisBlockReward` and does not write a chain. The historical default of 5 matches the devnet allocation, so a config that only sets `GenesisBlockReward: 5` still constructs.

A halving interval above zero uses era `(height-1)/HalvingInterval`. The scheduled subsidy is `InitialSubsidy` shifted right by the era. Era 64 or above schedules 0. A non-zero `MaxSupply` counts genesis allocation and scheduled subsidies, not fees. `AuthorizedSubsidy` returns the remaining room once the running schedule would pass the ceiling, then 0. A genesis allocation above the ceiling is an error. `issuedBefore` walks every earlier height and is used only when a ceiling is set. The devnet policy skips that walk.

## Network binding

Consensus-critical monetary parameters are not a local knob on an otherwise identical network.

`MonetaryPolicy.CanonicalBytes` is domain `ADRENOCHAIN_MONETARY_POLICY_V1` (raw, not length-prefixed), then a big-endian uint64 name length, the name, then genesis allocation, initial subsidy, halving interval, and max supply as big-endian uint64. `Digest` is SHA-256 of those bytes. It identifies the schedule only.

The genesis `PrevBlockHash` is `consensus.NetworkDigest(policy, consensusConfig)`, domain `ADRENOCHAIN_NETWORK_V1`. The preimage is a big-endian uint64 domain length, the domain, a big-endian uint64 length of the policy canonical bytes, those bytes, then big-endian uint64 fields: target block time in nanoseconds, difficulty interval, configured minimum difficulty, configured maximum difficulty, and the factor rational numerator and denominator. `factorRational` converts the config float once (`round(factor*1e6)/1e6`; the default 2 becomes 2/1, and the rejected value 1.1 would have been 11/10). Finality depth and checkpoint interval are local and are omitted. Maximum difficulty must be a representable exponent. The old default 1073741824 is rejected, so it is no longer a distinct identity of the same proof-of-work cap.

A stored genesis whose previous hash is not this digest fails `NewChain` with `stored genesis does not commit network` and the files are not deleted. Chains mined under 32 zero bytes, under the schedule digest alone, or under an older header hash are not loaded.

## Issuance rule

For an ordinary block the validator requires exactly one coinbase, at index 0, with no inputs, at least one output, and a non-empty script on every output. `LockTime` equals the block height. `Hash` equals `CalculateHash()`. A second transaction with no inputs is rejected as `multiple coinbase transactions`.

```text
coinbase_outputs <= authorized_subsidy(height) + validated_transaction_fees
```

Height 0 must pay the allocation exactly and must collect no fees. Later heights may pay less. The unpaid subsidy is not created. It is not a burn output.

Fees are the sum of `UTXOSet.CalculateFee` over non-coinbase transactions, applied in order on a clone of the parent UTXO set. `CalculateFee` is input value minus output value. The transaction `Fee` field is not added into the cap. A declared fee above the value difference is still rejected later by `ValidateTransactionInBlock` (`actual fee ... is less than specified fee`) when the coinbase itself is within the actual-fee cap. Unclaimed fees leave the spent inputs and are not recreated. They are removed from circulation.

Checked addition covers the fee sum, the coinbase output sum, and subsidy plus fees. Overflow returns `fee accumulation overflow`, `coinbase output accumulation overflow`, or `authorized coinbase overflow`.

The parent state is the candidate branch. `storeSideBranch` replays from genesis through the parent before `applyBlock`. A reward does not read the mempool.

`validateAmounts` rejects `LockTime > math.MaxUint32`. A height above that limit cannot satisfy both `LockTime == height` and the amount check. Devnet tests stay far below that height.

## Miner

`Miner.coinbaseFor` calls `Chain.BlockSubsidy` and `UTXOSet.CalculateFee` for transactions that have inputs. A missing input returns an error and `createNewBlock` does not mint a fee it cannot validate. `MinerConfig.CoinbaseReward` is ignored. The coinbase lock time is the height and the hash is `CalculateHash()`.

## What this policy does not decide

No display unit, no production halving, and no production supply cap. Operators must not treat `1000000` as a mainnet subsidy. Changing the devnet numbers changes `NetworkDigest` and therefore the genesis hash.
