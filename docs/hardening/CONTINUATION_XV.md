# Continuation XV — document commitments

**EXPERIMENTAL RELEASE CANDIDATE. Production readiness NOT_ESTABLISHED.**

Candidate level for document commitments: **LEVEL 1**. Native anchoring is **BLOCKED**. LEVEL 2 and LEVEL 3 are not claimed. The frozen capability matrix was not edited. The parent checkpoint is `9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea`. XIII and XIV were not included. The endurance service stayed active. Its store was not opened.

## 1. Capability and defect inventory

`pkg/pdf` is an experimental commitment beside a transaction. It is not called by `Chain.AddBlock` or `cmd/gochain`. Version 1 uses domain `ADRENOCHAIN_PDF_COMMITMENT_V1`, length prefixes, and a commitment that does not include its own output. The frozen digest is `1852cf8a9eea66618da9f9f9c0a6aa4d32cd45afd8230c4dd8909f138d115121`. That object is JSON, not chain state. `Signature` and `PublicKey` are outside the preimage and are not verified. `UploadTimestamp` is the local clock. The earlier self-referential hash, unprefixed name/type concatenation, and `IsValid` comparison of `Transaction.Hash` with itself are documented as corrected in `docs/hardening/DOCUMENT_ATTESTATION.md`. This continuation does not rewrite that package.

`pkg/block.MerkleRoot` is the native transaction tree. Leaves are recomputed `CalculateHash` values. Internal nodes are SHA-256 of the raw concatenation of two 32-byte children. An identical adjacent pair is rejected before an odd tail is duplicated. There was no inclusion-proof type.

A native transaction authenticates only its canonical preimage. `ScriptPubKey` is inside that preimage, but a spendable script is the 20-byte pubkey hash. A non-coinbase value of 0 is rejected. Any other script of value at least 546 is permanently unspendable and still enters the UTXO set. `ScriptSig` is 129 bytes. No OP_RETURN or data-carrier rule exists. `pkg/zk` Pedersen commitments are a different placeholder. `cmd/pdf_test` is a historical demonstration, not native evidence.

## 2. What this candidate adds

`pkg/doccommit` commits the exact document bytes under `ADRENOCHAIN_DOC_V1`. Salt is empty or 32 bytes. Metadata is either absent or an opaque blob, including an empty blob, and those two cases differ. Nothing in commitment generation writes the file. The document-set tree is domain-separated from the transaction tree, rejects every duplicate commitment, and promotes an odd tail without hashing it with itself.

The proof bundle is `ADRENOCHAIN_DOC_PROOF_V1`. It carries enough bytes to recompute the document-set root, the transaction identifier, the native Merkle root, and the block hash. It does not carry the document, the salt, or the metadata. Transaction inclusion uses the native Merkle rule and was checked equal to `block.MerkleRoot`. The binding between the document commitment and the transaction is `not_anchored`.

`pkg/chain/docview.go` is a read-only view of blocks that already sit in the validated tree. A raw storage hit is not treated as known. It does not change acceptance, work, or the monetary schedule.

The Python verifier `tools/protocolref/doccommit_ref.py` does not import `adreno_ref.py` or the Go module. Frozen inputs and outcomes are in `pkg/doccommit/testdata/vectors.json`.

## 3. Native anchoring

No existing consensus field can hold this 32-byte commitment without creating an unspendable UTXO. `doccommit anchor` exits 3 with `ANCHOR_BLOCKED` and creates nothing. [DATA_CARRIER_PROPOSAL.md](DATA_CARRIER_PROPOSAL.md) describes the hard-fork rule that would be required. It is not implemented.

A tested native block can still carry an ordinary transaction. The proof can show that transaction’s inclusion and, through the local validated chain, whether that block is currently canonical. That is not document anchoring. The two-transaction path is non-trivial: the chain test requires one real sibling, not an empty path. The CLI genesis check is a one-transaction coinbase path and is not that evidence.

## 4. Reorganization

`TestDocumentProofFollowsReorg` builds a funded block and a signed spend with the existing devnet helpers, checks the proof while that block is canonical, then applies the heavier fork used by the authorization tests. After the fork, block inclusion remains `valid`, canonical membership becomes `displaced`, depth is `not_applicable`, and finality stays `not_claimed`. A header nonce change on the same bytes is an internally valid proof of a block the tree does not contain, so membership is `unknown`. A different network is `wrong_network`.

`TestDocumentProofTwoChains` adds the same blocks to a second in-process chain. After only the first chain reorganizes, that chain reports `displaced` and the other still reports `member`. Both still report a valid block inclusion and `not_anchored`. This is one process and two stores. It is not LEVEL 3.

Confirmation depth is `tipHeight - blockHeight`. The tip is 0. The chain test observes depth 0 as `insufficient` when the caller requires 1, and `sufficient` when the caller requires 0. Neither result is finality.

## 5. Evidence

Command: `bash "/media/genius/INTERNAL SSD/adreno-xv/scripts/qualify-doccommit.sh" light`

While `adreno-24h-e70825d326bf.service` was `active`:

```text
ok  github.com/palaseus/adrenochain/pkg/doccommit  0.067s
ok  github.com/palaseus/adrenochain/pkg/chain      0.259s
ok  github.com/palaseus/adrenochain/cmd/doccommit  0.026s
VECTOR_OK count=35
LIGHT_OK endurance_active=1
ANCHOR_BLOCKED consensus_change=not_activated
LEVEL2_NOT_CLAIMED LEVEL3_NOT_CLAIMED
DISTRIBUTED_PREPARED_NOT_RUN
```

`distributed` printed `PREPARED_NOT_RUN` and exited 2. No separate host was started. The endurance path was not opened. These package results are not release qualification and do not move the frozen matrix.

## 6. Limits

The document is not inside the tested transactions. A matching commitment does not prove authorship, identity, legal authenticity, or a trusted timestamp. A transaction signature authorizes a spend. A header time is the miner’s Unix-second field. The portable verifier does not check proof of work. Canonical status depends on the local chain the caller opens. `canon` refuses a missing chain tip instead of creating a genesis, and it refuses the endurance store, but replaying a large directory is still expensive and was not done here.

## 7. Deferred commands

After the endurance service is inactive, and only against disposable directories:

```bash
systemctl --user is-active adreno-24h-e70825d326bf.service
cd "/media/genius/INTERNAL SSD/adreno-xv"
export GOMODCACHE=/tmp/adreno-go/mod GOCACHE=/tmp/adreno-go/build GOTMPDIR=/tmp/adreno-go/tmp GOPATH=/tmp/adreno-go/gopath GOTOOLCHAIN=go1.26.11 GOTELEMETRY=off GOMAXPROCS=2
nice -n 19 go test ./pkg/chain/ -count=1 -timeout 180s -p 1 -run 'TestDocumentProofFollowsReorg|TestDocumentProofTwoChains'
doccommit canon --data-dir DIR_A --file DOC --proof BUNDLE --min-confirmations 0
doccommit canon --data-dir DIR_B --file DOC --proof BUNDLE --min-confirmations 0
```

Reorganize one directory and run `canon` again. Expect `displaced` there and `member` on the other. Do not point either directory at `/tmp/adreno-tx-endurance.sM9lKh`. Do not treat that in-process procedure as separate-host agreement. LEVEL 2 stays blocked until a consensus carrier exists and a real commitment-bearing transaction is accepted by the current validator.
