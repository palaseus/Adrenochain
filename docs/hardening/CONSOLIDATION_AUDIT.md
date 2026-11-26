# XIII, XIV, and Native V2 consolidation audit

**No merge was performed. XXIII was not started.** The three trees are dirty and uncommitted. This pass compared paths and diff stats. It did not apply a three-way merge.

## Bases

| Tree | Path | HEAD |
| --- | --- | --- |
| XIII | `/tmp/adreno-xiii` | `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` |
| XIV | `/media/genius/INTERNAL SSD/adreno-xiv` | `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea` |
| Native V2 candidate | `/media/genius/INTERNAL SSD/adreno-xxii-b` | `158e74b428de100c89c3694cef0e92acf32e901f` |

`158e74b` is a descendant of `9ee1cac`. XIII and XIV are not the parent of the V2 worktree. Moving their work onto the candidate is a rebase or a manual port onto `158e74b` plus the uncommitted V2 tree. It is not a fast-forward.

## Overlap

Tracked diff against each tree's HEAD, limited to `cmd`, `pkg`, and `scripts`:

- XIII: `cmd/gochain/main.go`, `pkg/chain/chain.go`, `pkg/consensus/consensus.go`, `pkg/sync/worksync.go`. 240 insertions, 29 deletions.
- XIV: no tracked diff under `cmd`, `pkg`, or `scripts`. Its tracked dirt in this look is `.gitignore` and `docs/hardening/HANDOFF.md`.
- XXII-B: 32 files, 968 insertions, 1155 deletions. The native-v2 slice includes `cmd/gochain/main.go`, `cmd/gochain/control.go`, `pkg/chain/chain.go`, `pkg/chain/recovery.go`, `pkg/utxo/utxo.go`, `pkg/mempool/mempool.go`, and `pkg/miner/miner.go`. The same stat also contains pre-existing dirt in `pkg/governance`, `pkg/privacy`, `pkg/layer2`, `pkg/security`, `pkg/zk`, and `pkg/crypto/pqc`. That dirt is not the native-v2 integration set and was not reviewed as one.

Files present in only one tree:

- `pkg/sync/incremental.go` and `pkg/sync/paging.go` are in XIII and absent from XIV and XXII-B. They match XIII's HEAD, so they are part of that baseline rather than an uncommitted patch.
- `pkg/storage/txledger/store.go` is in XIV and absent from XIII and XXII-B. It matches XIV's HEAD.

`pkg/chain/chain.go` and `cmd/gochain/main.go` exist in all three. XIII and XXII-B both have uncommitted edits, on different bases. A clean apply was not attempted. XIV's copies match `9ee1cac`.

Untracked on XXII-B, and absent from the other two baselines as the V2 candidate: `pkg/nativev2/`, `pkg/txv2/`, `pkg/txauth/`, `pkg/pqauth/`, `cmd/gochain/v2dev.go`, and the qualification tools under `tools/qualify/` and `tools/protocolref/`.

## Incompatible assumptions

- XIII `syncqualify` uses retarget interval 100000 and target block time 10s. A serving node must be started `--network custom --retarget-interval 100000 --target-block-time 10s` or its network digest and genesis parent differ. Operational `native-v2` rejects `--difficulty-factor`, `--retarget-interval`, and `--target-block-time`.
- The endurance profile uses a custom network, difficulty factor 4, retarget interval 2, and target 10s. That profile is frozen V1. It is not a V2 network and not the XIII sync network.
- XIII chain state stores the tip hash and the height. V2 diagnostics add work, outstanding supply, coinbase paid, the state digest, and IntentID UTXOs.
- XIV schema 1 `TxHash` does not say whether the bytes are an envelope hash or an IntentID. Schema 2 keeps those identifiers apart. Schema 2 must not open a schema 1 store or the endurance store.
- XIII does not exempt genesis inside `ValidateProofOfWork`. The configured-genesis reload rule in XXII-B must not be copied onto XIII.
- V2 coinbase is a typed `ADNV2` lock, not a `txv2.Marshal`. XIII coinbase script bytes for mined blocks are the literal `syncqualify`.

## Regression tests required before any port

Do not treat this list as a run. None of these was started by the audit.

- XIII: receiver agreement at height 10000 through incremental sync, including restart and peer substitution. `v1store.py` self-test passed on a synthetic two-block chain and printed `GO_VALIDATION_NOT_CALLED`. That is not this regression.
- V2: `TestGenesisIdentity`, `TestGenesisIdentityNativeV2Program`, `TestShorterHeavierBranchWins`, and the native-v2 chain and mempool tests already recorded as in-process PASS. They must be repeated after a chain.go merge because both sides edit that file.
- Distributed: `standard`, `adversarial`, and `witness` on one named binary after the merge. They are unexecuted.
- XIV: schema 1 qualification stays on its own tree. Schema 2 stays unimplemented until it has tests that refuse schema 1 and the endurance path.
- Frozen V1: the endurance closeout, and the V1 regression suite, stay on the frozen executable `4c2170c3…`. A V2 merge does not rerun them by editing that executable.

## Safest sequence

This is the existing nine-stage order. It is not authorized, and this pass did not execute it.

1. Keep `b2161d55…` smoke-2 and `91be2e1f…` as separate identities.
2. Qualify the XIII receiver on the V1 baseline before any V2 port.
3. Requalify native consensus, history, convergence, and synchronization on one named binary.
4. Implement schema 2 behind a selector. Do not open schema 1 or the endurance store.
5. Integrate the selector only after those tests exist.
6. Differential-test it against a qualified V2 file store.
7. Requalify crash recovery and reorganization. SIGKILL is not power loss.
8. Run the distributed adversarial profiles one at a time.
9. Prepare an extended Native V2 endurance profile without starting it.

Do not merge the experimental governance, privacy, layer2, zk, or security diffs as part of that sequence.
