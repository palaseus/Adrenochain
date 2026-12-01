# Adrenochain

Adrenochain is an experimental Layer 1 blockchain written in Go. I am interested in how a distributed ledger can be verified, how its rules hold up under failure, and what changes when post-quantum signatures become part of those rules.

Each native node verifies proof of work, checks signed transactions against its own unspent transaction outputs (UTXOs), and maintains its own copy of the ledger. It follows the valid history with the most accumulated work; equal work leaves the current tip in place. Confirmations can be reversed by a reorganization.

**Status** Experimental development baseline · `0.8.0-dev` · Native V1 and opt-in Native V2 · Linux amd64. Public-testnet and production readiness remain unestablished.

## Start here

- [Research questions and design](docs/research/OVERVIEW.md)
- [Reproduce the RC II evidence](docs/research/ADRENOCHAIN_RESEARCHER_GUIDE.md)
- [Documentation and source map](docs/README.md)

## Run a local node

The commands below build the current checkout. To reproduce the recorded RC II executable instead, use the [pinned candidate and build procedure](docs/hardening/release-candidate-ii/README.md#build-and-verify). Development revisions may differ from that candidate.

You need Linux amd64 and Go with toolchain selection enabled. Race tests also require a C compiler. Run these commands from the repository root:

```bash
export GOTOOLCHAIN=go1.26.11
go mod verify
mkdir -p bin
CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false -o bin/adrenochain ./cmd/gochain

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

## Protocol and evidence

Native V1 is the default development profile. Native V2 is a separate experimental network with classical, ML-DSA-65 and hybrid AND authorization, witness-independent outpoints and document commitment carriers. See the [protocol rules](docs/protocol/CONSENSUS_RULES.md) and [Native V2 specification](docs/hardening/NATIVE_V2_SPEC.md).

The RC II public verifier checks the candidate and binary identities, replays a history ending at height 5, verifies two ML-DSA inputs, checks document inclusion and compares three recorded localhost node summaries. It does not start the native nodes. The retained 1,000-block experiment is represented publicly by a qualification summary, not its complete raw history.

No external technical/security review or independently operated multi-host network has been completed. RC II endurance remains untested; the earlier 24-hour experiment failed transaction accounting. The [release record](docs/hardening/release-candidate-ii/README.md) and [remaining risks](docs/hardening/REMAINING_RISKS.md) give the details.

The contract, DeFi, bridge and other [experimental packages](docs/research/EXPERIMENTAL_MODULES.md) are not supported native features. Do not use real funds or keys.

[Developer guide](docs/DEVELOPER_GUIDE.md) · [Contributing](CONTRIBUTING.md) · [Security reporting](SECURITY.md) · [Distribution checklist](docs/research/DISTRIBUTION_CHECKLIST.md)

AI tools have assisted substantially with development and internal review. That does not replace an independent review, and responsibility for the published work remains with the maintainers and contributors.

The source is available under the [MIT license](LICENSE).
