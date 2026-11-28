#!/bin/bash
# XIV qualification wrapper. smoke delegates to the XIV harness, which
# executes crash phases and a 4-block population check. Longer histories
# stay refused while endurance is active. Refusal is not a pass.
# Schema 1 is a V1 ledger. It does not store Native V2 typed outputs.
set -euo pipefail

export GOFLAGS="${GOFLAGS:-} -buildvcs=false"
ROOT="/media/genius/INTERNAL SSD/adreno-xiv"
UNIT="adreno-24h-e70825d326bf.service"
MODE="${1:-smoke}"
RUN_ID="xiv-$(date -u +%Y%m%dT%H%M%SZ)-$$"
INNER="${ROOT}/scripts/qualify-txledger.sh"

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

cd "$ROOT"
HEAD="$(git rev-parse HEAD)"
echo "run_id=${RUN_ID}"
echo "source=${HEAD}"
echo "workspace=${ROOT}"
echo "endurance_active=${active}"
echo "schema=1"
echo "profile_diff=V1 file-store equivalence; not the endurance store; not V2 typed outputs"

case "$MODE" in
  smoke)
    refuse "$ROOT"
    bash "$INNER" smoke
    echo "SMOKE_PASS"
    echo "HARNESS_IMPLEMENTED crash phases and 4-block scale"
    echo "PREPARED_NOT_RUN 1000 10000 25000 100000 filesystem-full crash-inside-leveldb-write power-loss"
    echo "SIGKILL after Sync:true is process-crash evidence, not physical power loss"
    ;;
  scale)
    blocks="${2:-}"
    case "$blocks" in
      1000|10000|25000|100000) ;;
      *)
        echo "usage: qualify-ledger-xiv.sh scale {1000|10000|25000|100000}" >&2
        exit 2
        ;;
    esac
    if [[ "$active" -eq 1 ]]; then
      echo "PREPARED_NOT_RUN endurance active; scale ${blocks} was not started"
      echo "HARNESS_IMPLEMENTED"
      exit 2
    fi
    bash "$INNER" scale "$blocks" 64
    echo "PASS scale=${blocks}"
    ;;
  *)
    echo "usage: qualify-ledger-xiv.sh [smoke|scale N]" >&2
    exit 2
    ;;
esac
