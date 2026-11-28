# Extended endurance qualification plan

**Four-hour and 24-hour endurance are NOT RUN for RC I and deferred.** The historical four-hour custom/V1 run passed at 14,402 steady seconds against executable `4c2170c3…`. The historical 24-hour run on that same earlier native executable failed transaction accounting with 560 unexplained accepted outcomes. Follow the [historical four-hour record](../FOUR_HOUR_FINAL.md) and retain the original 24-hour evidence archive. Neither result qualifies this binary.

## Stage 1 after explicit authorization

Replay the historical V1 custom workload on three isolated loopback processes using the existing resource-guarded `scripts/devnet-tx-endurance.sh`. Freeze hashes of the driver, guard, native node and development workload binary, plus effective configuration, Go closure, network/genesis, topology and actual seed. Use the native binary from [RC I](RELEASE_MANIFEST.json) and the prepared workload binary in the release evidence directory. Preflight in a separate short rehearsal on fresh stores before authorizing a new four-hour window. Historical evidence is neither a datastore seed nor an output location.

| Setting | Required profile |
| --- | --- |
| Window | At least 14,400 monotonic steady seconds after readiness and peer convergence, followed by an independent drain of at most 600 seconds. |
| Consensus fixture | Existing custom profile, retarget interval 2, factor 4, target 10 seconds, historical development issuance and standard harness restart/reorganization stages. |
| Workload | Seed 20261124; two-second scheduled signed spends, amount 1000, fee 546; at least 2,000 steady confirmations. Record skipped attempts and causes. |
| Resource protection | Dedicated host or host allocation, at least 8 GiB free on every used filesystem before start and at least 2 GiB reserve. Use the existing guard plus a supervisor budget of 2 GiB RSS per node and 512 MiB for the driver. Record actual effective caps and 30-second process or host samples. Cap retained run logs at 512 MiB; exceeding a cap ends the run and preserves the evidence. |
| Checkpoints | Before load; every 15 minutes; before/after scheduled interruption and recovery; end of steady interval; end of drain. Capture each tip, work, digest, output count, value, publication health, cursor, mempool and peer state. Record divergence during intentional partitions and require convergence by its declared deadline. |
| Stop and classify | Unexpected exit, invalid canonical state, repeated storage failure, workload accounting failure, caps exceeded, or missed mandatory phase is FAIL. Owner cancellation, host loss or incomplete evidence is INCOMPLETE. Stop owned processes gracefully where possible and record any signal exit. Preserve originals and forbid timing carryover between attempts. |
| Final acceptance | Zero unexplained accepted outcomes, distinguish evicted/invalidated from delivered, minimum confirmation target satisfied, expected fault recoveries observed, final same network/tip/work/supply/UTXO digest across nodes, exact independent replay, complete cleanup and checksummed artifacts. |

Prepared invocation after approval and preflight, with absolute paths and fresh evidence destination:

```bash
export ADRENO_NODE_BIN="$e/gochain" ADRENO_TXWORK_BIN="$e/devnet-txwork"
export ADRENO_EXPECT_NODE_SHA256="$(cut -d' ' -f1 "$e/binary.sha256")"
export ADRENO_EXPECT_TXWORK_SHA256="$(cut -d' ' -f1 "$e/workload.sha256")"
export ADRENO_ENDURANCE_SECONDS=14400 ADRENO_DRAIN_SECONDS=600 ADRENO_TX_MIN_CONFIRMED=2000
export ADRENO_TX_EVERY=2s ADRENO_TX_AMOUNT=1000 ADRENO_TX_FEE=546 ADRENO_TX_SEED=20261124
export ADRENO_PREFLIGHT_BYTES=8589934592 ADRENO_RUNTIME_RESERVE_BYTES=2147483648
# Invoke only under the approved supervisor with the per-node/process limits above.
bash scripts/devnet-tx-endurance.sh
```

Capture the harness-reported fresh run directory and hash all sanitized final outputs. The existing guard checks free-space reserves. The supervisor resource caps and periodic sampling are required separately in the approved runner.

## Stage 2 and V2 scope

Authorize a new 86,400-second V1 repetition only after Stage 1 passes, using the same workload settings with the original 24-hour seed 20261125, a 600-second drain, the same checkpoints and pass predicates, and at least 12,000 steady confirmations. Record the additional runtime authorization and host budget. Keep the original failure intact. A Native V2 endurance campaign needs a separately pinned V2 workload driver and independent replay with actual authorization mix and document carriers. The V1 development workload executable does not implement that V2 workload. The independently administered private exercise follows the [operator matrix](OPERATOR.md). Its preparation and execution are separate from these endurance campaigns.
