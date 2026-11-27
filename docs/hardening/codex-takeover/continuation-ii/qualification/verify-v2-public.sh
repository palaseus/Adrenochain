#!/usr/bin/env bash
set -eu
q="$(cd "$(dirname "$0")" && pwd)"
w="$(cat /tmp/adreno-continuation-work)"
verifier='/media/genius/INTERNAL SSD/adreno-post-endurance/opt/mldsa-verify/verify65'
for name in "$@"; do
 src="$w/stage"
 case "$name" in stage2b-*) src="$w/stage2b";; v2-incremental-*) src="$w/v2-incremental";; v2-integrated-*) src="$w/v2-integrated";; esac
 run="$w/qualification/$name"
 dst="$q/evidence/$name"
 test "$(cat "$dst/exit")" = 0
 key="$run/miner.pub.json"
 if [ ! -f "$key" ]; then key="$run/classical.pub.json"; fi
 script="$(python3 -c 'import json,sys; print("41444e56320001"+json.load(open(sys.argv[1]))["program_hex"])' "$key")"
 export PYTHONDONTWRITEBYTECODE=1
 set +e
 python3 "$src/tools/protocolref/v2hist.py" "$run/n0/chain" "$script" "$run/qualification-pq.json" > "$dst/qualification-replay.log" 2>&1
 r=$?
 set -e
 echo "$r" > "$dst/qualification-replay.exit"
 if [ "$r" -ne 0 ]; then cat "$dst/qualification-replay.log"; exit "$r"; fi
 set +e
 python3 "$src/tools/protocolref/verify_exported_mldsa.py" "$verifier" "$run/qualification-pq.json" "$run/qualification-pq-verified" > "$dst/qualification-pq-driver.log" 2>&1
 r=$?
 set -e
 echo "$r" > "$dst/qualification-pq.exit"
 cp "$run/qualification-pq.json" "$dst/"
 cp "$run/qualification-pq-verified/result.json" "$dst/qualification-pq-result.json"
 cp "$run/qualification-pq-verified/verify.log" "$dst/qualification-pq-verify.log"
 cat "$dst/qualification-pq-driver.log"
 if [ "$r" -ne 0 ]; then exit "$r"; fi
done
