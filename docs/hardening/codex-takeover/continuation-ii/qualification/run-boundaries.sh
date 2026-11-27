#!/usr/bin/env bash
set -eu
q="$(cd "$(dirname "$0")" && pwd)"
w="$(cat /tmp/adreno-continuation-work)"
base="$w/qualification"
export ADRENO_OWNER_HOST_RECORD="$q/host-supervisor.json"
export ADRENO_XIII_MANIFEST="$q/xiii-integrated-manifest.json"
export ADRENO_XIII_BINARY="$w/gochain-xiii-integrated"
export PYTHONDONTWRITEBYTECODE=1
for attempt in $(seq 1 240); do
 if [ -s "$q/evidence/xiii-integrated-9999-1/exit" ]; then break; fi
 sleep 5
done
test "$(cat "$q/evidence/xiii-integrated-9999-1/exit")" = 2
python3 - "$base/xiii-integrated-9999-1/result.json" <<'PY'
import json,sys
r=json.load(open(sys.argv[1]))
assert r["result"]=="HARNESS_SMOKE"
assert r["final"]["height"]==9999 and r["final"]["work"]=="20000" and r["final"]["outstanding"]==9999000005
assert r["reconciliation"]=="PASS" and r["durable_progress"]=="PASS"
assert r["applied_page_wire_bytes"]>0 and not r["copies_receiver_database"]
PY
mkdir "$base/boundary-extension"
cp -a "$base/xiii-integrated-9999-1/server-b/." "$base/boundary-extension/"
GOMAXPROCS=1 /usr/bin/time -v -o "$q/evidence/extension.resources.txt"  "$w/extend-retained-xiii" -blocks 10301 -dir "$base/boundary-extension" -profile retained-prefix-extension  > "$q/evidence/extension.json"
python3 "$q/create-boundary-senders.py" "$base/boundary-extension" "$base/boundary-senders"
for h in 10000 10001 10301; do
 name="xiii-integrated-$h-1"
 run="$base/$name"
 dest="$q/evidence/$name"
 mkdir -p "$dest"
 set +e
 bash "$q/run-xiii.sh" "$h" "$run" "$base/boundary-senders/$h" > "$dest/driver.log" 2>&1
 rc=$?
 set -e
 echo "$rc" > "$dest/exit"
 cp "$run.resources.txt" "$dest/"
 for f in "$run"/*.json "$run"/*.log "$run"/*.txt; do
  if [ -f "$f" ]; then cp "$f" "$dest/"; fi
 done
 if [ "$rc" != 0 ]; then cat "$dest/driver.log"; exit "$rc"; fi
 python3 - "$run/result.json" "$h" <<'PY'
import json,sys
r=json.load(open(sys.argv[1]))
assert r["result"]==r["gate_b"]==r["durable_progress"]==r["reconciliation"]=="PASS"
assert r["final"]["height"]==int(sys.argv[2]) and r["applied_page_wire_bytes"]>0
assert all(e["exit"]==0 for e in r["owned_process_exits"])
PY
done
