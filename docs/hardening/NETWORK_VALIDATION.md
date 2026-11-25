# Network validation

Local multi-process runs are recorded in `docs/hardening/ADVERSARIAL_NETWORK_VALIDATION.md` and `docs/hardening/LEDGER.md`. They use `--no-discovery`, loopback addresses, and a data-directory working directory. They are not a public network and not an endurance run. M4's recorded libp2p negatives passed. M9 and M12 remain open.

`cmd/gochain` passes peer blocks to `Chain.AddBlock`, which validates them. Libp2p authentication is not block validation. That is source inspection only.

`TestIndependentNodesConvergeOnHeavierChain` uses two `Chain` values and two data directories in one process. No partition, delay, duplication, or peer restart was applied. Level for distributed convergence: not level 4.

A later harness should start separate `adrenochain` processes with distinct data directories and the same genesis. Do not point them at a public bootstrap list.
