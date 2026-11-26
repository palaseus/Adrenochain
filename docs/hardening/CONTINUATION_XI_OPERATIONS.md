# Continuation XI operator notes

## 24-hour window

**PREPARED_NOT_RUN.** Use the portable v2 profile. The sealed v1 profile remains a historical record. The qualification floor is 12,000 steady confirmations in an actual 86,400 seconds, 600-second drain, two-second attempts, seed 20261125, fixed network and zero unexplained absences. Both direct and supervised launch require the explicit flag. Record the profile checksum independently before launch. The flag records operator intent. It is not an authentication mechanism.

```bash
release=artifacts/hardening/release/adreno-x-release-5det0t0c/adrenochain-experimental
profile=artifacts/hardening/verification/xi/qualification-24h/profile.json
python3 scripts/extended-qualification.py check "$profile"
# To prepare another unique profile
python3 scripts/extended-qualification.py prepare --bin-dir "$release/bin" --output /tmp/adreno-24h-owner-reviewed
# Only after the owner authorizes the execution window
python3 scripts/extended-qualification.py start "$profile" --authorized-window --detach
unit=$(jq -r .unit "$profile")
systemctl --user status "$unit"
tail -n 20 "${profile%/*}/supervisor.log"
# Set RUN_DIR to the exact dir= value on the supervisor START line
watch -n 20 python3 scripts/endurance-status.py "$RUN_DIR"
# Cancel the owned unit if needed
systemctl --user stop "$unit"
```

Foreground execution omits `--detach`. Inspect the PID in `started.json` and command ancestry before TERM to that supervisor. The temporary directory contains disposable signing keys, peer keys and stores. Do not share the directory. Runtime results include the supervisor exit record, temporary run and frozen harness evidence. Loss of power or forced kill can leave the result incomplete. Retain the original logs, metrics, partial state and process evidence. A harness exit of zero still requires separately replaying all stopped stores and checking the same canonical tip, work, UTXOs, diagnostic digest, monetary totals, lifecycle outcomes and process cleanup. Use the existing replay procedure and compare node outputs at the final shared tip. [Acceptance and evidence procedure](EXTENDED_QUALIFICATION.md) · [Four-hour reconstruction](FOUR_HOUR_FINAL.md)

The captured four-hour stores and workload log covered about 30 MiB; six-window linear scaling gives about 180 MiB for that subset only. Reorg retention, full lifecycle records, evidence duplication and any replay copies can grow differently. Require 8 GiB and 100,000 free inodes on each relevant filesystem at preflight. The observed host had around 85 GiB workspace, 50 GiB temporary, 43,155 MiB available RAM and eight logical CPUs. The Go module and build caches used about 859 MiB and 2.7 GiB. Review power, sleep policy, concurrent loads and temporary retention at the actual window. Never use the reserve to size production capacity.

Use advisory alerts at 256 MiB combined RSS sustained 15 minutes, 2× the initial stable medians for sampled goroutines or descriptors, 512 MiB of run artifacts or 10 minutes without a sampled tip advance. These are investigation thresholds, not consensus or qualification rules. Track RSS by process across restarts, cumulative CPU ticks or rates over consecutive samples of the same process, branch files vs canonical height, lifecycle bytes per accepted tx, restart replay time and separated sync latency. Log sampling gaps. Live supply comparison uses a subsidy upper bound. A gap can reflect unclaimed reward and requires independent replay.

## First remote session

Use one Florida bootstrap, one separately hosted validator and one mining-capable remote node with distinct persistent identity/store pairs. Prefer separate human operators. Each verifies the same source/release checksum, checks protocol, genesis and NetworkDigest, and generates keys locally. Use the existing private config and host validator before starting anything. Carry only the peer ID and reviewed IPv4 multiaddress between operators. Keep privileged listeners on loopback, permitting only selected P2P ingress over a restricted private network. The frozen node uses TCP and WebSocket listen addresses and libp2p secure transports. Automatic NAT port mapping is enabled in ordinary execution. Use isolated networking with no automatic port mapping to a public uplink and confirm effective listener/firewall rules. A future reviewed explicit opt-out would make this easier. NAT, CGNAT and dynamic addresses require an operator-managed overlay or provisioned reachable bootstrap. IPv6 reachability needs separate evidence.

Each operator captures software, hash, platform, independent identity and clean initialization. Synchronize from genesis, send an ordinary disposable test transaction, observe it remotely, confirm it and compare same-tip evidence. Restart the remote node and repeat the comparison. A different tip may indicate lag or a temporary branch. Same-tip differences in work or monetary state are stop conditions. Use a clearly labeled EXPERIMENTAL_TEST_NETWORK with NO_MONETARY_VALUE. A different monetary or difficulty profile needs separate vectors and evidence. Existing X network files are candidate starting points, not evidence for a different profile. [Commands and evidence format](MULTI_HOST_RUNBOOK.md)

Linux ARM64 is cross-built. For actual runtime qualification verify checksum and architecture on physical hardware, then perform independent sync, signed validation, persistent restart and shared-tip comparison while measuring RSS, CPU, disk and bandwidth. Record OS, kernel, hardware and elapsed time. Label emulated runs separately. A used amd64 host or spare Linux machine is the lowest-complexity baseline. Illustrative validator sizing is 1 GiB RAM and 25 GiB disk with monitored reserves. Use 2 GiB and dedicated or separately benchmarked CPU for mining. Three representative VPS can be modeled at $6 + $6 + $18 monthly before backups or taxes. Existing hardware or a volunteer omits rental but adds power and operator time. ARM cloud and Pi runtime remain unverified. [Provider price reference](https://www.digitalocean.com/pricing/droplets)

## Seven-day hold

The current sync server sends no history above local height 10,000. A seven-day run could cross this ceiling even at the historical 26.87-second mean. Require a separately reviewed, bounded catch-up path and ordinary late-join/restart coverage on both sides of the ceiling before the seven-day campaign. Per-frame and per-session counters do not establish cumulative bounds across peers and retries. Track requests, bytes, validation concurrency, unknown-parent retention, reconnection, rejected frames and polling cost. Use the existing seven-day workload, daily checkpoints and restart schedule once these blockers are resolved. The short remote ceremony remains a separately authorized milestone. [Sync implementation](../../pkg/sync/worksync.go) · [Seven-day criteria](EXTENDED_QUALIFICATION.md)

## Interfaces and durability

The local faucet uses existing authorized test funds. A saved duplicate survives restart, but a crash between broadcasting and persisting its request record leaves an outcome that must be reconciled. Before any public exposure require a durable pre-broadcast intent with funded outpoint reservation, deterministic retry, signer isolation, bounded concurrency and restart tests. Review wrong-network, rate-limit, insufficient-funds and duplicate behavior explicitly.

The explorer reads native state and distinguishes current canonical depth from pending. It cannot infer prior displacement from a missing transaction and has no independent historical index. Keep it local. Before wider exposure bound upstream response size, concurrent requests and time, prohibit upstream redirects and proxy use, provide stable unavailable status, and test escaped rendering and privileged interface separation.

The supported file store passed local graceful shutdown, crash and reconstruction exercises. Physical power loss and filesystem corruption require disposable-media qualification. Back up a stopped or verified consistent snapshot. Keep peer keys and wallets in encrypted private operational storage. Restore to a disposable copy and compare network, canonical work and digest before resuming. Never run two copies with the same identity.
