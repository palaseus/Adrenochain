# Crash recovery validation

These tests kill a child with `SIGKILL`. That is user-space process death. It is not an operating-system crash and it is not power loss. The file store writes a temporary file, syncs it, renames it, and syncs the directory. Production `NewChain` does not read `ADRENOCHAIN_CRASH_*`.

Command:

```text
go test ./pkg/chain/ -count=1 -timeout 8m -run 'TestProcessCrash|TestUnsupportedHeaderVersion|TestTimestampNanos|TestCleanupMemory|TestConfirmationDepth|TestNewChainIgnores|TestParentNanos' -v
```

Log `/tmp/adreno-iv/protocol-crash.log`. Package exit 0. Durations: extension boundaries 0.19s, startup replay 0.06s, reorganization 0.52s.

## Extension boundaries

`TestProcessCrashAtPersistenceBoundaries`, child env `ADRENOCHAIN_CRASH_CHILD=1`.

| Stage | After restart |
| --- | --- |
| before-store | Previous tip. Killed block absent. |
| after-store | Previous tip. Block file remains and is not canonical. |
| before-publish | New tip. The chain-state marker was already stored. |
| after-publish | That same committed tip. |

## Startup

`TestProcessCrashDuringStartupReplay`. The child calls `InstallPendingCommitProbe` before `NewChain`. Stages: `startup-history`, `startup`, `startup-branches`, `startup-integrity`. Each child exited non-zero. The next `NewChain` reproduced the committed tip, height 1, state digest, total value, and the coinbase output. Replay does not publish a partial UTXO set as canonical.

## Reorganization

`TestProcessCrashDuringReorganization`. Each stage uses a new directory. The parent stores a height-4 difficulty-1 chain (work 10). The child is killed while applying a height-2 branch whose second block has difficulty 3 (work 12).

| Stage | After restart |
| --- | --- |
| before-store | Light tip, height 4. Heavy block absent. |
| after-store | Light tip. Heavy block file present and not canonical. |
| before-publish | Heavy tip, height 2, chain work 12. |
| after-publish | Same heavy tip. The probe runs while the chain lock is held and only signals the process. |

`after-publish` in `reorganizeTo` holds `c.mu`. A probe that calls back into the chain can deadlock. The test probe does not.

## Timestamp and version on the same run

`TestTimestampNanosDoNotChangeAcceptance` accepted a block stamped 7200 seconds ahead with 800ms of nanoseconds and stored nanoseconds 0. A block 7205 seconds ahead was rejected and the height stayed 1. `TestParentNanosDoNotChangeRetarget` changed a stored parent by 900ms without changing its hash or the next difficulty. `TestUnsupportedHeaderVersionFailsClosed` rejected version 2 on `AddBlock` and on startup without deleting the file. `TestCleanupMemoryDeletesNothing` returned an error and left chain work, the side block, and the tip in place. `TestConfirmationDepthDoesNotBlockHeavierFork` adopted the heavier shorter branch while an older block had been inside the local confirmation depth. `TestNewChainIgnoresCrashEnvironment` opened a chain with the crash variables set and accepted a block.
