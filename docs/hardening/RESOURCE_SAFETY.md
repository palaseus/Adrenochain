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

A tip cap of 128 does not bound the ancestral history of one retained tip, cached bodies of canonical blocks, UTXO snapshots, or total process memory. One `StoreBlock` path writes one JSON file per block hash, so a duplicate hash overwrites that file instead of accumulating copies. Distinct blocks, including valid side blocks and blocks from repeated sync, are not under a cumulative disk quota. `maxWorkSyncHeight` limits one pull. It does not limit how many pulls a peer can cause.

`CleanupMemory` still returns an error and deletes nothing. Canonical history is not pruned by these caps. A reload that crosses 10000 blocks returns an error. That error is operational. It is not a statement that the heavier chain is invalid.

## Operational controls that do exist

`scripts/verify-native.sh` and `scripts/devnet-tx-endurance.sh` refuse to start when the root filesystem has under 8,000,000 KB free. The endurance script aborts, without deleting chain data, if the three data directories together exceed 2,000,000 KB. That abort is an experiment safety stop. It is not consensus invalidity.

The transactional 600-second run stayed inside those limits. Three data directories peaked at 716 KB combined. Resident set was 33–41 MB per process. Open file descriptors stayed at or below 24. Node 0 goroutines stayed between 70 and 93. Series: `artifacts/hardening/verification/endurance/tx-metrics.csv`.

No per-peer byte budget was added. No hidden rule refuses a valid heavier chain because the node is low on disk. An operator who fills the disk will see storage errors, not a forged consensus failure.

## Binds

`NetworkConfig.ListenIP` empty means `127.0.0.1`. `--listen-ip 0.0.0.0` and `network.listen_ip: "0.0.0.0"` are explicit public binds. The API, metrics, and health servers use the configured host. An empty host becomes `127.0.0.1`. `config/config.yaml`, `config/production.yaml`, and the k8s configmap shipped listen addresses are loopback.

`TestNewNetwork` checks `ListenAddresses` for loopback TCP. `TestListenIPPublicOverride` checks that `0.0.0.0` is what the host listens on when it is requested. A devnet process advertised `/ip4/127.0.0.1/tcp/...`.

libp2p also reports a `/p2p-circuit` listen address when hole punching is enabled. That is not an IPv4 wildcard socket. Relay is off unless `EnableRelay` is set.
