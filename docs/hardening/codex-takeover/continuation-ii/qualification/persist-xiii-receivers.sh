#!/usr/bin/env bash
set -eu
q="$(cd "$(dirname "$0")" && pwd)"
w="$(cat /tmp/adreno-continuation-work)"
for height in 9999 10000 10001 10301; do
 name="xiii-integrated-$height-1"
 dst="$q/evidence/$name"
 run="$w/qualification/$name"
 for i in $(seq 1 720); do
  if [ -s "$dst/exit" ] && [ -s "$dst/result.json" ]; then break; fi
  sleep 5
 done
 code="$(cat "$dst/exit")"
 if [ "$height" = 9999 ]; then test "$code" = 2; else test "$code" = 0; fi
 PYTHONDONTWRITEBYTECODE=1 python3 "$q/verify-xiii-state.py" "$w/stage/tools/protocolref/v1store.py" "$run" > "$dst/independent-state.json"
 printf '0\n' > "$dst/independent-state.exit"
 (
  cd "$run/receiver"
  find . -maxdepth 1 -type f -printf '%P\n' | grep -E '^([0-9a-f]{64}|chainstate|sync-progress-v2\.json)$' | LC_ALL=C sort |
   tar --verbatim-files-from -T - -czf "$dst/receiver-canonical.tar.gz"
 )
 (cd "$dst" && sha256sum receiver-canonical.tar.gz > receiver-canonical.sha256)
 cat "$dst/independent-state.json"
done
