#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 2 ]]; then
    echo "usage: bash build.sh UPSTREAM_ARCHIVE NEW_OUTPUT" >&2
    exit 2
fi
archive="$(realpath "$1")"
output="$(realpath -m "$2")"
here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
test ! -e "$output"
printf '%s  %s\n' 27254e84170bd296ad9e1c8082350d5761a8e5ee2e81404d12ce2e4b9765aa19 "$archive" | sha256sum -c >&2
tmp="$(mktemp -d)"
trap 'rm -rf -- "$tmp"' EXIT
tar -xzf "$archive" -C "$tmp"
upstream="$tmp/pq-code-package-mldsa-native-c9999d7/mldsa"
LC_ALL=C gcc -O2 -std=c99 -Wall -Wextra -Werror \
    -DMLD_CONFIG_PARAMETER_SET=65 -DMLD_CONFIG_NAMESPACE_PREFIX=mldsa -DMLD_CONFIG_NO_RANDOMIZED_API \
    -I "$upstream" "$here/verify.c" "$upstream/mldsa_native.c" -o "$output"
