# Supported native interfaces

See [the interface boundary](hardening/INTERFACES.md) for detail. This document replaces the legacy broad application API as the release entry point.

All controls stay on loopback. `/v1/diagnostic`, `/v1/peers`, `/v1/block` and `/v1/transaction?hash=` support native inspection. The same control listener also exposes POST submission and administrative operations; do not publish it or treat a reverse proxy to the entire listener as a read-only explorer.

Block lookup accepts height or hash and reports local canonical status. Transaction lookup searches canonical history and the current mempool; missing side-branch transactions return 404. Confirmation depth is local and reversible, with the tip depth equal to zero. The diagnostic digest compares executed state; no block header commits it as a consensus state root.

`python3 scripts/native-explorer.py --control 127.0.0.1:18080 --port 18090` starts an optional loopback-only GET inspection UI. No indexing service is used. Requests are separate snapshots, so a page assembled during mining can span adjacent tips. The explorer does not provide a privileged proxy endpoint.

The generic `pkg/api`, EVM/WASM interfaces, and `pkg/explorer` research application are outside the supported participant boundary. Do not rely on their balances or status as native authority. The operator wrapper disables the generic API and starts the native control explicitly.
