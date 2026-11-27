#!/usr/bin/env bash
set -eu
q="$(cd "$(dirname "$0")" && pwd)"
w="$(cat /tmp/adreno-continuation-work)"
export ADRENO_OWNER_HOST_RECORD="$q/host-supervisor.json"
export ADRENO_STAGE_SOURCE="$w/v2-incremental"
export ADRENO_QUALIFICATION_IDENTITY="$q/v2-incremental-identity.json"
export PYTHONDONTWRITEBYTECODE=1
python3 - "$q" "$w" <<'PY'
from pathlib import Path
import json,hashlib,sys
q,w=map(Path,sys.argv[1:])
source=json.loads((q/'v2-incremental-manifest.json').read_text())
digest=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
assert digest(w/'gochain-v2-incremental')==source['binary_sha256']
assert digest(w/'v2-incremental/tools/protocolref/v2hist.py')==source['files']['tools/protocolref/v2hist.py']['sha256']
record=dict(binary_sha256=source['binary_sha256'],source_fingerprint=source['source_sha256'],harness_sha256=digest(q/'dist_native_v2.py'),host_guard_sha256=digest(q/'host_guard.py'),host_record_sha256=digest(q/'host-supervisor.json'),dependencies=(q/'evidence/v2-incremental/modules.txt').read_text().splitlines(),network='cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c',consensus_profile='native-v2')
with (q/'v2-incremental-identity.json').open('x') as out: json.dump(record,out,indent=2)
PY
any_fail=0
for profile in dependent_capacity capacity standard adversarial witness; do
 run="$w/qualification/v2-incremental-$profile-1"
 dest="$q/evidence/v2-incremental-$profile-1"
 mkdir -p "$dest"
 case "$profile" in
   capacity|dependent_capacity) cmd=( "$q/v2-incremental_$profile.py" ) ;;
   *) cmd=( "$q/dist_native_v2.py" "$profile" ) ;;
 esac
 set +e
 /usr/bin/time -v -o "$dest/resources.txt" python3 "${cmd[@]}" "$w/gochain-v2-incremental" "$run" > "$dest/driver.log" 2>&1
 rc=$?
 set -e
 echo "$rc" > "$dest/exit"
 for f in "$run/"{result.json,*.log,*replay*.txt,*-lifecycle.jsonl}; do
  if [ -f "$f" ]; then cp "$f" "$dest/"; fi
 done
 cat "$dest/driver.log"
 if [ "$rc" -ne 0 ]; then any_fail=1; fi
done
exit "$any_fail"
