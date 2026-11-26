# Current continuation handoff

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

Continuation XV is in this tree. Read `docs/hardening/CONTINUATION_XV.md`. Document commitments are LEVEL 1. `doccommit anchor` returns `ANCHOR_BLOCKED`. LEVEL 2 is not claimed. The candidate is not wired into `cmd/gochain`.

Continuation XIV remains the detached, uncommitted worktree `/media/genius/INTERNAL SSD/adreno-xiv` at `9ee1cac`. Experimental package `pkg/storage/txledger` is not qualified and is not selected by the supported node. Do not merge it with XV.

Continuation XIII's native sync candidate is the detached, uncommitted worktree `/tmp/adreno-xiii` at `9ee1cac`. Do not merge it with XIV or XV.

The checkpoint remains `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea`. Frozen native SHA-256 remains `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`. `AGENTS.md` is a local constitution file and is not part of the published tree.

`adreno-24h-e70825d326bf.service` was still active when XV was recorded. Evidence is `/tmp/adreno-tx-endurance.sM9lKh`. Do not stop it, edit its harness, or migrate its stores. Seven-day qualification stays blocked until a candidate shows native sync above height 10,000. Public CI is billing-blocked.

```bash
systemctl --user status adreno-24h-e70825d326bf.service --no-pager
bash /tmp/adreno-xiii/scripts/qualify-long-sync.sh
bash "/media/genius/INTERNAL SSD/adreno-xiv/scripts/qualify-txledger.sh"
bash "/media/genius/INTERNAL SSD/adreno-xv/scripts/qualify-doccommit.sh"
```

The XIII command and the default XIV command print `PREPARED_NOT_RUN` and exit 2. The XV default runs the lightweight document-commitment tests and does not open the endurance store. XV `distributed` prints `PREPARED_NOT_RUN` and exits 2 while the endurance service is active.

Continuation XX is recorded in `docs/hardening/CONTINUATION_XX.md`, `docs/hardening/NATIVE_V2_SPEC.md`, and `docs/hardening/STORAGE_V2_REQUIREMENTS.md`. Its snapshot is `preservation/xx`. The V2 specification is not frozen. The V1 profile still returns `ANCHOR_BLOCKED`.

Continuation XXI is `/media/genius/INTERNAL SSD/adreno-xxi`. Its snapshot is `preservation/xxi`. Read `docs/hardening/CONTINUATION_XXI.md`.

Continuation XXII-B is this worktree, `/media/genius/INTERNAL SSD/adreno-xxii-b`, detached at `158e74b`. Read `docs/hardening/CONTINUATION_XXIIB.md`. The XXII baseline and its snapshot stay in `/media/genius/INTERNAL SSD/adreno-xxii`. Binary `91be2e1fa04b4e6be674f681fd0fa33fbc6d082ca64716c2159b9c668c2337e5` adds configured-genesis identity and has not been started as a node. Smoke-2 remains binary `b2161d55…`. `standard`, `adversarial`, and `witness` exit 3 while endurance is active. Their scenarios are implemented and unexecuted. Independent ML-DSA is blocked. Gates A, B, and C are NOT_READY. The specification is UNFROZEN. Do not begin XXIII.

The post-endurance queue is `docs/hardening/POST_ENDURANCE_QUEUE.md`. Closeout, the XIII receiver, the schema 2 interface vectors, and the unsigned `mldsa-native` v2.1.0 pin are prepared. The harness SHA-256 is `a9c9d4cf32ede9d7e5b643a4b3633b804cee1d6ad8b21bb5732a8c16c3757496`. No node was started and the endurance store was not opened. The exit timestamp was still empty.
