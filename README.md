# Adrenochain

Adrenochain is an experimental blockchain written in Go. Each native node verifies proof of work, validates signed transactions against its own unspent transaction outputs (UTXOs), and maintains its own copy of the ledger. Among valid histories, the node follows the one with the most accumulated work. Equal work leaves the current tip in place. Confirmations can be reversed by a reorganization.

**Status:** Experimental release candidate · `0.8.0-dev` · protocol `native-v1` · unreleased. Linux amd64 is the verified runtime. Linux arm64 has been cross-compiled and still needs runtime qualification. Production readiness has not been established.

## Run a local node

You need Linux amd64, a C compiler, and Go with toolchain selection enabled. Run these commands from the repository root:

```bash
export GOTOOLCHAIN=go1.26.11
go mod verify
mkdir -p bin
CGO_ENABLED=1 go build -trimpath -buildvcs=false -o bin/adrenochain ./cmd/gochain

state_dir=$(mktemp -d "${TMPDIR:-/tmp}/adreno-node.XXXXXX")
printf 'api:\n  enabled: false\n' > "$state_dir/local.yaml"
./bin/adrenochain --config "$state_dir/local.yaml" \
  --network devnet --data-dir "$state_dir/chain" \
  --listen-ip 127.0.0.1 --port 0 --no-discovery \
  --control 127.0.0.1:18080
```

From another terminal, inspect the node:

```bash
curl -fsS http://127.0.0.1:18080/v1/diagnostic
```

This starts an isolated node with mining off. The diagnostic shows its local tip, network identity, cumulative work, and UTXO state. Use Ctrl+C to stop it. Reuse the same data directory and network profile to retain its store and peer identity. Keep the control interface on loopback because it has no application-level authentication.

For signed test transactions, build `./cmd/devnet-txwork` and follow the [wallet and transaction guide](docs/hardening/TESTNET_TOOLING.md). Keys stay local, signatures are bound to the selected network, and the faucet spends existing test funds. Development coins have no monetary value. For a three-node run with competing histories and recovery, use the [local demonstration](docs/hardening/DEMONSTRATION.md).

## What has been verified

| Evidence | Result |
| --- | --- |
| [Four-hour transactional run](docs/hardening/FOUR_HOUR_FINAL.md) | Three nodes on one host, separate stores and identities, 14,402 steady seconds, 6,001 accepted workload transactions, and 5,998 canonical after drain. Three had transaction-specific contextual rejections. Every accepted workload transaction was accounted for. |
| [Independent monetary reconstruction](docs/hardening/FOUR_HOUR_FINAL.md#independent-monetary-and-protocol-replay) | Python independently replayed 539 canonical blocks from each stopped store and matched the reconstructed UTXOs. Final supply was 538,000,005 test units across 6,538 UTXOs. The reference uses separate code and was developed within the same engineering program. |
| [Build and test record](docs/hardening/RELEASE_ENGINEERING.md) | The frozen native and workload binaries matched across two local source reconstructions. Recorded checks include Go tests and race tests, protocol vectors, bounded fuzzing, and advisory scans. |

The endurance result covers one machine and one custom network profile. It establishes neither public-network throughput nor independent operation. See the [extended qualification record](docs/hardening/CONTINUATION_XII.md#b-endurance) for the 24-hour run. External review and independently operated multi-host qualification remain outstanding.

## Where the native node stops

The native scope covers proof of work, network-bound authorization, monetary rules, reorganizations, mempool reconciliation, file-store recovery, explicit peers, and local inspection. The frozen history-sync server stops serving history above height 10,000. The [paging research](research/work-sync/README.md) passed synthetic tests beyond that boundary. Native late-join and restart recovery at those heights are still unqualified. The [difficulty research](research/consensus-performance/REPORT.md) records long block gaps in the four-hour profile and compares alternatives outside the native protocol.

Smart contracts, alternative consensus, bridges, decentralized finance, and other experimental packages sit outside the native release scope. See the [capability matrix](docs/hardening/CAPABILITY_MATRIX.md) for the full boundary.

## Source and review

- [Protocol specification](docs/protocol/CONSENSUS_RULES.md) and [Python reference](docs/hardening/PROTOCOL_REFERENCE.md)
- [Developer guide](docs/DEVELOPER_GUIDE.md) and [whitepaper](docs/WHITEPAPER.md)
- [Independent review tasks](docs/research/INDEPENDENT_REVIEW_XI.md) and [private-network operator guide](docs/hardening/MULTI_HOST_RUNBOOK.md)
- [Contributing](CONTRIBUTING.md), [security reporting](SECURITY.md), and [redistribution status](docs/governance/REDISTRIBUTION_XII.md)

Substantial development and internal review have been AI-assisted. Maintainers and contributors are responsible for verifying changes and claims. The source is available under the [MIT license](LICENSE).
