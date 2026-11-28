# RC II controlled private-network procedure

Use published RC II commit `6b366a9f7ca9ea1438dcd199a9c56f040392d854` for controlled private testing. Independent three-operator execution is **BLOCKED**. Each approved participant must administer a separate machine, store, and identity. Establish out-of-band approval for participants, peer addresses, configured genesis, restricted application reachability, traffic limits, and start and stop authority before connecting.

## Candidate and topology

Each operator independently checks the [source inventory and executable](README.md#build-and-verify). Carry the verified Git commit, tree and executable SHA-256 in the acceptance record. Set `BIN` to the verified absolute binary path and retain this identity:

```bash
RC2_SHA=457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9
printf '%s  %s\n' "$RC2_SHA" "$BIN" | sha256sum -c
```

Use the Native V2 profile on a dedicated private segment with no route to a gateway offering UPnP or NAT-PMP. Enable only explicit peering and use `--no-discovery`. Keep API and monitoring disabled for this procedure. Bind diagnostics and control to numeric loopback, and confirm listening sockets with `ss -lntup`. RC II retains RC I's libp2p NAT mapping behavior. The private topology must prevent gateway mapping. Gateway isolation, remote operator authorization and firewall configuration remain owner responsibilities.

Reuse the RC I operator procedure from disposable key generation and configured genesis through startup, peering, incident handling, and transactions. Use the RC II executable and the strict comparison below throughout. Use the public C verification path on exported ML-DSA inputs. [Common setup and launch](../release-candidate-i/OPERATOR.md#rebuild-and-launch) · [Acceptance scenarios](../release-candidate-i/OPERATOR.md#acceptance-matrix) · [Transactions](../release-candidate-i/OPERATOR.md#transactions-and-controlled-mining)

## Acceptance and replay

Record the identities of all three authorized operators out of band. Compare three locally collected records with the agreed network and genesis:

```bash
python3 scripts/operator-evidence.py qualify --count 3 \
  --binary-sha256 "$RC2_SHA" --network "$EXPECTED_NETWORK" \
  --genesis "$EXPECTED_GENESIS_HASH" --consensus-profile native-v2 \
  --release unreleased node-a.json node-b.json node-c.json
```

Require strict PASS and separately confirm independent administration. The comparison checks publication health, exact tip, work, state and candidate identity. After each required recovery transition, repeat collection and comparison. For dependency recovery, confirm receiver-side admission of a retransmitted parent before attempting its child. Include a valid spend after recovery to check ordinary admission and template construction.

Export the common canonical chain to a private `$EXPORT/chain` directory with the agreed genesis program `$PROGRAM`. Use the [common export walkthrough](../release-candidate-i/OPERATOR.md#evidence-and-independent-checking), then run:

```bash
python3 tools/protocolref/v2hist.py "$EXPORT/chain" "41444e56320001$PROGRAM" \
  "$EXPORT/pq-inputs.json"
bash tools/protocolref/independent-mldsa/build.sh "$BUILD/mldsa-native.tar.gz" "$BUILD/operator-verify65"
python3 tools/protocolref/independent-mldsa/check.py "$BUILD/operator-verify65" "$EXPORT/pq-inputs.json"
```

Require matching digest, supply and work from independent replay and a successful ML-DSA result. The archive comes from the [pinned verifier procedure](VERIFIER.md). Retain the checksums and the sanitized acceptance records. Keep keys, addresses and raw stores private.

## Local smoke

The following disposable three-process test passed with the verified RC II executable. It exercises signatures, relay, disconnection catch-up, restart and document commitments. The compact evidence package separately verifies strict final-state agreement and independent replay.

```bash
REVIEW_ROOT="$PWD"
SMOKE="$(mktemp -d)"
printf 'api:\n  enabled: false\nmonitoring:\n  enabled: false\n' > "$SMOKE/config.yaml"
(cd "$SMOKE" && umask 077 && timeout --kill-after=10 125 bash \
  "$REVIEW_ROOT/scripts/distributed-native-v2.sh" smoke "$BIN" "$SMOKE/run")
```

The qualification gates still require independently administered machines and approved topology. [Curated smoke evidence](evidence/manifest.json)
