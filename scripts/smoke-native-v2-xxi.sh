#!/usr/bin/env bash
# Bounded single-process Native V2 lifecycle. It refuses the endurance store.
set -euo pipefail
export GOMAXPROCS=2
root="$(cd "$(dirname "$0")/.." && pwd)"
bin="${1:?binary}"
run="${2:?run directory}"
case "$run" in
  *adreno-tx-endurance*|*sM9lKh*) echo "refusing endurance path" >&2; exit 2 ;;
esac
mkdir -p "$run"
keys="$run/keys"
data="$run/data"
mkdir -p "$keys"
doc="$run/document.txt"
printf 'adrenochain native-v2 development anchor\n' > "$doc"
salt="$(printf '42%.0s' {1..32})"
log="$run/node.log"
pid=""
cleanup() {
  if [[ -n "${pid}" ]] && kill -0 "$pid" 2>/dev/null; then
    kill -INT "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
}
trap cleanup EXIT

"$bin" v2dev keygen --kind classical --out "$keys/miner.json" > "$run/miner.pub.json"
"$bin" v2dev keygen --kind mldsa --out "$keys/ml.json" > "$run/ml.pub.json"
"$bin" v2dev keygen --kind hybrid --out "$keys/hybrid.json" > "$run/hybrid.pub.json"
prog="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["program_hex"])' "$run/miner.pub.json")"
mlock="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["lock_body_hex"])' "$run/ml.pub.json")"
hlock="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["lock_body_hex"])' "$run/hybrid.pub.json")"

nice -n 19 "$bin" --network native-v2 --coinbase-script-hex "$prog" \
  --data-dir "$data" --listen-ip 127.0.0.1 --port 0 --no-discovery \
  --control 127.0.0.1:0 --mine-interval 1s >"$log" 2>&1 &
pid="$!"
control=""
for _ in $(seq 1 50); do
  if grep -q '^ADRENO_READY ' "$log" 2>/dev/null; then
    control="http://$(awk '/^ADRENO_READY /{print $2}' "$log" | tail -1 | cut -d= -f2-)"
    break
  fi
  if ! kill -0 "$pid" 2>/dev/null; then
    echo "node exited during startup" >&2
    tail -40 "$log" >&2 || true
    exit 1
  fi
  sleep 0.2
done
[[ -n "$control" ]] || { echo "control address missing" >&2; exit 1; }
network="$(awk '/^ADRENO_NETWORK /{print $2}' "$log" | tail -1)"
echo "control=$control network=$network"

coin="$(python3 - "$control" <<'PY'
import json, sys, time, urllib.request
base = sys.argv[1]
req = urllib.request.Request(base + "/v1/mining", data=b'{"enabled":true}', headers={"Content-Type":"application/json"})
urllib.request.urlopen(req, timeout=5).read()
deadline = time.time() + 20
while time.time() < deadline:
    body = json.load(urllib.request.urlopen(base + "/v1/diagnostic", timeout=5))
    coins = [u for u in body["utxos"] if u.get("coinbase") and u.get("value") == 1000000]
    if coins:
        coins.sort(key=lambda u: u["height"])
        print(coins[0]["tx_hash"])
        sys.exit(0)
    time.sleep(0.3)
sys.exit(1)
PY
)"
python3 - "$control" <<'PY'
import sys, urllib.request
req = urllib.request.Request(sys.argv[1] + "/v1/mining", data=b'{"enabled":false}', headers={"Content-Type":"application/json"})
urllib.request.urlopen(req, timeout=5).read()
PY

"$bin" v2dev anchor --network "$network" --key "$keys/miner.json" --prev "$coin" --index 0 \
  --prev-value 1000000 --fee 10000 --document "$doc" --salt-hex "$salt" \
  --change-body "$prog" --change-value 990000 --control "$control" > "$run/anchor.json"
anchor_env="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["envelope"])' "$run/anchor.json")"
anchor_intent="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["intent"])' "$run/anchor.json")"

python3 - "$control" "$anchor_env" <<'PY'
import json, sys, time, urllib.request
base, env = sys.argv[1:]
req = urllib.request.Request(base + "/v1/mining", data=b'{"enabled":true}', headers={"Content-Type":"application/json"})
urllib.request.urlopen(req, timeout=5).read()
deadline = time.time() + 30
while time.time() < deadline:
    try:
        body = json.load(urllib.request.urlopen(base + "/v1/transaction?hash=" + env, timeout=5))
    except Exception:
        time.sleep(0.4)
        continue
    if body.get("canonical"):
        req = urllib.request.Request(base + "/v1/mining", data=b'{"enabled":false}', headers={"Content-Type":"application/json"})
        urllib.request.urlopen(req, timeout=5).read()
        sys.exit(0)
    time.sleep(0.4)
sys.exit(1)
PY

"$bin" v2dev prove --control "$control" --envelope "$anchor_env" --document "$doc" \
  --salt-hex "$salt" --min-confirmations 0 --require-member > "$run/prove.json"

"$bin" v2dev spend --network "$network" --key "$keys/miner.json" --prev "$anchor_intent" --index 1 \
  --prev-value 990000 --fee 4000 --control "$control" \
  --out "mldsa:${mlock}:200000" --out "hybrid:${hlock}:200000" --out "legacy:${prog}:586000" \
  > "$run/split.json"
split_env="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["envelope"])' "$run/split.json")"
split_intent="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["intent"])' "$run/split.json")"
python3 - "$control" "$split_env" <<'PY'
import json, sys, time, urllib.request
base, env = sys.argv[1:]
req = urllib.request.Request(base + "/v1/mining", data=b'{"enabled":true}', headers={"Content-Type":"application/json"})
urllib.request.urlopen(req, timeout=5).read()
deadline = time.time() + 30
while time.time() < deadline:
    try:
        body = json.load(urllib.request.urlopen(base + "/v1/transaction?hash=" + env, timeout=5))
    except Exception:
        time.sleep(0.4)
        continue
    if body.get("canonical"):
        req = urllib.request.Request(base + "/v1/mining", data=b'{"enabled":false}', headers={"Content-Type":"application/json"})
        urllib.request.urlopen(req, timeout=5).read()
        sys.exit(0)
    time.sleep(0.4)
sys.exit(1)
PY

"$bin" v2dev spend --network "$network" --key "$keys/ml.json" --prev "$split_intent" --index 0 \
  --prev-value 200000 --fee 20000 --control "$control" \
  --out "legacy:${prog}:180000" > "$run/ml-spend.json"
"$bin" v2dev spend --network "$network" --key "$keys/hybrid.json" --prev "$split_intent" --index 1 \
  --prev-value 200000 --fee 20000 --control "$control" \
  --out "legacy:${prog}:180000" > "$run/hybrid-spend.json"
ml_env="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["envelope"])' "$run/ml-spend.json")"
hy_env="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["envelope"])' "$run/hybrid-spend.json")"
python3 - "$control" "$ml_env" "$hy_env" <<'PY'
import json, sys, time, urllib.request
base, left, right = sys.argv[1:]
req = urllib.request.Request(base + "/v1/mining", data=b'{"enabled":true}', headers={"Content-Type":"application/json"})
urllib.request.urlopen(req, timeout=5).read()
need = {left, right}
deadline = time.time() + 40
while time.time() < deadline:
    done = True
    for env in list(need):
        try:
            body = json.load(urllib.request.urlopen(base + "/v1/transaction?hash=" + env, timeout=5))
        except Exception:
            done = False
            continue
        if not body.get("canonical"):
            done = False
    if done:
        req = urllib.request.Request(base + "/v1/mining", data=b'{"enabled":false}', headers={"Content-Type":"application/json"})
        urllib.request.urlopen(req, timeout=5).read()
        sys.exit(0)
    time.sleep(0.4)
sys.exit(1)
PY

python3 - "$control" "$run" <<'PY'
import json, pathlib, sys, urllib.request
base, run = sys.argv[1:]
out = pathlib.Path(run)
diag = json.load(urllib.request.urlopen(base + "/v1/diagnostic", timeout=5))
(out / "diagnostic.json").write_text(json.dumps(diag))
for height in range(int(diag["height"]) + 1):
    body = json.load(urllib.request.urlopen(base + f"/v1/block?height={height}", timeout=5))
    (out / f"block-{height:04d}.json").write_text(json.dumps(body))
print(diag["tip"], diag["height"], diag["state_digest"])
PY
tip_before="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["tip"])' "$run/diagnostic.json")"
cleanup
pid=""
trap - EXIT

nice -n 19 "$bin" --network native-v2 --coinbase-script-hex "$prog" \
  --data-dir "$data" --listen-ip 127.0.0.1 --port 0 --no-discovery \
  --control 127.0.0.1:0 >"$run/restart.log" 2>&1 &
pid="$!"
trap cleanup EXIT
control2=""
for _ in $(seq 1 50); do
  if grep -q '^ADRENO_READY ' "$run/restart.log" 2>/dev/null; then
    control2="http://$(awk '/^ADRENO_READY /{print $2}' "$run/restart.log" | tail -1 | cut -d= -f2-)"
    break
  fi
  sleep 0.2
done
[[ -n "$control2" ]]
python3 - "$control2" "$tip_before" <<'PY'
import json, sys, urllib.request
base, tip = sys.argv[1:]
body = json.load(urllib.request.urlopen(base + "/v1/diagnostic", timeout=5))
if body.get("consensus_profile") != "native-v2" or body.get("tip") != tip:
    raise SystemExit("restart diverged: %s" % body.get("tip"))
print("restart", body["tip"], body["height"])
PY
cleanup
pid=""
set +e
nice -n 19 "$bin" --network devnet --data-dir "$data" --listen-ip 127.0.0.1 --port 0 \
  --no-discovery --control 127.0.0.1:0 >"$run/devnet-reject.log" 2>&1
rc=$?
set -e
[[ "$rc" -ne 0 ]]
grep -q 'refusing' "$run/devnet-reject.log"
python3 "$root/tools/protocolref/v2hist.py" "$run" | tee "$run/replay.txt"
grep -q '^ENCODING_OK$' "$run/replay.txt"
grep -q '^MONETARY_REPLAY_OK$' "$run/replay.txt"
grep -q '^PQ_NOT_VERIFIED$' "$run/replay.txt"
grep -q '^NODE_AGREEMENT_OK$' "$run/replay.txt"
if grep -q 'COMPLETE' "$run/replay.txt"; then
  echo "replay printed a complete status" >&2
  exit 1
fi
echo "SMOKE_OK tip=$tip_before"
