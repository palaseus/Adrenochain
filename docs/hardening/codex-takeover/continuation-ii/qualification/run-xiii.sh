#!/usr/bin/env bash
set -eu
q="$(cd "$(dirname "$0")" && pwd)"
w="$(cat /tmp/adreno-continuation-work)"
export ADRENO_OWNER_HOST_RECORD="$q/host-supervisor.json"
export ADRENO_XIII_MANIFEST="${ADRENO_XIII_MANIFEST:-$q/../MANIFEST.json}"
export ADRENO_XIII_BINARY="${ADRENO_XIII_BINARY:-$w/gochain-xiii-replay}"
export ADRENO_V1_REFERENCE="$w/stage/tools/protocolref/v1store.py"
export PYTHONDONTWRITEBYTECODE=1
exec /usr/bin/time -v -o "$2.resources.txt" python3 "$q/xiii_receiver.py" run "$1" "$2" --reuse-senders "$3"
