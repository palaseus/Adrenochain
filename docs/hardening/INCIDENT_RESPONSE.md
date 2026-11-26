# Incident response

Operational steps for a private node. They do not add a key that can alter another operator's balances.

| Event | First action | Do not |
| --- | --- | --- |
| One process crash | Keep the data directory. Restart the same `--network` and `--data-dir`. Compare `state_digest` at the same tip with a peer. | Delete the directory to "fix" startup. |
| Repeated crash | Stop mining. Keep logs and the data directory. Restart only after the panic is recorded. | Loop a restart script over a panic that rewrites state. |
| Sync stuck | Read peer count, bootstrap paused flag, and disk budget. Confirm the remote digest matches. | Treat local height as the network tip. |
| Two nodes, same tip, different `state_digest` | Stop mining and stop submitting transactions. Preserve both data directories. | Pick a winner by deleting files. |
| Disk budget or filesystem full | The node should stop accepting new block storage and keep the committed tip. Free space or raise the budget, then restart. | Fill the host disk on purpose. Do not delete canonical block files. |
| Corrupt `chainstate` or a missing tip file | Startup should fail and leave the files. Restore from a copy made while the node was stopped. | Open the directory with a different `--network` to force a new genesis. That path is rejected when the genesis digest does not match, and a missing chainstate with block files present is also rejected. |
| Dependency advisory | Stop publishing the binary. Rebuild after the module update and scan again. | Claim the old scan still covers the new binary. |
| A transaction that should have been invalid was accepted | Stop mining and transaction submission. Preserve the block and the diagnostic digest. | Issue a compensating mint. The faucet cannot mint. |
| Monetary identity breaks (`outstanding` not equal to the UTXO sum) | Same as above. This is a stop condition. | Keep mining. |
| Deep reorganization | Record depth, both tips, and both work totals. A heavier valid chain is the rule. An unexpected reorg is an incident to explain, not automatically a bug. | Describe a confirmation count as final. |
| Wallet or `p2p.key` copied somewhere it should not be | Stop using that wallet and that peer identity. Move funds with a new wallet if the network is still trusted. Generate a new data directory for a new peer key. | Paste the key into a log, ticket, or evidence file. |
| Faucet pays the wrong network or ignores its cap | Stop the faucet process. The lock and state file show what it already sent. | Raise the cap to hide the mistake. |
| A control, metrics, or API port is reachable off-box | Stop the process. Bind control to loopback. Metrics and the experimental API are forced to loopback by `controlBind`. P2P stays public only when `--listen-ip` says so. | Leave `docker-compose.yml` running. It is not the supported profile. |

Restart is appropriate after a clean shutdown, a resource limit that has been lifted, or a peer that came back. Restore from a stopped-node copy when startup refuses the directory and a known-good copy exists. There is no supported live backup.