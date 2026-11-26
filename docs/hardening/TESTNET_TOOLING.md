# Development-network tooling

These commands move development value on an explicit NetworkDigest. They do not create coins outside the consensus schedule, and they do not convert anything into an asset with real value.

## Wallet

`devnet-txwork init --dir <wallet-dir> --count 2` creates disposable wallets. The passphrase default is `devnet-local`. Keys stay in that directory.

`devnet-txwork balance --dir <wallet-dir> --index 0 --control 127.0.0.1:PORT` asks that node for its diagnostic UTXO set and sums outputs whose script matches the wallet. The network digest comes from the node. A digest that is not 32 bytes is rejected. The sum is a local view. Outputs in the mempool are not included. An output that is later spent disappears from the sum. `tip_scope` is local.

`devnet-txwork spend` builds and submits one transaction through `POST /v1/transaction`. The wallet is opened with the node digest, so a signature is bound to that network.

The `adrenochain wallet` command creates a key file under `./wallet_data` in the current directory. It prints the address and the public key. It does not print the private key. It is not bound to a network by itself.

`adrenochain send` refuses to run without `--network-digest` of 32 bytes. It binds the signing set to that digest, constructs a transaction, and does not broadcast it. Without inputs in that local set, construction fails. The reviewed supported submit flow is `devnet-txwork prepare` → review the signed envelope → `devnet-txwork submit`, with an explicit expected digest. `spend` is retained for controlled local experiments.

`adrenochain balance` does not read chain state. It returns an error pointing at `devnet-txwork balance`. An empty local UTXO set is not a zero confirmed balance.

## Faucet

`devnet-txwork faucet` spends an existing funded wallet index. It does not mint.

Required and default limits:

- `--allow-network` must be the 64-hex NetworkDigest. Empty is rejected before any spend.
- The node diagnostic must show that same digest. A mismatch does not write faucet state.
- `--max-amount` defaults to 1000. `--max-total` defaults to 1_000_000. `--min-interval` defaults to 1 second.
- `--request-id` is required. The same id, address, and amount returns the previous result and does not spend again. The same id with a different amount is rejected.
- `--to` must be a versioned base58 address this wallet implementation accepts.
- A lock file, `faucet.lock`, is exclusive. A second process gets `faucet lock is busy`.
- State is `faucet-state.json` next to the wallets unless `--state` is set. It stores the request id, address, amount, transaction id, and running total. It has no private key field. Corrupt JSON is left in place.
- A rejected spend does not consume the total or the request id.
- The funding key is used only through the existing spend path. The command output does not contain it.

`TestFaucetPolicyFailsClosed`, `TestFaucetDuplicateDoesNotAuthorizeAnotherSpend`, `TestFaucetLockAndCorruptState`, and `TestFaucetCommandRejectsWrongNetworkWithoutSpending` cover those gates. Corrected IX native qualification executed real funded payouts, propagation/confirmation, fees/balances, duplicate and concurrent same-ID behavior, and restart. See `ix/native-qualification.json` and the current defect register. The broadcast-to-ledger-save crash window is not an exactly-once guarantee.

The faucet is a local prototype. It is not a public service and it does not accept payment.

## Read-only lookup

`GET /v1/block` returns the local tip. `?height=` and `?hash=` select one block. A non-numeric height is HTTP 400. An unknown height is HTTP 404. A hash that is not 32 bytes is HTTP 400.

`GET /v1/transaction?hash=` walks the canonical chain. Confirmations are the local depth behind the local tip. The tip itself has depth 0. `finality` is `not_irreversible`. A mempool hit returns `canonical: false`, `in_mempool: true`, `finality: unconfirmed`. Anything else is HTTP 404. Side-branch transactions are not labeled canonical.

`GET /v1/diagnostic` includes `software`, `protocol`, `release`, `tip_scope: local`, peer id, peer count, and whether bootstrap retry is paused. It does not include private keys.

`pkg/explorer` is not started by the node and is not a second source of chain state.

`TestReadOnlyLookupStaysLocalAndNonFinal` covers the canonical, mempool, and error paths on an in-process node.


## Extended qualification and read-only inspection

Use [EXTENDED_QUALIFICATION.md](EXTENDED_QUALIFICATION.md) for the pinned prepared 24-hour profile; do not launch without an owner-approved window. Unique artifact directories preserve prior runs. `scripts/native-explorer.py` is the minimal local GET-only inspection UI; it reads native canonical state and does not use the research explorer index. See [API.md](../API.md).
