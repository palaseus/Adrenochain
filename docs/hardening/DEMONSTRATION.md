# Reproducible local technical demonstration

Run from a reviewed source checkout with the qualified host binaries:

```bash
python3 scripts/resource-guard.py --check
bash scripts/demo-native.sh /ABSOLUTE/RELEASE/bin
```

Allow 240 steady seconds, up to 600 seconds of final drain, plus setup/analysis. This is a fresh loopback-only custom network, not an external deployment or the 24-hour run. The script pins both executable hashes and NetworkDigest, uses three separate identities/stores, constructs and propagates signed workloads, partitions miners onto distinct valid histories, exercises authorized conflicting spends, reconnects, restarts both peers and compares final canonical work/state/UTXOs. Python independently reconciles monetary history and lifecycle. Signed bodies, seeds and faults are retained; private wallets stay outside ordinary artifacts.

Expected milestones: `NODE` ×3 with matching custom network, `STEADY_START`, `PARTITION … peers2=0`, distinct `COMPETING` tips/work, accepted `CONFLICT_SPEND`, heal, two restarts, `STEADY_END`, `DRAIN_END mempool0=0`, `MONETARY_REPLAY … PASS`, all-node final agreement, lifecycle with no unexplained absence, `FINAL`, `PASS`, `exit-status.json` completed true and `cleanup.json` owned processes exited true. Hashes, final height, branch winner, exact transaction count and duration vary with mining; do not fabricate fixed output. A failed criterion produces failure, preserved evidence and no qualifying PASS.

Executed X result: `/tmp/adreno-tx-endurance.wSc9NA`, **241** steady seconds, **94** accepted / **94** final canonical workload transactions, zero pending/absent/unexplained, **95** ordinary canonical transactions including the winning conflict, full final all-node state equality and cleanup PASS. Independent money replay: 42 blocks, 41,000,005 outstanding, 51,870 fees. `artifacts/hardening/verification/x/demo-result.json` and `demo-final.log` retain actual output. This demonstration happened to retain the original workload branch, so its lifecycle has no reconfirmations; the independently reconciled four-hour experiment supplies four actual reconfirmation sequences.

The first X short demo used a 120s drain and failed with 18 pending transactions; it remains `OQFlpT` with failed log/exit evidence. The passing run used the established 600s drain allowance and the same checks, not retroactive relabeling. New local demonstrations are not guaranteed to drain within their allowance under the observed custom retarget tail.

For isolated container deployment shape, separately run `python3 scripts/rehearse-private-network.py --image adrenochain:experimental-x-local`. That rehearsal covers real bridge peer connectivity/retry, ordinary signed propagation/confirmation and persistent restart/catch-up, without publishing host ports. Both demonstrations are one-host internal evidence.
