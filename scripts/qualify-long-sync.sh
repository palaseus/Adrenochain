#!/bin/sh
# Prepared long-history plan. This script does not mine, sync, or start a node.
echo "PREPARED_NOT_RUN"
echo "candidate=/tmp/adreno-xiii"
echo "frozen_native_sha256=4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0"
echo "Do not run resource-intensive qualification while adreno-24h-e70825d326bf.service is active."
echo "After that service has exited, follow docs/hardening/LONG_HISTORY_SYNC.md."
echo "Required native heights: 9999 10000 10001 10301 25000"
echo "Optional native height: 100000"
echo "Distinguish synthetic pages, native-valid histories, libp2p transfer, and live mining."
exit 2
