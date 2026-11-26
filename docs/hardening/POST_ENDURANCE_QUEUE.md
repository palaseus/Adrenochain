# Post-endurance qualification queue

**Not started.** At the last `systemctl --user show` in this window, `adreno-24h-e70825d326bf.service` was `active`/`running` and `ExecMainExitTimestamp` was empty. Elapsed time is not a pass. This queue is frozen V1 closeout first, then one Native V2 profile at a time. It does not start XXIII.

Stop at the first failure. Do not edit the acceptance numbers after seeing a result. Do not point any command at `/tmp/adreno-tx-endurance.sM9lKh`. A profile `PASS` does not set `binary_qualified`, does not freeze the specification, and is not LEVEL 4.

## Fingerprints

| Item | SHA-256 or identity |
| --- | --- |
| Frozen V1 node | `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0` |
| Frozen txwork | `67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120` |
| Endurance network | `f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e` |
| Smoke-2 node | `b2161d55d27f5189a5cac9495ddfdd7c28f44f88d12e94b8bcd7f1e107d315ce` |
| V2 candidate | `91be2e1fa04b4e6be674f681fd0fa33fbc6d082ca64716c2159b9c668c2337e5` at `/tmp/adreno-xxii-b-bin/adrenochain` |
| Harness | `a9c9d4cf32ede9d7e5b643a4b3633b804cee1d6ad8b21bb5732a8c16c3757496` |
| Steady floor | 86400 seconds and 12000 steady confirmations. The workload flag 86360 is not the floor. |

The candidate label is `XXIIB_CANDIDATE` only when the hash matches. `FROZEN_V1` must not be started. `XXII_SMOKE2` must not be reported as the candidate.

## Resources

Need at least 2GiB free before a profile and stop before 1GiB. `/` and `/tmp` are the same filesystem. Run one profile at a time. The harness sets `GOMAXPROCS=1` on the nodes it starts. Do not add `go test -race`, fuzz, a large XIII history, or an ML-DSA build beside a running profile.

## 1. Supervisor

```bash
systemctl --user show adreno-24h-e70825d326bf.service -p ActiveState -p SubState -p ExecMainExitTimestamp -p ExecMainStatus -p Result
```

Stop if `ExecMainExitTimestamp` is empty or `ActiveState` is `active`. Do not infer success from `Result=success` while the process is running.

## 2. Copy, then reconcile

After the unit is inactive, measure the store with `du -s` and refuse the copy when free space is below that size plus 1GiB. Copy to a new directory whose path does not contain `adreno-tx-endurance` or `sM9lKh`. Do not create that copy during the live window.

```bash
python3 "/media/genius/INTERNAL SSD/adreno-xxii-b/scripts/closeout-endurance-24h.py" reconcile /path/to/stopped-copy
```

Evidence is the JSON on stdout. Acceptance is exit 0, `result=PASS`, `not_native_v2=true`, and `experiment=FROZEN_V1_NOT_V2`. The frozen criteria are 86400 seconds, 12000 steady confirmations, drain evidence, competing history, retarget, restart of node 1, both conflicts accepted, unexplained absences 0, the frozen network and binary hashes, and monetary identity `outstanding = 5 + 1000000 * height`.

Stop on exit 1 (`FAIL`), exit 2 (`REFUSED` or `RESOURCE_LIMIT`), or exit 3 (`BLOCKED`). A missing supervisor record, a live process, or a missing harness snapshot is not a pass. This result is not Native V2 endurance.

## 3. Candidate identity

```bash
sha256sum "/tmp/adreno-xxii-b-bin/adrenochain"
python3 "/media/genius/INTERNAL SSD/adreno-xxii-b/tools/qualify/dist_native_v2.py" self-check
```

Stop unless the hash is `91be2e1f…` and self-check prints `HARNESS_SELF_CHECK_OK`. Self-check does not start a node.

## 4. Standard, then adversarial, then witness

Run the next command only if the previous one exited 0 and its `result.json` says `PASS` with `binary_label` `XXIIB_CANDIDATE` and `nodes_started` true. Any other result stops the queue. Preserve the directory.

```bash
python3 "/media/genius/INTERNAL SSD/adreno-xxii-b/tools/qualify/dist_native_v2.py" standard /tmp/adreno-xxii-b-bin/adrenochain /tmp/adreno-xxii-b-standard-1
python3 "/media/genius/INTERNAL SSD/adreno-xxii-b/tools/qualify/dist_native_v2.py" adversarial /tmp/adreno-xxii-b-bin/adrenochain /tmp/adreno-xxii-b-adversarial-1
python3 "/media/genius/INTERNAL SSD/adreno-xxii-b/tools/qualify/dist_native_v2.py" witness /tmp/adreno-xxii-b-bin/adrenochain /tmp/adreno-xxii-b-witness-1
```

Evidence for each is `result.json`, the chain dumps, and the replay text. Acceptance adds the profile's own checks: 12 transactions and a rejected invalid witness for standard; equal work keeping both incumbents and a heavier branch winning for adversarial; one IntentID with two witnesses and a surviving child for witness. `PQ_AUTH_NOT_VERIFIED` must remain. `HYBRID_AUTH_OK` and `COMPLETE` must not appear. `binary_qualified` stays false.

While the exit timestamp is empty these commands exit 3, write `nodes_started: false`, and start nothing. That blocked result is not a profile pass.

## 5. XIII receiver, only after the three profiles

Gate B is height 10000 or more, with receiver and server agreement, durable progress across a restart, and peer substitution. A 130-block run is a harness smoke and is not Gate B.

```bash
python3 "/media/genius/INTERNAL SSD/adreno-xxii-b/tools/qualify/xiii_receiver.py" run 10000 /tmp/adreno-xxii-b-xiii-10000
```

Stop if free space would fall below 2GiB plus three times `blocks * 8192` bytes. The command refuses while the endurance unit is active. It must not copy the server database onto the receiver. Evidence is `result.json` plus the reconciler lines `V1_STORE_AGREE`. Exit 0 is the only Gate B pass, and only at height 10000 or above. `SIGNATURES_NOT_VERIFIED` stays. This queue does not authorize `--allow-100000`.

## Explicitly outside this queue

- XIV `qualify-txledger.sh smoke`. It builds and sends SIGKILL. Do not point it at a live store.
- Fetching or compiling `mldsa-native`. The pin is `docs/hardening/MLDSA_NATIVE_PIN.md`. The archive hash is not known yet.
- Schema 2 storage, race, fuzz, and Groth16.
- Continuation XXIII, a merge of XIII or XIV, and any edit to the frozen V1 executable.
