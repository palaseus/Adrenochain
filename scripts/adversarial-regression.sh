#!/usr/bin/env bash
# Local adversarial and distributed regression. Child node binaries are not
# race-instrumented unless this script is invoked under go test -race or
# ADRENOCHAIN_RACE_NODES=1 is set in the environment.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
exec go test ./tests/dist/ -count=1 -timeout 30m -run 'TestDistributedNativeNodes|TestAdversarialWorkSync|TestNetworkProfile' "$@"
