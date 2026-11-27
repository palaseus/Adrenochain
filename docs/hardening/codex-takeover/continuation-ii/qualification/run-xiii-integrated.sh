#!/usr/bin/env bash
set -eu
q="$(cd "$(dirname "$0")" && pwd)"
w="$(cat /tmp/adreno-continuation-work)"
export ADRENO_XIII_MANIFEST="$q/xiii-integrated-manifest.json"
export ADRENO_XIII_BINARY="$w/gochain-xiii-integrated"
run_one() {
 name="$1"; height="$2"; senders="$3"; expected="$4"
 run="$w/qualification/$name"
 set +e
 bash "$q/run-xiii.sh" "$height" "$run" "$senders"
 rc=$?
 set -e
 mkdir -p "$q/evidence/$name"
 echo "$rc" > "$q/evidence/$name/exit"
 cp "$run.resources.txt" "$q/evidence/$name/"
 for f in "$run"/*.json "$run"/*.log "$run"/*.txt; do
  if [ -f "$f" ]; then cp "$f" "$q/evidence/$name/"; fi
 done
 [ "$rc" = "$expected" ]
 python3 - "$run/result.json" "$height" "$expected" <<'PY'
import json,sys
r=json.load(open(sys.argv[1]))
assert r["result"]==("HARNESS_SMOKE" if sys.argv[3]=="2" else "PASS")
assert r["final"]["height"]==int(sys.argv[2]) and r["reconciliation"]=="PASS"
assert r["durable_progress"]=="PASS" and r["applied_page_wire_bytes"]>0
PY
}
run_one xiii-integrated-smoke-1 130 "$w/qualification/smoke-130" 2
run_one xiii-integrated-9999-1 9999 '/media/genius/INTERNAL SSD/adreno-post-endurance/evidence/xiii/h9999' 2
