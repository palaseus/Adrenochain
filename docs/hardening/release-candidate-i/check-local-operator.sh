#!/usr/bin/env bash
# Safe loopback rehearsal with a fresh directory and only two owned processes.
set -euo pipefail
umask 077
bin="$(realpath "$1")"
work="$2"
repo="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)"
mkdir "$work"
work="$(realpath "$work")"
printf '%s  %s\n' ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64 "$bin" | sha256sum -c
pids=()
cleanup() {
    local pid
    for pid in "${pids[@]}"; do kill -INT "$pid" 2>/dev/null || :; done
    for pid in "${pids[@]}"; do
        local status=0
        wait "$pid" || status=$?
        printf '%s %s\n' "$pid" "$status"
    done
}
trap cleanup EXIT
trap 'exit 124' TERM
post() { curl --max-time 5 -fsS -H 'Content-Type: application/json' -d "$2" "$1"; }
get() { curl --max-time 5 -fsS "$1"; }
until_ok() {
    local limit=$((SECONDS+30))
    until "$@"; do
        (( SECONDS < limit )) || return 1
        sleep 0.25
    done
}
"$bin" v2dev keygen --kind classical --out "$work/miner.key" >"$work/miner-public.json"
program="$(jq -er .program_hex "$work/miner-public.json")"
printf 'api:\n  enabled: false\nmonitoring:\n  enabled: false\n' >"$work/local.yaml"
launch() {
    "$bin" --config "$work/local.yaml" --network native-v2 \
      --data-dir "$work/$1" --coinbase-script-hex "$program" \
      --listen-ip 127.0.0.1 --port 0 --no-discovery \
      --control 127.0.0.1:0 --mining=false --mine-interval 1s \
      --tx-events "$work/$1-lifecycle.jsonl" >"$work/$1.log" 2>&1 &
    pids+=("$!")
    until_ok grep -q '^ADRENO_NETWORK ' "$work/$1.log"
}
control() { sed -n 's/^ADRENO_READY control=/http:\/\//p' "$work/$1.log" | tail -1; }
launch a
launch b
a="$(control a)"
b="$(control b)"
network=cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c
get "$a/v1/block?height=0" >"$work/a-genesis.json"
get "$b/v1/block?height=0" >"$work/b-genesis.json"
genesis="$(jq -er 'select(.height==0 and .canonical) | .hash' "$work/a-genesis.json")"
jq -e --arg h "$genesis" '.height==0 and .canonical and .hash==$h' "$work/b-genesis.json"
for node in "$a" "$b"; do
    get "$node/v1/diagnostic" | jq -e --arg n "$network" '.network==$n and .consensus_profile=="native-v2" and .height==0 and (.publication_reopen_required|not)'
done
peer="$(get "$a/v1/peers" | jq -er .self)"
post "$b/v1/connect" "$(jq -nc --arg addr "$peer" '{addr:$addr}')" | jq -e .connected
post "$a/v1/mining" '{"enabled":true}' | jq -e .mining
coin_exists() { get "$a/v1/diagnostic" | jq -e 'any(.utxos[]; .coinbase and .value==1000000)' >/dev/null; }
until_ok coin_exists
post "$a/v1/mining" '{"enabled":false}' | jq -e '.mining==false'
get "$a/v1/diagnostic" | jq '[.utxos[] | select(.coinbase and .value==1000000)][0]' >"$work/coin.json"
coin=$(jq -er .tx_hash "$work/coin.json")
index=$(jq -er .index "$work/coin.json")
value=$(jq -er .value "$work/coin.json")
"$bin" v2dev spend --network "$network" --key "$work/miner.key" --prev "$coin" \
  --index "$index" --prev-value "$value" --fee 1000 \
  --out "legacy:$program:$((value-1000))" --tx-out "$work/spend.json" >"$work/spend-public.json"
envelope=$(jq -er .envelope "$work/spend-public.json")
b_has_coin() { get "$b/v1/diagnostic" | jq -e --arg id "$coin" 'any(.utxos[]; .tx_hash==$id)' >/dev/null; }
until_ok b_has_coin
post "$a/v1/transaction" "@$work/spend.json" | jq -e .accepted
b_has_pending() { get "$b/v1/diagnostic" | jq -e --arg id "$envelope" '.mempool | index($id)!=null' >/dev/null; }
until_ok b_has_pending
post "$a/v1/mining" '{"enabled":true}' | jq -e .mining
b_confirmed() {
    get "$b/v1/transaction?hash=$envelope" 2>/dev/null | jq -e .canonical >/dev/null
}
until_ok b_confirmed
post "$a/v1/mining" '{"enabled":false}' | jq -e '.mining==false'
converged() {
    local left right
    left="$(get "$a/v1/diagnostic" | jq -c '{network,tip,height,work,utxo_count,state_digest,outstanding}')"
    right="$(get "$b/v1/diagnostic" | jq -c '{network,tip,height,work,utxo_count,state_digest,outstanding}')"
    [[ -n "$left" && "$left" == "$right" ]] || return 1
    printf '%s\n' "$right" >"$work/final.json"
}
until_ok converged
mkdir "$work/chain"
get "$b/v1/diagnostic" >"$work/chain/diagnostic.json"
last="$(jq -er .height "$work/final.json")"
for ((height=0; height<=last; height++)); do
    printf -v file 'block-%08d.json' "$height"
    get "$b/v1/block?height=$height" >"$work/chain/$file"
done
python3 "$repo/scripts/operator-evidence.py" collect --control "${a#http://}" \
  --node-id loopback-a --binary "$bin" --output "$work/operator-a.json"
python3 "$repo/scripts/operator-evidence.py" collect --control "${b#http://}" \
  --node-id loopback-b --binary "$bin" --output "$work/operator-b.json"
python3 "$repo/scripts/operator-evidence.py" qualify --count 2 \
  --binary-sha256 ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64 \
  --network "$network" --genesis "$genesis" --consensus-profile native-v2 \
  --release unreleased "$work/operator-a.json" "$work/operator-b.json" >"$work/qualification.json"
trap - EXIT
cleanup >"$work/owned-exits.txt"
awk '$2 != 0 { bad=1 } END { exit (NR!=2 || bad) }' "$work/owned-exits.txt"
