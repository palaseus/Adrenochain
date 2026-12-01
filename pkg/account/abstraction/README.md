> Release context: this package/application guide does not establish a supported native network capability or production assurance. See the [current release scope](../../../docs/hardening/CAPABILITY_MATRIX.md) and [Continuation X](../../../docs/hardening/CONTINUATION_X.md). Research features and historical package metrics do not imply validated native financial execution.

# `pkg/account/abstraction` — ERC-4337 Account Abstraction

Off-chain account-abstraction research inspired by ERC-4337 and EIP-7702. The UserOperation hash uses a SHA-256 placeholder rather than the Ethereum-compatible construction. No EntryPoint deployment, standards conformance or native integration is established.

## Components

* **`UserOperation`** — the pseudo-transaction struct (sender, nonce,
  initCode, callData, gas limits, fees, paymasterAndData, signature) with
  `Hash()` and `ValidateBasic()`.
* **`EntryPoint`** — registers sender accounts and validates UserOperations
  against them (`ValidateUserOp`), mirroring the on-chain EntryPoint.
* **`Account`** — interface a smart contract account implements to validate
  a UserOperation.
* **`Paymaster` / `SponsoredPaymaster`** — gas abstraction: a paymaster
  sponsors transactions for whitelisted senders.
* **`Authorization`** — EIP-7702 authorization for an EOA to delegate to
  contract code (`SignHash`).
* **`GasEstimate` / `MaxFeeForGas`** — fee estimation helpers.

## Design notes

* This package is **off-chain only** — it does not deploy or interact with
  on-chain EntryPoint/paymaster contracts. A bundler or wallet uses these
  structures to build, validate, and fee-estimate UserOperations.
* `UserOperation.Hash()` uses SHA-256 here as a placeholder; mainnet
  ERC-4337 uses keccak256. Replace with the project's hashing primitive for
  mainnet parity.

## Example

```go
ep := abstraction.NewEntryPoint()
ep.RegisterAccount(sender, myAccount)
res, err := ep.ValidateUserOp(uo)
```

## Related

* `pkg/account/...` — future account lifecycle management
* ERC-4337: https://eips.ethereum.org/EIPS/eip-4337
* EIP-7702: https://eips.ethereum.org/EIPS/eip-7702
