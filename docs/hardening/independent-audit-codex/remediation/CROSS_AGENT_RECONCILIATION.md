# Cross-agent remediation reconciliation

The Grok working tree is the dirty remediation baseline in the manifest. Its tracked Go changes and untracked regressions remain original. The standalone main patch and the Grok overlay are alternative bases for overlapping research and storage files.

| Overlap | Recommendation | Source evidence and integration decision |
| --- | --- | --- |
| Legacy PQ, rollup, WASM, AMM | KEEP_GROK | Original main patch copies Grok production changes and selected regressions in the same paths. Reapplying would duplicate the correction. Retain Grok's broader matched fail-closed changes and capability documentation. |
| Wallet Save and storage | COMBINE_NARROWLY | Grok Wallet.Save calls WriteAtomic directly. The original main patch rewrote generic Write. The revision now routes Wallet.Save specifically through WriteAtomic and shares the JSON replacement primitive. Keep wallet-specific routing and converge on a unique-temp helper with an explicit post-rename error. Check existing storage and wallet tests and permissions. |
| Canonical marker | KEEP_CODEX | Grok original JSON storage helper can return an undifferentiated error after rename. Revised remediation patch adds visible-marker handling, generation publication and subsequent insertion fence without copying main's generic Write change. |
| Genesis | BOTH_REQUIRED | Exact configured identity is already present on XXII-B, absent from Grok native startup before the patch. Apply the matching V1 check only to V1 candidates after checking old stores. No genesis formula or network digest changes. |
| Networking and configuration | KEEP_GROK | Grok changes API startup, unsupported switch handling and production/experimental config, and includes check-research-imports.py. Neither the main patch nor XIII pagination replaces those safeguards. Recheck import boundaries after rebasing. |
| Native V2 authorization | BOTH_REQUIRED | Grok hardens legacy simulations and does not introduce CIRCL into native main. XXII-B has genuine typed authorization, its own native node and independent evidence gaps. Keep the two source identities distinct. |
| Control health and monitoring | COMBINE_NARROWLY | XXII-B adds reopen diagnostics and admission fences. Grok's API routing differs. Port semantics to equivalent entry points only after enumerating them. |
| Research tests | REQUIRES_DYNAMIC_COMPARISON | Grok deactivates earlier tests that accepted placeholders and provides negative tests. The standalone main patch ports a subset. Compare public error contracts and check dependencies under the selected complete worktree. |
| Network digest and issuance | OWNER_DECISION_REQUIRED | No Grok or Codex patch should mix genesis identity and payout conventions. Review the proposal separately under protocol governance. |

Apply revised/remediation.patch to the dirty Grok baseline as an alternative to combining both main and Grok storage patches. Run the full focused suite on that candidate after authorization. Keep the original patches for standalone recovery.
