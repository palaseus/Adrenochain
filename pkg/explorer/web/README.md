# Explorer web interface

This package contains an experimental Go web interface with HTML templates, CSS and JavaScript. It is separate from the native node's supported local inspection path. No public-service security or deployment qualification has been established.

For native block and transaction inspection, follow [native interfaces](../../../docs/API.md). The local GET-only explorer described there uses `scripts/native-explorer.py` and a loopback control listener. Its observations describe local state; confirmations may reverse and separate requests can observe different tips.

Do not expose the privileged control listener through a reverse proxy. The older web package is not a substitute for native consensus or an authoritative balance service.

The [original interface guide](https://github.com/palaseus/Adrenochain/blob/cbfbbcd76973876a9cf242c3828ece75f70c11d8/pkg/explorer/web/README.md) and [historical deployment guidance](https://github.com/palaseus/Adrenochain/blob/cbfbbcd76973876a9cf242c3828ece75f70c11d8/pkg/explorer/web/DEPLOYMENT.md) remain in Git history. Their feature descriptions and production recipes are not current operational instructions.

[Deployment boundary](../../../docs/DEPLOYMENT.md) · [Experimental modules](../../../docs/research/EXPERIMENTAL_MODULES.md)
