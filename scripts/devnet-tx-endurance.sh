#!/usr/bin/env bash
# Transactional endurance for a local custom network.
# Three loopback processes, explicit peers, no Kademlia DHT.
# ADRENO_ENDURANCE_SECONDS is the steady measurement window (default 600).
# Duration uses /proc/uptime, which is monotonic. Wall clock is logged separately.
# The script exits non-zero when a required stage fails.
set -euo pipefail
export PATH="$HOME/.local/bin:$PATH"
export GOMODCACHE="${GOMODCACHE:-/tmp/adreno-go/mod}"
export GOCACHE="${GOCACHE:-/tmp/adreno-go/build}"
export GOTMPDIR="${GOTMPDIR:-/tmp/adreno-go/tmp}"
export GOPATH="${GOPATH:-/tmp/adreno-go/gopath}"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.11}"
export GOTELEMETRY=off
mkdir -p "$GOMODCACHE" "$GOCACHE" "$GOTMPDIR" "$GOPATH"

steady_seconds="${ADRENO_ENDURANCE_SECONDS:-600}"
min_confirmed="${ADRENO_TX_MIN_CONFIRMED:-20}"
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
  if [ -f "$log" ]; then
    artifact_dir="$root/artifacts/hardening/verification/endurance"
    mkdir -p "$artifact_dir"
    cp "$log" "$artifact_dir/tx-endurance.log" || true
    if [ -f "$metrics" ]; then
      cp "$metrics" "$artifact_dir/tx-metrics.csv" || true
    fi
    if [ -f "$work/tx-summary.json" ]; then
      cp "$work/tx-summary.json" "$artifact_dir/tx-summary.json" || true
    fi
    if [ -f "$work/retarget.json" ]; then
      cp "$work/retarget.json" "$artifact_dir/tx-retarget.json" || true
    fi
  fi
}
trap cleanup EXIT

require_disk
note "TX_TARGET confirmed>=${min_confirmed} amount=${tx_amount} fee=${tx_fee} every=${tx_every} seed=${tx_seed} steady=${steady_seconds}s"
note "START $(date -Iseconds) dir=$work mono=$(mono)"
note "COMPETING_HISTORY SCHEDULED partition both miners"
note "RETARGET_BOUNDARY SCHEDULED custom interval=2 factor=4 target=10s"
note "USER_TX SCHEDULED signed spends of coinbase outputs"

( cd "$root" && go build -o "$work/adrenochain" ./cmd/gochain )
( cd "$root" && go build -o "$work/devnet-txwork" ./cmd/devnet-txwork )
"$work/devnet-txwork" init --dir "$work/wallets" --count 2 >"$work/wallets.json"
script_hex=$(jq -r '.[0].script_hex' "$work/wallets.json")
if [ -z "$script_hex" ] || [ "$script_hex" = "null" ]; then
  note "FAILED wallet script"
  exit 1
fi
note "WALLET0_SCRIPT $script_hex"

start_one() {
  local i=$1
  local dir=$work/n$i
  mkdir -p "$dir"
  setsid "$work/adrenochain" \
    --data-dir "$dir" \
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

echo "mono,wall,height0,height1,height2,tip0,tip1,tip2,work0,work1,diff0,diff1,diff2,digest0,mempool0,outstanding0,coinbase0,utxo0,goroutine0,peers0,rss0_kb,rss1_kb,rss2_kb,vsz0_kb,cpu_ticks0,cpu_ticks1,cpu_ticks2,fd0,fd1,fd2,dir_kb" >"$metrics"
sample() {
  local now t0 t1 t2
  now=$(mono)
  t0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" || true)
  t1=$(curl -fsS -m 5 "http://${controls[1]}/v1/diagnostic" || true)
  t2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic" || true)
  if [ -z "$t0" ] || [ -z "$t1" ] || [ -z "$t2" ]; then
    note "SAMPLE_SKIP mono=$now"
    return 0
  fi
  local peers dir_kb
  peers=$(curl -fsS -m 5 "http://${controls[0]}/v1/peers" | jq -r .count 2>/dev/null || echo "")
  dir_kb=$(du -sk "$work/n0" "$work/n1" "$work/n2" 2>/dev/null | awk '{s+=$1} END {print s+0}')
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
    "$dir_kb" >>"$metrics"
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
if [ "$steady_seconds" -lt 240 ]; then
  quiet=15
  part_at=2
  heal_at=25
  restart_at=45
fi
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
      fi
    fi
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
    kill -TERM -"${pids[1]}" 2>/dev/null || true
    sleep 1
    setsid "$work/adrenochain" \
      --data-dir "$work/n1" \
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
  wait "$tx_pid" || true
  tx_pid=""
fi
sample
steady_end=$(mono)
note "STEADY_END $(date -Iseconds) STEADY_ELAPSED $((steady_end - steady_start))s"

t0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic")
t1=$(curl -fsS -m 5 "http://${controls[1]}/v1/diagnostic")
t2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic")
tip0=$(jq -r .tip <<<"$t0")
tip1=$(jq -r .tip <<<"$t1")
tip2=$(jq -r .tip <<<"$t2")
d0=$(jq -r .state_digest <<<"$t0")
d1=$(jq -r .state_digest <<<"$t1")
d2=$(jq -r .state_digest <<<"$t2")
if [ "$tip0" != "$tip1" ] || [ "$tip0" != "$tip2" ] || [ "$d0" != "$d1" ] || [ "$d0" != "$d2" ]; then
  note "FAILED final convergence tip0=$tip0 tip1=$tip1 tip2=$tip2"
  fail=1
fi
if [ "$competing" -ne 1 ]; then
  note "FAILED competing history was not observed"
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
  note "RETARGET_CALC $(tr '\n' ' ' <"$work/retarget.json") $(tr '\n' ' ' <"$work/retarget.err")"
  cp "$work/retarget.json" "$work/retarget-kept.json"
fi
confirmed=0
accepted=0
if [ -f "$work/tx-summary.json" ]; then
  confirmed=$(jq -r .confirmed "$work/tx-summary.json")
  accepted=$(jq -r .accepted "$work/tx-summary.json")
  note "TX_SUMMARY $(jq -c '{constructed,submitted,accepted,rejected,confirmed,pending}' "$work/tx-summary.json")"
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
