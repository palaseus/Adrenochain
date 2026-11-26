#!/bin/bash
# Lightweight document-commitment checks.
# The default path does not mine a long history, open the endurance store,
# or start a node. distributed refuses to run while the endurance service
# is active and does not start separate hosts.
set -euo pipefail

ROOT="/media/genius/INTERNAL SSD/adreno-xv"
UNIT="adreno-24h-e70825d326bf.service"
MODE="${1:-light}"
export GOMODCACHE=/tmp/adreno-go/mod
export GOCACHE=/tmp/adreno-go/build
export GOTMPDIR=/tmp/adreno-go/tmp
export GOPATH=/tmp/adreno-go/gopath
export GOTOOLCHAIN=go1.26.11
export GOTELEMETRY=off
export GOMAXPROCS=2
export PATH="${HOME}/.local/bin:${PATH}"

active=0
if systemctl --user is-active --quiet "$UNIT"; then
  active=1
fi

cd "$ROOT"

light() {
  nice -n 19 go test ./pkg/doccommit/ -count=1 -timeout 180s -p 1
  nice -n 19 go test ./pkg/chain/ -count=1 -timeout 180s -p 1 -run 'TestDocumentProof'
  nice -n 19 go test ./cmd/doccommit/ -count=1 -timeout 180s -p 1
  python3 tools/protocolref/doccommit_ref.py --vectors pkg/doccommit/testdata/vectors.json
  echo "LIGHT_OK endurance_active=${active}"
  echo "ANCHOR_BLOCKED consensus_change=not_activated"
  echo "LEVEL2_NOT_CLAIMED LEVEL3_NOT_CLAIMED"
}

case "$MODE" in
  light)
    light
    echo "DISTRIBUTED_PREPARED_NOT_RUN"
    ;;
  distributed)
    if [[ "$active" == 1 ]]; then
      echo "PREPARED_NOT_RUN endurance service is active"
      echo "Do not open /tmp/adreno-tx-endurance.sM9lKh."
      echo "After it is inactive, on two disposable data directories that are not the endurance store:"
      echo "  go test ./pkg/chain/ -count=1 -timeout 180s -p 1 -run 'TestDocumentProofFollowsReorg|TestDocumentProofTwoChains'"
      echo "  doccommit canon --data-dir DIR_A --file DOC --proof BUNDLE --min-confirmations 0"
      echo "  doccommit canon --data-dir DIR_B --file DOC --proof BUNDLE --min-confirmations 0"
      echo "Reorganize one directory and run canon again. Expect displaced on that directory and member on the other."
      echo "That procedure was not started. Separate hosts were not started. In-process agreement is not LEVEL 3."
      exit 2
    fi
    echo "PREPARED_NOT_RUN separate hosts were not started"
    exit 2
    ;;
  *)
    echo "usage: qualify-doccommit.sh [light|distributed]" >&2
    exit 2
    ;;
esac
