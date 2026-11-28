#!/usr/bin/env bash
# Monitor all filesystems used by this run, including caches and evidence.
script_path=$(readlink -f "$0")
if [ "${ADRENO_RESOURCE_GUARDED:-}" != "$script_path" ]; then
  export ADRENO_RESOURCE_GUARDED="$script_path"
  exec python3 "$(dirname "$script_path")/resource-guard.py" bash "$script_path" "$@"
fi
# One verification pass for the current executable-source tree.
# Every stage prints its own EXIT line. A later stage still runs after an
# earlier failure. SCRIPT_EXIT is the first non-zero stage, or 0.
set -u
export PATH="$HOME/.local/bin:$PATH"
export GOMODCACHE="${GOMODCACHE:-/tmp/adreno-go/mod}"
export GOCACHE="${GOCACHE:-/tmp/adreno-go/build}"
export GOTMPDIR="${GOTMPDIR:-/tmp/adreno-go/tmp}"
export GOPATH="${GOPATH:-/tmp/adreno-go/gopath}"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.11}"
export GOTELEMETRY=off
mkdir -p "$GOMODCACHE" "$GOCACHE" "$GOTMPDIR" "$GOPATH/bin"

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
out=${1:-$(mktemp -u /tmp/adreno-verify.XXXXXX)}
mkdir "$out" || exit 1
out=$(cd "$out" && pwd) || exit 1
log=$out/verify.log
: >"$log"
: >"$out/exits.txt"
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
  echo "$name $code" >>"$out/exits.txt"
  if [ "$code" -ne 0 ] && [ "$fail" -eq 0 ]; then
    fail=$code
  fi
}

avail_kb=$(df -k --output=avail / | tail -1 | tr -dc '0-9')
echo "DISK_ROOT_AVAIL_KB=$avail_kb" | tee -a "$log"
if [ "$avail_kb" -lt 8000000 ]; then
  echo "EXIT disk 1" | tee -a "$log"
  echo "SCRIPT_EXIT 1" | tee -a "$log"
  exit 1
fi

python3 "$root/scripts/source-identity.py" >"$out/source-fingerprint.json"
echo "FINGERPRINT $(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["executable_sha256"])' "$out/source-fingerprint.json")" | tee -a "$log"

{
  echo "GO_VERSION $(go version)"
  go env GOVERSION GOTOOLCHAIN CGO_ENABLED GOFLAGS GOOS GOARCH
} | tee -a "$log"

run protocol_reference python3 tools/protocolref/adreno_ref.py
run mod_verify go mod verify
run build go build ./...
run vet go vet ./...
run test go test ./... -count=1 -timeout 30m -coverprofile="$out/coverage.out"
run cover go tool cover -func="$out/coverage.out"
run frozen go test ./pkg/block ./pkg/chain -run "Frozen|ProtocolVector" -count=1
run adversarial go test ./tests/dist -run TestAdversarialWorkSync -count=1 -timeout 5m
run race go test ./... -race -count=1 -timeout 40m
run fuzz_merkle go test -fuzz=FuzzMerkleRootCalculation ./pkg/block/ -fuzztime=20s
run fuzz_wire go test -fuzz=FuzzMalformedWireData ./pkg/block/ -fuzztime=20s
run fuzz_difficulty go test -fuzz=FuzzDifficultyCalculation ./pkg/consensus/ -fuzztime=20s
run dist env ADRENOCHAIN_RACE_NODES=1 ADRENOCHAIN_DIST_EVIDENCE="$out" go test ./tests/dist/ -count=1 -timeout 30m
run native_build go build -buildvcs=false -trimpath -o "$out/adrenochain" ./cmd/gochain
if [ -x "$out/adrenochain" ]; then
  sha256sum "$out/adrenochain" | tee "$out/binary.sha256" | tee -a "$log"
  go version -m "$out/adrenochain" >"$out/binary-version.txt" 2>&1 || true
fi
if ! command -v govulncheck >/dev/null 2>&1; then
  run govulncheck_install env GOBIN="$GOPATH/bin" go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
  export PATH="$GOPATH/bin:$PATH"
fi
run vuln_source govulncheck ./...
run vuln_binary govulncheck -mode binary "$out/adrenochain"
python3 "$root/scripts/source-identity.py" >"$out/source-fingerprint-after.json"
run source_unchanged python3 -c 'import json,sys; assert json.load(open(sys.argv[1]))["executable_sha256"] == json.load(open(sys.argv[2]))["executable_sha256"]' "$out/source-fingerprint.json" "$out/source-fingerprint-after.json"
echo "SCRIPT_EXIT $fail" | tee -a "$log"
exit "$fail"
