#!/usr/bin/env bash
# Monitor all filesystems used by this run, including caches and evidence.
script_path=$(readlink -f "$0")
if [ "${ADRENO_RESOURCE_GUARDED:-}" != "$script_path" ]; then
  export ADRENO_RESOURCE_GUARDED="$script_path"
  exec python3 "$(dirname "$script_path")/resource-guard.py" bash "$script_path" "$@"
fi
# Bounded local resource-pressure check for one operator-configured node.
# It does not claim denial-of-service resistance and it does not open a public port.
set -euo pipefail
export PATH="$HOME/.local/bin:$PATH"
export GOMODCACHE="${GOMODCACHE:-/tmp/adreno-go/mod}"
export GOCACHE="${GOCACHE:-/tmp/adreno-go/build}"
export GOTMPDIR="${GOTMPDIR:-/tmp/adreno-go/tmp}"
export GOPATH="${GOPATH:-/tmp/adreno-go/gopath}"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.11}"
export GOTELEMETRY=off
mkdir -p "$GOMODCACHE" "$GOCACHE" "$GOTMPDIR" "$GOPATH"

root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d /tmp/adreno-resource.XXXXXX)
log=$work/run.log
fail=0
pid=""
note() { echo "$*" | tee -a "$log"; }
cleanup() {
  if [ -n "${pid}" ]; then
    kill -TERM -"$pid" 2>/dev/null || kill -TERM "$pid" 2>/dev/null || true
    sleep 1
    kill -KILL -"$pid" 2>/dev/null || true
  fi
  if [ -f "$log" ]; then
    mkdir -p "$root/artifacts/hardening/verification/$(basename "$work")"
    cp "$log" "$root/artifacts/hardening/verification/$(basename "$work")/resource-pressure.log" || true
  fi
}
trap cleanup EXIT

note "START $(date -Iseconds) dir=$work"
( cd "$root" && go build -o "$work/adrenochain" ./cmd/gochain )
dir=$work/node
mkdir -p "$dir"

start_node() {
  local budget=$1
  local stdout=$2
  setsid "$work/adrenochain" \
    --data-dir "$dir" \
    --data-budget-bytes "$budget" \
    --min-free-bytes 0 \
    --port 0 \
    --control 127.0.0.1:0 \
    --no-discovery \
    --network custom \
    --difficulty-factor 4 \
    --retarget-interval 1000 \
    --target-block-time 10s \
    --mine-interval 50ms \
    >"$stdout" 2>"$dir/stderr.log" &
  pid=$!
  local ready=""
  for _ in $(seq 1 80); do
    if grep -q '^ADRENO_READY ' "$stdout" 2>/dev/null; then
      ready=$(grep '^ADRENO_READY ' "$stdout" | head -n 1)
      break
    fi
    sleep 0.25
  done
  if [ -z "$ready" ]; then
    note "FAILED node did not become ready"
    exit 1
  fi
  control=$(printf '%s\n' "$ready" | sed -n 's/.*control=//p')
  case "$control" in
    127.0.0.1:*) ;;
    *) note "FAILED control is not loopback: $control"; exit 1 ;;
  esac
  note "NODE control=$control budget=$budget pid=$pid"
}

stop_node() {
  if [ -n "${pid}" ]; then
    kill -TERM -"$pid" 2>/dev/null || true
    sleep 1
    kill -KILL -"$pid" 2>/dev/null || true
    pid=""
  fi
}

block_files() {
  find "$dir" -maxdepth 1 -type f -regextype posix-extended -regex '.*/[0-9a-f]{64}$' -printf '%f %s\n' | sort
}

start_node 0 "$dir/stdout.log"
curl -fsS -m 10 -X POST "http://${control}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}' >/dev/null
height=0
deadline=$((SECONDS + 90))
while [ "$SECONDS" -lt "$deadline" ]; do
  height=$(curl -fsS -m 5 "http://${control}/v1/diagnostic" | jq -r .height)
  if [ "$height" -ge 6 ]; then break; fi
  sleep 0.3
done
curl -fsS -m 10 -X POST "http://${control}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}' >/dev/null
if [ "$height" -lt 6 ]; then
  note "FAILED height $height before pressure"
  exit 1
fi
tip=$(curl -fsS -m 5 "http://${control}/v1/diagnostic" | jq -r .tip)
before=$(block_files)
before_bytes=$(printf '%s\n' "$before" | awk '{s+=$2} END {print s+0}')
note "BASE height=$height tip=$tip block_bytes=$before_bytes"
body=$(cat "$dir/$tip")
dup_ok=0
dup_reject=0
for _ in $(seq 1 80); do
  code=$(curl -sS -m 10 -o "$work/dup.json" -w '%{http_code}' -X POST "http://${control}/v1/block" -H 'Content-Type: application/json' --data-binary @"$dir/$tip" || echo 000)
  if [ "$code" = "200" ]; then dup_ok=$((dup_ok + 1)); else dup_reject=$((dup_reject + 1)); fi
done
after=$(block_files)
if [ "$before" != "$after" ]; then
  note "FAILED duplicate submissions changed the block-file set"
  fail=1
fi
note "DUPLICATES http200=$dup_ok other=$dup_reject"
invalid=0
for _ in $(seq 1 40); do
  code=$(curl -sS -m 10 -o /dev/null -w '%{http_code}' -X POST "http://${control}/v1/block" -H 'Content-Type: application/json' --data '{"header":null}' || echo 000)
  if [ "$code" != "200" ]; then invalid=$((invalid + 1)); fi
done
python3 -c 'import sys; open(sys.argv[1],"w").write("a"*3000000)' "$work/over.bin"
over=$(curl -sS -m 10 -o /dev/null -w '%{http_code}' -X POST "http://${control}/v1/block" -H 'Content-Type: application/json' --data-binary @"$work/over.bin" || echo 000)
after_invalid=$(block_files)
if [ "$before" != "$after_invalid" ]; then
  note "FAILED invalid submissions created block files"
  fail=1
fi
diag=$(curl -fsS -m 5 "http://${control}/v1/diagnostic")
rss=$(awk '/VmRSS/ {print $2}' "/proc/$pid/status")
fds=$(find "/proc/$pid/fd" -maxdepth 1 -type l 2>/dev/null | wc -l)
note "INVALID rejected=$invalid oversized_http=$over rss_kb=$rss fds=$fds goroutines=$(jq -r .goroutines <<<"$diag") tip_still=$(jq -r .tip <<<"$diag")"
if [ "$(jq -r .tip <<<"$diag")" != "$tip" ]; then
  note "FAILED tip moved during duplicate and invalid submissions"
  fail=1
fi
stop_node
# Budget the persisted block bodies only. Chain state and logs are already
# in the directory, so a new body cannot fit. A budget equal to the whole
# directory is too loose: restart truncates the log and frees that space.
used=$(block_files | awk '{s+=$2} END {print s+0}')
if [ "$used" -lt 1 ]; then
  note "FAILED no persisted block bodies"
  exit 1
fi
note "RESTART_TIGHT budget=$used"
start_node "$used" "$dir/stdout-tight.log"
curl -fsS -m 10 -X POST "http://${control}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}' >/dev/null
sleep 12
tight=$(curl -fsS -m 5 "http://${control}/v1/diagnostic")
tight_height=$(jq -r .height <<<"$tight")
tight_tip=$(jq -r .tip <<<"$tight")
capacity_lines=$(grep -c 'operational storage capacity' "$dir/stderr.log" || true)
note "TIGHT height=$tight_height tip=$tight_tip capacity_lines=$capacity_lines"
if [ "$tight_height" != "$height" ] || [ "$tight_tip" != "$tip" ]; then
  note "FAILED tight budget changed the committed tip"
  fail=1
fi
if [ "$capacity_lines" -lt 1 ]; then
  note "FAILED tight budget produced no operational capacity alert"
  fail=1
fi
kept=$(block_files)
if [ "$before" != "$kept" ]; then
  note "FAILED tight budget changed persisted block files"
  fail=1
fi
stop_node
note "RESTART_OPEN budget=0"
start_node 0 "$dir/stdout-open.log"
curl -fsS -m 10 -X POST "http://${control}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}' >/dev/null
open_height=$height
deadline=$((SECONDS + 90))
while [ "$SECONDS" -lt "$deadline" ]; do
  open_height=$(curl -fsS -m 5 "http://${control}/v1/diagnostic" | jq -r .height)
  if [ "$open_height" -ge $((height + 2)) ]; then break; fi
  sleep 0.3
done
curl -fsS -m 10 -X POST "http://${control}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}' >/dev/null
open_tip=$(curl -fsS -m 5 "http://${control}/v1/diagnostic" | jq -r .tip)
note "RESUME height=$open_height tip=$open_tip previous=$tip"
if [ "$open_height" -lt $((height + 2)) ]; then
  note "FAILED mining did not resume after the budget was lifted"
  fail=1
fi
if ! block_files | awk '{print $1}' | grep -qx "$tip"; then
  note "FAILED the previous canonical block file was removed"
  fail=1
fi
stop_node
if [ "$fail" -ne 0 ]; then
  note "FAIL dir=$work"
  exit 1
fi
note "PASS dir=$work"
exit 0
