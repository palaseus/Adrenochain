# Current defect register

Continuation X dispositions apply to the frozen native candidate and separately qualified operator tooling. Earlier descriptions and failures remain in [the historical register](history/DEFECT_REGISTER_IX.md) and [Continuation IX](CONTINUATION_IX.md). A broad endurance PASS does not substitute for the targeted evidence below.

| ID / issue | Classification | Specific evidence and remaining boundary |
| --- | --- | --- |
| M1 coinbase/issuance | CLOSED — VERIFIED | Monetary chain regressions, negative distributed over-subsidy checks, independent replay of all three four-hour histories. Devnet policy only; permanent policy unresolved. |
| M2 identifier/Merkle ambiguity | CLOSED — VERIFIED | Canonical/version/frozen vectors, stale hash and duplicate-pair rejection, independent header/tx/Merkle recomputation. |
| M3 authorization/network replay | CLOSED — VERIFIED | Input-bound and network-bound sighash tests, reorg revalidation, negative native signed-field tests and native startup replay. |
| M4 network/version boundary | CLOSED — VERIFIED | Adversarial work-sync rejects invalid wire/header/PoW/authorization/monetary inputs without changing canonical state. |
| M5 canonical mempool reconciliation | CLOSED — VERIFIED | Reorg recovery/drop-conflict/failed-reorg regressions; four-hour transaction-specific inclusion/displacement/recovery/reconfirmation proofs. |
| M6 side-branch restart indexing | CLOSED — VERIFIED | Persisted-side-branch, uncommitted-heavier and invalid-record recovery tests. |
| M7 hybrid retarget inversion | OPEN — ISOLATED EXPERIMENTAL COMPONENT | Research hybrid PoW calculation remains inverted. `cmd/gochain` constructs native consensus; no release flag enables hybrid state execution. |
| M8 EVM aliases | OPEN — ISOLATED EXPERIMENTAL COMPONENT | CALLCODE/DELEGATECALL alias CALL, CREATE2 aliases CREATE. No EVM compatibility/native state-execution claim. |
| M9 local future-time policy | OPEN — PUBLIC TESTNET BLOCKER | Local `time.Now()+7200s`, no committed peer-median clock policy; multi-host skew qualification remains incomplete. Also a production blocker. No consensus change made. |
| M10 profile selection | CLOSED — VERIFIED | Network-profile tests prove custom overrides change digest, devnet rejects overrides, unconfigured mainnet/testnet fail closed. |
| M11 false finality/work interpretation | CLOSED — VERIFIED | Confirmation helper does not block a heavier fork; fork choice uses arbitrary-precision sum of `2^D`. No irreversible finality claim. |
| M12 vulnerable DHT dependency path | CLOSED — VERIFIED | DHT removed from native construction; corrected source/binary govulncheck exit 0 on recorded toolchain/database. This is advisory evidence, not a security proof. |
| M13 missing process partition evidence | CLOSED — VERIFIED | Native distributed A–J and adversarial checks, race-built subprocesses, completed four-hour branches/faults; internet evidence remains NOT_RUN. |
| M14 recovered relay | CLOSED — VERIFIED | Relay reconciliation tests and native recovered spend delivered/confirmed on peers. Bounded queue delivery is not guaranteed under saturation. |
| M15 document inclusion/signature | OPEN — ISOLATED EXPERIMENTAL COMPONENT | PDF commitment is not proof of canonical membership; application signature/time claims remain unverified. |
| M16 research transaction pointer race | CLOSED — VERIFIED | Sidechain/sharding snapshot regressions and corrected full repository race suite. Does not graduate these packages. |
| M17 research PDF RNG race | CLOSED — VERIFIED | Serialized RNG regression/package race and corrected full race suite. |
| M18 missing metadata treated empty | CLOSED — VERIFIED | File/LevelDB raw inventory regressions, `TestStorageEngineRecoveryAndInventoryProtection`; corrupt/incomplete records preserved. |
| M19 unsupported transaction version | CLOSED — VERIFIED | Only version 1 accepted; canonical negative/version/vector regressions. |
| M20 public control binding | CLOSED — VERIFIED | `TestControlBindRejectsPublicHost`; new wrapper fixes loopback control and disables generic API. Operator may explicitly expose P2P. |
| M21 misleading local wallet balance | CLOSED — VERIFIED | Legacy balance errors, network-pinned prepare/submit and authoritative UTXO balance workflows; funded native participant qualification. |
| M22 duplicate-input fee | CLOSED — VERIFIED | `TestDuplicateInputInOneTransactionIsRejected`, `TestFeeRejectsInvalidStructureAndAmounts`, `TestFeeAgreesWithContextualValidation`. |
| M23 unfunded faucet qualification gap | CLOSED — VERIFIED | Corrected IX native qualification spends existing funds, checks payout/propagation/confirmation/fees, negative requests, duplicate IDs, concurrent same-ID refusal and restart. Public service durability/auth remains a launch blocker. |
| M24 proxy not native / direct bypass | CLOSED — VERIFIED | Corrected IX native byte-counted delay/pause/churn, explicit advertised addresses prevent learned-direct bypass. Kernel packet loss remains NOT_RUN. |
| M25 stale verification | CLOSED — VERIFIED | Corrected IX driver reran all stages after material miner fix with unchanged start/end inputs; exact current native/workload identity association retained. New X tools separately checked. |
| Side-block mined tx removal | CLOSED — VERIFIED | `TestMinedSideBlockRetainsEligiblePendingTransaction`; canonical reconciliation replaces unconditional removal. |
| Recovered dependent tx fee/mining | CLOSED — VERIFIED | `TestMinedSideBlockRetainsEligiblePendingTransaction` (parent/child portion), candidate UTXO clone replay, complete corrected verification and four-hour history. |
| Canonical observer ordering | CLOSED — VERIFIED | Serialized commit/observer delivery, recovery regressions and corrected full race/distributed stages. |
| Paused-peer submission blocking | CLOSED — VERIFIED | Bounded queue/deadline; native paused-stream submission succeeds and later delivers. Queue-full messages preserve local acceptance. |
| Source reconstruction omitted pkg/config | CLOSED — VERIFIED | Ignore rule removed; complete clean source inventories reproduce binaries. X separates dependency closures from harness/docs. |
| Disk sampler rename race | CLOSED — VERIFIED | 300-sample directory churn qualification; rename-tolerant `directory-usage.py`. |
| Artifact directory collision | CLOSED — VERIFIED | Unique runtime/artifact names and cleanup fallback; failed attempts retained. No historical evidence overwritten. |
| Peer identity/bootstrap/health | CLOSED — VERIFIED | Persistent/corrupt-key/bootstrap pause tests, IX native unavailable/retry/wrong-ID checks, local health/capacity recovery tests, X operator restart and bridge retry. |
| Timestamp nanosecond ordering | CLOSED — VERIFIED | Whole-second canonicalization regressions; does not close M9 wall-clock policy. |
| X port-preflight TIME_WAIT restart | CLOSED — VERIFIED | SO_REUSEADDR models ordinary listener restart; no SO_REUSEPORT. Regression exercises immediate restart and active-owner refusal. |
| Original final snapshots only node0 | CLOSED — VERIFIED for retained stored-state agreement | X replays each separate store independently in Python and native startup copies. Original node1/2 live snapshots/mempools cannot be retroactively invented. Future harness saves all three. |
| Historical two-hour three eligible absences | INSUFFICIENT EVIDENCE | Final contextual validity is retained but historical removal cause unrecorded; never relabeled explained using later runs. |
| LevelDB capacity protections | OPEN — PRODUCTION BLOCKER | Engine is excluded from supported experimental operation; native defaults with quotas reject it. |
| Power-loss durability / storage batch API | OPEN — PRODUCTION BLOCKER | Process-kill and stopped-copy restore tests are narrower evidence. |
| Custom retarget long tails / growing state | OPEN — PUBLIC TESTNET BLOCKER | 722-second canonical gap and increasing RSS need longer/external qualification and economic review. No unsupported liveness/scalability claims. |
| Public service authentication, funding-ledger crash window | OPEN — PUBLIC TESTNET BLOCKER | Local funded faucet is bounded; no public service or exactly-once guarantee across broadcast/state-save crash. |
| Permanent money/governance/economic security | OPEN — PRODUCTION BLOCKER | Mainnet decision register remains unresolved. |
| Independent operators/builds/external review | INSUFFICIENT EVIDENCE | Prepared tools/local tests do not satisfy external D2/D5–D9. |

No newly identified native protocol correctness change is required for this experimental packaging boundary. Public/production blockers remain explicit and prevent those promotions. Read the final report for actual new-tool results; intermediate failed attempts are retained.
