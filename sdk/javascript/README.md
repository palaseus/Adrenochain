# JavaScript and TypeScript client research

This directory contains an experimental HTTP client for older application interfaces. It is not a qualified client for the Native V1 or Native V2 protocol.

**Do not supply real keys, mnemonics or passphrases.** The [wallet class](src/wallet.ts) sends these values to API endpoints in request bodies. It does not provide the local-signing boundary of the supported disposable native tools.

The source exports client, wallet, transaction, DeFi and explorer classes. The [package manifest](package.json) declares build, lint and test commands. No package publication, successful build, test execution, endpoint compatibility or safe key custody is established by this guide.

For native experiments, use the [developer guide](../../docs/DEVELOPER_GUIDE.md). For local node inspection, see [native interfaces](../../docs/API.md).

The [earlier SDK guide](https://github.com/palaseus/Adrenochain/blob/cbfbbcd76973876a9cf242c3828ece75f70c11d8/sdk/javascript/README.md) remains in Git history. Its installation, security and integration claims are historical development context, not verified instructions.

[MIT license](../../LICENSE)
