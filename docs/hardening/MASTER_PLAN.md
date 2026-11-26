> Continuation X status: [current report](CONTINUATION_X.md), [gates](RELEASE_QUALIFICATION.md), [four-hour result](FOUR_HOUR_FINAL.md), [operator runbook](MULTI_HOST_RUNBOOK.md). Earlier checkpoint/status statements below retain their historical scope and are superseded for current readiness.

# Master plan

The program in the mandate is larger than this working tree. This is the order that was followed and what remains.

## Done in this tree

1. Read the native path and confirmed findings A–E and the README claims against current source.
2. Ran `go test` on `pkg/chain`, `pkg/consensus`, and `pkg/utxo` before editing those rules.
3. Replaced inverted retarget math with integer `expected/actual` retarget and known-answer tests.
4. Replaced tip-only `AddBlock` with chain-work fork choice, orphan hold, and reorganization that replays the UTXO set.
5. Moved the UTXO publish to after `StoreChainState`.
6. Failed closed the hybrid engine's non-PoW modes and the EVM switch default.
7. Wrote the protocol notes under `docs/protocol/` and this hardening record.
8. Qualified the README metrics that this session did not reproduce.

## Continuation II, in this dirty tree

9. Bound coinbase value to the devnet schedule and to fees computed from input and output values. Genesis previous hash is `NetworkDigest`.
10. Replaced exponent multiplication with `old + trunc(log2(expected/clampedActual))`. Default factor is 2. Factor below 2 is rejected.
11. Replaced block and transaction identifier preimages with length-prefixed version 1. Did not reinterpret old identifiers.

## Not done

Follow `HANDOFF.md`. Sighash version 1 is implemented. Continuation IV recorded the libp2p negatives, network profiles, relay, shorter-heavier convergence, and SIGKILL recovery. The next verification is a fresh full-module test and race run tied to one source fingerprint. Do not add features.

After that: authoritative-path audit (M4), mempool reconciliation, reindex of stored side blocks, process-kill recovery, state digests, multi-process partition tests. PDF commitments were versioned earlier and are still not chain inclusion. EVM differential tests remain out of scope.

## Acceptance against the mandate's phases

| Phase | Status |
| --- | --- |
| 0 Baseline | Partial. Core packages tested. Full module, vuln scan, and remote CI not run |
| 1 CI | Local core tests pass. Workflow upload no longer requires coverage files that are not produced. Remote CI not run |
| 2 Specification | Drafted from the implementation. Gaps are marked open |
| 3 PoW and retarget | Native engine uses trunc-log2 of expected work. Exponent multiplication and the ±1 step are withdrawn. Hybrid PoW helper is still inverted and not on the node path |
| 4 Fork choice | Met in-process, including shorter heavier chains, equal work, invalid branches, orphans, and restart of the winner |
| 5 Crash consistency | Met for injected storage errors. Not met for `SIGKILL` |
| 6 Monetary invariants | Devnet cap, fee accounting, overflow, zero subsidy, and reorg conservation are tested in `pkg/chain`. Not a production schedule. Repository-wide tests were not the evidence |
| 7 Multi-node | Not met. Two chains, one process |
| 8 Quarantine | Hybrid non-PoW mode fails closed. Other experimental packages were classified, not deleted |
| 9 EVM | Silent default removed. No Ethereum spec tests |
| 10 PDF | Not started |
| 11–14 | Threat model and README correction only. No fuzz expansion, no benchmark rerun, no testnet deployment |
