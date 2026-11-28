# Independent private-network operator runbook

Prepared architecture: three independently initialized validating nodes on three to five hosts. Initially use an owner bootstrap/validator, a remote validator, and a remote mining-capable validator. Add a validator or restricted monitoring host if useful. Each node validates native consensus and keeps its own history, UTXOs, data directory, process and peer key. Shared hosting is not independent ownership; separate operators must retain their own build/deployment evidence. No external deployment has occurred.

## Network and exposure

Start with the default **devnet** profile, whose NetworkDigest is `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. The four-hour custom profile uses interval 2, factor 4, target 10s and digest `f63e8a72…`; never mix those profiles. The devnet target is 12s with a 2016-block retarget interval and factor 2. These are test parameters, not permanent tokenomics.

Only a reviewed P2P TCP listener (example port 30303) needs cross-host exposure. The configured native TCP/WebSocket transports use the selected TCP port (30303 here); ephemeral-port tests can report separate random listeners. Prepared bootstrap addresses use explicit TCP 30303. Permit only the agreed P2P port and operator SSH sources at the host firewall. The firewall is an operator prerequisite; these tools do not change it. There is no public RPC/wallet/metrics requirement. Disable mDNS using `--no-discovery`. DNS is optional: numeric `/ip4/HOST/tcp/30303/p2p/ID` works; `/dns4/HOSTNAME/...` requires independently controlled correct resolution. Neither example assigns a real public hostname.

Control (`127.0.0.1:18080` in the example), health/metrics, explorer, wallet and legacy APIs stay private. Control has no token authentication and includes mutating methods. For monitoring use an operator-managed restricted SSH tunnel, e.g. `ssh -N -L 18081:127.0.0.1:18080 operator@AUTHORIZED_HOST`; never bind the tunnel to all interfaces. This is an example for a future authorized host, not a command executed by this continuation.

## Onboarding ceremony

1. Obtain the owner-reviewed source/package and its expected checksum over an approved channel. Verify `SHA256SUMS` and the executable hash. Confirm `0.8.0-dev`/`native-v1`/`unreleased` and the proposed package identity.
2. Copy `deploy/private/node.example.json` to an operator-owned directory outside source. Replace every placeholder. Choose a unique public node label, an absolute release binary path and its SHA-256, separate absolute data directory, reviewed profile/digest, P2P listen IP/port and loopback control. Mining defaults off.
3. Validate before initialization: `python3 scripts/private-node.py validate /path/to/node.json`. Unresolved placeholders, checksum/network mismatch and unauthorized non-loopback P2P are rejected before a node starts.
4. Initialize an empty directory: `python3 scripts/private-node.py init /path/to/node.json`. This writes an ownership marker, never imports an owner's store or keys. Nonempty directories are refused. On first native start a fresh local peer identity is generated.
5. Review firewall rules and bootstrap peer IDs out of band. Bootstrap nodes can start with an empty peer list. Read their public ID locally; configure complete authorized peer multiaddrs on validators. Advertised addresses must be reachable by the other operators, not loopback/NAT-only addresses. Do not copy `p2p.key` to another node.
6. For a future approved external host only, set a reviewed reachable P2P bind/advertise address and `external_p2p_authorized: true`. Unmodified examples remain loopback and never expose the current machine.
7. Start: `python3 scripts/private-node.py run /path/to/node.json`. The supervisor checks quota/reserve, port availability, directory ownership, exclusive operator lock, checksum and runtime NetworkDigest. It disables the legacy API and incidental config discovery. Local access by other users is outside this loopback boundary.
8. Inspect `/v1/diagnostic`, peer count and canonical synchronization through local controls/tunnel. A live isolated node is not globally ready. Compare at a common tip; do not infer agreement from height alone.
9. Collect public evidence with `scripts/operator-evidence.py collect --control 127.0.0.1:18080 --node-id LABEL --binary /absolute/bin/adrenochain --output /path/to/new-evidence.json`. Uptime is null unless supplied from an operator-supervised process record. Record restart/sync outcomes truthfully.
10. Gracefully stop with SIGTERM to the supervisor. Back up the stopped data directory including chainstate, blocks and **that node's own** key in private operator storage. Restart the same configuration and collect a new record; compare peers, tip/work/digest, persistent identity and local health.

A mismatch is an incident to investigate, not permission to erase history or change the expected digest. Read [incident response](INCIDENT_RESPONSE.md). The wrapper refuses arbitrary existing-store adoption; recovery of an unmarked existing directory requires explicit operator examination and a documented marker matching its profile/identity. It never deletes blockchain data.

On a development build with genesis recovery, a quota failure during initial creation can leave the genesis block on disk before the chain tip is recorded. Restore write capacity and retry with the original profile and genesis settings. The node finishes initialization only if the sole persisted block independently validates as that configuration's exact genesis. A missing tip alongside additional block files still requires investigation.

## Deployment forms and monitoring

Native Python supervisor is the main prepared operator path. `deploy/private/compose.yml` is a safe local individual-operator example: pinned local image required, internal bridge, no published ports, named persistent volume, no automatic restart. It is not an external network config until reviewed and customized. `adrenochain.service.example` is an uninstalled systemd template. No service or external firewall was installed. Snapshot/backup only after graceful stop; copying a live file store is not a supported backup ceremony.

For periodic observation collect sanitized operator evidence and monitor process uptime, free bytes/inodes, quota refusals, peer loss, canonical advancement and mempool. Health's synchronization field can be unknown. An examiner should use the native canonical chain, not legacy application indexes. `operator-evidence.py compare node-a.json node-b.json node-c.json` distinguishes incompatible networks, duplicate peer IDs, different tips (lag/competing branches), and mismatched state at a shared tip. It cannot prove independent ownership, honesty, signature of a report or network-wide agreement.

## Local rehearsal limitations

`python3 scripts/rehearse-private-network.py --image adrenochain:experimental-x-local` uses three namespaces, an internal Docker bridge, separate volumes/keys, explicit advertised DNS/TCP peers, a signed transaction, propagation/confirmation, configured-peer retry after a bridge disconnection, restart and persisted catch-up. No database is shared and no host port is published. Stopped containers, network and volumes are retained for inspection. This tests the deployment shape on one host; it is not geographic, independent-operator or public-internet evidence. The complementary short native demo covers competing valid histories and independent Python monetary replay.

Common mistakes: wrong digest/profile; cloned peer identity; advertising 127.0.0.1 remotely; wrong peer ID; blocked P2P firewall; using an HTTP URL instead of a multiaddr; mining to a script the wallet cannot spend; confusing live health with sync; switching storage engine; enabling legacy broad APIs; publishing control ports; deleting chainstate to force initialization.

## Hardware scope

Linux amd64 is the verified runtime. The four-hour single-node RSS peaks were approximately 64–66 MiB on a small 539-block history; these are observations, not minimum hardware specifications. Reserve headroom for the OS, signatures, history/UTXO growth and backups, with at least the declared storage reserve. Low-cost node suitability needs the longer run and actual host measurements. ARM64 cross-compilation does not establish ARM runtime or Raspberry Pi support.
