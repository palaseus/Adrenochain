#!/usr/bin/env bash
# Fresh controlled loopback demo; maximum 240s steady + 600s drain, plus setup.
set -euo pipefail
if [ "$#" -ne 1 ]; then echo 'usage: demo-native.sh /absolute/qualified/bin-directory' >&2; exit 2; fi
demo_bins=$(readlink -f "$1")
export ADRENO_NODE_BIN="$demo_bins/adrenochain"
export ADRENO_TXWORK_BIN="$demo_bins/devnet-txwork"
export ADRENO_EXPECT_NODE_SHA256=4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0
export ADRENO_EXPECT_TXWORK_SHA256=67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120
export ADRENO_EXPECT_NETWORK=f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e
export ADRENO_ENDURANCE_SECONDS=240 ADRENO_TX_MIN_CONFIRMED=20 ADRENO_DRAIN_SECONDS=600
export ADRENO_TX_SEED=20261124 ADRENO_TX_EVERY=2s ADRENO_TX_AMOUNT=1000 ADRENO_TX_FEE=546
export ADRENO_PARTITION2_AT=90 ADRENO_HEAL2_AT=120 ADRENO_RESTART2_AT=160
exec bash "$(dirname "$0")/devnet-tx-endurance.sh"
