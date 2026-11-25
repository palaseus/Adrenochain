# Endurance validation

Status: two different 600-second measurements on go1.26.11. The mining-only devnet run is preserved below and does not by itself satisfy Gate G. The transactional custom-profile run is the Gate G measurement. Neither is a one-hour result. Neither is a production run.

`ONE_HOUR_ENDURANCE: NOT_RUN`

`scripts/devnet-endurance.sh` starts three local `cmd/gochain` processes on `devnet` with `--no-discovery`, control bound to `127.0.0.1:0`, and each data directory as the working directory. Node 0 mines until height is at least 3, then mining stops so the three tips can match. A positive `ADRENO_ENDURANCE_SECONDS` turns node 0 mining back on for that many seconds. Mining stops for the last 20 seconds. The script then requires the three tips and state digests to match, and it fails a window of at least 60 seconds if height did not advance. Samples are every 10 seconds.

The harness does not take a workload seed. The node count is fixed at 3. It does not submit a signed user transaction. It does not inject a heavier fork. It does not sample CPU, resident memory, goroutines, or file descriptors. Those items are NOT_RUN, not a claim that they were fine.

## Earlier runs, not the qualification interval

Continuation IV matched three nodes in 4 seconds (`/tmp/adreno-iv/endurance.log`). That was initial synchronization only.

On this tree, before mining resumed for the steady window:

- Idle 120 seconds, `artifacts/hardening/verification/endurance/endurance-120s-idle.log`. `STEADY_ELAPSED 120s`. Height stayed 4 because mining was off. Partition, heal, and node 1 restart completed. Tips matched. Network digest `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. This does not show continued block production.
- Mining 120 seconds, `endurance-120s-mining.log` and `metrics-120s-mining.csv`. Match height 4, final height 502, work 1006. Node 2 lagged by 101 blocks during the partition and returned to the same height after the heal. `SCRIPT:0`.

## 600-second run

Log: `artifacts/hardening/verification/endurance/endurance-600s.log`. Series: `metrics-600s.csv`. The same bytes are `endurance.log` and `metrics.csv`. `SCRIPT:0`.

- Start `2026-11-24T21:57:29-06:00`. Steady start `2026-11-24T21:57:33-06:00`. Steady end `2026-11-24T22:07:33-06:00`. `STEADY_ELAPSED 600s`. Wall `ELAPSED 605s`, which includes setup and excludes nothing that the script printed as steady time.
- Configured duration 600 seconds. Three processes. No workload seed.
- Directory `/tmp/adreno-endurance.mPdVYd`. Controls and peer addresses were `127.0.0.1`. `--network devnet`. `--no-discovery`.
- All three printed NetworkDigest `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`.
- Match tip `5417ada96651caeca5bbc2c33ed730dcde7ac90c3769f0a7e7e88421b1ee20b0`, height 4, work 10, digest `22cd7c852a19ccd388a7714fdff55414ddc416bd672e8b97923b523187fee213`.
- `MINING_ON` at the start of the steady window. `PARTITION` node 2 at 30s. `HEAL` at 50s. `RESTART` node 1 at 90s. `MINING_OFF` at 580s.
- Final tip `1683beef4ddb6b74519aa3d1f7baa203673512479fc29aeae3fd7ab7de5596fa`, height 2892, work 5786, digest `ae57b90f4e687d7cd99178dbccfb9718f8bab19fe32aa4db9710ebc59a81a5fe`. All three heights were 2892. `coinbase_paid` was 2892000005, which is `1000000 * height + 5` and matches `DevNetInitialSubsidy` after a genesis allocation of 5.
- Block production: height 4 to 2892 during the steady window. Mempool length stayed 0. No user transaction was submitted.
- Maximum recorded height spread was 67 (257, 257, 190) at the heal sample. The next samples after that were level until the restart sample, which showed a spread of 5. Later samples differed by at most 1. The final sample matched.
- Isolated custom profile, not connected to the devnet: NetworkDigest `1cc11a859d5237d72aa1fab8aa2e8eb2ca74ef7280dd815bb0e79564843098b9`. No retarget boundary was mined. `RETARGET_BOUNDARY` is NOT_RUN.
- `COMPETING_HISTORY` NOT_RUN. `USER_TX` NOT_RUN.
- Restart count 1. Connectivity interruption count 1. Reorganization count was not recorded by the harness.
- Cleanup is the script's EXIT trap, which signals the process groups. The script exited 0.

The run digest is not the frozen diagnostic vector. The unit test is that proof. Different blocks produce different digests.

One-hour and multi-hour commands are in `PRIVATE_TESTNET_RUNBOOK.md`. They are NOT_RUN. This mining-only run does not show the absence of a leak. CPU, RSS, goroutine, and file-descriptor series were not collected on it.

## Transactional 600-second run

Script: `scripts/devnet-tx-endurance.sh`. Log: `artifacts/hardening/verification/endurance/tx-endurance.log`. Series: `tx-metrics.csv` (61 rows, 10-second spacing, monotonic elapsed 600). Summary: `tx-summary.json`. Retarget check: `tx-retarget.json`. Inner exit `TX600_EXIT:0`. A 90-second smoke of the same script is `tx-smoke-90s.log` and is not this measurement.

The target was printed before work started: `TX_TARGET confirmed>=20 amount=1000 fee=546 every=2s seed=20261124 steady=600s`.

- Steady start `2026-11-24T23:38:32-06:00`, steady end `2026-11-24T23:48:32-06:00`, `STEADY_ELAPSED 600s`. Directory `/tmp/adreno-tx-endurance.hblniq`.
- Three processes, `--no-discovery`, `--network custom`, `--difficulty-factor 4`, `--retarget-interval 2`, `--target-block-time 10s`, `--mine-interval 200ms`, loopback control. Default devnet was not changed. A separate devnet process printed `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`.
- All three printed NetworkDigest `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e`.
- Executable SHA-256 `2c3b72e25f544a59e3f7e6a9e09704fe64f64a98e333ab9b5acac927410ea6f8`, the same file the VI binary scan read.
- `PARTITION` node 2 at 2s, heights 15 and 15, `peers2=0`. `COMPETING` tips `00000c7750ebd602a18b139e95e0be32aefa5ae2c98bf05ad5fb6e8bdfe1f2ab` and `0000199956a90ed50205c4d847b4f9e5a548afb562c4cddb4c7677e4798b1746`, both work `873816`, heights 20 and 20, difficulty 19. Three metric rows also show `tip0 != tip2`. `HEAL` at 30s. `RESTART` node 1 at 200s onto the same data directory and the same custom flags.
- Final heights 40, 40, 40. Same tip `00000057bd9e90e79dfa60945cbabdf88b06468ee072037a63b7cb0adbcd4141`. Same digest `f02d32a97f281055b7c71fe394ca89301981f96d615a7ff8267135668bb1de86`. Final work `441800024`, which is above the heavier competing snapshot (`873816`).
- Retarget: the steady window sampled difficulty moving from 3 to 21 at height 22. `devnet-txwork retarget` walked the canonical chain and recomputed `ExpectedDifficulty`. First change: height 4, parent difficulty 1, accepted 3, calculated 3, actual 1 second, expected 10 seconds. Sixteen canonical difficulty changes matched the calculation. `RETARGET_CHANGES 16`.
- Transactions, from the summary and the final diagnostic: constructed 162, submitted 162, accepted 162, rejected 0, confirmed 136, pending 26. Mempool length at the end was 26. Confirmed means an accepted txid still appeared as a diagnostic UTXO `tx_hash`. The 26 pending txs were accepted and still unconfirmed when mining stopped for the quiet tail. They are not counted as confirmed.
- Monetary identity on the final node 0 diagnostic: UTXO sum `40000005` equals outstanding `40000005` equals authorized full subsidy `5 + 1000000 * 40`. Coinbase outputs sum to `40074261`. The difference, `74256`, is `136 * 546`. Fees sit inside coinbase outputs and are not new issuance. Outstanding stays the subsidy.
- Samples, 61 rows: RSS 33424–40860 kB, file descriptors 11–24, node 0 goroutines 70–93, three data directories together 96–716 kB. Node 0 cumulative CPU ticks (`utime+stime`) ended at 81746. That is cumulative processor time, not an instantaneous percent. Virtual size was sampled for node 0 only.
- The EXIT trap stopped the process groups. A later `pgrep` found no endurance processes.

Displaced-by-reorg and recovered-after-restart transaction counts were not measured. The harness does not invent them. Keys stayed under the temp wallet directory and are not in the artifacts.

`ONE_HOUR_ENDURANCE: NOT_RUN`.
