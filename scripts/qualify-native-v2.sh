#!/bin/bash
# Bounded Native V2 candidate checks.
# This script does not replace scripts/qualify-txauth.sh.
# light stays inside this worktree and does not open the endurance store.
# distributed is not implemented. Exit 2 is that fact, not a pass.
set -euo pipefail

ROOT="/media/genius/INTERNAL SSD/adreno-xx"
UNIT="adreno-24h-e70825d326bf.service"
MODE="${1:-light}"

export GOMODCACHE=/tmp/adreno-go/pkg/mod
export GOCACHE=/tmp/adreno-go/cache
export GOTMPDIR=/tmp/adreno-go/tmp
export GOPATH=/tmp/adreno-go
export GOTOOLCHAIN=go1.26.11
export GOTELEMETRY=off
export GOMAXPROCS=2
export CGO_ENABLED=0
export GOFLAGS=-buildvcs=false

active=0
if systemctl --user is-active --quiet "$UNIT"; then
  active=1
fi

cd "$ROOT"
echo "workspace=${ROOT}"
echo "source=$(git rev-parse HEAD)"
echo "endurance_active=${active}"
echo "profile=native-v2 experimental; not the frozen devnet; not an external deployment"

case "$MODE" in
  light)
    nice -n 19 go test -count=1 -timeout 180s -p 1 \
      ./pkg/txv2/ ./pkg/nativev2/ ./pkg/txauth/ ./pkg/doccommit/ ./pkg/pqauth/ \
      -skip 'TestBoundedCost'
    nice -n 19 go test -count=1 -timeout 180s -p 1 \
      ./pkg/chain/ ./pkg/block/ ./pkg/utxo/ ./pkg/mempool/ \
      -run 'TestNativeV2|TestForkChoiceReorganizesToGreaterWork|TestEqualWorkKeepsFirstCanonicalChain|TestCanonical|TestValidateTransactionComprehensive$'
    python3 tools/protocolref/txv2_ref.py
    echo "PYTHON_LINE_NATIVE_V2_NOT_ACTIVATED is the XVIII reference status string"
    echo "GO_ADD_BLOCK_TESTS are the native acceptance evidence in this worktree"
    echo "LIGHT_OK"
    echo "SPEC_NOT_FROZEN"
    echo "LEVEL3_NOT_CLAIMED"
    echo "PRODUCTION_NOT_ESTABLISHED"
    ;;
  distributed)
    echo "NOT_IMPLEMENTED separate processes, separate data directories, P2P connections, relay, and convergence"
    echo "in-process chain objects are not distributed evidence"
    exit 2
    ;;
  *)
    echo "usage: qualify-native-v2.sh [light|distributed]" >&2
    exit 2
    ;;
esac
