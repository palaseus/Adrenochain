# Current qualification gates

Continuation X; exact final source/package identity is recorded in its manifest. Only PASS, PARTIAL, FAIL, BLOCKED and NOT_RUN are gate values. PASS is limited by the stated scope; local results do not create external evidence.

**Classification: EXPERIMENTAL RELEASE CANDIDATE. Production readiness: NOT_ESTABLISHED.**

| Gate | Status | Evidence boundary |
| --- | --- | --- |
| A | PASS | Independent all-node monetary replay; development policy only. |
| B | PASS | Canonical negative/signature/vector tests and native replay. |
| C | PARTIAL | Math/reference PASS; local-clock policy M9 and retarget operational limits remain. |
| D | PASS | Supported file store startup/crash/restore evidence; no power-loss claim. |
| E | PASS | Corrected full IX verification, unchanged native inputs, separately tested X tools. |
| F | PASS | Single-host native histories/faults and isolated container rehearsal only. |
| G | PARTIAL | Local package/deployment reproducibility; independent operation not run. |
| R1 | PASS | Content-identified native/workload freeze; full source candidate still uncommitted. |
| R2 | PASS | Recorded corrected Go source/binary scans; no external review or full OS CVE scan. |
| R3 | PARTIAL | Resource reserve/refusal/cancellation verified; growing state needs longer measurement. |
| R4 | PARTIAL | Four-hour PASS, original 24-hour acceptance criterion remains NOT_RUN. |
| R5 | PASS | Two clean host reconstructions and separate-container local deployment. |
| R6 | PARTIAL | Exact proposed inventory; no commit. |
| R7 | NOT_RUN | No external verification. |
| P1 | PARTIAL | Portable reference/vectors; same engineering authorship, independent operator challenge pending. |
| P2 | PARTIAL | Coherent local unpublished candidate; owner checkpoint review pending. |
| P3 | PARTIAL | Four-hour/restart evidence on one host; extended external operation pending. |
| P4 | PARTIAL | Native TCP/proxy/bridge faults; geographic links and kernel loss unqualified. |
| P5 | PASS | Funded participant flow and local operator/explorer regressions. |
| P6 | PARTIAL | Prepared local artifacts/faucet/explorer; no provisioned public infrastructure. |
| P7 | PARTIAL | Loopback/quota safeguards; public authentication/hardening incomplete. |
| P8 | NOT_RUN | Independent deployment not run. |
| P9 | NOT_RUN | External review not run. |
| P10 | PARTIAL | Monetary/network/upgrade/incident launch governance not adopted. |
| D1 | PARTIAL | Experimental candidate identity prepared and locally examined; owner-reviewed checkpoint/release not complete. |
| D2 | NOT_RUN | Local two-tree builds do not satisfy independent operator reproduction. |
| D3 | PASS | Documented native supervisor and isolated bridge container rehearsal executed locally. |
| D4 | PASS | Distinct locally initialized stores/identities match protocol and NetworkDigest; scope explicitly one host. |
| D5 | NOT_RUN | No actual separate-host deployment. |
| D6 | NOT_RUN | No independently operated state comparison. |
| D7 | NOT_RUN | Local recovery passed; independent-infrastructure recovery not run. |
| D8 | NOT_RUN | Seven-day independent endurance not run. |
| D9 | NOT_RUN | No external technical review. |
| D10 | NOT_RUN | No launch authorization; preparation only. |

R4 retains the 24-hour requirement. The 14,402-second local result is a completed intermediate qualification, not a 24-hour substitution. D4 is compatible independent initialization on one host; D5–D8 need independently described actual hosts/operators. D1/R6 remain incomplete until owner review/authorization and actual checkpoint creation. No remote action is implied by PASS preparation checks.

Machine-readable evidence: `artifacts/hardening/verification/x/qualification-gates.json`. Historical earlier manifests remain unchanged and are superseded for current status.
