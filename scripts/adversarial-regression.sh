#!/usr/bin/env bash
# Monitor all filesystems used by this run, including caches and evidence.
script_path=$(readlink -f "$0")
if [ "${ADRENO_RESOURCE_GUARDED:-}" != "$script_path" ]; then
  export ADRENO_RESOURCE_GUARDED="$script_path"
  exec python3 "$(dirname "$script_path")/resource-guard.py" bash "$script_path" "$@"
fi
# Local adversarial and distributed regression. Child node binaries are not
# race-instrumented unless this script is invoked under go test -race or
# ADRENOCHAIN_RACE_NODES=1 is set in the environment.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
exec go test ./tests/dist/ -count=1 -timeout 30m -run 'TestDistributedNativeNodes|TestAdversarialWorkSync|TestNetworkProfile' "$@"
