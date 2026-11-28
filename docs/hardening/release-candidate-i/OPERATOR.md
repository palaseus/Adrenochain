# Adrenochain RC I operator guide

Status **BLOCKED** for independently administered execution. Arrange three distinct administrators and machines or independent VMs on an approved private network. Each operator controls a separate private data directory, P2P identity, local logs and evidence. Use disposable development keys and funds. Approve the private network, addresses and experiment bounds before opening listeners. Keep APIs, diagnostics and wallet materials local. Bind P2P only to the agreed private address and allow TCP 30303 only between approved peers. No firewall or external deployment was changed in this assignment.

Adrenochain is an experimental Go proof-of-work ledger. The procedure uses the Native V2 profile and disposable development funds. Each node validates its own chain. The scope is a Linux amd64 private network with separate operators. Required tools are Git, Go 1.26.11, Bash, curl, jq, Python 3 and GNU coreutils. The Go build needs the pinned modules in `go.mod` and `go.sum`, available through an approved module cache or proxy. CGO is disabled for the sealed build.

Use an isolated network segment with no public routes and no automatic gateway port mapping. The frozen libp2p host may request NAT port mapping; `--no-discovery` disables discovery, while the topology must separately prohibit public reachability. Leave firewall and router changes to the authorized infrastructure operators.

## Rebuild and launch

Reconstruct the candidate from commit `2e14280f7dac4f59e771111db6028eb3ee1d449f` with the patch and added-source archive in the checksummed RC I evidence bundle supplied by the reviewer. Start in a clean checkout of that parent and set `e` to the absolute directory holding the verified evidence files. Check the sources and dependencies before building:

```bash
git apply "$e/implementation.patch"
tar -xzf "$e/added-source.tar.gz"
sha256sum -c "$e/source-files.sha256"
export GOTOOLCHAIN=go1.26.11 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOFLAGS=
go mod verify
CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false -o ./gochain ./cmd/gochain
printf '%s  %s\n' ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64 ./gochain | sha256sum -c
```

Set `BIN` to the absolute executable path and `RUN` to a new owner-private directory on a Unix filesystem. Every operator creates that directory once with `umask 077; mkdir -m 700 "$RUN"`. The chain store under it starts empty.

The designated miner creates a disposable classical key **before** operators choose the common genesis program. Preserve only the public program in the peer setup bundle.

```bash
umask 077
"$BIN" v2dev keygen --kind classical --out "$RUN/miner.key" >"$RUN/miner-public.json"
jq -er .program_hex "$RUN/miner-public.json"
```

Agree on the same Native V2 20-byte coinbase program and exact configured genesis before peering. One authorized disposable miner holds the signing key. Other operators use only its public program for the genesis match. Use no retarget overrides. Start with an empty owner-private directory, a reviewed absolute executable path and the following configuration. Fill the named environment values privately.

```bash
umask 077
printf 'api:\n  enabled: false\nmonitoring:\n  enabled: false\n' > "$RUN/local.yaml"
"$BIN" --config "$RUN/local.yaml" --network native-v2 \
  --coinbase-script-hex "$PROGRAM" --data-dir "$RUN/store" \
  --listen-ip "$PRIVATE_IP" --port 30303 --no-discovery \
  --control 127.0.0.1:18080 --mining=false \
  --data-budget-bytes 1073741824 --min-free-bytes 2147483648 \
  > "$RUN/node.log" 2>&1
```

Use a supervised foreground process and SIGINT for normal shutdown. Operators add authenticated multiaddresses with `--peer` or local `POST /v1/connect` using `{"addr":"/ip4/PRIVATE_IP/tcp/30303/p2p/PEER_ID"}`. Verify the address and peer ID out of band. Share only sanitized operator records. Use the reviewer's agreed SHA-256, Native V2 network digest `cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c`, genesis hash and different peer IDs as preconditions.

```bash
python3 scripts/operator-evidence.py collect --control 127.0.0.1:18080 \
  --node-id "$OPERATOR_ID" --binary "$BIN" --output "$RUN/diagnostic.json"
curl -fsS http://127.0.0.1:18080/v1/diagnostic | jq '{utxo_count,publication_reopen_required}'
python3 scripts/operator-evidence.py compare A.json B.json C.json
```

Require the explicit shared-tip result, one binary identity and equal UTXO counts. Diagnostics are local unauthenticated controls. Never publish them directly. Export only public canonical block views via the existing `v2hist.py` input format and compare independent state. Use the pinned independent ML-DSA verifier for the exported inputs. The 1,000-block local qualification observed approximately 92 MiB peak RSS for the largest individual node and approximately 18 MB of logical receiver files. These are sizing observations for that history. Provision substantial memory and storage headroom, monitor free bytes and inodes and cap or rotate supervisor logs outside the chain database.

Record the trusted genesis hash and 20-byte public program out of band before connecting. Each operator runs these checks on the isolated store before peering.

```bash
curl -fsS 'http://127.0.0.1:18080/v1/block?height=0' > "$RUN/genesis.json"
jq -e --arg expected "$EXPECTED_GENESIS_HASH" '.height == 0 and .hash == $expected' "$RUN/genesis.json"
curl -fsS http://127.0.0.1:18080/v1/diagnostic |
  jq -e --arg network "$EXPECTED_NETWORK" '.network == $network and .consensus_profile == "native-v2" and .publication_reopen_required == false'
```

Repeat health checks during operation. At fixed intervals record process RSS, FD count, goroutines from diagnostics, free space, log size, height and work. Use a Linux supervisor with a documented local memory, restart and log-storage budget. In the five-process loopback run, the most memory-intensive process peaked at 44,256 KiB, while the receiver peaked at 103 sampled goroutines and 25 sampled FDs. Use these figures as test observations with headroom. Record provisioning limits and deviations separately for each operator.

## Acceptance matrix

| Scenario | Required observation |
| --- | --- |
| Initialization | All three start independently with equal expected genesis and network digest and distinct peer IDs. Reject mixed profiles or different genesis fixtures. |
| Relay and confirmation | Exercise classical, ML-DSA, hybrid and document commitments. Verify accepted envelopes across all three before mining. After confirmation require exact final tip, work, digest, UTXO count and outstanding value and independent replay. |
| Pending recovery | Send child first to restarted C and observe missing dependency through its ledger lifecycle. A retains both. Use local retransmit command below, wait for C's receipt of parent, then child. Mine and verify all nodes. |
| Peer and node loss | Stop C, retain A and B independently. Restart C from a validated partial history and reconnect to compatible B. Require saved-anchor reuse, positive native page progress and exact final reconciliation. Separately record deliberate process-kill exits and approved delays. |
| Limits | With bounded local test traffic confirm duplicate suppression, frame/request rejection, memory/goroutine/FD high-water and recovery after load stops. Record actual failures and deadline predicates. |
| Variability | Freeze success deadlines before peering. Capture monotonic time for initialization, first receipt, confirmation, loss and reconnection, plus peer RTT and each operator's OS, storage and resource configuration. Identify variability across hosts and retain every failed or timed-out stage. |
| Closeout | Collect public state, checksums, independent replay, budgets and process exits. No mixed revisions or unexplained accepted outcomes. Record operator provenance separately. |

On A's local control, use the pending envelope hash and C's actual connected peer ID:

```bash
jq -nc --arg peer "$PEER_ID" --arg envelope "$ENVELOPE" '{peer:$peer,envelope:$envelope}' |
  curl -fsS -H 'Content-Type: application/json' --data-binary @-     http://127.0.0.1:18080/v1/transaction/retransmit
```

The sender reports stream write completion. C must separately verify its mempool receipt before A sends the next dependency. Pending transactions are volatile. Keep explicitly retained signed envelopes for recovery. Wait or use another authorized peer on HTTP 429. Absence or confirmation may produce HTTP 404. The operator controls retries. Avoid public retransmission automation.

Stop mining, request SIGINT through the supervisor, and wait for the owned node to exit. After graceful shutdown, back up each store to a protected owner directory, record its checksum and test reopening a disposable copy with the exact original profile and software. Keep peer and wallet keys private and distinct. Never clone a peer identity to a second running node. Confirm restoration reproduces the expected canonical tip, ledger digest and genesis. An uncertain publication health error requires shutdown, evidence preservation and documented reopen. This procedure makes no power-loss or public-network readiness claim.

## Incident handling

Record binary and source identities, the independently agreed network and genesis, the last known safe tip, work and UTXO digest, offending subsystem, and the first time publication health changed. Keep detailed logs local. Pause mining or transaction submission if publication health requires reopening. Gracefully stop the affected process when possible. Preserve its store and logs, reopen a disposable copy using the same candidate and compare with an independently established canonical history. A partially synchronized receiver may reconnect to another authorized peer after checking the cursor hash and local history. If startup rejects the store, preserve it for diagnosis and resynchronize a separate empty store after verifying the profile. Keep the original store until the replacement has been independently reconciled.

Use explicit operator retransmission for any pending parent-child pair lost at restart. Restored canonical history, resumed page transfer and pending-envelope recovery are separate acceptance rows. Record evidence for each and retain failed attempts beside any successors.

## Operator checklist

1. Confirm authorization for the three private hosts and their private TCP 30303 rule. Verify the approved source and executable independently on each host.
2. Provision fresh owner-private stores and distinct identities. Disable discovery and optional public listeners. Check genesis, profile and network before peering and record each check.
3. Record binary and operator identity, health baselines, data budget and the planned probe windows. Complete the acceptance matrix with a separately administered operator observing each of the three nodes.
4. Recheck exact tip, work, outstanding value, UTXO count and digest after restart and substitution. Export public canonical data, verify it independently and record outcomes and process exits. Keep signed recovery envelopes and private key material local.
5. Classify private operation only after reviewing the three independent operator records. Preserve any failed run and apply the incident procedure above before making changes.

## Transactions and controlled mining

Verify tip/genesis and keep one designated miner initially. To enable mining, then pause it after observing a spendable development coinbase:

```bash
CTRL=http://127.0.0.1:18080
curl -fsS -H 'Content-Type: application/json' -d '{"enabled":true}' "$CTRL/v1/mining" | jq -e .mining
curl -fsS "$CTRL/v1/diagnostic" | jq '[.utxos[] | select(.coinbase and .value==1000000)]'
curl -fsS -H 'Content-Type: application/json' -d '{"enabled":false}' "$CTRL/v1/mining" | jq -e '.mining==false'
```

Set `PREV`, `INDEX` and `VALUE` from an unspent output owned by the signing key. For V2, diagnostic `tx_hash` is the prior **IntentID**, `index` is its output index in that transaction, and `value` is the integer amount. Set `RECIPIENT` to a verified public classical program. Repeat the mining switch to confirm the payment after observing it in the other nodes' mempools.

```bash
"$BIN" v2dev spend --network "$EXPECTED_NETWORK" --key "$RUN/miner.key" \
  --prev "$PREV" --index "$INDEX" --prev-value "$VALUE" --fee 1000 \
  --out "legacy:$RECIPIENT:$((VALUE-1000))" --tx-out "$RUN/spend.json" >"$RUN/spend-public.json"
curl -fsS -H 'Content-Type: application/json' --data-binary @"$RUN/spend.json" "$CTRL/v1/transaction" | jq -e .accepted
envelope="$(jq -er .envelope "$RUN/spend-public.json")"
curl -fsS "$CTRL/v1/transaction?hash=$envelope" | jq -e .canonical
```

For ML-DSA and hybrid acceptance, each recipient uses the matching `v2dev keygen --kind mldsa` or `--kind hybrid`. Fund a small confirmed output with `--out "mldsa:$LOCK_BODY:$AMOUNT"` or `hybrid` using the recipient's public `lock_body_hex`. The recipient then spends that confirmed output with its matching key and the same `v2dev spend` procedure. Verify both hybrid components through the independent replay and verifier listed below. Document commitments use `v2dev anchor --document` with the same previous-output flags, plus optional classical change via `--change-body` and `--change-value`. After confirmation use `v2dev prove --control "$CTRL" --envelope "$envelope" --document "$FILE" --require-member`. Retain the document and any salt privately.

## Evidence and independent checking

On each operator host collect an operator JSON record through `scripts/operator-evidence.py collect` as shown above, and save diagnostics, lifecycle logs and wall-clock plus monotonic timings. Capture connection and probe latencies without claiming a service guarantee. Export canonical block views into a fresh `chain` directory using loopback `GET /v1/block?height=N` for every height 0 through the agreed final tip. Use filenames such as `block-00000000.json` and put the final diagnostic JSON at `chain/diagnostic.json`. Cross-check exported tip and finalized diagnostic of each quiesced node. For a classical-only rehearsal, the reviewer runs `python3 tools/protocolref/v2hist.py "$EXPORT/chain" "41444e56320001$PROGRAM"`. The three-operator matrix requires a history with actual PQ spends. For that mixed history the reviewer runs:

```bash
python3 tools/protocolref/v2hist.py "$EXPORT/chain" "41444e56320001$PROGRAM" "$EXPORT/pq-inputs.json"
printf '%s  %s\n' 74b9208f67d7fa0a7ed5b176750c08152d3edcb350adf5d901989fa460accd29 "$VERIFY65" | sha256sum -c
python3 tools/protocolref/verify_exported_mldsa.py "$VERIFY65" "$EXPORT/pq-inputs.json" "$EXPORT/pq"
```

The independent verifier is a separate evidence input supplied with its provenance and checksum. If unavailable, classify independent ML-DSA verification as BLOCKED. Compare reported work, monetary state and reconstructed digest with all final diagnostics. Save each exit status and checksums. For deliberate abrupt recovery use only an owned node's supervisor PID in the isolated experiment. Record its signal exit, reopen its original test store and show a surviving peer continuing service. Require successful canonical verification after restart and use explicit signed parent-first retransmission for pending payments.

## Loopback command validation

The release-preparation run verified these command families using two owned native processes on a single host. To repeat with a disposable empty destination using the sealed executable, run:

```bash
timeout --kill-after=10 110 bash docs/hardening/release-candidate-i/check-local-operator.sh "$BIN" "$NEW_RUN"
```

Check the recorded owned exits, `final.json`, and the exported `chain` using the classical replay procedure above. The loopback test is separate from the three independent operator acceptance matrix.
