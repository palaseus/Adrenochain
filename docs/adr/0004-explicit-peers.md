# ADR 0004: Supported nodes dial explicit peers and do not run a Kademlia DHT

## Status

Accepted. Not deployed. Included in the continuation VI checkpoint.

## Context

GO-2024-3218 affects `github.com/libp2p/go-libp2p-kad-dht` v0.43.1. The Go vulnerability database lists no fixed version. The previous native node constructed that DHT from `pkg/net`. A private testnet with a fixed operator peer set does not need permissionless Kademlia discovery.

The alternatives were:

- A. Remove Kademlia from the supported node so the module is not required and not linked.
- B. Keep the code behind an experimental build tag that the supported executable does not use.
- C. Replace it with another discovery protocol.
- D. Keep it and document residual risk.

A build tag would still leave the source in the repository. A runtime flag that left the package linked would not clear a binary scan. A replacement discovery protocol is more machinery than a three-node testnet needs. A custom DHT is not justified.

## Decision

Option A.

- `pkg/net` does not import `go-libp2p-kad-dht`. It does not call `dht.New`.
- `go.mod` has no requirement on that module after `go mod tidy`.
- libp2p, Noise, GossipSub, and the work-sync protocol stay.
- Bootstrap is the configured multiaddr list. mDNS remains an optional link-local extra and is off when `--no-discovery` is set.
- The private-testnet profile is expected to pass `--no-discovery` and to list more than one peer.

## Consequences

Symbol and binary `govulncheck` runs after the removal, with govulncheck v1.10.0 and the database timestamp `2026-11-24T15:56:00Z`, both exited 0. Reports: `artifacts/hardening/verification/govulncheck-vi.txt` and `govulncheck-binary-vi.txt`. The scanned binary SHA-256 is `2c3b72e25f544a59e3f7e6a9e09704fe64f64a98e333ab9b5acac927410ea6f8`. A later rebuild of the same `cmd/gochain` sources can have a different hash. The finding is absent because the module is gone, not because a scanner ignore was added.

`klauspost/compress` is also not imported. The `replace` that forced v1.20.3 was removed. `go mod why` reports that the main module does not need that package. The symbol scan did not report GO-2026-6865.

Connectivity now depends on the operator's peer list. That is an availability assumption, not a consensus rule. See `docs/hardening/NETWORK_DISCOVERY.md`.
