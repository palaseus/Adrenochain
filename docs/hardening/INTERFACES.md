# Interface inventory

Nothing in the supported native path is authorized for the public internet. This list is the current code, not a penetration test.

| Interface | Default bind | Auth | Notes |
| --- | --- | --- | --- |
| libp2p TCP | `--listen-ip` default `127.0.0.1`, random port when `--port 0` | Peer must speak the network protocol. Wrong NetworkDigest does not merge history. | `0.0.0.0` is an explicit public bind. Do not set it for a private test. |
| mDNS | Off when `--no-discovery` is set | Same host link-local discovery | Not Kademlia. |
| Control HTTP | `--control` must be `127.0.0.1`, `localhost`, or `::1`, or the process refuses it | None. Loopback is the control. | `POST /v1/mining`, `/v1/connect`, `/v1/disconnect`, `/v1/bootstrap`, `/v1/transaction`, `/v1/block` mutate or inject. `GET /v1/diagnostic`, `/v1/peers`, `/v1/block`, `/v1/transaction` read. Body limits are 1 MiB for transactions and control JSON, 2 MiB for blocks. Header timeout 5s, read 30s, write 60s. |
| Metrics and health | Started only if `monitoring.enabled` is set. `controlBind` forces the host to loopback. | None | A yaml value of `0.0.0.0` is rewritten to `127.0.0.1`. Docker HEALTHCHECK uses HTTP status, not the JSON `degraded` field. |
| Experimental API | Started only if `api.enabled` is set. The same loopback rewrite applies. | None. The wallet object passed in is empty. | Not the supported transaction path. Leave it off. |
| `pkg/explorer` | Not started by `cmd/gochain` | n/a | Do not treat it as chain state. |
| Faucet | No listener. A CLI that calls the control API. | `--allow-network` must match the node. | Local process only. |
| `docker-compose.yml` | Publishes ports and sets a Grafana password | Not a supported profile | Do not start it. |

P2P message size limits for work sync are `maxWorkFrame` 8 MiB and `maxWorkSyncHeight` 10000. Those limits are not a complete denial-of-service defense. Disk budget defaults are 1 GiB of block files and 64 MiB free. They do not apply to LevelDB or to wallet files.

Read-only routes do not pause bootstrap, connect peers, or submit transactions. `GET` on `/v1/block` and `/v1/transaction` is separate from `POST`.