# Owner decisions and implementation boundaries

Use the post-endurance workspace's `docs/CONSOLIDATED_OWNER_DECISIONS.md` for the full trade-offs and `docs/SCHEMA_2_IMPLEMENTATION_REQUIREMENTS.md` for the existing interface. This checkpoint proposes no activation.

| Decision | Recommendation and required evidence | Blocks |
| --- | --- | --- |
| Network and material parameters | Retain current digest and exact genesis checks for existing profiles. For a new profile, decide between separate negotiated genesis hash plus current parameter commitment, or a versioned acyclic consensus descriptor. Specify replay protection and store mismatch behavior. Verify deterministic same-profile genesis, changed-parameter refusal and frozen vectors. | New identity scheme only |
| Coinbase maturity and locktime | Preserve current experimental acceptance. Decide nonzero maturity, exact locktime semantics, clock/height source and activation before any stricter rule. Current relay and encoding/apply semantics differ. Test boundary blocks and reorgs. | Protocol freeze or new enforcement |
| Data carriers and difficulty | Keep the existing carrier, byte and auth bounds and established retarget. Approve any separate carrier budget or difficulty model only with independent vectors, compatibility cases and bounded live profiles. | New protocol rules only |
| Experimental issuance | Keep development allocation and subsidy. Approve a separate long-term incentive and monetary specification before public activation. Verify issuance, fees and replay independently. | Public monetary-policy adoption |
| P02 and Schema 2 | Require validator-owned transition evidence tied to block, branch and generation, complete IntentID-keyed records and exact reconstruction against stored state. Keep Schema 1 outside native V2 and avoid implicit migrations. | XIV adoption into native V2 |
| P03 | Approve bounded reorg journal plan, cursor and recovery contracts. Replace repeated plan rewriting only after crash and stale-plan tests, and measure actual bytes written and reorg cost. | Production accounting and XIV integration |
| History retention and pruning | Retain validated history while proving sync and recovery. Consider explicit archival and verified reconstruction prerequisites before pruning. Test historical authorization and branch reorgs, and specify unavailable histories. | Pruning only |

None of these decisions blocks isolated file-store improvements, independent replay, or staged operational-policy qualification.
