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
