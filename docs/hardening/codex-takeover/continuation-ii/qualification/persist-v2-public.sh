#!/usr/bin/env bash
set -eu
q="$(cd "$(dirname "$0")" && pwd)"
w="$(cat /tmp/adreno-continuation-work)"
for arg in "$@"; do
  run="$w/qualification/$arg"
  dest="$q/evidence/$arg"
  test -f "$run/result.json"
  mkdir -p "$dest/public"
  for file in "$run"/*.pub.json "$run"/*-lifecycle.jsonl "$run"/*.tx.json "$run"/result.json; do
    if [ -f "$file" ]; then cp "$file" "$dest/public/"; fi
  done
  for node in "$run"/n[0-9]; do
    if [ -d "$node/chain" ]; then
       mkdir -p "$dest/public/${node##*/}"
       cp -r "$node/chain" "$dest/public/${node##*/}/"
    fi
  done
done
