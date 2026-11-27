# Cross-agent takeover handoff

Stage 1 is a new isolated build retaining the authoritative V2 path and applying the reviewed operational-policy, file-store and bounded legacy response changes. It did not modify published main, Grok's checkout, original evidence, or the protected endurance store. This is a package-verified checkpoint. Native V2 distributed capacity, XIII transfer, schema 2 integration and integrated qualification are still open.

## Recover the stage

Start from commit `d94fff4cd6d3af1623277ce682ac518e8618a875`, tree `48d9f444d2cd8e8f0a2f2a5b1d199d340d96a54a`. Extract `git archive d94fff4` into a new empty directory, then extract [stage1-overlay.tar.gz](stage1-overlay.tar.gz) on top. No files were removed. Compare every SHA-256 in [CORRECTIVE_CANDIDATE_MANIFEST.json](CORRECTIVE_CANDIDATE_MANIFEST.json). The original tracked patch and untracked tar retain Grok's starting edits. Use Go 1.26.11, `CGO_ENABLED=0`, `GOFLAGS=-buildvcs=false` and the existing isolated cache in `/tmp/adreno-go`. Build the node with `go build -p 2 -trimpath -o NEW_PATH ./cmd/gochain`. The previously qualified executables remain sealed.

## Verified checkpoint

- Final focused suite exit 0. Command `go test -short -count=1 -timeout 150s -p 2 ./pkg/consensus ./pkg/miner ./pkg/mempool ./pkg/storage ./pkg/sync ./pkg/chain ./pkg/nativev2 ./pkg/txauth ./pkg/pqauth ./cmd/gochain`. Earlier findings include one expected legacy test-semantic failure, one diagnostic storage run with a deliberately shorter timeout, and three preserved error-text compatibility test failures. The final run preserves those logs. [Final package evidence](evidence/final-tests.log).
- Focused race exit 0 using `CGO_ENABLED=1 CC=/usr/bin/gcc go test -race -count=1 -timeout 60s -p 2 -run 'Test(CachedAccountingTracksReplacementAndDeletion|EqualFeeIsRetainedAndInferiorDoesNotEvict|WorkBudgetIsAggregateAndAtomic|PublicationGuardRejectsAdmission)$' ./pkg/storage ./pkg/mempool ./pkg/sync`. [Race evidence](evidence/stage-race.log).
- Fee comparator fuzzing against the big.Int oracle passed 22,892 executions in 2 seconds with one worker. [Fuzz evidence](evidence/stage-fuzz.log).
- Two sender histories independently replayed through height 9999 and match. Stage driver fails closed without current supervisor state available. [XIII forensics](XIII_FAILURE_FORENSICS.md).
- The two digest values result from separate monetary policy names under the same numerical settings. [Digest evidence](NETWORK_DIGEST_INVESTIGATION.md).
- The independent verifier accepted all five committed PQ inputs from retained profiles and rejected all 20 changes. [Independent verification](INDEPENDENT_VERIFIER_CORRECTIONS.md).
- The file-store cache cuts scans, but the bounded project-SSD test found nearly identical durable-write wall times. [Storage evidence](STORAGE_OPTIMIZATION_QUALIFICATION.md).

## Next integration boundary

1. Establish current supervisor status through an authorized host view. Preserve the historical FAIL. Run a small XIII profile with the revised guard and same prerequisites, measure NewChain reconstruction separately from network readiness, then test the retained 9999 histories using disposable sender-only copies. The next three boundaries are 10000, 10001 and 10301. Do not regenerate both 9999 histories. Do not start height 25000 before the required boundaries.
2. Complete V2 dependency retention and lifecycle attribution under capacity and reorg. Seal the harness against the new binary and actual network. Run a bounded distributed capacity profile followed by standard, adversarial and alternative-witness checks for this identity. Do not cite earlier results as evidence for it.
3. Keep XIV separate. Its previous component/crash/scale evidence is useful, but P02, P03 and Schema 2 still require decisions, measurement and a validator-owned integration boundary. [Owner decisions](OWNER_DECISIONS_CONSOLIDATED.md).

See the [takeover ledger](CODEX_TAKEOVER_STATE.json), [finding dispositions](POST_AUDIT_FINDING_DISPOSITION.json) and [integration status](STAGED_INTEGRATION_READINESS.json).
