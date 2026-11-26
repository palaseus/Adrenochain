> Continuation X status: [current report](CONTINUATION_X.md), [gates](RELEASE_QUALIFICATION.md), [four-hour result](FOUR_HOUR_FINAL.md), [operator runbook](MULTI_HOST_RUNBOOK.md). Earlier checkpoint/status statements below retain their historical scope and are superseded for current readiness.

# Deployment

The supported private profile is operator-configured peers on a network the operator chooses. It is not permissionless global discovery.

## Native single host

Build with Go 1.26.11 (`toolchain go1.26.11`, language version in `go.mod` is 1.26.6). Caches and the exact flags are in `docs/hardening/PRIVATE_TESTNET_RUNBOOK.md`. The binary is `cmd/gochain`. Leave `--listen-ip` at `127.0.0.1` unless the host is isolated. Pass `--no-discovery` when mDNS must be off. Check the printed `NetworkDigest` against `018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4` for devnet. A custom retarget profile prints a different digest. That process must not be mixed with devnet peers.

Disk: the endurance scripts refuse to start below about 8 GB free on the root filesystem. The default data budget is 1 GiB and the default free-space floor is 64 MiB. A node that hits either limit keeps its committed tip and returns an operational error. Free space or raise `--data-budget-bytes`, then start the same data directory again.

Shutdown is SIGINT or SIGTERM. Restart the same `--data-dir`. Back up that directory, including `chainstate` and the 64-hex block files. Do not back up wallet keys into the source tree.

## Containers

The Dockerfile builds `cmd/gochain` with `golang:1.26.11-alpine` and runs as user `adrenochain`. The default command is:

```text
./adrenochain --data-dir /app/data --listen-ip 127.0.0.1 --no-discovery --network devnet
```

The health check requests `http://127.0.0.1:8081/health` from inside the container. Do not publish 8080, 8081, 9090, or 30303 on the host for a private test.

`docker-compose.yml` is not this profile. It publishes those ports and sets `GF_SECURITY_ADMIN_PASSWORD=admin`.

The local image tag used for the smoke test is `adrenochain:rc-vii`. The build and smoke results are filled in after the commands finish. Until that paragraph names an image ID and a passing smoke log, container deployment is not verified.

Isolated smoke, after the image exists, and without publishing ports:

```text
docker run -d --name adreno-rc-smoke \
  --network none \
  adrenochain:rc-vii
docker inspect --format '{{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{end}}' adreno-rc-smoke
docker stop adreno-rc-smoke
docker start adreno-rc-smoke
docker stop adreno-rc-smoke
docker rm adreno-rc-smoke
```

`--network none` still has loopback, so the in-container health check can run. It cannot reach another container. A multi-container private network is a separate experiment: a user-defined bridge, no published ports, `--listen-ip 0.0.0.0` only inside that bridge, and explicit peer multiaddrs. That experiment is not claimed here unless a later paragraph records it.

## Multi-host

Not run. Documentation of the shape is not a result.

## Remote CI

`.github/workflows/ci.yaml` pins Go 1.26.11 and fails the job on `go mod verify`, build, vet, tests, race, the distributed suite, govulncheck, fuzz, and the image build. Extended endurance is not a CI job. Remote CI is NOT_RUN until a run is actually observed. Do not push solely to trigger it.