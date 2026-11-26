#!/usr/bin/env bash
# Monitor all filesystems used by this run, including caches and evidence.
script_path=$(readlink -f "$0")
if [ "${ADRENO_RESOURCE_GUARDED:-}" != "$script_path" ]; then
  export ADRENO_RESOURCE_GUARDED="$script_path"
  exec python3 "$(dirname "$script_path")/resource-guard.py" bash "$script_path" "$@"
fi
# Local devnet run: three processes, loopback only, measured wall time.
# ADRENO_ENDURANCE_SECONDS=0 stops at the first three-node match.
# A positive value resumes node 0 mining for that many seconds after the match.
# Mining stops in the last quiet seconds so the three tips can settle.
# The steady interval is printed as STEADY_ELAPSED and excludes the build.
set -euo pipefail
export PATH="$HOME/.local/bin:$PATH"
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.11}"
steady_seconds="${ADRENO_ENDURANCE_SECONDS:-0}"
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d /tmp/adreno-endurance.XXXXXX)
bin=$work/adrenochain
log=$work/run.log
start_s=$(date +%s)
echo "START $(date -Iseconds) dir=$work" | tee "$log"
pids=()
cleanup() {
  local pid
  for pid in "${pids[@]:-}"; do
    kill -TERM -"$pid" 2>/dev/null || true
  done
  sleep 1
  for pid in "${pids[@]:-}"; do
    kill -KILL -"$pid" 2>/dev/null || true
  done
}
trap cleanup EXIT
( cd "$root" && go build -o "$bin" ./cmd/gochain )
start_one() {
  local i=$1 script=$2
  local dir=$work/n$i
  mkdir -p "$dir"
  setsid "$bin" \
    --data-dir "$dir" \
    --port 0 \
    --control 127.0.0.1:0 \
    --no-discovery \
    --network devnet \
    --mine-interval 200ms \
    --coinbase-script-hex "$script" \
    >"$dir/stdout.log" 2>"$dir/stderr.log" &
  pids+=($!)
}
start_one 0 00112233445566778899aabbccddeeff00112233
start_one 1 1111111111111111111111111111111111111111
start_one 2 2222222222222222222222222222222222222222
field() {
  local file=$1 key=$2
  sed -n "s/^${key} //p" "$file" | head -n 1
}
for i in 0 1 2; do
  for _ in $(seq 1 80); do
    if grep -q '^ADRENO_READY ' "$work/n$i/stdout.log"; then
      break
    fi
    sleep 0.25
  done
  grep -q '^ADRENO_READY ' "$work/n$i/stdout.log"
  # Peer listen defaults to 127.0.0.1. A public control bind is a failure.
  if grep -E '0\.0\.0\.0:(8080|8081|9090)' "$work/n$i/stdout.log" "$work/n$i/stderr.log"; then
    echo "FAILED public API bind in n$i" | tee -a "$log"
    exit 1
  fi
done
controls=()
peers=()
networks=()
for i in 0 1 2; do
  ready=$(grep '^ADRENO_READY ' "$work/n$i/stdout.log" | head -n 1)
  controls+=("$(printf '%s\n' "$ready" | sed -n 's/.*control=//p')")
  case "${controls[$i]}" in
    127.0.0.1:*) ;;
    *) echo "FAILED control is not loopback: ${controls[$i]}" | tee -a "$log"; exit 1 ;;
  esac
  peers+=("$(field "$work/n$i/stdout.log" ADRENO_PEER)")
  case "${peers[$i]}" in
    *"/ip4/127.0.0.1/"*) ;;
    *) echo "FAILED peer listen is not loopback: ${peers[$i]}" | tee -a "$log"; exit 1 ;;
  esac
  networks+=("$(field "$work/n$i/stdout.log" ADRENO_NETWORK)")
  echo "NODE $i control=${controls[$i]} peer=${peers[$i]} network=${networks[$i]}" | tee -a "$log"
done
if [ "${networks[0]}" != "${networks[1]}" ] || [ "${networks[0]}" != "${networks[2]}" ]; then
  echo "FAILED network mismatch" | tee -a "$log"
  exit 1
fi
for i in 0 1 2; do
  for j in 0 1 2; do
    if [ "$i" -eq "$j" ]; then
      continue
    fi
    curl -fsS -m 10 -X POST "http://${controls[$i]}/v1/connect" \
      -H 'Content-Type: application/json' \
      -d "{\"addr\":\"${peers[$j]}\"}" >/dev/null
  done
done
curl -fsS -m 10 -X POST "http://${controls[0]}/v1/mining" \
  -H 'Content-Type: application/json' \
  -d '{"enabled":true}' >/dev/null
deadline=$((SECONDS + 90))
height=0
while [ "$SECONDS" -lt "$deadline" ]; do
  height=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" | jq -r .height)
  if [ "$height" -ge 3 ]; then
    break
  fi
  sleep 0.4
done
curl -fsS -m 10 -X POST "http://${controls[0]}/v1/mining" \
  -H 'Content-Type: application/json' \
  -d '{"enabled":false}' >/dev/null
if [ "$height" -lt 3 ]; then
  echo "FAILED miner height $height" | tee -a "$log"
  exit 1
fi
deadline=$((SECONDS + 45))
ok=0
while [ "$SECONDS" -lt "$deadline" ]; do
  t0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic")
  t1=$(curl -fsS -m 5 "http://${controls[1]}/v1/diagnostic")
  t2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic")
  tip0=$(jq -r .tip <<<"$t0")
  tip1=$(jq -r .tip <<<"$t1")
  tip2=$(jq -r .tip <<<"$t2")
  h1=$(jq -r .height <<<"$t1")
  h2=$(jq -r .height <<<"$t2")
  d0=$(jq -r .state_digest <<<"$t0")
  d1=$(jq -r .state_digest <<<"$t1")
  d2=$(jq -r .state_digest <<<"$t2")
  if [ "$tip0" = "$tip1" ] && [ "$tip0" = "$tip2" ] && [ "$h1" -ge 3 ] && [ "$h2" -ge 3 ] && [ "$d0" = "$d1" ] && [ "$d0" = "$d2" ]; then
    ok=1
    match_height=$(jq -r .height <<<"$t0")
    echo "MATCH tip=$tip0 height0=$match_height work=$(jq -r .work <<<"$t0") digest=$d0" | tee -a "$log"
    break
  fi
  sleep 0.5
done
if [ "$ok" -ne 1 ]; then
  end_s=$(date +%s)
  echo "END $(date -Iseconds) ELAPSED $((end_s - start_s))s" | tee -a "$log"
  echo "FAILED convergence" | tee -a "$log"
  exit 1
fi
metrics=$work/metrics.csv
echo "ts,height0,height1,height2,tip0,work0,digest0,mempool0,coinbase0" >"$metrics"
sample() {
  local now t0 t1 t2
  now=$(date +%s)
  t0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic" || true)
  t1=$(curl -fsS -m 5 "http://${controls[1]}/v1/diagnostic" || true)
  t2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic" || true)
  if [ -z "$t0" ] || [ -z "$t1" ] || [ -z "$t2" ]; then
    echo "SAMPLE_SKIP ts=$now" | tee -a "$log"
    return 0
  fi
  printf '%s,%s,%s,%s,%s,%s,%s,%s,%s\n' \
    "$now" \
    "$(jq -r .height <<<"$t0")" \
    "$(jq -r .height <<<"$t1")" \
    "$(jq -r .height <<<"$t2")" \
    "$(jq -r .tip <<<"$t0")" \
    "$(jq -r .work <<<"$t0")" \
    "$(jq -r .state_digest <<<"$t0")" \
    "$(jq -r '.mempool | length' <<<"$t0")" \
    "$(jq -r .coinbase_paid <<<"$t0")" >>"$metrics"
}
echo "COMPETING_HISTORY NOT_RUN reason=shell harness has no heavier-fork injector" | tee -a "$log"
echo "USER_TX NOT_RUN reason=no signed spend helper; coinbase issuance is the recorded transaction activity" | tee -a "$log"
custom_dir=$work/custom
mkdir -p "$custom_dir"
setsid "$bin" \
  --data-dir "$custom_dir" \
  --port 0 \
  --control 127.0.0.1:0 \
  --no-discovery \
  --network custom \
  --difficulty-factor 4 \
  --retarget-interval 2 \
  --target-block-time 1s \
  >"$custom_dir/stdout.log" 2>"$custom_dir/stderr.log" &
custom_pid=$!
pids+=($custom_pid)
for _ in $(seq 1 40); do
  if grep -q '^NetworkDigest: ' "$custom_dir/stdout.log"; then
    break
  fi
  sleep 0.25
done
custom_network=$(sed -n 's/^NetworkDigest: //p' "$custom_dir/stdout.log" | head -n 1)
echo "RETARGET_PROFILE network=$custom_network devnet=${networks[0]}" | tee -a "$log"
if [ -z "$custom_network" ] || [ "$custom_network" = "${networks[0]}" ]; then
  echo "FAILED custom retarget profile did not change NetworkDigest" | tee -a "$log"
  exit 1
fi
kill -TERM -"$custom_pid" 2>/dev/null || true
steady_start=$(date +%s)
echo "STEADY_START $(date -Iseconds) seconds=$steady_seconds" | tee -a "$log"
quiet=20
if [ "$steady_seconds" -lt 40 ]; then
  quiet=5
fi
mining_on=0
if [ "$steady_seconds" -gt 0 ]; then
  curl -fsS -m 10 -X POST "http://${controls[0]}/v1/mining" \
    -H 'Content-Type: application/json' \
    -d '{"enabled":true}' >/dev/null
  mining_on=1
  echo "MINING_ON node=0 quiet_tail=${quiet}s" | tee -a "$log"
fi
if [ "$steady_seconds" -gt 0 ]; then
  next_sample=$steady_start
  partitioned=0
  restarted=0
  healed=0
  while [ $(( $(date +%s) - steady_start )) -lt "$steady_seconds" ]; do
    now=$(date +%s)
    elapsed=$((now - steady_start))
    if [ "$now" -ge "$next_sample" ]; then
      sample
      next_sample=$((now + 10))
    fi
    if [ "$mining_on" -eq 1 ] && [ "$elapsed" -ge $((steady_seconds - quiet)) ]; then
      curl -fsS -m 10 -X POST "http://${controls[0]}/v1/mining" \
        -H 'Content-Type: application/json' \
        -d '{"enabled":false}' >/dev/null
      mining_on=0
      echo "MINING_OFF node=0 at=${elapsed}s" | tee -a "$log"
    fi
    if [ "$partitioned" -eq 0 ] && [ "$elapsed" -ge 30 ]; then
      curl -fsS -m 10 -X POST "http://${controls[2]}/v1/disconnect" >/dev/null
      echo "PARTITION node=2 at=${elapsed}s" | tee -a "$log"
      partitioned=1
    fi
    if [ "$partitioned" -eq 1 ] && [ "$healed" -eq 0 ] && [ "$elapsed" -ge 50 ]; then
      curl -fsS -m 10 -X POST "http://${controls[2]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[0]}\"}" >/dev/null
      curl -fsS -m 10 -X POST "http://${controls[0]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[2]}\"}" >/dev/null
      echo "HEAL node=2 at=${elapsed}s" | tee -a "$log"
      healed=1
    fi
    if [ "$restarted" -eq 0 ] && [ "$elapsed" -ge 90 ]; then
      kill -TERM -"${pids[1]}" 2>/dev/null || true
      sleep 1
      setsid "$bin" \
        --data-dir "$work/n1" \
        --port 0 \
        --control 127.0.0.1:0 \
        --no-discovery \
        --network devnet \
        --mine-interval 200ms \
        --coinbase-script-hex 1111111111111111111111111111111111111111 \
        >"$work/n1/stdout-restart.log" 2>"$work/n1/stderr-restart.log" &
      pids[1]=$!
      for _ in $(seq 1 80); do
        if grep -q '^ADRENO_READY ' "$work/n1/stdout-restart.log"; then
          break
        fi
        sleep 0.25
      done
      ready=$(grep '^ADRENO_READY ' "$work/n1/stdout-restart.log" | head -n 1)
      controls[1]=$(printf '%s\n' "$ready" | sed -n 's/.*control=//p')
      peers[1]=$(field "$work/n1/stdout-restart.log" ADRENO_PEER)
      curl -fsS -m 10 -X POST "http://${controls[1]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[0]}\"}" >/dev/null
      curl -fsS -m 10 -X POST "http://${controls[0]}/v1/connect" -H 'Content-Type: application/json' -d "{\"addr\":\"${peers[1]}\"}" >/dev/null
      echo "RESTART node=1 control=${controls[1]} peer=${peers[1]} at=${elapsed}s" | tee -a "$log"
      restarted=1
    fi
    sleep 1
  done
fi
sample
steady_end=$(date +%s)
echo "STEADY_END $(date -Iseconds) STEADY_ELAPSED $((steady_end - steady_start))s" | tee -a "$log"
t0=$(curl -fsS -m 5 "http://${controls[0]}/v1/diagnostic")
t1=$(curl -fsS -m 5 "http://${controls[1]}/v1/diagnostic")
t2=$(curl -fsS -m 5 "http://${controls[2]}/v1/diagnostic")
tip0=$(jq -r .tip <<<"$t0")
tip1=$(jq -r .tip <<<"$t1")
tip2=$(jq -r .tip <<<"$t2")
d0=$(jq -r .state_digest <<<"$t0")
d1=$(jq -r .state_digest <<<"$t1")
d2=$(jq -r .state_digest <<<"$t2")
end_s=$(date +%s)
echo "END $(date -Iseconds) ELAPSED $((end_s - start_s))s" | tee -a "$log"
if [ "$tip0" != "$tip1" ] || [ "$tip0" != "$tip2" ] || [ "$d0" != "$d1" ] || [ "$d0" != "$d2" ]; then
  echo "FAILED final convergence tip0=$tip0 tip1=$tip1 tip2=$tip2" | tee -a "$log"
  exit 1
fi
final_height=$(jq -r .height <<<"$t0")
if [ "$steady_seconds" -ge 60 ] && [ "$final_height" -le "${match_height:-0}" ]; then
  echo "FAILED height did not advance match=${match_height:-0} final=$final_height" | tee -a "$log"
  exit 1
fi
echo "FINAL tip=$tip0 height=$final_height work=$(jq -r .work <<<"$t0") digest=$d0 network=${networks[0]}" | tee -a "$log"
artifact_dir="$root/artifacts/hardening/verification/endurance/$(basename "$work")"
mkdir -p "$artifact_dir"
cp "$log" "$artifact_dir/endurance.log"
cp "$metrics" "$artifact_dir/metrics.csv"
echo "PASS dir=$work steady=${steady_seconds}s" | tee -a "$log"
cp "$log" "$artifact_dir/endurance.log"
