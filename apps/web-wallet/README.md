# Web wallet prototype

This is an unfinished React and TypeScript interface, not a functioning native Adrenochain wallet.

**Do not enter a real private key, mnemonic or passphrase. Do not use real funds.** The [wallet hook](src/hooks/useWallet.tsx) takes part of the supplied key as a mock address, saves the supplied key without encryption in browser local storage, generates a simulated balance, and returns a simulated transaction hash. None of that establishes a valid address, signature, transaction broadcast or settlement. A successful toast is only UI feedback.

The prototype is retained for studying the interface. It is not a supported network client, a custody solution or a DeFi service. Do not deploy it publicly.

## Development notes

The [package manifest](package.json) declares React, TypeScript and Vite, and lists development, build, preview, lint and type-check scripts. The manifest does not declare a test script. The build and runtime have not been qualified in this review; the presence of a script is not a passing result.

A future implementation would need verified native address derivation and transaction construction, safe handling of secrets, network-bound signing, an explicitly selected network, and tests that distinguish actual node responses from UI state. Those are requirements for future work, not implemented assurances.

If a real key was entered into this prototype, treat it as potentially exposed. Removing the local storage entry is not a substitute for replacing an exposed key.

For disposable native transactions, start with the [developer guide](../../docs/DEVELOPER_GUIDE.md). For the wider research context, see the [experimental modules map](../../docs/research/EXPERIMENTAL_MODULES.md).

The [earlier wallet guide](https://github.com/palaseus/Adrenochain/blob/cbfbbcd76973876a9cf242c3828ece75f70c11d8/apps/web-wallet/README.md) is preserved in Git history as development context. Its security, integration, and deployment claims are not current operating instructions.

[MIT license](../../LICENSE)
