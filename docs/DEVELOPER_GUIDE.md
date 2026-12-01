# Developer guide

Start with the [root README](../README.md), [Native V1 rules](protocol/CONSENSUS_RULES.md), [Native V2 specification](hardening/NATIVE_V2_SPEC.md), and [RC II evidence](hardening/release-candidate-ii/README.md). Adrenochain's experimental native runtime uses PoW/UTXO; Native V1 is the default and Native V2 is a separate opt-in profile. Most other packages are research.

## Prerequisites and portable builds

The verified runtime is Linux amd64. Pin `GOTOOLCHAIN=go1.26.11`. `go.mod` declares Go language 1.26.6. Install Git, Python 3.11 or later, curl, jq and a C compiler for race tests and the independent ML-DSA verifier. Docker is optional for isolated deployment rehearsal.

```bash
export GOTOOLCHAIN=go1.26.11 GOTELEMETRY=off GOENV=off GOWORK=off GOFLAGS=
export GOMODCACHE="${TMPDIR:-/tmp}/adreno-go/mod"
export GOCACHE="${TMPDIR:-/tmp}/adreno-go/build"
export GOTMPDIR="${TMPDIR:-/tmp}/adreno-go/tmp"
mkdir -p "$GOMODCACHE" "$GOCACHE" "$GOTMPDIR" bin
go mod verify
env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
  go build -mod=readonly -trimpath -buildvcs=false -o bin/adrenochain ./cmd/gochain
env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
  go build -mod=readonly -trimpath -buildvcs=false -o bin/devnet-txwork ./cmd/devnet-txwork
```

These commands build the current checkout. To reproduce the exact RC II node, follow the [pinned source and checksum procedure](hardening/release-candidate-ii/README.md#build-and-verify). ARM64 cross-compilation establishes build coverage only. Container builds have separate executable identities.

The compact RC II evidence gate reads the checked-in inventory and hashes the listed files in the current checkout. It also resolves the recorded integration-base tree in Git history and checks the supplied executable hash. A development checkout that has changed inventoried files may fail this check even if it retains the candidate ancestry. Use the pinned candidate checkout for the historical verification.

## Source map

- `cmd/gochain`: native startup, configuration, loopback controls, read-only lookup.
- `pkg/block`: versioned identifiers, Merkle commitments, network-bound signing preimages.
- `pkg/nativev2`, `pkg/txv2`, `pkg/txauth`, `pkg/pqauth`: Native V2 typed transactions, authorization, verification budgets and cryptographic primitives.
- `pkg/doccommit`, `cmd/doccommit`: document commitment and proof research; consult the Native V2 specification for the current native carrier boundary.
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

Set `ADRENOCHAIN_DIST_EVIDENCE` to an absolute directory path when you need to retain the distributed result and node logs. Each run creates a fresh `native-dist-*` subdirectory there. Without the variable, Go cleans up the temporary results directory after the test.

The reference command deterministically regenerates vectors and simulations; inspect the diff, which should be empty for existing fixtures. Full qualification is `bash scripts/verify-release.sh /tmp/choose-a-new-verification-directory`. It runs build, vet, all tests, all race tests, bounded fuzzing, native subprocess checks, vectors and advisory scans. Allow its declared runtime, disk reserve and CPU budget. Do not repeat it merely to refresh a document when native inputs are unchanged. The full suite includes research packages; passing their own tests does not graduate their capabilities.

Use the direct Go test commands and the CI workflow for regression checks. `make test-all` now runs uncached normal and race tests with the same package timeouts as CI (30m and 40m respectively); it is not a full release qualification, fuzzing campaign or security review. The historical runner `scripts/test_suite.sh` remains available for reference, but is not recommended as a qualification route.

Its reporting has concrete defects: pipelines ending in `tee` can mask upstream errors, some auxiliary failures do not propagate to the final exit status, package basenames collide in test and coverage filenames, discovery uses only `.TestGoFiles`, and text-based failure counts can double-count failure markers. Fuzz and benchmark log-file counts do not establish executed or passing case counts. It also clears its prior output directories. Historical aggregate statistics from this runner need reconciliation with original command statuses and retained logs.

The legacy `cmd/security` tool is also not a subsystem security gate. In `pkg/security/real_security_validator.go`, named packages are report labels for generic helper exercises: input acceptance is simulated, concurrency helpers operate on local counters and arrays, and the memory-allocation helper returns false. A completed report can contain failing results while the command exits successfully. Its printed security outcomes are not measurements of the named implementations. Tests that require retired cryptographic APIs to reject inputs are useful fail-closed regression tests; their success does not demonstrate working proof systems or quantum-resistant cryptography. Native ML-DSA authorization has its own separately scoped evidence.

No new Go regression run or historical result reclassification is claimed by this review.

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
