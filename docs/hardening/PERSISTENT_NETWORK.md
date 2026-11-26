# Persistent private network

This profile is for a node that should survive restart. It is not a public testnet and it has not been run on more than one physical computer.

## What an operator must not confuse

| Identity | Where it lives | Restart behavior |
| --- | --- | --- |
| Human-readable network name | `--network devnet` or `--network custom` | Selects the profile. It is not the protocol identity. |
| NetworkDigest | Printed at startup and on `GET /v1/diagnostic` | Derived from monetary and retarget parameters. Devnet is `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. |
| Genesis identifier | Previous hash of the genesis block, which is the NetworkDigest | A data directory from another digest is rejected and left on disk. |
| P2P peer identity | `<data-dir>/p2p.key`, mode 0600 | Reused when the file exists. A corrupt file is not regenerated. Copying the data directory copies this identity. |
| Wallet | A separate directory, `devnet-txwork init --dir` | Not inside the node data directory. A copied wallet is the same spending key. |
| Mining reward script | `--coinbase-script-hex` | Not a wallet backup. |
| Control API | `--control 127.0.0.1:...` | Loopback only. No administrative token. Do not publish it. |

`config/config.yaml` contains a `genesis_block_reward` value. The native node does not apply that key. Issuance comes from `--network`. A custom profile that changes the difficulty factor, interval, or target time is a different NetworkDigest. Devnet rejects those overrides.

Software version reported by the current tree is `0.8.0-dev`, protocol `native-v1`, release `unreleased`. That is a development build. It is not a published release.

## Data directory

Use a directory on a filesystem that is not cleaned on reboot and that has free space. Do not use `/tmp` for a node you intend to keep. On the machine used for this qualification, `/home` was full, so a persistent directory has to sit on another mounted filesystem. The endurance harness still uses `/tmp` because those runs are disposable.

Do not point two nodes at one data directory. Do not copy `p2p.key` between nodes unless the intent is one peer identity, which is the wrong intent.

Opening an existing directory:

- Same network: the stored tip is restored, including UTXO state and cumulative work. `TestCopiedDataDirRestoresCanonicalState` copied a stopped file-storage directory after one mined block and compared the diagnostic digest, tip, height, outstanding value, and coinbase total.
- Different consensus parameters: startup returns `stored genesis does not commit` and does not rewrite the files.
- Block files present but `chainstate` missing: startup refuses to create a new genesis and does not write a replacement chainstate.
- Tip block file missing, or `chainstate` not valid JSON: startup returns an error and leaves the remaining files in place.

That guard uses the file-storage block inventory. The LevelDB backend does not implement that inventory, so this refusal was not demonstrated for LevelDB.

There is no supported live consistent backup. Stop the process, copy the data directory, and start the copy with the same `--network` in a different directory. Wallet files and `p2p.key` are sensitive. Do not put them in evidence artifacts.

## Bootstrap

There is no Kademlia DHT. Peers come from `--peer`. `--no-discovery` also disables mDNS.

When `--peer` is set, the process retries those addresses. The backoff starts at 2 seconds and doubles up to 30 seconds. Progress resets it. `POST /v1/bootstrap` with `{"paused": true}` stops that loop until `{"paused": false}` or until the process restarts. `POST /v1/disconnect` also pauses it. `POST /v1/connect` still dials while the loop is paused. Pause is memory-only.

A one-sided disconnect does not stay partitioned if some other node lists the isolated peer in `--peer` and its retry loop is running. The endurance script does not pass `--peer`. It connects with `POST /v1/connect`, so its partitions stay down until an explicit connect. An operator who wants a durable partition must pause bootstrap on every node that is configured to dial across the cut, or omit that peer.

Unavailable peers are skipped. Invalid addresses are skipped. The loop does not start when the bootstrap list is empty. This is an operator-configured peer list, not decentralized discovery. The operator trusts the addresses and peer identifiers they configure. A wrong NetworkDigest fails at the protocol, not by merging histories.

## Example

```text
adrenochain \
  --network devnet \
  --data-dir /srv/adrenochain/node-a \
  --listen-ip 127.0.0.1 \
  --port 0 \
  --control 127.0.0.1:8081 \
  --no-discovery \
  --data-budget-bytes 1073741824 \
  --min-free-bytes 67108864
```

Add `--peer` only for a peer that should be dialed again after a restart. Read `Peer identity file:` and `NetworkDigest:` from the startup log before copying anything. `GET /v1/diagnostic` reports `tip_scope: local`. Local height is not a claim about any other node.

Three-node and five-node shapes are the same pattern with one data directory and one `p2p.key` each. The executed endurance topology is three processes on one host. A five-node run was not executed. Containers on one host were not executed as a set. Physically separate hosts were not executed.