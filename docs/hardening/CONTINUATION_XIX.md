# Continuation XIX

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

Isolated Native V2 authorization candidate. Consensus is not activated. The frozen network executable is unchanged. Adrenochain is not quantum-resistant.

## Identity

| Item | Value |
| --- | --- |
| Workspace | `/media/genius/INTERNAL SSD/adreno-xix` |
| Parent | `158e74b428de100c89c3694cef0e92acf32e901f` |
| Branch | detached, uncommitted |
| Go | `go 1.26.6`, `toolchain go1.26.11` |
| New module | `github.com/cloudflare/circl v1.6.5` |
| Unchanged crypto modules | `btcec/v2 v2.3.5`, `golang.org/x/crypto v0.59.0` |
| Endurance at this record | `adreno-24h-e70825d326bf.service` active. Store not opened. |
| XVIII sample txid | `6fc31b624869c3870d3a214d2b1a76daf2d4e9dfb1abf39e68df9c678737286e` |
| XVIII sighash | `fcd702f068583d51527b43032057b861b8ac04ed3e4a15d77296f9798c37f84e` |
| Auth digest, sample prevout | `0fef9bcbec8a1fde8937d3d256021bb1247d23fc299459be08bfd90d3cf596ad` |
| Auth digest, data byte `0x56` | `88247d9b922c826d6a2bf0b388471562cfc29ac9349dbc305d321facd65c9530` |

`go.sum` gained the two `circl v1.6.5` lines and no other module. XVII's `go 1.26.8` and gnark were not taken. No unrelated dependency was upgraded. Circl is the XVI ML-DSA-65 implementation. This tree does not contain a second ML-DSA.

## What was integrated

- `pkg/txv2` from XVIII, plus `OpenWitness` and `OutputEncoding`. Encoding bytes are unchanged. `testdata/sample.hex` is the XVIII file.
- `pkg/pqauth` from XVI, including `testdata/nist_mldsa65.json`.
- XVII fail-closed files: `pkg/crypto/pqc`, `pkg/zk`, governance, layer2 rollup, privacy pools, private DeFi, and `pkg/security/zk_proofs.go`.
- XVIII `pkg/security/quantum_resistant.go`.

`ErrPlaceholder` is one sentinel. The XVII string was `security: placeholder proof system is not a verifier`. Both packages now return `security: named algorithm is not implemented`. Tests use `errors.Is`.

XVI's edits to `pkg/crypto/pqc` were not used. XVII's fail-closed `pqc.go` is the one in this tree. SLH-DSA and ML-KEM remain unimplemented. Proof type 5 stays rejected. Groth16 was not copied.

## Authorization

`pkg/txauth` decides from the referenced output.

| Output | Witness | Rule |
| --- | --- | --- |
| 1 legacy | 1, 65-byte key + 64-byte low-S signature | last 20 bytes of SHA-256(pubkey) equal the output body |
| 3 ML-DSA-65 | 2 | `pqauth.Commitment` equals the output body; one ML-DSA-65 signature |
| 4 hybrid AND | 3 | commitment matches; secp256k1 and ML-DSA-65 both verify |
| 2 data, 5 proof | none | rejected |

There is no fallback to another algorithm. A hybrid witness with one bad signature is rejected. Context for ML-DSA is `adrenochain-auth-v1`. Signing is hedged. Both algorithms sign the same 32-byte `AuthDigest`.

`AuthDigest` domain is `ADRENOCHAIN_AUTH_V2`, format `1`. It binds version 2, network, input index, required witness class, referenced type, value, and lock, the spent outpoint and sequence, locktime, fee, every input outpoint without witnesses, and every output. It does not contain the signature. The XVIII sighash does not bind the previous output and is unchanged.

Other inputs' amounts are not in this signature. The validator reads them from the UTXO view. The spent output's amount is in the digest, so a stale value fails.

The transaction identifier remains SHA-256 of the full encoding, witnesses included. A mutated signature changes the txid. That malleability is the XVIII rule. It was not redefined.

`Map.Apply` resolves coins, rejects structural input before verification, checks conservation, then verifies signatures, and swaps the map only after success. Data outputs are not inserted. Missing data outpoints fail with `ErrNoCoin`. This map is not `pkg/utxo` and is not called by `cmd/gochain`.

AND security holds only while both checks run, both cover `AuthDigest`, the commitment comes from the output, the context and parameter set stay fixed, and secp256k1 stays low-S. It does not claim quantum resistance.

## Resource proposal

Not activated. `Weight` is `bytes + 1` per classical check and `bytes + 8` per ML-DSA-65 check. Hybrid is the sum. The `8` is a fixed integer so one ML-DSA check outweighs one classical check. It is not a measured cycle count and is not a throughput claim. `Apply` does not enforce it. Codec limits remain `MaxTxBytes` 65536, 64 inputs, 64 outputs. Relay policy is not defined here.

## Qualification

`bash "/media/genius/INTERNAL SSD/adreno-xix/scripts/qualify-txauth.sh" light` printed `LIGHT_OK endurance_active=1`. That run executed `pkg/txv2`, `pkg/txauth`, `pkg/pqauth` except `TestBoundedCost`, the fail-closed packages above, the filtered `pkg/security` tests, and both Python references. `distributed` exits 2. Fuzz targets exist and were not campaigned.

XIII smoke: `bash "/media/genius/INTERNAL SSD/adreno-xix/scripts/qualify-sync-xiii.sh" smoke` printed `SMOKE_PASS`. It ran the frame, budget, wrong-network, and invalid-page tests in `/tmp/adreno-xiii`. The page tests use in-memory fixtures. They are not native histories. The history runner compiled: `de9a28c550157d2765322c569d0147761ce8545d36cdc2ad9959d5bae00707de`. `history 9999` printed `PREPARED_NOT_RUN` and exited 2. The same refusal applies to 10000, 10001, 10301, 25000, and 100000.

`cmd/syncqualify` was added after the XVIII preservation tarball. That tarball was not rewritten. The runner, when it is allowed to run, mines with `chain.AddBlock`, rejects a subsidy that was incremented, and reopens the store. It does not implement native hash pagination, peer substitution, equal-work retention, or a shorter heavier branch. `TestNativeApplyAdoptsShorterHeavierHistory` already mines and was not run.

XIV smoke: `bash "/media/genius/INTERNAL SSD/adreno-xix/scripts/qualify-ledger-xiv.sh" smoke` printed `SMOKE_PASS` and the XIV harness printed `SMOKE_OK`. Crash phases report `power_loss=NOT_CLAIMED`. `scale 1000` exited 2. Schema 1 is V1 only.

## Native integration boundary

Do not change these frozen-network functions in place. A later experimental network should call one admission function from all of them:

- `block.Transaction` `CanonicalBytes`, `CalculateHash`, `SigningDigest`
- `utxo.verifyInputAuthorization`, `utxo.ValidateTransaction`
- `mempool.admits` via `ValidateTransaction`
- `chain.applyBlock`, `chain.AddBlock`
- coinbase in `chain.createCoinbaseTransaction` and `consensus.MineBlock`
- file storage and `txledger` schema 1
- XIII `ApplyPage` after the block has passed that same function

V2 bytes on the frozen network would be an incompatible state transition. `DraftNetworkID` is `483b999d911bed320c996b19e68195edb42ca361c6f8366388a13912fae4834c`. It is not a genesis and not the devnet digest.

Sequence for a later candidate: new genesis, one dispatcher, reject V2 on the frozen digest, typed UTXO persistence, then the same function for mempool, blocks, replay, and reorg. Not this continuation.

## Post-endurance queue

Do not run this queue while the service is active. Do not advance past a failed stage.

1. Exit record for `adreno-24h-e70825d326bf.service` and reconciliation of `/tmp/adreno-tx-endurance.sM9lKh`. Success: formal stop, unchanged binary hash, reconciled tip. Failure: stop. Do not open the store from this tree.
2. Independent replay of the stopped stores with the frozen executable. Workspace: main checkout at `158e74b`. Success: replay matches the exit tip and supply.
3. XIII patch replay onto `158e74b` in a clean worktree. `git apply` of `preservation/xiii` excluding the handoff hunk. Success: the patch applies or the conflict is recorded.
4. `qualify-sync-xiii.sh history` for 9999, 10000, 10001, 10301, 25000. Optional 100000. Success: JSON `PASS` from `syncqualify` and a second node's agreement. Refusal while endurance was active is not this result.
5. `qualify-ledger-xiv.sh scale` for 1000, 10000, 25000. Optional 100000. Success: the XIV tool's own pass line. Power loss stays unclaimed.
6. `qualify-txauth.sh light` in this workspace. Success: `LIGHT_OK`.
7. `go test -race` on `pkg/txv2`, `pkg/txauth`, and `pkg/pqauth` only, with `GOMAXPROCS=2`. Success: exit 0. Not the repository suite.
8. `go test -fuzz=FuzzParse -fuzztime=30s ./pkg/txv2`. Success: no crash. A short run is not a completed campaign.
9. `govulncheck ./pkg/txauth/ ./pkg/pqauth/ ./pkg/txv2/`. Success: report reviewed. A finding is not an automatic upgrade.
10. Isolated V2 integration readiness review. Success: the boundary in this file is still accurate. Activation is not success.

## Candidate evidence

| Capability | Grade | Evidence |
| --- | --- | --- |
| ML-DSA-65 primitive | LEVEL 1 component | NIST subset test passed in this tree. Not a second implementation. |
| Fail-closed placeholders | component | Package tests passed. Not native. |
| V2 codec | LEVEL 1 component | Frozen sample and Python agreement. Not activated. |
| Auth preimage | component | Python and Go agree. Not native acceptance. |
| Classical, ML-DSA, hybrid dispatch | component | `pkg/txauth` tests. Not LEVEL 2. |
| Monetary transition | isolated | `Map.Apply` only. |
| Data carrier | component | Value 0, not inserted, mutation breaks authorization. |
| XIII harness | SMOKE_PASS | Long histories PREPARED_NOT_RUN. |
| XIV harness | SMOKE_PASS | Long scale PREPARED_NOT_RUN. Power loss not claimed. |
| Native V2 | BLOCKED | Not wired to `cmd/gochain`. |
| Distributed operation | PREPARED_NOT_RUN | No separate hosts. |

LEVEL 2 is not granted. LEVEL 3 is not granted. The frozen capability matrix was not edited.

## Blockers

- Endurance is active and has no exit record.
- Native V2 is not integrated.
- Long XIII and XIV profiles were not run.
- The history runner does not cover native pagination, peer substitution, or fork choice. Those remain unimplemented for native histories.
- `txledger` schema 1 cannot store a typed V2 output.
- Fuzz, race, and vulnerability scan were not run.
- No external review.
- Public CI remains billing-blocked.
