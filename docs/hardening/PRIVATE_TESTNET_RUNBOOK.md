# Private testnet runbook

Local only. No public bind, no deployment, no asset transfer. The node binary is `cmd/gochain`. Control rejects any host other than `127.0.0.1`, `localhost`, or `::1`.

`/home` on this machine was nearly full during the module download. Point the Go caches at a filesystem with free space before building:

```text
export GOMODCACHE=/tmp/adreno-go/mod
export GOCACHE=/tmp/adreno-go/build
export GOTMPDIR=/tmp/adreno-go/tmp
export GOPATH=/tmp/adreno-go/gopath
export GOTOOLCHAIN=go1.26.11
export PATH="$HOME/.local/bin:$PATH"
```

Build and run one node from a data directory, not the repository root. The root `config/config.yaml` enables API, metrics, health, and file logging. The process working directory below is the data directory, so that file is not loaded. Peer listen stays on `127.0.0.1` unless `--listen-ip` is set.

```text
mkdir -p "$HOME/adreno-devnet/n0"
go build -o "$HOME/adreno-devnet/adrenochain" ./cmd/gochain
cd "$HOME/adreno-devnet/n0"
"$HOME/adreno-devnet/adrenochain" \
  --data-dir "$HOME/adreno-devnet/n0" \
  --port 0 \
  --listen-ip 127.0.0.1 \
  --control 127.0.0.1:0 \
  --no-discovery \
  --network devnet
```

Expect `NetworkDigest: 018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4` and `ADRENO_PEER` to contain `/ip4/127.0.0.1/`. A second node uses its own `--data-dir`. Connect with `POST /v1/connect` and `{"addr":"<ADRENO_PEER>"}`. Mine with `POST /v1/mining` and `{"enabled":true}`. Read `GET /v1/diagnostic`.

`scripts/devnet-endurance.sh` runs three nodes. `ADRENO_ENDURANCE_SECONDS=0` stops at the first matching tip. A positive value turns node 0 mining back on for that window, disconnects node 2 from 30s to 50s, restarts node 1 at 90s, and writes `artifacts/hardening/verification/endurance/metrics.csv`. Mining stops for the last 20 seconds (5 seconds when the window is under 40) so the three tips can settle. A window of at least 60 seconds fails if height does not advance past the match. The script also starts an isolated `--network custom --difficulty-factor 4` process and requires its NetworkDigest to differ. It does not connect that process to the devnet.

```text
ADRENO_ENDURANCE_SECONDS=600 bash scripts/devnet-endurance.sh
ADRENO_ENDURANCE_SECONDS=3600 bash scripts/devnet-endurance.sh
```

The mining-only script does not submit a signed user transaction and does not record a competing tip. Its 600-second log is `artifacts/hardening/verification/endurance/endurance-600s.log`. `ADRENO_ENDURANCE_SECONDS=3600 bash scripts/devnet-endurance.sh` is `ONE_HOUR_ENDURANCE: NOT_RUN`.

## Transactional endurance

`scripts/devnet-tx-endurance.sh` is a separate custom-profile run. It does not change devnet. It checks that the root filesystem has at least 8,000,000 KB free, builds `cmd/gochain` and `cmd/devnet-txwork`, creates two disposable wallets, mines to wallet 0's public-key hash, and cross-connects three `--no-discovery` nodes. The workload posts signed transactions to `POST /v1/transaction`. Rejected responses are not counted as accepted.

```text
df -k --output=avail /
ADRENO_ENDURANCE_SECONDS=90 ADRENO_TX_MIN_CONFIRMED=1 bash scripts/devnet-tx-endurance.sh
ADRENO_ENDURANCE_SECONDS=600 ADRENO_TX_MIN_CONFIRMED=20 bash scripts/devnet-tx-endurance.sh
ADRENO_ENDURANCE_SECONDS=3600 ADRENO_TX_MIN_CONFIRMED=20 bash scripts/devnet-tx-endurance.sh
```

The 90-second command was executed (`tx-smoke-90s.log`). The 600-second command was executed (`tx-endurance.log`, `STEADY_ELAPSED 600s`, 136 confirmed). The 3600-second command is `ONE_HOUR_ENDURANCE: NOT_RUN`. Do not add the smoke and the 600-second log together and call that an hour.

The script stops its process groups on exit. Wallet keys stay in the temp directory it prints and are not copied into `artifacts/`.

Do not delete a data directory to change networks. A store whose genesis does not commit the requested NetworkDigest fails closed.
