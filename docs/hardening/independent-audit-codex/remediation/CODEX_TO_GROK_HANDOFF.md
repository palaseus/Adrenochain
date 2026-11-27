# Codex to Grok handoff

**Endurance protected. Preparatory work only. Executable verification PREPARED_NOT_RUN.**

Five revised patch candidates are sealed independently. The original five patches, original findings, dispositions and temporary source copies remain intact. [PATCH_MANIFEST.json](PATCH_MANIFEST.json) contains exact baseline commits, dirty status/hash fingerprints, preimages, postimages, additions/removals and patch hashes. [BASELINE_PREIMAGES.zip](BASELINE_PREIMAGES.zip) contains the dirty snapshots and all needed patch preimages. Both original and revised patches passed nonmutating apply checks against their matching source trees and archive-only reconstruction. Revisions are full replacements for each original patch.

## Where to begin

1. Review [REMEDIATION_SELF_REVIEW.md](REMEDIATION_SELF_REVIEW.md) for the seven cross-cutting changes and remaining failure paths. Use [FINAL_FINDING_DISPOSITION.json](FINAL_FINDING_DISPOSITION.json) for all 23 findings and each next action.
2. For V1 consolidation, prefer the complete Grok dirty overlay with [revised/remediation.patch](revised/remediation.patch). This retains existing research and startup boundary work and avoids duplicating main's research port. Use [revised/main.patch](revised/main.patch) as the standalone alternative. See [CROSS_AGENT_RECONCILIATION.md](CROSS_AGENT_RECONCILIATION.md).
3. Keep [XIII](revised/xiii.patch), [XIV](revised/xiv.patch) and [XXII-B](revised/xxii-b.patch) isolated. XIII's new receiver proof requires the revised XIII page trace and the revised XXII-B receiver harness. XIV has per-handle serialization and prepared tests, with transition binding and journal design still open. XXII-B requires a new binary pin and a manually audited sealed identity record.
4. After formal supervisor exit and owner authorization, the original queue's frozen V1 stopped-copy closeout stays first. The queue was not modified. Then use [POST_ENDURANCE_VERIFICATION_MATRIX.md](POST_ENDURANCE_VERIFICATION_MATRIX.md) for separate candidate checks. Old equal-work results lack positive side-work evidence and old XIII runs cannot prove saved-anchor reuse. Do not give them the revised evidence scope.
5. Keep [identity and consensus decisions](CONSENSUS_DECISIONS_REQUIRED.md) outside the non-consensus patch track. Follow the [dependency graph](INTEGRATION_DEPENDENCIES.md) before any proposal involving V2 or Schema 2.

## Main risks to check before adoption

- Canonical marker handling now publishes the visible generation and fences subsequent block mutations. Reorg and actual filesystem fault tests remain required. Main/XIII/Grok ingress coverage is incomplete, and admission already in progress can race the XXII-B health transition.
- The configured-genesis check preserves the construction and digest. Review intentionally provisioned historical histories before adoption. No migration was implemented.
- XIII reserves the full optional work hint and packs an exact record prefix. Verify repeated pulls against an individually incompatible record, concurrent branch hint ownership and long-history behavior under bounded resources.
- XIV tests cover the winning generation, reopened UTXO records, supply and stale recovery intent. They do not qualify crash behavior, race safety or trusted-state integration. Follow the callback re-entry restriction.
- V2 template metering is shared with authoritative budget checks and includes byte overhead. Signed mixed, dependent and fee-adjustment fixtures remain required. Miner selection uses a bounded valid prefix rather than trying to fill every unused slot.
- PQ material extraction is prepared. The independently pinned C implementation remains absent. Record archive and license evidence, then verify actual generated signatures under the exact context. No cryptographic independence is claimed.
- Operational identity attestations are independently auditable inputs. Keep the historical named candidate, its preserved queue and the newly built revision separate.

This review did not query, stop or restart the service, open endurance stores, launch nodes, compile Go, run tests, download the verifier, merge, commit, or start qualification or XXIII. The project handoff and original queue were preserved.
