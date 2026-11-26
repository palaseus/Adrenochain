# Developer guide

Start with the root README, [native rules](protocol/CONSENSUS_RULES.md), and [current evidence](hardening/CONTINUATION_X.md). Adrenochain's supported runtime is native PoW/UTXO. Most other packages are research.

## Prerequisites and portable builds

Verified runtime: Linux amd64. Pin `GOTOOLCHAIN=go1.26.11`; `go.mod` declares Go language 1.26.6. Install Git, Python 3.10+, curl, jq and a C compiler. Docker is optional for isolated deployment rehearsal. No developer-home file is a required source input.

```bash
export GOTOOLCHAIN=go1.26.11 GOTELEMETRY=off
export GOMODCACHE="${TMPDIR:-/tmp}/adreno-go/mod"
export GOCACHE="${TMPDIR:-/tmp}/adreno-go/build"
export GOTMPDIR="${TMPDIR:-/tmp}/adreno-go/tmp"
mkdir -p "$GOMODCACHE" "$GOCACHE" "$GOTMPDIR" bin
go mod verify
CGO_ENABLED=1 go build -trimpath -buildvcs=false -o bin/adrenochain ./cmd/gochain
CGO_ENABLED=1 go build -trimpath -buildvcs=false -o bin/devnet-txwork ./cmd/devnet-txwork
```

The exact qualified host binary uses CGO=1, linux/amd64, GOAMD64=v1 and those build flags. Pure-Go arm64 builds are build evidence only; no ARM runtime is claimed. Different libc/container environments need separate binary identities.

## Source map

- `cmd/gochain`: native startup, configuration, loopback controls, read-only lookup.
- `pkg/block`: versioned identifiers, Merkle commitments, network-bound signing preimages.
- `pkg/consensus`: native proof of work, integer retarget, development monetary policy.
- `pkg/chain`: canonical application, branch work, reorganizations, startup replay, diagnostics.
- `pkg/utxo`, `pkg/mempool`, `pkg/miner`: contextual authorization/accounting, reconciliation, dependency-aware candidates.
- `pkg/storage`: supported bounded file store; LevelDB operational capacity is unsupported.
- `pkg/net`, `pkg/sync`: persistent peer identities, configured-peer retry, work/transaction streams.
- `cmd/devnet-txwork`: disposable local wallets, signed envelopes, balances, bounded funded faucet, test workloads.
- `tests/dist`, `tools/faultproxy`: native process/fault experiments.
- `tools/protocolref`, `testdata/protocol`: independent Python calculations and portable frozen vectors.
- `tools/replay-state`: retrospective native startup validation of a disposable key-free store copy.
- `scripts`, `deploy/private`: release and local/private operator tooling.

## Tests and references

```bash
go test ./pkg/block ./pkg/consensus ./pkg/chain ./pkg/utxo ./pkg/mempool ./pkg/miner
go test ./cmd/gochain ./cmd/devnet-txwork
go test ./tests/dist -count=1 -timeout 10m
python3 tools/protocolref/adreno_ref.py
```

The reference command deterministically regenerates vectors and simulations; inspect the diff, which should be empty for existing fixtures. Full qualification is `bash scripts/verify-release.sh /tmp/choose-a-new-verification-directory`. It runs build, vet, all tests, all race tests, bounded fuzzing, native subprocess checks, vectors and advisory scans. Allow its declared runtime, disk reserve and CPU budget. Do not repeat it merely to refresh a document when native inputs are unchanged. The full suite includes research packages; passing their own tests does not graduate their capabilities.

## Local node and transactions

Use the [runbook](hardening/MULTI_HOST_RUNBOOK.md) for checksum-pinned operation and distinct data directories. A quick local node is shown in README. Connect peers with complete `/ip4/.../tcp/.../p2p/PEER_ID` or `/dns4/...` addresses, read from startup output. Preserve `p2p.key` locally and never clone it across nodes.

Disposable wallet flow (use a new wallet directory outside source):

```bash
bin/devnet-txwork init --dir /tmp/adreno-demo-wallets --count 2
bin/devnet-txwork balance --dir /tmp/adreno-demo-wallets --index 0 --control 127.0.0.1:18080
```

To fund a wallet, start a development miner with wallet 0's public `script_hex` as `--coinbase-script-hex`, then enable mining locally. Existing default rewards may not belong to that wallet. `prepare` signs locally and outputs a reviewable envelope:

```bash
bin/devnet-txwork prepare --dir /tmp/adreno-demo-wallets --control 127.0.0.1:18080 --allow-network EXPECTED_64_HEX_DIGEST --to RECIPIENT_ADDRESS --amount 1000 --fee 546 --out /tmp/adreno-signed.json
# Review the envelope: network, recipient, amount, fee and selected inputs.
bin/devnet-txwork submit --file /tmp/adreno-signed.json --control 127.0.0.1:18080 --allow-network EXPECTED_64_HEX_DIGEST
curl -fsS 'http://127.0.0.1:18080/v1/transaction?hash=TRANSACTION_ID'
```

Placeholders must be replaced by local observed/reviewed values. The devnet digest is `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. The custom endurance digest differs. Keys never go to validators. These are disposable wallets with a known test passphrase, not production custody tooling. A pending, rejected or displaced transaction is not settlement. Inspect the current inputs and rejection reason before constructing a replacement; resubmitting an invalid losing-branch dependency cannot repair its parent history.

## Debugging and reporting

Inspect `/v1/diagnostic` locally: tip/work/network, peer count, mempool, UTXOs and health. Health reports local liveness/startup integrity; it does not establish global synchronization. Compare independently sampled shared tips with `scripts/operator-evidence.py`. Use `scripts/native-explorer.py --control 127.0.0.1:18080` for local read-only inspection. SIGTERM shuts the node down; restart its original directory/profile. Do not edit chain records to resolve compatibility errors.

For reproducible defects record binary and source identities, exact command/profile, expected versus actual behavior, sanitized logs and minimal inputs. Never attach peer or wallet private keys. See [SECURITY.md](../SECURITY.md) for sensitive reports and [CONTRIBUTING.md](../CONTRIBUTING.md) for compatibility and evidence requirements.
