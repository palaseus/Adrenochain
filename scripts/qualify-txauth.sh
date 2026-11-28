#!/bin/bash
# Bounded XIX authorization checks. Does not open the endurance store,
# start a node, run the repository suite, or start a fuzz campaign.
set -euo pipefail

ROOT="/media/genius/INTERNAL SSD/adreno-xix"
UNIT="adreno-24h-e70825d326bf.service"
MODE="${1:-light}"
export GOMODCACHE=/tmp/adreno-go/mod
export GOCACHE=/tmp/adreno-go/build
export GOTMPDIR=/tmp/adreno-go/tmp
export GOPATH=/tmp/adreno-go/gopath
export GOTOOLCHAIN=go1.26.11
export GOTELEMETRY=off
export GOMAXPROCS=2
export CGO_ENABLED=0

active=0
if systemctl --user is-active --quiet "$UNIT"; then
  active=1
fi
cd "$ROOT"

case "$MODE" in
  light)
    nice -n 19 go test ./pkg/txv2/ ./pkg/txauth/ -count=1 -timeout 240s -p 1
    nice -n 19 go test ./pkg/pqauth/ -count=1 -timeout 240s -p 1 -skip 'TestBoundedCost'
    nice -n 19 go test ./pkg/crypto/pqc/ ./pkg/zk/ ./pkg/governance/ ./pkg/governance/delegated/ ./pkg/governance/quadratic/ ./pkg/privacy/defi/ ./pkg/privacy/pools/ ./pkg/layer2/rollups/ -count=1 -timeout 180s -p 1
    nice -n 19 go test ./pkg/security/ -count=1 -timeout 180s -p 1 -run 'TestGetAlgorithmInfo|TestGenerateKeyPair|TestSignAndVerify|TestOtherPublicOperationsRefuse|TestGetRecommendedAlgorithms|TestGetAlgorithmSecurityLevel|TestIsPostQuantum|TestKeyPairProperties|TestInvalidAlgorithm|TestZK'
    python3 tools/protocolref/txv2_ref.py
    python3 tools/protocolref/txauth_ref.py
    echo "LIGHT_OK endurance_active=${active}"
    echo "NATIVE_V2_NOT_ACTIVATED"
    echo "LEVEL2_NOT_CLAIMED"
    echo "FUZZ_CAMPAIGN_PREPARED_NOT_RUN"
    ;;
  distributed)
    echo "PREPARED_NOT_RUN"
    if [[ "$active" == 1 ]]; then
      echo "endurance service is active"
    fi
    echo "Do not open /tmp/adreno-tx-endurance.sM9lKh."
    echo "txauth is not wired into cmd/gochain."
    exit 2
    ;;
  *)
    echo "usage: qualify-txauth.sh [light|distributed]" >&2
    exit 2
    ;;
esac
