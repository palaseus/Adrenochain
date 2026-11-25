# ADR 0003: Build the native node with Go 1.26.11

## Status

Accepted. Not deployed. Included in the continuation VI checkpoint.

## Context

The module previously declared `go 1.23.8` and `toolchain go1.23.12`. The Dockerfile used `golang:1.23-alpine`. Go 1.25 is outside the two-most-recent-major support window checked on 2026-11-24. Go 1.26's newest patch that day was go1.26.11 (2026-11-10). Go 1.27.4 was also current. A dependency set that includes `github.com/klauspost/compress` v1.20.x and current libp2p majors requires a Go 1.25 or newer language version.

The previous `replace` forced `klauspost/compress` v1.15.15. That pin predates the GO-2026-6865 fix in v1.20.2.

## Decision

- `go 1.26.6` is the language line selected by the module graph. `toolchain go1.26.11` is the toolchain.
- The Dockerfile builder image is `golang:1.26.11-alpine`. That tag was not pulled in this session.
- CI `.github/workflows/ci.yaml` now pins `go-version: "1.26.11"` because `go-version-file` would select the language line 1.26.6. The job timeout is 90 minutes, `go test` uses 30 minutes, and the race job uses 40 minutes. The workflow was edited locally and was not executed on a remote runner.
- libp2p that remains is `go-libp2p` v0.52.0, `go-libp2p-pubsub` v0.19.0, `quic-go` v0.64.1, `webtransport-go` v0.13.0, `pion/dtls/v3` v3.1.4, `gorilla/websocket` pseudo-version `v1.5.4-0.20240701034025-d67f41855da4`, `otel/trace` v1.47.0. `go-libp2p-kad-dht` v0.43.1 was removed after this toolchain move. ADR 0004. It is not a current dependency.
- `pion/dtls/v2` is no longer in the module graph.
- `klauspost/compress` is not imported by this module. The later VI pass removed the v1.20.3 replace after `go mod why` reported that the main module does not need the package. kad-dht was removed in ADR 0004. Prometheus and viper still mention compress in the module graph. The VI symbol scan did not report GO-2026-6865.
- Go 1.27 was not selected. The native code does not need its language changes.

## Consequences

The supported node does not construct a Kademlia DHT. The earlier note that `dht.New` no longer takes a context describes the library version that was removed. Frozen sighash `b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a` and state digest `64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203` were re-run on this toolchain and passed. A devnet process printed NetworkDigest `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4`. An earlier unmined custom profile printed `1cc11a859d5237d72aa1fab8aa2e8eb2ca74ef7280dd815bb0e79564843098b9`. The mined transactional profile (factor 4, interval 2, target 10s) printed `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e`. Those custom digests are not the devnet constant.

The module cache for this session is `/tmp/adreno-go/mod` because `/home` had about 375MB free when the download was resumed. `GOMODCACHE` and `GOCACHE` must point at a filesystem with room, or `go build` will fill `/home` again.
