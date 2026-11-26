# Proposed capability matrix for the document-commitment candidate

The frozen matrix in `docs/hardening/CAPABILITY_MATRIX.md` is unchanged. Its document-commitment row remains Research. This file is the proposed row for Continuation XV. It is not a release authorization.

| Capability | Proposed level | Evidence and limit |
| --- | --- | --- |
| Document commitment version 1 | LEVEL 1, component verified | Normative encoding, frozen vectors, Go tests, and an independent Python verifier. Exact bytes are committed. Salt and opaque metadata are optional. Signatures, identity, trusted time, and legal authenticity are out of scope. |
| Portable proof bundle | LEVEL 1, component verified | Strict bounded parser, positive and negative cases, wrong document, wrong network, mutated path, truncated and trailing bundles. |
| Native transaction inclusion and reorganization status | Chain-level evidence, not document anchoring | In-process native blocks: a two-transaction block has a non-trivial Merkle path; after a heavier fork the same path stays cryptographically valid and canonical membership becomes `displaced`. A second in-process chain that did not reorganize still reports `member`. This is not a separate-host run. |
| Native document anchoring | Blocked | `anchor` returns `ANCHOR_BLOCKED`. No consensus carrier exists. The data-carrier proposal is not activated. LEVEL 2 is not claimed. |
| Distributed proof status | Not claimed | Separate hosts were not started. LEVEL 3 is not claimed. |
| Experimental release support | Not claimed | The frozen release scope is unchanged. LEVEL 4 requires owner-approved release scope. LEVEL 5 is not claimed. Production readiness remains NOT_ESTABLISHED. |

A passing package test does not move the frozen matrix. This candidate is not wired into `cmd/gochain` and is not selected by the supported node.
