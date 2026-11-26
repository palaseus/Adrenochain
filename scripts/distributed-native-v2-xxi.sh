#!/usr/bin/env bash
# XXI printed PREPARED_NOT_RUN. XXII runs the smoke through the executable harness.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
exec bash "$root/scripts/distributed-native-v2.sh" smoke "$@"
