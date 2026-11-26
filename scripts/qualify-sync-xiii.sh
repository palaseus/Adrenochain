#!/bin/bash
# XIII qualification harness.
# smoke executes frame, budget, and page-rejection tests, plus one bounded
# native pagination run. The native run covers a real chain history, a
# bounded page, restart, a substitute peer, and fork choice.
# Histories at 9999 blocks and above are not part of smoke.
# history N mines native blocks through cmd/syncqualify and is refused
# while the endurance service is active. Refusal is not a pass.
set -euo pipefail

ROOT="/tmp/adreno-xiii"
UNIT="adreno-24h-e70825d326bf.service"
MODE="${1:-smoke}"
RUN_ID="xiii-$(date -u +%Y%m%dT%H%M%SZ)-$$"
export GOMODCACHE=/tmp/adreno-go/mod
export GOCACHE=/tmp/adreno-go/build
export GOTMPDIR=/tmp/adreno-go/tmp
export GOPATH=/tmp/adreno-go/gopath
export GOTOOLCHAIN=go1.26.11
export GOTELEMETRY=off
export GOMAXPROCS=2
export CGO_ENABLED=0
export GOFLAGS=-buildvcs=false

active=0
if systemctl --user is-active --quiet "$UNIT"; then
  active=1
fi

refuse() {
  case "$1" in
    /|/tmp|/home|/home/genius|/var|/usr|*adreno-tx-endurance*|*sM9lKh*)
      echo "refusing unsafe path" >&2
      exit 2
      ;;
  esac
}

owned=""
cleanup() {
  if [[ -n "${owned}" && -d "${owned}" ]]; then
    rm -rf "${owned}"
  fi
}
trap cleanup EXIT

cd "$ROOT"
HEAD="$(git rev-parse HEAD)"
echo "run_id=${RUN_ID}"
echo "source=${HEAD}"
echo "workspace=${ROOT}"
echo "endurance_active=${active}"
echo "profile_diff=devnet isolated chain; not the endurance digest; not a 10000-block native history"

case "$MODE" in
  smoke)
    nice -n 19 go test ./pkg/sync/ -count=1 -timeout 180s -p 1 \
      -run 'TestRequestFrameMatchesIndependentVector|TestOversizedFrameIsRejectedBeforeTheBody|TestAggregateBudgetStopsALegalSecondRequest|TestWrongNetworkAndMissingAncestor|TestInvalidBlockKeepsValidatedPrefix|TestNativePaginationPeerAndFork'
    if [[ ! -f cmd/syncqualify/main.go ]]; then
      echo "BLOCKED history runner missing"
      exit 1
    fi
    owned="$(mktemp -d /tmp/adreno-xiii-build.XXXXXX)"
    refuse "$owned"
    nice -n 19 go build -buildvcs=false -o "${owned}/syncqualify" ./cmd/syncqualify
    echo "history_runner_sha256=$(sha256sum "${owned}/syncqualify" | awk '{print $1}')"
    echo "SMOKE_PASS"
    echo "SYNC_PACKAGE_EXERCISED frame, budget, native pagination, peer substitution, and fork choice"
    echo "HISTORY_RUNNER_UNCHANGED it mines with AddBlock and does not paginate, substitute a peer, or choose a fork"
    echo "PREPARED_NOT_RUN native histories 9999 10000 10001 10301 25000 100000"
    echo "smoke mines a few difficulty-1 blocks; it is not a 10000-block synchronization"
    ;;
  history)
    n="${2:-}"
    case "$n" in
      9999|10000|10001|10301|25000|100000) ;;
      *)
        echo "usage: qualify-sync-xiii.sh history {9999|10000|10001|10301|25000|100000}" >&2
        exit 2
        ;;
    esac
    if [[ "$active" -eq 1 ]]; then
      echo "PREPARED_NOT_RUN endurance active; native history ${n} was not started"
      echo "HARNESS_IMPLEMENTED"
      exit 2
    fi
    owned="$(mktemp -d /tmp/adreno-xiii-hist.XXXXXX)"
    refuse "$owned"
    bin="${owned}/syncqualify"
    nice -n 19 go build -buildvcs=false -o "$bin" ./cmd/syncqualify
    echo "binary_sha256=$(sha256sum "$bin" | awk '{print $1}')"
    nice -n 19 "$bin" --blocks "$n" --dir "${owned}/chain" --profile "history-${n}" --max-disk-bytes $((512 * 1024 * 1024))
    echo "PASS native_history=${n}"
    ;;
  *)
    echo "usage: qualify-sync-xiii.sh [smoke|history N]" >&2
    exit 2
    ;;
esac
