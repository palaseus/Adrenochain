# Supported peer discovery

Decision: ADR 0004. The supported native node does not construct or import a Kademlia DHT.

## What the node actually dials

`pkg/net.NewNetwork` builds a libp2p host with Noise, TCP, and WebSocket. GossipSub carries transactions. Block sync uses the work protocol `/adrenochain/work/1.0.0`.

Peer discovery on this path is one of:

- An explicit multiaddr, passed as `--peer` or posted to the loopback `/v1/connect` endpoint. `connectToBootstrapPeers` dials every configured address.
- Optional link-local mDNS (`EnableMDNS`, default true) under the service name `adrenochain-discovery`. `--no-discovery` skips mDNS. Explicit dials still run.

There is no DHT bootstrap, no provider routing, no content routing, and no Kademlia refresh. `github.com/libp2p/go-libp2p-kad-dht` is not a module requirement after `go mod tidy`. `go list -deps ./cmd/gochain` does not list it. A runtime flag that left the package linked would not have been treated as removal.

libp2p itself stays. This is not a replacement networking stack.

## Trust and availability

The supported private-testnet profile is operator-configured connectivity, not permissionless discovery.

- The operator chooses the peer set. A peer that is dialed is authenticated by the libp2p handshake, then subject to the existing network checks. Authentication is not the same thing as authorization to extend the canonical chain. Chain acceptance still depends on proof-of-work, cumulative work, and the shared NetworkDigest.
- One configured peer is a single point of operational failure for a node that has no other address. The endurance harness and the distributed tests dial every other node, so each process has two explicit peers.
- mDNS can add link-local peers the operator did not list. The measured runs pass `--no-discovery` and do not rely on it. A node that leaves mDNS on can accept a neighbor on the same broadcast domain.
- If every configured peer is down, the node keeps producing blocks locally and has nobody to sync with. Recovery is dialing a live peer again. The 600-second harness disconnects one node (`peers=0`), lets it mine, then dials the other two.

This is not decentralized peer discovery.

## What GO-2024-3218 was, and what it was not

GO-2024-3218 (CVE-2023-26248, GHSA-mqr9-hjr8-2m9w) is content censorship through Kademlia DHT abuse in `go-libp2p-kad-dht`. The Go vulnerability database lists no fixed version. The advisory's IPFS content-routing story does not, by itself, become currency counterfeiting or signature forgery. Adrenochain did not use the DHT for consensus validation or monetary authorization. The previous native node did construct a DHT for peer discovery, so a DHT-level eclipse or discovery failure could isolate a node from peers. Isolation can delay sync. It does not authorize a block.

Removal deletes that discovery path. It does not add a new censorship-resistance proof. An operator who lists only hostile peers can still be eclipsed. That is a property of the configured peer set.

## Experimental packages

`pkg/router` has its own mDNS helper and is not the native node. Research packages are not a second supported discovery stack. They are not linked into `cmd/gochain` except `pkg/security`, and that link is package init plus `cryptoRand`, not a DHT.

## Measured behavior after removal

A 90-second smoke on the custom profile (`difficulty-factor 4`, `retarget-interval 2`, `target-block-time 10s`, `--no-discovery`) started three loopback processes, cross-connected them, disconnected node 2 (`peers2=0`), observed two distinct tips, healed, restarted node 1, and converged. Log: `artifacts/hardening/verification/endurance/tx-smoke-90s.log`. The same profile then ran `STEADY_ELAPSED 600s` with the same connectivity model. Log: `artifacts/hardening/verification/endurance/tx-endurance.log`. Both used explicit dials. Neither used a DHT.

The same profile's NetworkDigest is `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e`. That is not the devnet digest. Devnet parameters were not changed to obtain it.
