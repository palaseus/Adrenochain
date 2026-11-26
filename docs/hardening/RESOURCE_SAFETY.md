> Continuation X status: [current report](CONTINUATION_X.md), [gates](RELEASE_QUALIFICATION.md), [four-hour result](FOUR_HOUR_FINAL.md), [operator runbook](MULTI_HOST_RUNBOOK.md). Earlier checkpoint/status statements below retain their historical scope and are superseded for current readiness.

# Resource safety

## Side branches

`maxSideBlocks` is 128. After `AddBlock`, non-canonical blocks above that cap are removed from `blocks` and `chainWork`, lowest-work tips first. The files from `StoreBlock` stay. Canonical blocks are not removed. If the walk from the tip does not reach genesis, nothing is evicted.

`maxStoredReload` is 10000. A later block whose parent was evicted is loaded from storage, checked with the same parent, height, consensus, and `applyBlock` rules used at startup, and indexed again. Missing storage returns the historical orphan path. A broken stored ancestor returns an error. Crossing 10000 blocks returns `stored branch exceeds reload budget`. That error is not a fork-choice loss and it is not `MaxReorgDepth`.

`CleanupMemory` still returns an error and deletes nothing. The old height-window delete had no reload path.

`TestSideBranchMemoryReloadsHeavierChild` keeps the in-memory side set at or below 128, reads an evicted sibling back from storage, and adopts a heavier child of that sibling.

Orphans stay capped at 64. A full orphan set still returns `parent block unknown`.

## Work sync

Each frame is rejected above 8 MiB. A pull accepts at most `maxWorkSyncHeight` (10000) block frames and then returns an error. The server already refused to send when its height was above that cap. Advertised work is still only a send gate. The client applies block frames it receives.

## What those caps do not bound

A tip cap of 128 does not bound the ancestral history of one retained tip, cached bodies of canonical blocks, UTXO snapshots, or total process memory. One `StoreBlock` path writes one JSON file per block hash, so a duplicate hash overwrites that file instead of accumulating copies. `maxWorkSyncHeight` limits one pull. It does not limit how many pulls a peer can cause.

`CleanupMemory` still returns an error and deletes nothing. Canonical history is not pruned by these caps. A reload that crosses 10000 blocks returns an error. That error is operational. It is not a statement that the heavier chain is invalid.

## File-storage budget

`Storage.MaxDataBytes` and `Storage.MinFreeBytes` are operational limits on the file store. Zero disables that check. They are not consensus rules. LevelDB storage does not apply them.

`--data-budget-bytes` defaults to 1 GiB. `--min-free-bytes` defaults to 64 MiB. The node prints both at startup.

`writeJSONAtomic` encodes into a `.pending-*` file in the data directory. It calls `admitBytes` before `rename`. Admission sums every directory entry except the destination name and the pending files. If that sum plus the new file would pass the budget, or if `statfs` available blocks are below the free-space floor, the pending file is removed and the previous file stays. The error is `storage.ErrOperationalCapacity`.

`Chain.storeBlockOperational` maps that error to `operational storage capacity`. It does not move the canonical tip. A canonical extension may delete non-canonical block files and retry once, so a full side-branch directory does not have to stop the canonical chain. A side-branch store only deletes files that are already gone from the in-memory index, so a retained competing tip is not deleted to make room for another side block. If the retry still fails, the error remains operational. Callers must not report it as a consensus failure.

The loopback block API returns HTTP 507 for that error and HTTP 400 for a consensus or decode failure. The miner logs `operational storage capacity; committed tip unchanged` at most once every five seconds and keeps the previous tip.

What remains unbounded:

- Process memory, including the 128 in-memory side tips and their ancestors.
- Peer-request rate. There is no per-peer byte budget.
- LevelDB data directories.
- A valid heavier history that the node cannot store. The node keeps its current tip and can accept that history after the operator raises the budget or frees disk. Missing side-branch bodies can be requested again. Canonical block files are not deleted. The metadata that must remain is the chain-state tip record and the canonical block files named by their hashes. A side file that was removed is reconstructed when a peer sends the block again and `restoreStoredBranch` can still read any ancestor that was kept.

This is not complete denial-of-service resistance.

## Controlled pressure result

`scripts/devnet-resource-pressure.sh` ran on 2026-11-25 against one loopback custom-profile process (`retarget-interval` 1000, so the run does not climb difficulty). Work directory `/tmp/adreno-resource.KsH1Ci`.

- Height 6, tip `2f2475ea1b4b8aad7a51ef0803ea2a2eeddeea82659a11ec276e70f81b37e58e`, 2932 bytes of block files.
- 80 duplicate submissions of that tip. HTTP 200 count was 0. Some connections closed without a response (`curl` exit 52). The block-file set did not change.
- 40 invalid `{"header":null}` submissions were rejected. One 3,000,000-byte body returned HTTP 400. The tip did not move.
- Resident set about 37,564 KB, 22 file descriptors, 81 goroutines.
- Restart with `--data-budget-bytes 2932` (the block bodies only). Mining for 12 seconds stayed at height 6 and the same tip. Stderr contained 3 operational-capacity lines. The block-file set did not change.
- Restart with the budget disabled. Mining resumed to height 12, tip `7e7f88fa3b1c1c5c7a46f8e1960e1bc3a9d3d6fc1ab3304cdfbaa33e32ddcaa7`. The previous canonical file was still present.

An earlier attempt set the budget to the whole directory size, including a log that the restart truncated. The node then had room for more blocks and advanced to height 173 before the quota stopped it. That was a weak budget, not a failure of the quota. The retained log is `artifacts/hardening/verification/resource-pressure.log` from the passing run only if the script's exit trap copied it. The passing run's own log line is `PASS dir=/tmp/adreno-resource.KsH1Ci`.

## Operational controls that do exist

`scripts/verify-native.sh` and `scripts/devnet-tx-endurance.sh` refuse to start when the root filesystem has under 8,000,000 KB free. The endurance script aborts, without deleting chain data, if the three data directories together exceed 2,000,000 KB. That abort is an experiment safety stop. It is not consensus invalidity.

The transactional 600-second run stayed inside those limits. Three data directories peaked at 716 KB combined. Resident set was 33–41 MB per process. Open file descriptors stayed at or below 24. Node 0 goroutines stayed between 70 and 93. Series: `artifacts/hardening/verification/endurance/tx-metrics.csv`.

No per-peer byte budget was added. No hidden rule refuses a valid heavier chain because the node is low on disk. An operator who fills the disk will see storage errors, not a forged consensus failure.

## Binds

`NetworkConfig.ListenIP` empty means `127.0.0.1`. `--listen-ip 0.0.0.0` and `network.listen_ip: "0.0.0.0"` are explicit public binds. The API, metrics, and health servers use the configured host. An empty host becomes `127.0.0.1`. `config/config.yaml`, `config/production.yaml`, and the k8s configmap shipped listen addresses are loopback.

`TestNewNetwork` checks `ListenAddresses` for loopback TCP. `TestListenIPPublicOverride` checks that `0.0.0.0` is what the host listens on when it is requested. A devnet process advertised `/ip4/127.0.0.1/tcp/...`.

libp2p also reports a `/p2p-circuit` listen address when hole punching is enabled. That is not an IPv4 wildcard socket. Relay is off unless `EnableRelay` is set.
