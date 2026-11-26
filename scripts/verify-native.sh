#!/usr/bin/env bash
# Monitor all filesystems used by this run, including caches and evidence.
script_path=$(readlink -f "$0")
if [ "${ADRENO_RESOURCE_GUARDED:-}" != "$script_path" ]; then
  export ADRENO_RESOURCE_GUARDED="$script_path"
  exec python3 "$(dirname "$script_path")/resource-guard.py" bash "$script_path" "$@"
fi
# Fresh native verification. The script exits non-zero if any step exits non-zero.
# It does not stop at the first failure, so the log has every EXIT line.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
avail_kb=$(df -k --output=avail / | tail -1 | tr -dc '0-9')
echo "DISK_ROOT_AVAIL_KB=$avail_kb"
if [ "$avail_kb" -lt 8000000 ]; then
  echo "EXIT disk 1"
  exit 1
fi
log=${1:-$(mktemp -u /tmp/adreno-verify-native.XXXXXX.log)}
mkdir -p "$(dirname "$log")"
(set -o noclobber; : >"$log") || exit 1
fail=0
run() {
  local name=$1
  shift
  echo "BEGIN $name $(date -Iseconds)" | tee -a "$log"
  set +e
  "$@" >>"$log" 2>&1
  local code=$?
  set +e
  echo "EXIT $name $code" | tee -a "$log"
  if [ "$code" -ne 0 ] && [ "$fail" -eq 0 ]; then
    fail=$code
  fi
}
run mod_verify go mod verify
run build go build ./...
run vet go vet ./...
run test go test ./... -count=1 -timeout 30m -coverprofile="${log%.log}.coverage.out"
run race go test ./... -race -count=1 -timeout 40m
run fuzz_merkle go test -fuzz=FuzzMerkleRootCalculation ./pkg/block/ -fuzztime=20s
run fuzz_wire go test -fuzz=FuzzMalformedWireData ./pkg/block/ -fuzztime=20s
run fuzz_difficulty go test -fuzz=FuzzDifficultyCalculation ./pkg/consensus/ -fuzztime=20s
echo "SCRIPT_EXIT $fail" | tee -a "$log"
exit "$fail"
