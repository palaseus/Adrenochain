# Checkpoint

The owner authorized this commit and the push to `origin/main` on 2026-11-25. The parent revision is `e21d8b8716d5f3cd25a3be5569d96affd87ff2bd`. The checkpoint hash is the revision that contains this file.

The tree is one interdependent snapshot. Splitting it into commits that each compile was not verified, so the checkpoint is one commit of the source, docs, scripts, and the small JSON and CSV evidence. Verification logs and the coverage profile stay on disk and are ignored.

## Include

Tracked modifications and untracked source:

- `.github/workflows/ci.yaml`, `Dockerfile`, `go.mod`, `go.sum`
- `cmd/gochain/`, `cmd/devnet-txwork/`
- `config/config.yaml`, `config/production.yaml`, `scripts/deployment/k8s/configmap.yaml`
- `pkg/block`, `pkg/chain`, `pkg/consensus`, `pkg/utxo`, `pkg/mempool`, `pkg/miner`, `pkg/net`, `pkg/sync`, `pkg/storage`, `pkg/wallet`, `pkg/api`, `pkg/monitoring`
- Experimental race fixes: `pkg/bridge`, `pkg/crosschain/validators`, `pkg/defi/lending/advanced`, `pkg/exchange`, `pkg/governance`, `pkg/layer2/sharding`, `pkg/layer2/sidechains`, `pkg/privacy/defi`, `pkg/security`, `pkg/testing`, `pkg/pdf`, `pkg/router`, `pkg/contracts/evm`, `pkg/crypto_utils`
- `tests/`, `scripts/verify-native.sh`, `scripts/devnet-endurance.sh`, `scripts/devnet-tx-endurance.sh`, `scripts/adversarial-regression.sh`
- `docs/hardening/`, `docs/protocol/`, `docs/adr/`, the README status lines
- `artifacts/hardening/verification/**/*.json` and `**/*.csv`

## Exclude

- `*.log` and `*.out` are already ignored. That covers `verify-native-vi.log`, `race-vi-first-rerun.log`, `post-v.log`, and `coverage-vi.out` (about 1.6 MB). They remain in the working directory.
- `/tmp/adreno-go/gochain` and any other built executable.
- Wallet keys and chain data under `/tmp/adreno-tx-endurance.*` and `/tmp/adreno-endurance.*`. Do not copy those directories into the repository.
- Module and build caches under `/tmp/adreno-go/{mod,build,tmp,gopath}`.
- `data/`, `logs/`, `wallet_data/`, and `*.db` are already ignored.

Do not add a broader ignore that hides `pkg/` or `docs/`.

## Commit message

```text
Record the hardened native checkpoint.

Pin Go 1.26.11, remove Kademlia from the supported node, and keep explicit peers. Enforce canonical identifiers, sighash version 1, the devnet coinbase cap, and cumulative-work fork choice. Close the reported experimental data races. Add the local verification and transactional endurance evidence.

This is not a production release.
```

## Logical groups inside that one commit

| Group | Paths | Why it is not its own commit |
| --- | --- | --- |
| Toolchain and discovery | `go.mod`, `go.sum`, `Dockerfile`, `.github/workflows/ci.yaml`, `pkg/net`, `cmd/gochain`, `docs/adr` | `cmd/gochain` calls chain APIs added in the same tree |
| Consensus | `pkg/block`, `pkg/chain`, `pkg/consensus`, `pkg/utxo`, `pkg/mempool`, `pkg/miner`, `docs/protocol` | The node binary imports them together |
| Experimental races | bridge, lending, exchange, governance, layer2, privacy, security, testing, pdf, router | Not on the native `AddBlock` path, but the race suite treats them as one result |
| Evidence | `docs/hardening`, `scripts`, `tests`, `cmd/devnet-txwork`, `artifacts/hardening/verification` | Describes the code in the same snapshot |

## Changelog

- Supported peer discovery is explicit multiaddrs plus optional mDNS. `go-libp2p-kad-dht` is not a module requirement.
- Go toolchain directive is 1.26.11. CI is pinned locally to 1.26.11 and was not executed remotely. The Docker tag exists and the image was not built here.
- Devnet monetary policy, sighash version 1, and canonical identifiers are unchanged from the frozen vectors.
- In-memory non-canonical tips are capped at 128. That cap is not a cumulative disk bound. `CleanupMemory` deletes nothing.
- A 600-second transactional run on a custom profile confirmed 136 ordinary transactions. A separate mining-only devnet run reached height 2892. One continuous hour was not run.

## Known unresolved defects

- M7 hybrid PoW retarget is still inverted and is not selected by `cmd/gochain`.
- M8 EVM `CALLCODE`, `DELEGATECALL`, and `CREATE2` still delegate to other opcodes.
- M9 block acceptance uses the local wall clock, with a 7200-second future window.
- M15 PDF commitments are not chain-inclusion proofs.
- Remote CI was not run. The Docker image was not built.
- `ONE_HOUR_ENDURANCE` is NOT_RUN.
- Displaced and recovered transaction counts were not measured in the 600-second run.
- There is still no cumulative disk quota for distinct side-branch bodies.
- The second full `go test ./... -race` exited 0. That result is not an unresolved race.
