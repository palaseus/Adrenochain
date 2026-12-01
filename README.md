# Adrenochain

Adrenochain is an experimental Layer 1 blockchain written in Go. I am interested in how a distributed ledger can be verified, how its rules hold up under failure, and what changes when post-quantum signatures become part of those rules.

Each native node verifies proof of work, checks signed transactions against its own unspent transaction outputs (UTXOs), and maintains its own copy of the ledger. It follows the valid history with the most accumulated work; equal work leaves the current tip in place. Confirmations can be reversed by a reorganization.

I want someone who comes across this project to be able to build it, examine the evidence, and question the conclusions. If a result cannot be reproduced, that is something worth investigating in its own right.

**Status** Experimental development baseline · `0.8.0-dev` · Native V1 and opt-in Native V2 · Linux amd64. Public-testnet and production readiness remain unestablished.

## Start here

- [Research overview](docs/research/OVERVIEW.md): research questions, protocol design, evidence and limitations.
- [First review](docs/research/FIRST_REVIEW.md): a short reading path and a few concrete experiments to consider.
- [Researcher guide](docs/research/ADRENOCHAIN_RESEARCHER_GUIDE.md): reproduce the public evidence, verify both signature algorithms independently, or choose a research project.
- [Quick start](QUICKSTART.md): run an isolated development node.
- [Documentation map](docs/README.md): current guidance, specifications and historical evidence.
- [Experimental modules](docs/research/EXPERIMENTAL_MODULES.md): the research beyond the native ledger and where to find it in the source.

RC II is the current published research baseline. The development branch may be ahead of it. When reading a test result, check which source revision, executable and workload it describes.

## Run a local node

RC II is the experimental development baseline for controlled private testing. The published candidate is commit `6b366a9f7ca9ea1438dcd199a9c56f040392d854`. Use the [RC II release record](docs/hardening/release-candidate-ii/README.md) for the exact source inventory, build, evidence and operator gates. The [published RC I records](docs/hardening/release-candidate-i/INTEGRATION.md) remain available.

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

## Native profiles and qualification

- **Native V1** remains the default `devnet` profile. The `custom` profile is for controlled experiments with explicitly configured parameters. See the [Native V1 consensus rules](docs/protocol/CONSENSUS_RULES.md).
- **Native V2** is a separate experimental network selected with `--network native-v2`. It supports classical, ML-DSA-65, and hybrid AND authorization, stable intent-based outpoints, and document commitment carriers. It uses its own configured genesis and authorization rules. See the [Native V2 specification](docs/hardening/NATIVE_V2_SPEC.md).
- **Incremental synchronization** uses bounded pages and persistent hash-anchored progress. The retained-history qualification exercised native late join and restart through height 10,301 with independently reconstructed state. Those histories contain only coinbase transactions.

Separate-process localhost profiles verified relay, confirmation, reorganization, restart, and capacity accounting. Displaced or evicted transactions may remain undelivered. Independent replay checked classical signatures and a separate ML-DSA implementation verified canonical and alternative-witness inputs. The hybrid checks apply to transaction authorization. Network-wide quantum resistance remains unestablished.

Document commitments bind supplied bytes to a digest. Transaction inclusion can link a commitment to a validated chain. Authorship, truth, identity, legal authenticity, and trusted time require separate evidence.

[Qualification and reproducibility record](docs/hardening/consolidation-iii/INTEGRATION.md) · [Capability matrix](docs/hardening/CAPABILITY_MATRIX.md)

## Limits

RC II has a recorded compact three-process localhost verification, including two independently checked ML-DSA inputs and a document-inclusion proof. Its release record also identifies a retained 1,000-block substitute-peer experiment with independent ledger replay and 1,998 verified ML-DSA inputs; the full campaign was not repeated for the compact gate. See the [RC II evidence and gates](docs/hardening/release-candidate-ii/README.md#corrections-and-evidence). Transaction-heavy scalability beyond that fixture, independently administered operation and public-network behavior remain unqualified.

RC II four-hour and 24-hour endurance runs and external technical/security review remain NOT RUN. The historical 24-hour endurance run failed transaction accounting; the earlier four-hour result belongs to its own executable and workload. Advisory scans and reproducible builds establish specific results, not production security. [Historical four-hour report](docs/hardening/FOUR_HOUR_FINAL.md)

Native storage uses the file-backed implementation. Schema 2 and the P02/P03 transactional publication decisions remain deferred. Smart contracts, bridges, decentralized finance, alternative consensus, and other research packages remain outside the native capability boundary.

## Source and review

- [Protocol specification](docs/protocol/CONSENSUS_RULES.md) and [Python reference](docs/hardening/PROTOCOL_REFERENCE.md)
- [Developer guide](docs/DEVELOPER_GUIDE.md), [current research overview](docs/research/OVERVIEW.md) and [historical Native V1 whitepaper](docs/WHITEPAPER.md)
- [RC II independent review assignments](docs/hardening/release-candidate-ii/REVIEW.md) and [private-network operator guide](docs/hardening/release-candidate-ii/OPERATOR.md)
- [Contributing](CONTRIBUTING.md), [security reporting](SECURITY.md), and [redistribution status](docs/governance/REDISTRIBUTION_XII.md)

AI tools have assisted substantially with development and internal review. That does not replace an independent review, and responsibility for the published work remains with the maintainers and contributors.

The source is available under the [MIT license](LICENSE).
