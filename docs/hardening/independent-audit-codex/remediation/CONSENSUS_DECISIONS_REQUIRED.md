# Protocol and architecture decisions required

## Configured genesis and identity

The current `NetworkDigest` hashes a length-prefixed domain, canonical monetary policy and retarget parameters. Policy commits name, genesis allocation, initial subsidy, halving interval and max supply. Retarget input commits target duration, interval, minimum and maximum difficulty and the rational adjustment factor. V2 uses a distinct policy name. The profile's header template, configured genesis recipient, explicit authorization revision and future activation rules are outside that digest. Local checkpoints and finality depth are intentionally outside it. XXII-B local startup compares the exact genesis commitment before exempting it from PoW, but peers can still present the same digest for different configured genesis locks.

Proposed for owner review. Keep the frozen V1 identity unchanged. Give a future network profile an immutable, versioned consensus descriptor that commits the genesis template or an independently encoded genesis specification, the active monetary/retarget rules and the authorization/transition semantics. Keep operator payout, relay policy, connectivity and local confirmation heuristics outside it. Commit genesis inputs without referencing a header hash that already contains the digest. Alternatively keep an acyclic parameter digest and require the separately computed exact genesis hash during negotiation. If histories sharing an old digest segregate under a new descriptor, declare each compatibility and migration outcome. The spend preimage must bind the authorization domain that actually owns an outpoint. Legacy signed transactions must not silently change interpretation.

| Proposed deterministic fixture | Expected property |
| --- | --- |
| Two separately initialized nodes, same immutable descriptor | Identical canonical descriptor bytes, digest, genesis header, coinbase leaf, Merkle root and genesis hash |
| Same descriptor, different local miner payout | Identical genesis and network identity. Later coinbase payouts can differ under normal consensus. |
| Single changed genesis recipient, timestamp, nonce or allocation | Exact genesis mismatch. Different negotiated identity under the approved future scheme. |
| Change one retarget, subsidy, maturity or locktime rule at a time | New descriptor or explicit scheduled activation under the approved upgrade rules. Wrong profile is refused before accepting history. |
| Existing frozen V1 vectors and valid store | Unchanged digest, genesis and authorization replay. Existing path and successful reopen are required. |
| Same current V2 digest, mismatching configured genesis | Negotiation cannot claim compatibility in the proposed scheme. Native acceptance still requires known validated ancestry. |
| Same authorization witness replayed under a different descriptor | Authorization fails for the changed network domain when all other required fields are held fixed. |

Do not invent concrete digest values for an unapproved encoding. Once the owner selects one encoding, publish byte-exact inputs and independently computed digests before acceptance changes.

## Coinbase, timing and fees

Decide which coinbase output types and data limits are normative. The V2 miner convention emits one classical output, while acceptance permits a wider typed set. Specify where zero-value outputs disappear from state and whether multiple payees are supported. Decide coinbase maturity, locktime interpretation, height or time source, sequence meaning, and whether mempool policy is intentionally narrower than block validity. Specify changes to fees, burns, subsidy and security incentives independently. Ordinary development mining must not activate future policy.

## XIV and Schema 2

XIV's generation lock addresses concurrency on one handle. Persistent integration requires a validated transition type whose construction is confined to the authoritative validator. It must name prior generation, parent, exact block commitment, complete intent-key net changes and undo, supply and work. Published views spanning multiple keys need a named ledger snapshot or one coherent read operation. Reopen must reconcile complete UTXO state against deterministic reconstruction and check canonical commitments, rather than trusting totals. Pair schema identity with chain identity and explicit outpoint kinds. Schema 1 cannot silently accept V2 intent keys. Follow `adreno-xxii-b/docs/hardening/SCHEMA_V2.md` in the sibling worktree.

For journal scaling, separate immutable plan records from mutable cursor and shadow updates. Bound per-step work and total batch/resource cost. Specify recovery before choosing a layout, including stale requested plan handles, replay versus persisted cursor ownership, interrupted cleanup and atomic publish. Keep the data model independent of consensus adoption. N04's native history-copy problem also needs generated incremental transitions plus separately budgeted reconstruction. Avoid checkpoints or trusted snapshots that weaken genesis replay.
