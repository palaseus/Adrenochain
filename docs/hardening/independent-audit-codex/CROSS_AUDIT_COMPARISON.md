# Cross-audit comparison

The independent findings were written to [FINDINGS.json](FINDINGS.json) before opening the prior audit or remediation reports. The current engineering handoff itself disclosed two earlier conclusions, including the rollup mock, so the rollup finding is source-reconfirmed with prior awareness. The prior audit and implementation sources remain unchanged.

## Corroborated findings and severity boundaries

| Independent | Prior audit | Assessment |
| --- | --- | --- |
| R01 | AUD-PQC-SIM | Signatures are simulated on main. Same-library round trips do not establish secret-dependent authentication. |
| R02 | AUD-L2-MOCK | Default proof verification is unconditional and controls a state update. |
| R03 | AUD-AMM-DIRECTION | B-input pricing and reserve writes disagree on main. |
| R04 | AUD-WASM-SUCCESS | Success can be returned without running WASM bytecode. The function-call branch also only charges gas. |
| N03 | AUD-WALLET-DURABILITY | Main can lose the prior wallet contents on an interrupted overwrite. Medium for the shipped local wallet path given key-loss impact. |
| V01 | AUD-V2-DATA-BUDGET | The data-limit mismatch is accompanied by producer-versus-acceptance ambiguity around admissible coinbase locks and output count. Medium as a protocol-freeze issue. |
| Architectural decisions | AUD-COINBASE-MATURITY and AUD-LOCKTIME-SPLIT | Immediate coinbase spending and wall-clock pool locktime checks remain governance questions. |
| Native authorization boundary | AUD-CONSENSUS-SIGSKIP | The earlier distinction holds. Structural consensus success is followed by contextual authorization on authoritative acceptance. |

The earlier P2 ratings for research placeholders considered present exposure. This audit reports high intrinsic severity for R01–R04 and records the deployment prerequisite separately. No critical native remote acceptance bypass was confirmed by either review.

## New paths or materially extended findings

- N01 extends the prior network-marker and allocation observations to the missing configured-genesis commitment on main startup. XXII-B implements the additional check. The remediation tree leaves native genesis unchanged.
- N02 identifies the exact post-rename error window in main and the candidate file-store paths. The earlier observation about file and directory sync describes the successful path. It does not establish publication agreement after an error.
- N04 traces repeated UTXO copies and deep replay in native acceptance. The earlier audit recognized a long-sync gap. Pagination alone does not remove validation cost.
- S01–S04 and P01–P03 identify defects and trust boundaries in XIII and XIV beyond the previous diff inventory. At inspection XIV had a substantial untracked `pkg/storage/txledger` implementation. A tracked diff alone cannot identify it.
- V02 and Q01–Q03 add the envelope-versus-prevout admission cost, false-positive equal-work observation, conditional rejection evidence, partial PQ replay and dirty-source/resume attribution gaps.
- The prior unreviewed findings on other research surfaces remain prior claims with their original provenance. This audit does not upgrade their evidence.

## Remediation status

The remediation source sends wallet saves through `WriteAtomic`. The original direct-overwrite window is addressed for that caller. M01 remains after rename, and N02 remains on canonical marker writes. The AMM mutation now follows the priced reserve direction. The sampled rollup constructor and processing path fail closed. Remediation reports also describe changes to API wallet startup, research switches, WASM and legacy crypto. Those dispositions are separate from the unchanged main and were not dynamically verified here. The remediation documentation records Go verification as NOT_RUN. Independent qualification and a complete audit of the remediation delta remain pending.

Prior records consulted include `docs/hardening/audit/FINDINGS.json`, `CODEBASE_INTEGRITY_AUDIT.md`, `AUDIT_COVERAGE.md` and the isolated `docs/hardening/remediation/FINDING_RESOLUTION.json` and `INTEGRITY_REMEDIATION.md`.

The final cross-check added V03 and V04 after comparison. The original 21 findings were recorded first. Neither the template signature budget mismatch nor the configurable genesis versus advertised network digest mismatch appears in the prior findings inventory.
