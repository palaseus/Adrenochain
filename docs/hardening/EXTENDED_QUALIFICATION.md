# Extended private qualification

24-hour local qualification: **NOT_RUN**. Seven-day independent network: **NOT_RUN**. Preparation does not satisfy either gate. R4 retains its original 24-hour requirement; the successful four-hour result is a separate intermediate qualification.

## Prepared 24-hour profile

Use the portable v2 launcher and [Continuation XI checks and commands](CONTINUATION_XI_OPERATIONS.md). The v1 copy in the sealed package is historical.

A genuine uninterrupted 86,400-second steady window; immutable four-hour-qualified native/workload binaries; verified source association; frozen harness snapshot; unique run and artifact directories; custom NetworkDigest `f63e8a72…`; seed 20261125; 2-second submission attempts; amount 1000, fee 546; minimum **12,000 steady canonical workload confirmations**; no unexplained accepted-transaction absence; final mempools empty; complete per-node final identity/work/state/monetary agreement; independent Python monetary replay and transaction-specific lifecycle proof; two controlled partitions, competing branches and conflicting spends, two identity-preserving restarts; final drain up to 600s; resource sampling and recorded cleanup.

12,000 is a qualification floor, not a throughput objective: the four-hour run's 5,991 steady confirmations would yield 35,946 if linear for six windows; the declared floor is about one third of that extrapolation to allow larger-state cost and operational variance. Neither extrapolation nor success is promised. Do not lower the target after a run starts. A failure remains a failure; a new criterion means a separately identified new experiment.

Prepare without launching:

```bash
python3 scripts/resource-guard.py --check
python3 scripts/extended-qualification.py prepare --bin-dir /ABSOLUTE/RELEASE/bin --output /ABSOLUTE/NEW/qualification-24h
```

The generated profile records exact hashes and copies harness runtime scripts into a private frozen tree, with a static provenance manifest reporter and separate hashes of that snapshot. The native/workload bytes are pinned. Python/runtime/OS availability still need operator maintenance. This machine must remain awake; require adequate uninterrupted power, free disk/inodes, no concurrent heavy benchmarks and an explicitly approved execution window.

**Only after owner execution authorization:**

```bash
python3 scripts/extended-qualification.py start /ABSOLUTE/NEW/qualification-24h/profile.json --authorized-window --detach
```

This starts an explicitly named user systemd unit, independent of the coding-agent session. No detached service was started by this continuation. Foreground mode omits `--detach`. Reusing a started profile is refused. If systemd is unavailable, run foreground in an operator-owned persistent terminal; do not assume a tool/interactive session will survive.

Monitor `systemctl --user status UNIT`, `journalctl --user -u UNIT`, and `tail -n 20 /ABSOLUTE/NEW/qualification-24h/supervisor.log`. The log's START line names `/tmp/adreno-tx-endurance.UNIQUE`; inspect its metrics/configuration read-only. `started.json` names the supervisor PID; inspect command ancestry before sending a signal. Cancel with `systemctl --user stop UNIT` or SIGTERM to the foreground supervisor. Cancellation propagates to the resource guard/harness and records incomplete status, diagnostic attempts and owned-process cleanup. SIGKILL/power loss cannot guarantee final evidence generation; already flushed records and private stores remain for recovery.

Final result is `supervisor-result.json` plus the run's `exit-status.json`, `cleanup.json`, complete log, final-node0/1/2 diagnostics, monetary replay, retarget and lifecycle records. Prepared artifacts under the frozen harness's `artifacts/hardening/verification/endurance/` are intentionally separate from the repository's completed historical evidence. Never interpret a stale running manifest or a log's last PASS alone as cleanup proof.

Three consecutive unavailable diagnostic samples fail qualification; one temporary failure is recorded and skipped. A missing node is a real failure. The rename-tolerant disk sampler prevents benign atomic-file churn from killing the experiment. Per-node final full UTXO/work/network comparison and all-node empty mempools are required. Advisory/reserve checks cover workspace and temporary/cache filesystems. If reserve is exhausted, stop only the experiment and retain partial evidence.

## Seven-day independently hosted private network

The frozen sync server stops serving history above local height 10,000. Close and qualify that late-join limit before approving a seven-day run. See the [operational hold](CONTINUATION_XI_OPERATIONS.md#seven-day-hold).

Window: 604,800 continuous seconds following compatible startup and source verification. Minimum three hosts and three independently maintained stores/keys, preferably at least two independently accountable operators. Document which hosts share provider, power, network and operator. Use reviewed packages, explicit bootstrap peers, loopback controls and restricted operator monitoring.

Before day 0, each operator independently builds/verifies the package, records binary/toolchain/network/genesis, confirms firewall/backup arrangements, synchronizes and signs off on the declared criteria. Run an ordinary signed test workload (initial proposal: one attempt per 10s on one disposable funded sender, capped at 60,480 attempts; prepared qualification floor **20,000 final canonical workload transactions**, zero unexplained accepted absences and no pending final mempool. This floor is a proposal requiring explicit prelaunch adoption after reviewing the 24-hour run). This is a qualification floor, not a throughput promise. No seven-day execution window is approved; any prospective criteria revision must be documented before a separately identified launch, never retroactively. At least two operators should demonstrate mining in separate scheduled periods; mining participation is not economically meaningful security.

Collect observations every minute where feasible and public evidence at least daily, plus pre/post incident. Alert after 10 minutes of peer loss or unexpectedly stalled canonical advancement; compare with the declared difficulty/mining/power state rather than resetting chain data. Require >=2GiB free reserve and 100,000 free inodes, explicit quotas and host-specific memory/CPU budgets approved in advance. Four-hour memory growth is insufficient to size seven days automatically.

Schedule independent graceful restarts on days 1 and 3, a reviewed 10-minute P2P outage on day 2, a mining handover on day 4, stopped-store backup/restore verification on day 5, and a final cross-operator shared-tip monetary/state comparison on day 7. Never copy a peer key to another concurrently running node. Backups stay private; daily evidence excludes keys/wallet files.

Temporary equal-work branch divergence is allowed until valid greater work arrives. A node behind on a known ancestor is synchronization lag; repeated failure to catch up is degradation. Different UTXOs/work/digest at the **same canonical tip/profile** is a material state failure. An unauthorized coinbase, nonexistent/double input spend or arithmetic mismatch is a material monetary failure. Canonical acceptance of an invalid signature/block or persistent incompatible fork selection is a material consensus failure. Preserve data, stop affected workload/mining where necessary and follow incident response; do not alter rules or erase evidence.

Success requires the full declared continuous window, no unexplained consensus/monetary violation, complete transaction accounting, attributable operational faults, successful independent restart/reconnection/reconstruction and matching shared-tip state. Missing observations, uncontrolled interruption or unresolved inconsistency prevents a PASS. External connectivity, independent state agreement and reviewer evidence remain distinct D5–D9 gates.
