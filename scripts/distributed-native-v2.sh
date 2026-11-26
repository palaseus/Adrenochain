#!/usr/bin/env bash
# Native V2 distributed qualification.
# smoke starts three loopback processes. Other profiles do not start nodes.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
profile="${1:-smoke}"
bin="${2:?binary}"
run="${3:?run directory}"
exec python3 "$root/tools/qualify/dist_native_v2.py" "$profile" "$bin" "$run"
