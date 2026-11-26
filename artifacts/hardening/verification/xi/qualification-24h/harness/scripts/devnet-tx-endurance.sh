#!/usr/bin/env bash
# Monitor all filesystems used by this run, including caches and evidence.
script_path=$(readlink -f "$0")
if [ "${ADRENO_RESOURCE_GUARDED:-}" != "$script_path" ]; then
  export ADRENO_RESOURCE_GUARDED="$script_path"
  exec python3 "$(dirname "$script_path")/resource-guard.py" bash "$script_path" "$@"
fi
# Transactional endurance for a local custom network.
# Three loopback processes, explicit peers, no Kademlia DHT.
# ADRENO_ENDURANCE_SECONDS is the steady measurement window (default 600).
# Duration uses /proc/uptime, which is monotonic. Wall clock is logged separately.
# The script exits non-zero when a required stage fails.
set -Eeuo pipefail
export PATH="$HOME/.local/bin:$PATH"
export GOMODCACHE="${GOMODCACHE:-/tmp/adreno-go/mod}"
export GOCACHE="${GOCACHE:-/tmp/adreno-go/build}"
export GOTMPDIR="${GOTMPDIR:-/tmp/adreno-go/tmp}"
export GOPATH="${GOPATH:-/tmp/adreno-go/gopath}"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.11}"
export GOTELEMETRY=off
mkdir -p "$GOMODCACHE" "$GOCACHE" "$GOTMPDIR" "$GOPATH"

steady_seconds="${ADRENO_ENDURANCE_SECONDS:-600}"
if [ -n "${ADRENO_TX_MIN_CONFIRMED:-}" ]; then
  min_confirmed="$ADRENO_TX_MIN_CONFIRMED"
elif [ "$steady_seconds" -ge 3600 ]; then
  min_confirmed=100
else
  min_confirmed=20
fi
drain_seconds="${ADRENO_DRAIN_SECONDS:-90}"
tx_every="${ADRENO_TX_EVERY:-2s}"
tx_amount="${ADRENO_TX_AMOUNT:-1000}"
tx_fee="${ADRENO_TX_FEE:-546}"
tx_seed="${ADRENO_TX_SEED:-20261124}"
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d /tmp/adreno-tx-endurance.XXXXXX)
log=$work/run.log
metrics=$work/metrics.csv
fail=0
pids=()
controls=()
peers=()
tx_pid=""

mono() { awk '{print int($1)}' /proc/uptime; }
note() { echo "$*" | tee -a "$log"; }
require_disk() {
  local avail_kb
  avail_kb=$(df -k --output=avail / | tail -1 | tr -dc '0-9')
  note "DISK_ROOT_AVAIL_KB=$avail_kb"
  if [ "$avail_kb" -lt 8000000 ]; then
    note "FAILED disk: root has ${avail_kb}KB, need 8000000KB"
    exit 1
  fi
}
cleanup() {
  local exit_status=$?
  trap - ERR INT TERM
  set +e
  if [ "$exit_status" -ne 0 ]; then
    note "INCOMPLETE exit=$exit_status; preserving final observations before shutdown" || true
    if [ -n "${tx_pid}" ]; then
      kill -TERM -"$tx_pid" 2>/dev/null || kill -TERM "$tx_pid" 2>/dev/null || true
      wait "$tx_pid" 2>/dev/null || true
      tx_pid=""
    fi
    for i in 0 1 2; do
      if [ -n "${controls[$i]:-}" ]; then
        curl -fsS -m 1 -X POST "http://${controls[$i]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}' >/dev/null 2>&1 || true
      fi
    done
    for i in 0 1 2; do
      if [ -n "${controls[$i]:-}" ]; then
        curl -fsS -m 1 "http://${controls[$i]}/v1/diagnostic" >"$work/exit-node$i.json" 2>"$work/exit-node$i.err" || true
      fi
    done
    if jq -e '.network and .tip' "$work/exit-node0.json" >/dev/null 2>&1; then
      cp "$work/exit-node0.json" "$work/final-node0.json"
    fi
  fi
  printf '{"exit_status":%s,"completed":%s}\n' "$exit_status" "$([ "$exit_status" = 0 ] && echo true || echo false)" >"$work/exit-status.json"
  if [ -n "${tx_pid}" ]; then
    kill -TERM -"$tx_pid" 2>/dev/null || kill -TERM "$tx_pid" 2>/dev/null || true
  fi
  local pid
  for pid in "${pids[@]:-}"; do
    kill -TERM -"$pid" 2>/dev/null || true
  done
  sleep 1
  for pid in "${pids[@]:-}"; do
    kill -KILL -"$pid" 2>/dev/null || true
  done
  local cleanup_failed=0
  for pid in "${pids[@]:-}"; do
    wait "$pid" 2>/dev/null || true
    if kill -0 "$pid" 2>/dev/null; then cleanup_failed=1; fi
  done
  if [ -n "${tx_pid}" ]; then
    kill -KILL -"$tx_pid" 2>/dev/null || true
    wait "$tx_pid" 2>/dev/null || true
    if kill -0 "$tx_pid" 2>/dev/null; then cleanup_failed=1; fi
  fi
  printf '{"owned_processes_exited":%s,"measurement_exit_status":%s}\n' \
    "$([ "$cleanup_failed" = 0 ] && echo true || echo false)" "$exit_status" >"$work/cleanup.json"
  if [ "$cleanup_failed" -ne 0 ] && [ "$exit_status" -eq 0 ]; then exit_status=1; fi
  printf '{"exit_status":%s,"completed":%s}\n' "$exit_status" "$([ "$exit_status" = 0 ] && echo true || echo false)" >"$work/exit-status.json"
  if [ "$exit_status" -ne 0 ] && [ -f "$work/tx-loop.log" ]; then
    if [ ! -f "$work/tx-summary.json" ]; then
      python3 "$root/scripts/derive-tx-summary.py" "$work" || true
    fi
    if jq -e '.network and .tip' "$work/final-node0.json" >/dev/null 2>&1; then
      python3 "$root/scripts/audit-tx-lifecycle.py" "$work" >"$work/lifecycle-result.json" 2>"$work/lifecycle-error.txt" || true
      python3 "$root/scripts/reconcile-money.py" "$work" >"$work/monetary-replay.json" 2>"$work/monetary-error.txt" || true
    fi
  fi
  if [ -f "$log" ]; then
    artifact_dir="$root/artifacts/hardening/verification/endurance/$(basename "$work")"
    if ! mkdir "$artifact_dir"; then
      artifact_dir=$(mktemp -d "$artifact_dir.cleanup.XXXXXX")
    fi
    cp "$log" "$artifact_dir/tx-endurance.log" || true
    for evidence in "$work"/exit-status.json "$work"/cleanup.json "$work"/configuration.json "$work"/exit-node*.json "$work"/exit-node*.err "$work"/lifecycle-error.txt "$work"/monetary-error.txt "$work"/monetary-replay.json "$work"/source-fingerprint.json "$work"/binaries.sha256 "$work"/build-metadata.txt "$work"/tx-lifecycle.json "$work"/lifecycle-result.json "$work"/final-node*.json "$work"/tx-loop.log "$work"/tx-classify.json; do
      if [ -f "$evidence" ]; then cp "$evidence" "$artifact_dir/" || true; fi
    done
    for i in 0 1 2; do
      if [ -f "$work/n$i/lifecycle.jsonl" ]; then cp "$work/n$i/lifecycle.jsonl" "$artifact_dir/node$i-lifecycle.jsonl" || true; fi
    done
    if [ -f "$metrics" ]; then
      cp "$metrics" "$artifact_dir/tx-metrics.csv" || true
    fi
    if [ -f "$work/tx-summary.json" ]; then
      cp "$work/tx-summary.json" "$artifact_dir/tx-summary.json" || true
    fi
    if [ -f "$work/conflict0.json" ]; then
      cp "$work/conflict0.json" "$artifact_dir/tx-conflict0.json" || true
      cp "$work/conflict2.json" "$artifact_dir/tx-conflict2.json" || true
    fi
    if [ -f "$work/retarget.json" ]; then
      cp "$work/retarget.json" "$artifact_dir/tx-retarget.json" || true
    fi
  fi
  exit "$exit_status"
}
trap cleanup EXIT
trap 'note "CANCELLED signal=TERM"; exit 143' TERM
trap 'note "CANCELLED signal=INT"; exit 130' INT
trap 'code=$?; printf "FAILED shell line=%s exit=%s\n" "$LINENO" "$code" | tee -a "$log" >&2' ERR

require_disk
note "TX_TARGET confirmed>=${min_confirmed} amount=${tx_amount} fee=${tx_fee} every=${tx_every} seed=${tx_seed} steady=${steady_seconds}s drain=${drain_seconds}s"
note "START $(date -Iseconds) dir=$work mono=$(mono)"
note "COMPETING_HISTORY SCHEDULED partition both miners"
note "RETARGET_BOUNDARY SCHEDULED custom interval=2 factor=4 target=10s"
note "USER_TX SCHEDULED signed spends of coinbase outputs"

python3 "$root/scripts/source-identity.py" >"$work/source-fingerprint.json"
if [ -n "${ADRENO_NODE_BIN:-}" ]; then
  cp "$ADRENO_NODE_BIN" "$work/adrenochain"
  cp "$ADRENO_TXWORK_BIN" "$work/devnet-txwork"
else
  ( cd "$root" && go build -trimpath -buildvcs=false -o "$work/adrenochain" ./cmd/gochain )
  ( cd "$root" && go build -trimpath -buildvcs=false -o "$work/devnet-txwork" ./cmd/devnet-txwork )
fi
chmod 0555 "$work/adrenochain" "$work/devnet-txwork"
sha256sum "$work/adrenochain" "$work/devnet-txwork" >"$work/binaries.sha256"
if [ -n "${ADRENO_EXPECT_NODE_SHA256:-}" ]; then
  test "$(sha256sum "$work/adrenochain" | cut -d ' ' -f 1)" = "$ADRENO_EXPECT_NODE_SHA256"
  test "$(sha256sum "$work/devnet-txwork" | cut -d ' ' -f 1)" = "$ADRENO_EXPECT_TXWORK_SHA256"
fi
go version -m "$work/adrenochain" >"$work/build-metadata.txt"
note "IMMUTABLE_BINARIES $(tr '\n' ' ' <"$work/binaries.sha256")"
"$work/devnet-txwork" init --dir "$work/wallets" --count 2 >"$work/wallets.json"
script_hex=$(jq -r '.[0].script_hex' "$work/wallets.json")
if [ -z "$script_hex" ] || [ "$script_hex" = "null" ]; then
  note "FAILED wallet script"
  exit 1
fi
note "WALLET0_SCRIPT $script_hex"

stop_for_restart() {
  local i=$1 old_pid=${pids[$1]}
  kill -TERM -"$old_pid"
  for _ in $(seq 1 80); do
    if ! kill -0 "$old_pid" 2>/dev/null; then break; fi
    sleep 0.1
  done
  if kill -0 "$old_pid" 2>/dev/null; then
    note "FAILED node $i did not stop before restart"
    exit 1
  fi
  wait "$old_pid"
}

start_one() {
  local i=$1
  local dir=$work/n$i
  mkdir -p "$dir"
  setsid "$work/adrenochain" \
    --data-dir "$dir" \
    --tx-events "$dir/lifecycle.jsonl" \
    --port 0 \
    --control 127.0.0.1:0 \
    --no-discovery \
    --network custom \
    --difficulty-factor 4 \
    --retarget-interval 2 \
    --target-block-time 10s \
    --mine-interval 200ms \
    --coinbase-script-hex "$script_hex" \
    >"$dir/stdout.log" 2>"$dir/stderr.log" &
  pids[$i]=$!
}
start_one 0
start_one 1
start_one 2
field() { sed -n "s/^${2} //p" "$1" | head -n 1; }
for i in 0 1 2; do
  for _ in $(seq 1 80); do
    if grep -q '^ADRENO_READY ' "$work/n$i/stdout.log"; then
      break
    fi
    sleep 0.25
  done
  grep -q '^ADRENO_READY ' "$work/n$i/stdout.log"
done
controls=()
peers=()
networks=()
for i in 0 1 2; do
  ready=$(grep '^ADRENO_READY ' "$work/n$i/stdout.log" | head -n 1)
  controls[$i]=$(printf '%s\n' "$ready" | sed -n 's/.*control=//p')
  case "${controls[$i]}" in
    127.0.0.1:*) ;;
    *) note "FAILED control is not loopback: ${controls[$i]}"; exit 1 ;;
  esac
  peers[$i]=$(field "$work/n$i/stdout.log" ADRENO_PEER)
  networks[$i]=$(field "$work/n$i/stdout.log" ADRENO_NETWORK)
  note "NODE $i control=${controls[$i]} peer=${peers[$i]} network=${networks[$i]} pid=${pids[$i]}"
done
if [ "${networks[0]}" != "${networks[1]}" ] || [ "${networks[0]}" != "${networks[2]}" ]; then
  note "FAILED network mismatch"
  exit 1
fi
if [ -n "${ADRENO_EXPECT_NETWORK:-}" ] && [ "${networks[0]}" != "$ADRENO_EXPECT_NETWORK" ]; then
  note "FAILED unexpected NetworkDigest"
  exit 1
fi
python3 - "$steady_seconds" "$drain_seconds" "$min_confirmed" "$tx_seed" "$tx_every" "$tx_amount" "$tx_fee" "${networks[0]}" <<'PYCONFIG' >"$work/configuration.json"
import json,sys
keys=['steady_seconds','drain_seconds','min_steady_confirmed','seed','every','amount','fee','network']
print(json.dumps(dict(zip(keys,sys.argv[1:])),indent=2))
PYCONFIG
for i in 0 1 2; do
  for j in 0 1 2; do
    if [ "$i" -eq "$j" ]; then continue; fi
    curl -fsS -m 10 -X POST "http://${controls[$i]}/v1/connect" \
      -H 'Content-Type: application/json' \
      -d "{\"addr\":\"${peers[$j]}\"}" >/dev/null
  done
done

proc_field() {
  local pid=$1 key=$2
  awk -v k="$key" '$1==k {print $2}' "/proc/$pid/status" 2>/dev/null || true
}
cpu_ticks() {
  local pid=$1
  awk '{print $14+$15}' "/proc/$pid/stat" 2>/dev/null || echo 0
}
fd_count() {
  local pid=$1
  find "/proc/$pid/fd" -maxdepth 1 -type l 2>/dev/null | wc -l
}

echo "mono,wall,height0,height1,height2,tip0,tip1,tip2,work0,work1,diff0,diff1,diff2,digest0,mempool0,outstanding0,coinbase0,utxo0,goroutine0,peers0,rss0_kb,rss1_kb,rss2_kb,vsz0_kb,cpu_ticks0,cpu_ticks1,cpu_ticks2,fd0,fd1,fd2,dir_kb,tmp_free_bytes,tmp_free_inodes,workspace_free_bytes,workspace_free_inodes" >"$metrics"
sample() {
  local now t0 t1 t2
  now=$(mono)
  for pid in "${pids[@]}"; do
    if ! kill -0 "$pid" 2>/dev/null; then note "FAILED owned node exited pid=$pid"; exit 1; fi
  done
  t0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" || true)
  t1=$(curl -fsS -m 5 "http://${controls[1]}/v1/diagnostic" || true)
  t2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic" || true)
  if [ -z "$t0" ] || [ -z "$t1" ] || [ -z "$t2" ]; then
    sample_failures=$(( ${sample_failures:-0} + 1 ))
    note "SAMPLE_SKIP mono=$now"
    if [ "$sample_failures" -ge 3 ]; then note "FAILED three consecutive unavailable diagnostic samples"; exit 1; fi
    return 0
  fi
  sample_failures=0
  local peers dir_kb
  peers=$(curl -fsS -m 5 "http://${controls[0]}/v1/peers" | jq -r .count 2>/dev/null || echo "")
  # Atomic persistence renames can remove a file while a sampler scans it.
  # du exits 1 for that harmless race, which used to terminate this script.
  dir_kb=$(python3 "$root/scripts/directory-usage.py" "$work/n0" "$work/n1" "$work/n2")
  if [ "${dir_kb:-0}" -gt 2000000 ]; then
    note "FAILED data directories ${dir_kb}KB exceed the 2000000KB experiment budget"
    exit 1
  fi
  printf '%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s\n' \
    "$now" "$(date -Iseconds)" \
    "$(jq -r .height <<<"$t0")" "$(jq -r .height <<<"$t1")" "$(jq -r .height <<<"$t2")" \
    "$(jq -r .tip <<<"$t0")" "$(jq -r .tip <<<"$t1")" "$(jq -r .tip <<<"$t2")" \
    "$(jq -r .work <<<"$t0")" "$(jq -r .work <<<"$t1")" \
    "$(jq -r .difficulty <<<"$t0")" "$(jq -r .difficulty <<<"$t1")" "$(jq -r .difficulty <<<"$t2")" \
    "$(jq -r .state_digest <<<"$t0")" \
    "$(jq -r '.mempool | length' <<<"$t0")" \
    "$(jq -r .outstanding <<<"$t0")" "$(jq -r .coinbase_paid <<<"$t0")" \
    "$(jq -r .utxo_count <<<"$t0")" "$(jq -r .goroutines <<<"$t0")" \
    "$peers" \
    "$(proc_field "${pids[0]}" VmRSS:)" "$(proc_field "${pids[1]}" VmRSS:)" "$(proc_field "${pids[2]}" VmRSS:)" \
    "$(proc_field "${pids[0]}" VmSize:)" \
    "$(cpu_ticks "${pids[0]}")" "$(cpu_ticks "${pids[1]}")" "$(cpu_ticks "${pids[2]}")" \
    "$(fd_count "${pids[0]}")" "$(fd_count "${pids[1]}")" "$(fd_count "${pids[2]}")" \
    "$dir_kb" | tr -d '\n' >>"$metrics"
  python3 - "$work" "$root" <<'PYDISK' >>"$metrics"
import os,sys
values=[]
for p in sys.argv[1:]:
 s=os.statvfs(p);values += [s.f_bavail*s.f_frsize,s.f_favail]
print(','+','.join(map(str,values)))
PYDISK
}

curl -fsS -m 10 -X POST "http://${controls[0]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}' >/dev/null
deadline=$(( $(mono) + 90 ))
height=0
while [ "$(mono)" -lt "$deadline" ]; do
  height=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" | jq -r .height)
  if [ "$height" -ge 3 ]; then break; fi
  sleep 0.4
done
if [ "$height" -lt 3 ]; then
  note "FAILED miner height $height"
  exit 1
fi
initial_diff=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" | jq -r .difficulty)
note "INITIAL_DIFFICULTY $initial_diff height=$height"

# Partition while blocks are still cheap. A 10s target and a factor of 4
# raise difficulty by 2 at every fast retarget, and a single-threaded miner
# then needs tens of seconds per block. Waiting until that regime starts
# misses the competing-tip window.
quiet=40
part_at=2
heal_at=30
restart_at=200
part2_at=0
heal2_at=0
restart2_at=0
if [ "$steady_seconds" -lt 240 ]; then
  quiet=15
  part_at=2
  heal_at=25
  restart_at=45
elif [ "$steady_seconds" -ge 900 ]; then
  part2_at=500
  heal2_at=560
  restart2_at=1200
fi
part2_at=${ADRENO_PARTITION2_AT:-$part2_at}
heal2_at=${ADRENO_HEAL2_AT:-$heal2_at}
restart2_at=${ADRENO_RESTART2_AT:-$restart2_at}
tx_window=$((steady_seconds - quiet))
if [ "$tx_window" -lt 1 ]; then tx_window=1; fi
setsid "$work/devnet-txwork" loop \
  --dir "$work/wallets" \
  --control "${controls[0]}" \
  --seconds "$tx_window" \
  --every "$tx_every" \
  --amount "$tx_amount" \
  --fee "$tx_fee" \
  --seed "$tx_seed" \
  --summary "$work/tx-summary.json" \
  >"$work/tx-loop.log" 2>"$work/tx-loop.err" &
tx_pid=$!
note "TX_LOOP pid=$tx_pid window=${tx_window}s"

steady_start=$(mono)
note "STEADY_START $(date -Iseconds) mono=$steady_start seconds=$steady_seconds"
next_sample=$steady_start
partitioned=0
healed=0
restarted=0
partitioned2=0
healed2=0
restarted2=0
conflict_spent=0
competing=0
retarget=0
part_h0=0
part_h2=0
comp_w0=""
comp_w2=""
while [ $(( $(mono) - steady_start )) -lt "$steady_seconds" ]; do
  now=$(mono)
  elapsed=$((now - steady_start))
  if [ "$now" -ge "$next_sample" ]; then
    sample
    next_sample=$((now + 10))
    if [ "$retarget" -eq 0 ]; then
      diff_now=$(tail -n 1 "$metrics" | awk -F, '{print $11}')
      if [ -n "$diff_now" ] && [ "$diff_now" != "$initial_diff" ] && [ "$diff_now" != "null" ]; then
        retarget=1
        note "RETARGET old=$initial_diff new=$diff_now at=${elapsed}s height=$(tail -n 1 "$metrics" | awk -F, '{print $3}')"
      fi
    fi
  fi
  if [ "$partitioned" -eq 0 ] && [ "$elapsed" -ge "$part_at" ]; then
    part_h0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" | jq -r .height)
    part_h2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic" | jq -r .height)
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/disconnect" >/dev/null
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}' >/dev/null
    peers2=$(curl -fsS -m 5 "http://${controls[2]}/v1/peers" | jq -r .count 2>/dev/null || echo "unknown")
    note "PARTITION node=2 at=${elapsed}s height0=$part_h0 height2=$part_h2 peers2=$peers2"
    if [ "$peers2" != "0" ]; then note "FAILED first partition not isolated"; exit 1; fi
    partitioned=1
  fi
  if [ "$partitioned" -eq 1 ] && [ "$competing" -eq 0 ]; then
    t0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" || true)
    t2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic" || true)
    if [ -n "$t0" ] && [ -n "$t2" ]; then
      tip0=$(jq -r .tip <<<"$t0")
      tip2=$(jq -r .tip <<<"$t2")
      h0=$(jq -r .height <<<"$t0")
      h2=$(jq -r .height <<<"$t2")
      if [ "$tip0" != "$tip2" ] && [ "$h0" -gt "$part_h0" ] && [ "$h2" -gt "$part_h2" ]; then
        competing=1
        comp_w0=$(jq -r .work <<<"$t0")
        comp_w2=$(jq -r .work <<<"$t2")
        printf '%s\n%s\n' "$comp_w0" "$comp_w2" >"$work/competing-work.txt"
        note "COMPETING tip0=$tip0 tip2=$tip2 work0=$comp_w0 work2=$comp_w2 height0=$h0 height2=$h2 diff0=$(jq -r .difficulty <<<"$t0") diff2=$(jq -r .difficulty <<<"$t2")"
        if [ "$conflict_spent" -eq 0 ]; then
          conflict_spent=1
          printf '%s\n' "$t0" >"$work/conflict-view0.json"
          printf '%s\n' "$t2" >"$work/conflict-view2.json"
          common=$(python3 - "$script_hex" "$work/conflict-view0.json" "$work/conflict-view2.json" "$tx_fee" "$tx_amount" <<'PY'
import json, sys
script, left, right, fee, amount = sys.argv[1:]
need = int(fee) + int(amount) + 1
def outs(path):
    rows = {}
    for item in json.load(open(path)).get("utxos", []):
        if item.get("script") != script or int(item.get("value", 0)) <= need:
            continue
        rows[f"{item['tx_hash']}:{item['index']}"] = int(item["value"])
    return rows
shared = outs(left).keys() & outs(right).keys()
print(sorted(shared)[0] if shared else "")
PY
)
          if [ -z "$common" ]; then
            note "CONFLICT_SPEND unavailable no shared unlocked outpoint"
          else
            alt_amount=$((tx_amount + 1))
            "$work/devnet-txwork" spend --dir "$work/wallets" --control "${controls[0]}" --seed 4242 --outpoint "$common" --amount "$tx_amount" --fee "$tx_fee" >"$work/conflict0.json" || true
            "$work/devnet-txwork" spend --dir "$work/wallets" --control "${controls[2]}" --seed 4242 --outpoint "$common" --amount "$alt_amount" --fee "$tx_fee" >"$work/conflict2.json" || true
            note "CONFLICT_SPEND outpoint=$common amount0=$tx_amount amount2=$alt_amount node0=$(tr -d '\n' <"$work/conflict0.json") node2=$(tr -d '\n' <"$work/conflict2.json")"
          fi
        fi
      fi
    fi
  fi
  if [ "$part2_at" -gt 0 ] && [ "$partitioned2" -eq 0 ] && [ "$healed" -eq 1 ] && [ "$elapsed" -ge "$part2_at" ]; then
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/disconnect" >/dev/null
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}' >/dev/null
    peers2=$(curl -fsS -m 5 "http://${controls[2]}/v1/peers" | jq -r .count)
    note "PARTITION2 node=2 at=${elapsed}s peers2=$peers2"
    if [ "$peers2" != "0" ]; then note "FAILED second partition not isolated"; exit 1; fi
    partitioned2=1
  fi
  if [ "$partitioned2" -eq 1 ] && [ "$healed2" -eq 0 ] && [ "$elapsed" -ge "$heal2_at" ]; then
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}' >/dev/null || true
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[0]}\"}" >/dev/null || true
    note "HEAL2 node=2 at=${elapsed}s"
    healed2=1
  fi
  if [ "$restart2_at" -gt 0 ] && [ "$restarted2" -eq 0 ] && [ "$elapsed" -ge "$restart2_at" ]; then
    identity2=${peers[2]##*/}
    stop_for_restart 2
    setsid "$work/adrenochain" \
      --data-dir "$work/n2" \
      --tx-events "$work/n2/lifecycle.jsonl" \
      --port 0 \
      --control 127.0.0.1:0 \
      --no-discovery \
      --network custom \
      --difficulty-factor 4 \
      --retarget-interval 2 \
      --target-block-time 10s \
      --mine-interval 200ms \
      --coinbase-script-hex "$script_hex" \
      >"$work/n2/stdout-restart.log" 2>"$work/n2/stderr-restart.log" &
    pids[2]=$!
    for _ in $(seq 1 80); do
      if grep -q '^ADRENO_READY ' "$work/n2/stdout-restart.log" 2>/dev/null; then break; fi
      sleep 0.25
    done
    ready2=$(grep '^ADRENO_READY ' "$work/n2/stdout-restart.log" | head -n 1 || true)
    controls[2]=$(printf '%s\n' "$ready2" | sed -n 's/.*control=//p')
    peers[2]=$(field "$work/n2/stdout-restart.log" ADRENO_PEER)
    if [ "${peers[2]##*/}" != "$identity2" ]; then note "FAILED node 2 identity changed"; exit 1; fi
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[0]}\"}" >/dev/null || true
    note "RESTART2 node=2 control=${controls[2]} peer=${peers[2]} at=${elapsed}s"
    restarted2=1
  fi
  if [ "$partitioned" -eq 1 ] && [ "$healed" -eq 0 ] && [ "$elapsed" -ge "$heal_at" ]; then
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}' >/dev/null || true
    curl -fsS -m 10 -X POST "http://${controls[2]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[0]}\"}" >/dev/null || true
    curl -fsS -m 10 -X POST "http://${controls[0]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[2]}\"}" >/dev/null || true
    curl -fsS -m 10 -X POST "http://${controls[1]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[2]}\"}" >/dev/null || true
    note "HEAL node=2 at=${elapsed}s"
    healed=1
  fi
  if [ "$restarted" -eq 0 ] && [ "$elapsed" -ge "$restart_at" ]; then
    identity1=${peers[1]##*/}
    stop_for_restart 1
    setsid "$work/adrenochain" \
      --data-dir "$work/n1" \
      --tx-events "$work/n1/lifecycle.jsonl" \
      --port 0 \
      --control 127.0.0.1:0 \
      --no-discovery \
      --network custom \
      --difficulty-factor 4 \
      --retarget-interval 2 \
      --target-block-time 10s \
      --mine-interval 200ms \
      --coinbase-script-hex "$script_hex" \
      >"$work/n1/stdout-restart.log" 2>"$work/n1/stderr-restart.log" &
    pids[1]=$!
    for _ in $(seq 1 80); do
      if grep -q '^ADRENO_READY ' "$work/n1/stdout-restart.log" 2>/dev/null; then break; fi
      sleep 0.25
    done
    ready=$(grep '^ADRENO_READY ' "$work/n1/stdout-restart.log" | head -n 1 || true)
    controls[1]=$(printf '%s\n' "$ready" | sed -n 's/.*control=//p')
    peers[1]=$(field "$work/n1/stdout-restart.log" ADRENO_PEER)
    if [ "${peers[1]##*/}" != "$identity1" ]; then note "FAILED node 1 identity changed"; exit 1; fi
    curl -fsS -m 10 -X POST "http://${controls[1]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[0]}\"}" >/dev/null
    curl -fsS -m 10 -X POST "http://${controls[0]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[1]}\"}" >/dev/null
    note "RESTART node=1 control=${controls[1]} peer=${peers[1]} at=${elapsed}s"
    restarted=1
  fi
  if [ "$elapsed" -ge $((steady_seconds - quiet)) ]; then
    curl -fsS -m 10 -X POST "http://${controls[0]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}' >/dev/null || true
  fi
  sleep 1
done
if [ -n "$tx_pid" ]; then
  if ! wait "$tx_pid"; then note "FAILED workload generator exited unsuccessfully"; fail=1; fi
  tx_pid=""
fi
sample
steady_end=$(mono)
note "STEADY_END $(date -Iseconds) STEADY_ELAPSED $((steady_end - steady_start))s"

# Drain is outside the measured window. Mining continues and no new
# transactions are submitted. Mempool entries are not deleted by the script.
note "DRAIN_START $(date -Iseconds) seconds=$drain_seconds"
curl -fsS -m 10 -X POST "http://${controls[0]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":true}' >/dev/null || true
drain_end=$(( $(mono) + drain_seconds ))
drain_mem="unknown"
while [ "$(mono)" -lt "$drain_end" ]; do
  drain_mem=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" | jq -r '.mempool|length' || echo unknown)
  if [ "$drain_mem" = "0" ]; then
    break
  fi
  sleep 2
done
curl -fsS -m 10 -X POST "http://${controls[0]}/v1/mining" -H 'Content-Type: application/json' -d '{"enabled":false}' >/dev/null || true
sleep 2
note "DRAIN_END mempool0=$drain_mem"

t0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic")
t1=$(curl -fsS -m 5 "http://${controls[1]}/v1/diagnostic")
t2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic")
printf '%s\n' "$t0" >"$work/final-node0.json"
printf '%s\n' "$t1" >"$work/final-node1.json"
printf '%s\n' "$t2" >"$work/final-node2.json"
tip0=$(jq -r .tip <<<"$t0")
tip1=$(jq -r .tip <<<"$t1")
tip2=$(jq -r .tip <<<"$t2")
d0=$(jq -r .state_digest <<<"$t0")
d1=$(jq -r .state_digest <<<"$t1")
d2=$(jq -r .state_digest <<<"$t2")
if ! python3 - "$work" <<'PYAGREE'
import json,pathlib,sys
p=pathlib.Path(sys.argv[1]);states=[json.load(open(p/f'final-node{i}.json')) for i in range(3)]
for key in ['network','tip','height','work','difficulty','state_digest','outstanding','coinbase_paid','utxos']:
    if not all(s[key]==states[0][key] for s in states):raise SystemExit(f'final agreement differs: {key}')
if any(s['mempool'] for s in states):raise SystemExit('final mempool not empty on every node')
PYAGREE
then
  note "FAILED full final node agreement"
  fail=1
fi
if [ "$tip0" != "$tip1" ] || [ "$tip0" != "$tip2" ] || [ "$d0" != "$d1" ] || [ "$d0" != "$d2" ]; then
  note "FAILED final convergence tip0=$tip0 tip1=$tip1 tip2=$tip2"
  fail=1
fi
if [ "$competing" -ne 1 ]; then
  note "FAILED competing history was not observed"
  fail=1
fi
if ! jq -e '.accepted == true and (.tx | length == 64)' "$work/conflict0.json" >/dev/null 2>&1 || \
   ! jq -e '.accepted == true and (.tx | length == 64)' "$work/conflict2.json" >/dev/null 2>&1; then
  note "FAILED two authorized conflicting spends were not both exercised"
  fail=1
fi
if [ "$retarget" -ne 1 ]; then
  note "FAILED retarget difficulty did not change from $initial_diff"
  fail=1
fi
if [ "$restarted" -ne 1 ]; then
  note "FAILED restart did not run"
  fail=1
fi
if [ "$restart2_at" -gt 0 ] && [ "$steady_seconds" -ge "$restart2_at" ] && [ "$restarted2" -ne 1 ]; then
  note "FAILED second restart did not run"
  fail=1
fi
if [ "$part2_at" -gt 0 ] && [ "$steady_seconds" -ge "$part2_at" ] && [ "$partitioned2" -ne 1 ]; then
  note "FAILED second partition did not run"
  fail=1
fi
printf '%s\n' "$t0" >"$work/final-node0.json"
python3 - "$work/final-node0.json" <<'PY' || fail=1
import json, sys
state = json.load(open(sys.argv[1]))
utxos = state["utxos"]
total = sum(int(u["value"]) for u in utxos)
outstanding = int(state["outstanding"])
paid = int(state["coinbase_paid"])
height = int(state["height"])
subsidy = 5 + 1000000 * height
# Coinbase outputs include collected fees. Those fees were already in the
# UTXO set and move into the coinbase, so net issued value is the subsidy.
# outstanding is the UTXO sum. coinbase_paid is the sum of coinbase outputs.
print(f"ACCOUNT outstanding={outstanding} utxo_sum={total} coinbase_paid={paid} subsidy={subsidy} fees={paid - outstanding} height={height} mempool={len(state['mempool'])}")
if total != outstanding:
    print("FAILED utxo sum != outstanding")
    sys.exit(1)
if outstanding != subsidy:
    print("FAILED outstanding != authorized full subsidy")
    sys.exit(1)
if paid < outstanding:
    print("FAILED coinbase outputs sum to less than outstanding value")
    sys.exit(1)
PY
if ! python3 "$root/scripts/reconcile-money.py" "$work" >"$work/monetary-replay.json"; then
  note "FAILED independent monetary replay"
  fail=1
fi
note "MONETARY_REPLAY $(jq -c . "$work/monetary-replay.json")"

if [ -f "$work/competing-work.txt" ]; then
  python3 - "$work/final-node0.json" "$work/competing-work.txt" <<'PY' || fail=1
import json, sys
state = json.load(open(sys.argv[1]))
works = [int(line) for line in open(sys.argv[2]) if line.strip()]
heavier = max(works)
final = int(state["work"])
print(f"WORK_BOUND heavier_observed={heavier} final={final}")
if final < heavier:
    print("FAILED final work is below a competing tip that already existed")
    sys.exit(1)
PY
fi
if ! "$work/devnet-txwork" retarget \
  --data-dir "$work/n0" \
  --difficulty-factor 4 \
  --retarget-interval 2 \
  --target-block-time 10s \
  >"$work/retarget.json" 2>"$work/retarget.err"; then
  note "FAILED retarget calculation $(tr '\n' ' ' <"$work/retarget.err")"
  fail=1
else
  note "RETARGET_CALC $(tr '\n' ' ' <"$work/retarget.err") changes=$(jq -r .changes "$work/retarget.json") epochs=$(jq -r .epochs "$work/retarget.json")"
  cp "$work/retarget.json" "$work/retarget-kept.json"
fi
if [ -f "$work/tx-summary.json" ]; then
  jq '.steady_confirmed = .confirmed | .steady_pending = .pending | .steady_in_mempool = .in_mempool | .steady_absent = .absent' \
    "$work/tx-summary.json" >"$work/tx-summary-steady.json"
  mv "$work/tx-summary-steady.json" "$work/tx-summary.json"
  if "$work/devnet-txwork" classify --control "${controls[0]}" --summary "$work/tx-summary.json" >"$work/tx-classify.json"; then
    note "DRAIN_DISPOSITION $(jq -c '{confirmed,in_mempool,absent,pending,steady_confirmed,steady_pending,unique_accepted}' "$work/tx-summary.json")"
  else
    note "FAILED drain classification"
    fail=1
  fi
fi
if ! python3 "$root/scripts/audit-tx-lifecycle.py" "$work" >"$work/lifecycle-result.json"; then
  note "FAILED transaction lifecycle attribution"
  fail=1
fi
note "LIFECYCLE $(cat "$work/lifecycle-result.json")"

confirmed=0
accepted=0
if [ -f "$work/tx-summary.json" ]; then
  confirmed=$(jq -r '.steady_confirmed // .confirmed' "$work/tx-summary.json")
  accepted=$(jq -r .unique_accepted "$work/tx-summary.json")
  note "TX_SUMMARY $(jq -c '{constructed,submitted,accepted,unique_accepted,rejected,steady_confirmed,steady_pending,steady_in_mempool,steady_absent,confirmed,in_mempool,absent,pending}' "$work/tx-summary.json")"
else
  note "FAILED tx summary missing"
  fail=1
fi
if [ "${confirmed:-0}" -lt "$min_confirmed" ]; then
  note "FAILED confirmed ${confirmed:-0} < target $min_confirmed"
  fail=1
fi
note "FINAL tip=$tip0 height=$(jq -r .height <<<"$t0") work=$(jq -r .work <<<"$t0") diff=$(jq -r .difficulty <<<"$t0") digest=$d0 network=${networks[0]} accepted=$accepted confirmed=$confirmed"
if [ "$fail" -ne 0 ]; then
  note "FAIL dir=$work"
  exit 1
fi
note "PASS dir=$work steady=${steady_seconds}s"
exit 0
