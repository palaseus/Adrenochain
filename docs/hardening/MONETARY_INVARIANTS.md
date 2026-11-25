# Monetary invariants

## Rule

Amounts are `uint64`. Consensus arithmetic uses checked addition. No floating point is used in value checks. The devnet schedule is `adrenochain-devnet-monetary-v1`: genesis allocation 5, later subsidy 1000000, no halving, no ceiling. It is not production policy. `docs/hardening/MONETARY_POLICY.md` is the parameter document.

For a non-coinbase transaction, `UTXOSet.ValidateTransaction` requires the sum of outputs to be less than or equal to the sum of inputs, and rejects overflow on those sums. `ValidateBlockTransactions` applies that check against a snapshot so two transactions in one block cannot spend the same output, and so a transaction cannot overwrite an existing unspent output with the same txid.

`Chain.applyBlock` runs `checkEconomy`, then `ValidateBlockTransactions`, then `ProcessBlock`, on the parent state of the candidate branch. The same order is used for a side branch, a reorganization replay, and `NewChain` restore.

The coinbase cap is `paid <= subsidy(height) + actual fees` after genesis, and `paid == allocation` at genesis. Actual fees come from `CalculateFee`. The declared `Fee` field is not the cap. Unpaid subsidy is excluded from circulation. Unpaid fees are destroyed because the inputs are spent and the unpaid part is not recreated. With every subsidy and every fee fully claimed, the sum of unspent outputs equals the genesis allocation plus the sum of later subsidies, because fees move value that already existed. `TestCoinbaseRulesAndSupply` checks `issuedCoinbase == TotalValue` for its chain. `TestUnclaimedSubsidyIsNotCreated` checks the same equality when one unit is left unclaimed.

## Reorg evidence

`TestForkChoiceReorganizesToGreaterWork` records balances before and after the heavier branch wins, and again after `NewChain`. The disconnected coinbase balance is 0. Connected post-genesis coinbases pay the devnet subsidy. Genesis `COINBASE_0` remains 5. `TestHeavyBranchCannotInflate` rejects a higher-work sibling whose coinbase pays one unit above the subsidy and leaves the prior tip in place.

Signature checks on ordinary inputs are in `ValidateTransaction`. The reorg tests use coinbase-only blocks, so they do not demonstrate signature failure or a signed double-spend. They do demonstrate that outputs created on a losing branch do not remain spendable. `TestForgedFeeDoesNotIncreaseCoinbase` covers a signed spend whose declared fee is above the value difference.

## Limits

Height above `math.MaxUint32` cannot set `LockTime` equal to the height and also pass `validateAmounts`. A non-zero `MaxSupply` makes `issuedBefore` walk every earlier height. Full-repository tests, race of `./...`, and a multi-process supply comparison were not the evidence for this rule. The package tests named above are.
