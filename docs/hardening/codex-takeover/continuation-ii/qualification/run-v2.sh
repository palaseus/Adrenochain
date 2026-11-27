#!/usr/bin/env bash
set -eu
q="$(cd "$(dirname "$0")" && pwd)"
w="$(cat /tmp/adreno-continuation-work)"
export ADRENO_OWNER_HOST_RECORD="$q/host-supervisor.json"
export ADRENO_STAGE_SOURCE="$w/stage"
export ADRENO_QUALIFICATION_IDENTITY="$q/stage2-identity.json"
export PYTHONDONTWRITEBYTECODE=1
python3 - "$q" "$w" <<'PY'
from pathlib import Path
import json,hashlib,sys
q,w=map(Path,sys.argv[1:])
source=json.loads((q.parent/'MANIFEST.json').read_text())['stage2']
def digest(p): return hashlib.sha256(p.read_bytes()).hexdigest()
assert digest(w/'gochain-stage2')==source['binary_sha256']
assert digest(w/'stage/tools/protocolref/v2hist.py')==source['files']['tools/protocolref/v2hist.py']['sha256']
record=dict(binary_sha256=source['binary_sha256'],source_fingerprint=source['source_sha256'],harness_sha256=digest(q/'dist_native_v2.py'),host_guard_sha256=digest(q/'host_guard.py'),host_record_sha256=digest(q/'host-supervisor.json'),dependencies=(q.parent/'evidence/stage-build-modules.txt').read_text().splitlines(),network='cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c',consensus_profile='native-v2')
path=q/'stage2-identity.json'
if path.exists():
 assert json.loads(path.read_text())==record
else:
 with path.open('x') as out: json.dump(record,out,indent=2)
PY
for profile in standard adversarial witness; do
 run="$w/qualification/stage2-$profile-1"
 mkdir -p "$q/evidence/stage2-$profile-1"
 set +e
 /usr/bin/time -v -o "$q/evidence/stage2-$profile-1/resources.txt" python3 "$q/dist_native_v2.py" "$profile" "$w/gochain-stage2" "$run" > "$q/evidence/stage2-$profile-1/driver.log" 2>&1
 rc=$?
 set -e
 echo "$rc" > "$q/evidence/stage2-$profile-1/exit"
 if [ -f "$run/result.json" ]; then cp "$run/result.json" "$q/evidence/stage2-$profile-1/"; fi
 for f in "$run"/*.log "$run"/*replay*.txt; do
  if [ -f "$f" ]; then cp "$f" "$q/evidence/stage2-$profile-1/"; fi
 done
 if [ "$rc" -ne 0 ]; then cat "$q/evidence/stage2-$profile-1/driver.log"; exit "$rc"; fi
done
