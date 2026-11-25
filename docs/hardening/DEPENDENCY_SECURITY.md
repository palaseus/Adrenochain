# Dependency security

Scanned on 2026-11-24 after removing Kademlia from the supported node. The module line is `go 1.26.6` and `toolchain go1.26.11`. Toolchain decision: ADR 0003. Discovery decision: ADR 0004.

The pre-upgrade inventory remains `artifacts/hardening/verification/vulnerability-inventory.json` (go1.23.12, 12 affecting). The pre-removal inventory remains `vulnerability-inventory-v.json` (one affecting finding, GO-2024-3218). The current inventory is `vulnerability-inventory-vi.json`.

## Current scanner

`govulncheck` v1.10.0, Go go1.26.11, vulnerability database last modified `2026-11-24T15:56:00Z`.

Symbol scan of `./...` exited 0. Report: `artifacts/hardening/verification/govulncheck-vi.txt`.

```text
No vulnerabilities found.
```

Binary scan of `/tmp/adreno-go/gochain` (`govulncheck -mode binary`) exited 0. SHA-256 `2c3b72e25f544a59e3f7e6a9e09704fe64f64a98e333ab9b5acac927410ea6f8`. Report: `govulncheck-binary-vi.txt`. The same text: no vulnerabilities found.

That binary result is the supported native executable. It is not a claim that a future experimental import is clean, and it is not an independent audit. No scanner ignore was added. CI vulnerability checks were not removed.

## GO-2024-3218

| ID | Module | Previous version | Fixed in | Disposition |
| --- | --- | --- | --- | --- |
| GO-2024-3218 | `github.com/libp2p/go-libp2p-kad-dht` | v0.43.1 | none published | Removed. `pkg/net` does not import it. `go mod tidy` dropped the requirement. `go list -deps ./cmd/gochain` does not list it. |

The advisory is DHT content censorship. It is not, on the evidence in this repository, a currency-counterfeiting or signature-forgery bug. The native node no longer has that discovery path. See `NETWORK_DISCOVERY.md`.

## Compress

`go mod why github.com/klauspost/compress` reports that the main module does not need the package. The `replace` to v1.20.3 was removed. `go.mod` and `go.sum` contain no `klauspost/compress` line. The module graph still shows viper v1.17.0 requiring v1.17.0 and prometheus client_golang v1.25.0 requiring v1.20.1, and `go list -m` prints v1.20.1 when the module is queried. Nothing in this module imports it, and the symbol scan did not report GO-2026-6865. The replace stays off unless a later import makes that finding reachable.

## Closed by the upgrade

| ID | Previous module | Now |
| --- | --- | --- |
| GO-2026-6974 | `otel/trace` v1.35.0 | v1.47.0. Not reported. |
| GO-2026-6865 | `klauspost/compress` v1.15.15 replace | Not imported. The v1.20.3 replace was removed after `go mod why` showed the main module does not need the package. Not reported by the VI scan. |
| GO-2026-6278 | `gorilla/websocket` v1.5.3 | pseudo-version `v1.5.4-0.20240701034025-d67f41855da4`. Not reported. |
| GO-2026-6165 | `pion/dtls/v3` v3.0.6 | v3.1.4. Not reported. |
| GO-2026-6099, GO-2026-4488, GO-2026-4485, GO-2026-4483 | `webtransport-go` v0.9.0 | v0.13.0. Not reported. |
| GO-2026-5676, GO-2025-4233 | `quic-go` v0.54.0 | v0.64.1. Not reported. |
| GO-2026-4479 | `pion/dtls/v2` v2.2.12 | Module is not in the graph. Not reported. |

Effective modules after the removal tidy, from `go list -m` queries and `go mod graph`. There is no replace arrow.

```text
github.com/klauspost/compress v1.20.1
github.com/quic-go/quic-go v0.64.1
github.com/quic-go/webtransport-go v0.13.0
github.com/pion/dtls/v3 v3.1.4
github.com/gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4
go.opentelemetry.io/otel/trace v1.47.0
github.com/libp2p/go-libp2p v0.52.0
github.com/libp2p/go-libp2p-pubsub v0.19.0
```

`go-libp2p-kad-dht` is not a known dependency. `pion/dtls/v2` is not a known dependency. `go mod verify` exited 0 after the removal tidy. `go mod tidy` exited 0.

The native executable's known-affecting count at this scan is zero. A zero on this scan does not close Gate E by itself. Gate E later passed on the post-fix `go vet ./...` exit 0 and the full `go test ./... -race` exit 0. See `docs/hardening/PRIVATE_TESTNET_QUALIFICATION.md`.
