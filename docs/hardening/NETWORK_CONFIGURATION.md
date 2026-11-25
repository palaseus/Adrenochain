# Network configuration

Four identities are separate:

| Identity | What it is | How it is chosen |
| --- | --- | --- |
| Profile name | Operator label | `--network` |
| Peer id | libp2p key for this process | Generated at start. Not the chain. |
| NetworkDigest | Consensus identity in the genesis previous hash | Monetary schedule plus retarget parameters |
| Protocol ids | `/adrenochain/work/1.0.0`, `/adrenochain/tx/1.0.0` | Constants. A transport connection is not acceptance. |

`--network devnet` is the default. It uses `DefaultConsensusConfig` and the devnet monetary schedule. It rejects `--difficulty-factor`, `--retarget-interval`, and `--target-block-time`.

`--network custom` applies those overrides and prints that they change `NetworkDigest`. The node then prints `NetworkDigest: %x`.

`--network mainnet` and `--network testnet` fail closed: `network profile %q is not configured; use devnet or custom`. There is no silent mainnet.

Changing the default flag from the old `mainnet` string to `devnet` does not change the digest. The previous process already used `DefaultConsensusConfig`. The devnet digest observed in this session is `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. Header version checks and timestamp normalization do not change it. Custom retarget flags do.

A store whose genesis previous hash is a different digest is refused with `stored genesis does not commit network`. The directory is not deleted.

The supported node does not construct a Kademlia DHT. `--no-discovery` disables mDNS. The measured runs pass that flag and dial explicit multiaddrs. More than one peer can be listed. If every configured peer is down, the node has no other discovery path. That is an operator availability assumption. It is not decentralized discovery. See `docs/hardening/NETWORK_DISCOVERY.md`.

`TestNetworkProfile` (non-race 3.15s, race 3.65s) covers: mainnet rejected, devnet plus a difficulty factor rejected, restart with the same profile keeping tip and digest, custom factor 4 on that directory failing closed with the files still present, and a later devnet open of the same directory matching the original tip and digest.

Experiment H connects two processes with different digests. The transport stays up. The foreign height stays 0.

`config/config.yaml` binds the API, metrics, and health listeners on `127.0.0.1`, and `network.listen_ip` is `127.0.0.1`. `config/production.yaml` and the k8s configmap use the same loopback hosts. An empty listen host in the node becomes `127.0.0.1`. `--listen-ip 0.0.0.0` is an explicit public override. `pkg/router` and the explorer are not started by `cmd/gochain` and still contain `0.0.0.0` examples. The distributed harness still sets each node's working directory to its data directory.
