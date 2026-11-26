> Continuation X status: [current report](CONTINUATION_X.md), [gates](RELEASE_QUALIFICATION.md), [four-hour result](FOUR_HOUR_FINAL.md), [operator runbook](MULTI_HOST_RUNBOOK.md). Earlier checkpoint/status statements below retain their historical scope and are superseded for current readiness.

# Continuation IX consolidation

This file supersedes historical readiness statements in the earlier handoffs. Work remains uncommitted on HEAD `5ced7eecb0a6ace7131eb4c1c0e6502e04afacc4`. No commit, push, tag, publication, public listener, or external deployment was performed.

## Source and verification

Candidate executable-source identity (v2): `135b39bed0d3092a6c05fe5034e4e87ee2eeca8662c6032fee9aff6e6b8331b3`, 562 inputs. Native binary: `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`. Toolchain: Go 1.26.11, linux/amd64, CGO enabled, `go build -trimpath -buildvcs=false`. Immutable local release files: `/tmp/adreno-ix-release-consolidated.7xwjh2zr/`.

The v2 manifest includes Python verification tools, frozen JSON data, and required `pkg/config/init.go`. An old ignore rule hid that source directory. The previous `1eb8b53f…` fingerprint's 538 inputs were therefore an incomplete source inventory; the retained two-hour binary remains independently identified by its actual SHA-256. The ignore rule is removed. Both independent final source reconstructions include the required source.

`artifacts/hardening/verification/ix/` contains identity, input deltas, prior-race evidence, six-transaction reconstruction, independent monetary replay and disk audit. The first complete IX verification ran on fingerprint `5d74274e…`; its verification-script input changes and failed timing assertions remain retained. The incomplete four-hour attempt subsequently exposed a material miner dependency defect. Current verification is rerunning the complete suite on the corrected fingerprint; earlier native PASS results are not transferred to that change.

| Check | Actual result |
| --- | --- |
| Retained VIII race suite | `RACE_EXIT 1`; obsolete CLI description assertions; no DATA RACE report; distributed children passed |
| `go mod verify`, `go build ./...`, `go vet ./...` | PASS |
| `go test ./... -count=1 -timeout 30m` | PASS |
| First IX full race suite | FAIL: explorer cache wall-clock assertions, 240.7 ms set / 202.1 ms get; retained without changing thresholds |
| Isolated `go test ./... -race -count=1 -timeout 40m` | Exit 0 in the clean corrected-source driver; distributed package 80.376 s |
| Frozen vectors, independent Python protocol reference | PASS; frozen constants unchanged |
| Native adversarial and distributed tests | PASS; separate race-instrumented subprocess pass on the corrected source (exact duration in the retained log) |
| Persistence / recovery / resource tests | PASS, including new file and LevelDB inventory tests and native operational pressure recovery |
| Bounded fuzzing | PASS, 20 seconds each: Merkle, malformed wire, difficulty |
| Source and native binary govulncheck | Exit 0, no vulnerabilities found |
| Extracted container binary govulncheck | Exit 0, no vulnerabilities found |

Original driver `/tmp/adreno-ix-verify-20261125/` exits 1: the first race attempt failed and its end fingerprint correctly detected changes to verification scripts during that run. The earlier isolated race result is `/tmp/adreno-ix-race-isolated.log`. After the dependency fix, `/tmp/adreno-ix-verify-dependent-20261125/` reran every required stage and finished `SCRIPT_EXIT 0`, with an unchanged start/end fingerprint. `ix/verification.json` binds those current results. No earlier failed driver was relabeled PASS.

## Native defects and experiments

M22 is corrected. `CalculateFee` rejects duplicate inputs before returning a monetary result. Its native consumers are block economy validation, miner coinbase fee calculation and fee-rate validation. Wallet/control admission still uses authoritative contextual validation. Regressions cover duplicates, missing inputs, multiple valid inputs, input/output overflow, excessive outputs, no outputs, valid fees and signed contextual agreement. This helper calculates amounts; it does not replace signature validation.

A miner finishing a valid side block previously removed that block's transactions from the pool regardless of canonical membership. It now reconciles against canonical state. `TestMinedSideBlockRetainsEligiblePendingTransaction` proves that the eligible pending spend remains. Canonical commits and their observers are serialized so recovery cannot run against a later tip's state. Historical logs cannot prove which removal path caused the old unexplained absences.

Propagation now uses a bounded queue; local acceptance replies do not wait for a paused peer stream. Direct relay uses connected peers only and a shared delivery deadline. Explicit advertised P2P addresses keep the proxy experiment from silently reconnecting to a learned direct address. Queue saturation is logged and does not roll back local acceptance. This is a development node, not a guaranteed-delivery service.

M23 is closed by `adreno-ix-native.tz0ficz5/result.json`: real subsidy funding, a signed 1,000-unit faucet payout, peer admission, canonical confirmation, recipient balance, fee accounting, remaining funds and issuance reconciliation. Wrong digest, invalid recipient, excessive amount, empty wallet, rate limit, duplicate ID, concurrent same-ID processes and restart were exercised. Concurrent same-ID requests produced one payout; a busy lock may return an explicit retryable refusal. The faucet remains a local development command. No arbitrary issuance or remote private-key signing was added.

The same evidence executes `prepare` → review signed envelope → `submit` → peer mempool → canonical lookup. A wrong-network submit fails before transmission. Review metadata must match the signed recipient, amount and fee. The node receives the signed transaction only.

M24 is closed for the supported TCP mechanisms: 40/120 ms asymmetric chunk delay, paused delivery, slow catch-up, delayed blocks, delayed transactions, three interrupted connections, competing histories and recovery. Native bytes were counted through the relay. The final two nodes agreed at height 17 with outstanding 17,000,005 and identical state commitments. These are application stream delay and transport interruption experiments. TCP chunk deletion is stream corruption; kernel/IP packet loss was NOT_RUN.

Configured-peer tests used `--peer`, not POST `/v1/connect`: initial bootstrap, returning peer, persistent identity restart, unavailable identities, incorrect peer ID, duplicate entries, bounded dial counts and paused intentional partitions. Copying a key produces a duplicate identity which cannot peer with itself. Operators must preserve each node's own key and must not clone it to another node.

## Six absent two-hour workload transactions

The original stores and all previous artifacts are preserved. Full records are `ix/six-absent.json` and `ix/six-absent-contextual.json`. Every listed transaction was initially submitted and accepted.

| Transaction | Retained evidence / final disposition |
| --- | --- |
| `f1c9e9d99a02a6787992324b156aaf2aed6c1219823a692adfff668fa7666937` | Displaced block at height 25, stored on nodes 0 and 1; final input unspent; signed contextual validation succeeds; historical removal cause unexplained |
| `680f3f05a3ed1ff4611d030305579fabe71ce6929884fbdade1995551c880a97` | Same displaced block and peer storage; final input unspent; signed contextual validation succeeds; historical removal cause unexplained |
| `4b384c46abac42d8b0e2ec41af9867163c68bf88602a3b946ad2114a1de07779` | Same displaced block; input's parent exists only on the losing branch; final contextual validation rejects missing input |
| `da49bd90d5d2a29ccae4bafa059ee5c6e98878d938e339534da3245f5e37f13a` | Same displaced block; input's parent exists only on the losing branch; final contextual validation rejects missing input |
| `441376d24abf87d9e1035082602a9ce5d05489be8b4002066bb53c8907151047` | Same displaced block and peer storage; final input unspent; signed contextual validation succeeds; historical removal cause unexplained |
| `236c53614611ed7aae92efe6744b96840f88542daa70d540f2fbc6649633bb2a` | Accepted submission spends change from losing conflict `199547a8…`; input is absent on the winning history; body, peer mempool receipt and historical inclusion were not retained |

None is in the final canonical chain or mempool. Storage on two peers proves block propagation, not exact initial mempool arrival. No retained unique rejection event proves the original revalidation reason. Three transactions were actually still eligible at final state; their historical absences remain unexplained. This limitation is not hidden by the empty pool.

Independent Python replay of all 330 canonical blocks confirms 3,040 ordinary transactions (3,039 workload plus the winning conflict), fees 1,659,840, subsidy/outstanding 329,000,005, coinbase outputs 330,659,845 and exact UTXO equality. The two-hour elapsed/exit evidence remains 7201 seconds / 0; it was not rerun.

New endurance runs retain signed transaction bodies and per-node `(node, session, sequence)` lifecycle events. Final attribution distinguishes confirmed, pending, displaced events, recovered, reconfirmed, conflict invalidation, contextual revalidation rejection and unexplained absence. Any unexplained final absence fails the harness. Confirmation checks use full canonical block membership, including fully spent transactions, rather than UTXO presence alone.

## Storage, resources and health

File storage is the supported native engine. File and LevelDB tests execute clean initialization, persisted history, restart, offline copy/restore, historical reconstruction, monetary/commitment comparison, wrong-network rejection, missing metadata and corrupt canonical records. Raw inventory counts include corrupt records, preventing an incomplete store from being mistaken for an empty store. LevelDB remains EXPERIMENTAL: it lacks operational storage quotas and capacity monitoring. Default native resource limits now reject that backend explicitly instead of silently ignoring the limits. Existing stores were not deleted.

The disk audit found about 87 GiB free in the workspace filesystem and 55–56 GiB in `/tmp`, with healthy inode reserves. Dedicated test caches are about 3 GiB combined; Docker usage includes unrelated running projects. No cache, chain store, wallet, Docker volume or unrelated file was deleted or pruned. Stale compiler temporary files and this project's rebuildable cache are identified as optional future reclaim candidates; they are not needed to complete this run.

Expensive test scripts now preflight every used filesystem and run under a monitor: 8 GiB available to start, 2 GiB runtime reserve, 100,000 available inodes, configurable upward by the operator. Artificial high-reserve checks demonstrated preflight refusal and termination of a test-owned process group. Node storage pressure was rejected without moving the committed tip; restart with capacity restored resumed mining. New experiment artifacts use unique directories. Completed evidence is not overwritten.

A valid genesis-only node is locally healthy despite the historical genesis timestamp. `/v1/diagnostic.health` separately reports liveness, startup-replayed storage integrity, synchronization (`genesis_only` or `unknown`), peer connectivity, mining, resource limits and local readiness. An isolated node reports `isolated`; a capacity-limited node reports `resource_limited`; connected observations say `connected_local`. Global readiness is always `unknown`. This is not a claim of consensus with every network participant. Regression tests cover startup, isolation, connected unknown sync state, capacity exhaustion and recovery.

## Reproducible deployment and endurance

Two clean reconstructions build with identical inputs/toolchain/flags and produce the same `f92d3f0c…` executable. Their metadata and dependency inventory (249 modules) and CycloneDX SBOM are retained under `artifacts/hardening/verification/adreno-ix-repro.r9gj1fao/`. Builds share the dedicated Go build/module cache; they use distinct source directories. The claim is binary reproducibility under those documented inputs, not reproducibility across toolchains or operating systems.

The final local image is `adrenochain:rc-ix-consolidated`, `sha256:b34559764abac3c4217ee893f095561b2509f913db461ad7a269fecad83a6a26`, and its embedded executable is `a3e25d3e355921e0a9014e96bdf5772b62f0ff91b1ae9daf7a18449b9473007b`. It is local only. Its embedded executable uses the Alpine/musl toolchain and is identified separately from the host binary. Three independently stored containers passed connectivity, mining, ordinary signed transaction propagation/confirmation, clean SIGTERM (exit 0), restart, persistent identity, reconstruction, final state and monetary agreement. They use host networking with loopback listeners and no published ports; their stopped containers and named data volumes are retained. The earlier `rc-vii` image is not current-source evidence. OS package inventory is retained; govulncheck scans Go code, not a full operating-system CVE database.

FOUR_HOUR_ENDURANCE: INCOMPLETE_DEFECT_FOUND (first attempt). Started 2026-11-25 12:57:30 America/Chicago; steady window 14,400 seconds, minimum 2,000 confirmations during that window, 2-second submissions, amount 1,000, fee 546, independent money replay, lifecycle attribution, final drain up to 600 seconds. The first attempt was stopped after recovery exposed a miner fee dependency defect. It is not a four-hour success. Retained directory: `endurance/adreno-tx-endurance.Vl4AKH/`. The miner now replays candidate transactions in a cloned UTXO state when aggregating fees. Its regression mines a recovered parent and child, verifies their combined fees, and proves that issuance rises only by the subsidy. A 180-second live run accepted 75 workloads: 74 confirmed (two reconfirmed), one attributable contextual rejection, zero unexplained absences, and an empty final mempool. The replacement four-hour window will start from zero; partial time is not carried forward. TWENTY_FOUR_HOUR_ENDURANCE: NOT_RUN.

## Exact independent operator commands

Run from a complete reviewed checkout, including untracked required source in this proposed checkpoint. Use a new directory for every experiment. File storage and loopback are the supported starting configuration.

```bash
export GOTOOLCHAIN=go1.26.11 GOTELEMETRY=off
export GOMODCACHE=/tmp/adreno-go/mod GOCACHE=/tmp/adreno-go/build GOTMPDIR=/tmp/adreno-go/tmp
mkdir -p "$GOMODCACHE" "$GOCACHE" "$GOTMPDIR"
python3 scripts/resource-guard.py --check
python3 scripts/source-identity.py > /tmp/adreno-operator-source.json
go mod verify
go build -trimpath -buildvcs=false -o /tmp/adrenochain ./cmd/gochain
go build -trimpath -buildvcs=false -o /tmp/devnet-txwork ./cmd/devnet-txwork
operator_root=$(mktemp -d /tmp/adreno-operator.XXXXXX)
/tmp/devnet-txwork init --dir "$operator_root/wallets" --count 2 > "$operator_root/wallets-public.json"
script_hex=$(jq -r '.[0].script_hex' "$operator_root/wallets-public.json")
mkdir "$operator_root/node0" "$operator_root/node1"
printf 'export operator_root=%q\nexport script_hex=%q\n' "$operator_root" "$script_hex" > "$operator_root/operator.env"
printf 'In each additional terminal, run: source %q\n' "$operator_root/operator.env"
```

In each terminal, source the exact `operator.env` path printed above. In terminal 1, leave the node in the foreground. Stopping it with SIGTERM/Control-C preserves its data and peer identity. The custom profile is for quick development funding; it is a different NetworkDigest from devnet.

```bash
cd "$operator_root/node0"
/tmp/adrenochain --data-dir "$operator_root/node0" --network custom \
  --retarget-interval 1000 --target-block-time 10s --port 18710 \
  --control 127.0.0.1:18701 --no-discovery --mine-interval 200ms \
  --coinbase-script-hex "$script_hex"
```

Read `ADRENO_PEER` from that output. In terminal 2, after sourcing that same `operator.env`, configure automatic bootstrap:

```bash
peer0='COPY_THE_EXACT_ADRENO_PEER_MULTIADDR_FROM_NODE0'
cd "$operator_root/node1"
/tmp/adrenochain --data-dir "$operator_root/node1" --network custom \
  --retarget-interval 1000 --target-block-time 10s --port 18711 \
  --control 127.0.0.1:18702 --no-discovery --peer "$peer0" \
  --coinbase-script-hex "$script_hex"
```

Use a third terminal. All amounts are integer development units. Save and review the returned NetworkDigest before authorizing a payout.

```bash
control=127.0.0.1:18701
curl -fsS "http://$control/v1/diagnostic" | jq '{network,peer_id,peer_count,health}'
digest=$(curl -fsS "http://$control/v1/diagnostic" | jq -r .network)
curl -fsS -X POST "http://$control/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}'
# Inspect until height >= 4, then stop mining.
curl -fsS "http://$control/v1/diagnostic" | jq '{height,network}'
curl -fsS -X POST "http://$control/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}'
/tmp/devnet-txwork balance --dir "$operator_root/wallets" --index 0 --control "$control"
# Eligible confirmed outputs for the local funding script; mempool conflicts still require node validation.
curl -fsS "http://$control/v1/diagnostic" | jq --arg script "$script_hex" '.utxos[] | select(.script == $script)'
recipient=$(jq -r '.[1].address' "$operator_root/wallets-public.json")
# Review these intended values before invoking local construction/signing.
jq -n --arg recipient "$recipient" --arg network "$digest" '{recipient:$recipient,amount:1000,fee:546,network:$network}'
/tmp/devnet-txwork prepare --dir "$operator_root/wallets" --from 0 --to "$recipient" \
  --control "$control" --allow-network "$digest" --amount 1000 --fee 546 \
  --out "$operator_root/reviewed-signed.json"
jq '{network,recipient,amount,fee,transaction}' "$operator_root/reviewed-signed.json"
/tmp/devnet-txwork submit --control "$control" --allow-network "$digest" \
  --file "$operator_root/reviewed-signed.json" > "$operator_root/submission.json"
txid=$(jq -r .tx "$operator_root/submission.json")
curl -fsS "http://$control/v1/transaction?hash=$txid"
curl -fsS "http://127.0.0.1:18702/v1/transaction?hash=$txid"
curl -fsS -X POST "http://$control/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}'
# Inspect the transaction until canonical:true, then stop mining again.
curl -fsS "http://$control/v1/transaction?hash=$txid"
curl -fsS -X POST "http://$control/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}'
/tmp/devnet-txwork balance --dir "$operator_root/wallets" --index 1 --control "$control"
/tmp/devnet-txwork faucet --dir "$operator_root/wallets" --from 0 --to "$recipient" \
  --control "$control" --allow-network "$digest" --amount 1000 --fee 546 \
  --request-id operator-first-payout
```

The default passphrase is exclusively for these disposable wallets. NetworkDigest pinning is independent of address encoding. A canonical lookup is local chain membership, not irreversible finality. To reproduce automated qualification, run `python3 scripts/resource-guard.py python3 scripts/qualify-native.py` with `ADRENO_NODE`, `ADRENO_TXWORK` and `ADRENO_PROXY` pointing to locally built executables. Use `bash scripts/verify-release.sh NEW_UNIQUE_OUTPUT_DIRECTORY` for complete verification; it refuses an existing output directory. Use `python3 scripts/resource-guard.py python3 scripts/reproduce-build.py` for the two builds.


Reproduce the local native operational and container checks from the reviewed checkout:

```bash
go build -trimpath -buildvcs=false -o /tmp/adreno-ix-node ./cmd/gochain
go build -trimpath -buildvcs=false -o /tmp/adreno-ix-txwork ./cmd/devnet-txwork
go build -trimpath -buildvcs=false -o /tmp/adreno-ix-proxy ./tools/faultproxy
python3 scripts/resource-guard.py python3 scripts/qualify-native.py
docker build --tag adrenochain:rc-ix-operator .
ADRENO_IMAGE=adrenochain:rc-ix-operator python3 scripts/resource-guard.py python3 scripts/qualify-container.py
```

These qualification scripts create unique directories and stop their own processes/containers. They preserve chain directories and named volumes. No Docker prune, host firewall change, external hosting, or image publication is part of these commands.


The second four-hour attempt exited 1 after about four minutes, without a retained shell-command trace; it is also INCOMPLETE. A demonstrated directory-sampling race was corrected: concurrent atomic renames made legacy `du` fail in 144 of 300 controlled samples, while the new sampler completed all 300. The harness now retains explicit shell-error locations, waits for clean process exit before restarting a store, asserts persistent peer IDs, verifies both partitions have zero peers, and captures failed-run diagnostics and accepted-transaction dispositions. These harness/container-recipe changes do not alter any Go, module, configuration or frozen-data input from the clean full-verification driver (`e31a73c6…`); `ix/consolidated-input-delta.json` records the exact association. The new harness is qualified independently rather than inheriting its earlier result.


The hardened four-minute harness qualification passed: both partitions were verified at zero peers, both processes exited cleanly before identity-preserving restarts, 84 workloads were accepted, 81 confirmed (two reconfirmed), three had attributable contextual rejection, and no unexplained absence remained. Its independent replay accounted for all 82 ordinary canonical transactions including the winning conflict. The mempool drained to zero. The deliberate unreachable-target test exited 1 with `completed:false`, retained its known transaction disposition and stopped its nodes. The replacement four-hour run uses this qualified harness and the same verified native binary, in a third unique directory; neither incomplete attempt contributes time to it.


Endurance connectivity is manual `POST /v1/connect` with empty bootstrap lists. Configured-peer retry claims come from the separate native qualification and three-container runs using actual `--peer` arguments. They are not inferred from the endurance connections. The old two-hour first partition retains an explicit zero-peer query; the second has disconnect/event and node-0 peer observations, without the hardened harness's new node-2 assertion. `ix/prior-run-reconciliation.json` records that evidence boundary.
