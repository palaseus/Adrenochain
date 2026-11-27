# Long-history sync qualification

Status: **PREPARED_NOT_RUN**.

The active 24-hour endurance window is using the frozen executable. Do not run this qualification until that supervisor has exited and its processes are gone. These commands do not start the 24-hour job and they do not publish anything.

The synthetic paging fixture already passed at 9,999, 10,000, 10,001, and 10,301 blocks. That is not native validation, not libp2p, and not live mining. The version-2 unit tests show that a height of 10,001 is not rejected by a constant. They do not mine or transfer those histories.

## After the endurance window

```bash
export GOMODCACHE=/tmp/adreno-go/mod
export GOCACHE=/tmp/adreno-go/build
export GOTMPDIR=/tmp/adreno-go/tmp
export GOPATH=/tmp/adreno-go/gopath
export GOTOOLCHAIN=go1.26.11
export GOTELEMETRY=off
export PATH="$HOME/.local/bin:$PATH"
cd /tmp/adreno-xiii
nice -n 19 go test ./pkg/sync/ ./pkg/chain/ ./pkg/consensus/ -count=1 -timeout 45m
nice -n 19 go test ./... -race -count=1 -timeout 40m
nice -n 19 go test ./tests/dist/ -count=1 -timeout 30m
nice -n 19 go build -buildvcs=false -trimpath -o /tmp/adreno-xiii-bin ./cmd/gochain
sha256sum /tmp/adreno-xiii-bin
govulncheck -mode binary /tmp/adreno-xiii-bin
govulncheck ./...
```

Record the new executable SHA-256 separately from `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`. Do not copy the frozen qualification onto it.

## Histories still to build

Build deterministic native-valid histories, with proof-of-work and signatures satisfied, at 9,999, 10,000, 10,001, 10,301, and 25,000 blocks. Add 100,000 only when disk and the endurance window allow it. Keep synthetic pages, generated native blocks, libp2p transfer, and live mining in separate evidence files.

For each native history, measure a fresh join, a multi-page catch-up, an interrupted transfer, a process restart, resumption from a second peer, a moving server tip, a server reorganization, a shorter higher-work branch, one invalid block inside a page, and an incorrect advertised work value. Confirm the legacy protocol still reports an incomplete result above 10,000 blocks. Check the canonical tip, height, local work, difficulty, monetary supply, full UTXO state, and diagnostic digest. Replay the final monetary state with the existing independent tool. Record sync time, CPU, RSS, bytes, disk, restart time, and page count.

```bash
# Prints the prepared plan and does not generate histories.
bash /tmp/adreno-xiii/scripts/qualify-long-sync.sh
```

There is no generator command yet. Do not describe that absence as a completed run.
