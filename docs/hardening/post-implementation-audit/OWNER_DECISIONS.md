# Owner decisions

Nothing in this file is authorization. Recommendations are not permission to change consensus, encoding, the network digest, the monetary schedule, schema, or licensing.

The long form of A through I is `docs/CONSOLIDATED_OWNER_DECISIONS.md`. This page is the set that still blocks or bounds the next integration. The post-implementation audit did not activate any of them.

## A. Network identity

Question: does `NetworkDigest` commit the genesis template, recipient, allocation, and authorization revision?

Why it matters: two configurations can share a digest. Height 0 currently refuses a header that is not `expectedGenesisBlock`. That check is not part of the digest.

Alternatives: leave the digest; or add a versioned descriptor and split every store.

Recommendation: do not change the digest.

Security: the reopen check refuses a substituted genesis. A missing check would open the wrong monetary assumptions.

Compatibility: a new digest splits frozen V1 `f63e8a72…` and Native V2 `cc4fbce6…`.

Operational: inventory stores before any adoption.

Implementation if changed: a new digest function and a new identity. Not authorized now.

Verification: every preserved profile would have to be regenerated.

Blocks integration: no, as long as the digest and the genesis constructor stay as they are.

## B. Coinbase maturity

Question: may a coinbase output be spent in the next block?

Why it matters: preserved histories spend coinbase immediately. A nonzero maturity rejects those histories.

Alternatives: keep immediate spend; or choose N and put it in the digest.

Recommendation: keep immediate spend for these experiments. Do not activate N.

Security: a reorg can invalidate a payment that spent a young coinbase.

Compatibility: any N other than 0 is a new consensus rule.

Operational: receivers would wait N blocks.

Blocks integration: no for the current rule. A maturity change blocks every existing profile.

## C. Locktime

Question: does `LockTime` delay inclusion?

Why it matters: the field is signed. Coinbase locktime equals height. Consensus does not compare a spend's locktime with time or height. This audit found two extra local rules. The mempool rejects a nonzero locktime above the wall clock (`AUDIT-04`). `validateAmounts` rejects a locktime above 2^32-1 on the fee and apply paths (`AUDIT-05`). The V2 preimage encodes a u64.

Alternatives: leave it signed and unenforced; height lock; median-time lock; relay-only policy; reject nonzero locktime.

Recommendation: leave consensus locktime unenforced. Do not reject height-valued coinbases. Do not treat the mempool wall-clock check as consensus. Changing either local rule needs an explicit policy choice.

Security: today the field does not delay inclusion.

Compatibility: an enforcing rule changes which transactions a new network accepts.

Operational: the mempool rule already splits admission from consensus for future unix locktimes.

Blocks integration: the unresolved local-versus-consensus split blocks any claim that mempool admission matches consensus. It does not block leaving the sealed pool unintegrated.

## D. Data-carrier budget

Question: does a block need a carrier budget besides `MaxBlockSize` 1048576?

Why it matters: a zero-value data output is exempt from dust, keeps its index, and is omitted from the UTXO set. The block cap is the only byte ceiling.

Alternatives: keep one cap; or add a carrier ceiling.

Recommendation: do not add a second ceiling unless you want that policy.

Security: one block can be mostly carrier payload, still inside the block cap.

Compatibility: a second ceiling is a new consensus rule.

Blocks integration: no.

## E. Difficulty

Question: which retarget may experiments use, and which may a public network use?

Why it matters: `RetargetDifficulty` was not changed. The failed 24-hour run used interval 2 and factor 4. The largest metrics gap was 1612 seconds, heights 853 to 854. Window 16 factor 4 and ASERT, LWMA, and DigiShield are not authorized integer specifications.

Alternatives: devnet 2016 and factor 2; stop using 2 and 4; adopt a measured window; adopt a continuous algorithm.

Recommendation: experiments stay on 2016 and factor 2. Do not authorize a new algorithm from this audit.

Security: interval 2 factor 4 produced the observed stalls.

Compatibility: a public algorithm is a different identity.

Operational: do not start a new difficulty simulation beside the XIII generator.

Blocks integration: a new algorithm blocks integration. Keeping the current function does not.

## F. Monetary schedule

Question: are the development subsidy, halving, and max supply permanent?

Why it matters: they sit inside the current digest. Unpaid subsidy is not created. The independent checker hardcodes allocation 5 and subsidy 1_000_000 as a check, not as a second policy.

Alternatives: freeze this schedule; or keep it developmental.

Recommendation: keep it developmental.

Security: calling it permanent would fix issuance that has not been reviewed as public policy.

Compatibility: a new schedule changes the digest.

Blocks integration: no, while the schedule is explicitly developmental.

## G. Legacy equal-work sync

Question: is a per-stream height cap enough before more adversarial sync tests?

Why it matters: `worksync.go` sends heights 1..tip when local work is greater or equal. Caps are 10000 blocks, 8 MiB frames, and 30 seconds per stream. There is no aggregate budget. `AddBlock` keeps the incumbent on equal work. This audit confirmed that split (`AUDIT-07`).

Alternatives: stop adversarial tests of this protocol; add an aggregate budget; move the tests to XIII.

Recommendation: do not extend the legacy protocol. Prefer XIII. Keep equal work on the incumbent.

Security: repeated pulls multiply historical validation.

Compatibility: a budget change in the sealed tree is a new binary and drops attribution of `96d8b1fb`.

Blocks integration: it blocks more adversarial tests of the legacy protocol. It does not by itself block a XIII receiver run after the generator exits.

## H. Schema 2

Question: may Native V2 persistence switch to schema 2 now?

Why it matters: XIV is schema 1. The schema 2 requirements exist. No migration exists. Opening schema 1 as schema 2 would treat envelope hashes as IntentIDs.

Alternatives: keep schema 1; or implement schema 2 beside it and refuse schema 1 files.

Recommendation: do not implement or activate schema 2 until P02, P03, and decision A are explicit.

Blocks integration: yes. There is no authoritative Native V2 store to consolidate onto.

## I. V2 mempool

Question: may the qualified V1 policy be copied into the sealed V2 pool?

Why it matters: the sealed pool still evicts without an exact fee comparison and orders by the declared fee (`AUDIT-02`, `AUDIT-03`). Parents are indexed by envelope hash, not IntentID (`AUDIT-06`). The qualified policy is binary `388b8d0f…`, not `96d8b1fb…`.

Alternatives: leave the sealed pool; or integrate `opt/v2mempool` in a new tree and qualify a new binary.

Recommendation: do not copy the V1 pool into the sealed tree. Integrate the isolated V2 policy in a new tree after the generator exits.

Security: the sealed pool can prefer a cheap declared fee and can evict a better resident.

Compatibility: IntentID and signed id must not be collapsed.

Blocks integration: yes. Gate E stays partial until a new binary is qualified.

## P02. Who computes a storage transition?

Question: may `Commit` trust a caller-supplied spent set and created set?

Why it matters: XIV applies the caller's sets. A caller can publish a transition the block does not justify.

Alternatives: keep that contract for the component; or require the store to derive the transition from a validated block.

Recommendation: do not change `Commit` until you choose. Package, race, process-kill, and 1000-block results do not extend to untrusted callers.

Blocks integration: yes for any schema 2 store.

## P03. Journal shape

Question: may recovery rewrite the in-progress plan in place?

Why it matters: a torn rewrite can lose the plan. Append-only recovery needs a cursor. Neither was shown under physical power loss.

Alternatives: keep the rewrite; or append records and move a cursor after they are durable.

Recommendation: do not rewrite the journal in this qualification. `power_loss` stays `NOT_CLAIMED`.

Blocks integration: yes for any durability claim beyond the existing schema 1 component tests.

## J. Health-fix binary

Question: should fingerprint `95f40ad2…` be built and allowed to replace `evidence/v2/gochain`?

Why it matters: the nested health fix is source-only. Binary `96d8b1fb…` still reports a fenced node as live in the nested health object. Replacing the file would orphan every pass attributed to that hash.

Alternatives: leave the qualified binary untouched and build a new named binary later; or overwrite `evidence/v2/gochain`.

Recommendation: do not overwrite it. A later build gets a new path and a new hash. No consensus decision is required for the health strings themselves.

Security: the fence already stops the node edges. The stale report is operator-facing.

Compatibility: none for blocks.

Operational: monitors of the old binary can still miss the fence if they read only nested health.

Blocks integration: no.

## Not decided here

Licensing and redistribution were not reviewed. No public release is authorized. No new difficulty run, soak, or endurance run is authorized.
