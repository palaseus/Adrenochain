# Adrenochain Release Candidate I

RC I is the published experimental Linux amd64 baseline. Start with the [operator guide](OPERATOR.md) for the exact checkout and build, the [evidence package](EVIDENCE.md) for independent replay, and the [review assignments](../../research/INDEPENDENT_REVIEW_XI.md) for targeted technical scrutiny.

## Published identity

| Item | Verified value |
| --- | --- |
| GitHub `main` and `release-candidate-i` | `207b9d92260ba77eb228539a83e70e5a9c22fe21` |
| Published tree | `0995ac3712a447d6c56bd879aca82b10f1d2b426` |
| Implementation commit and immediate parent | `6d6ae07768091bb925de2aaf5ecdda9d4ffae9d1` |
| Cumulative integration base | `2e14280f7dac4f59e771111db6028eb3ee1d449f` |
| Linux amd64 executable SHA-256 | `ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64` |
| Frozen implementation inventory SHA-256 | `0d39978d0ea3a17c6ccfd644962db5e221d058d5a92745a5f8538d6c15403994` |

On 2026-11-28, `git ls-remote git@github.com:palaseus/Adrenochain.git refs/heads/main refs/heads/release-candidate-i` returned both refs at the listed commit. GitHub's authenticated API reported public visibility. Anonymous HTTPS returned an authentication prompt and the unauthenticated REST ref endpoints returned HTTP 404 from the review environment. An authenticated SSH fetch into a fresh Git repository verified the published tree and reproduced the binary byte for byte using tracked content and Go 1.26.11. The tree contained 2,691 regular files and 30 Git-executable files. The implementation inventory covers 2,716 paths at the implementation commit. The release commit added five documentation and rehearsal paths and edited README.md. The implementation checksum list belongs to the immediate parent and differs at README.md when checked against the release commit. All 2,716 SHA-256 entries matched a fresh checkout of the implementation commit. The published checkout also matched every recorded Git executable bit on a filesystem supporting those bits. The original build from the integration base plus the cumulative overlay remains historical provenance in the [release manifest](RELEASE_MANIFEST.json).

The owner's primary local `main` was clean at `b751e8971c2c8c2105bee0e25edfdc1428f4daae`, three commits behind the published candidate. The local candidate branch and both cached remote-tracking refs matched the live refs. Prior worktrees and the historical endurance evidence were preserved. No active qualification was observed. At initialization, available space was 78 GiB on the review volume and 44 GiB on the system filesystem. The host exposed 8 logical CPUs and about 49 GiB available RAM. The separate home filesystem later filled, so the benchmark used an isolated build cache on the system filesystem. The build and review used separate checkouts.

## Current release gates

| Category | Available evidence | Remaining gates and authorization | Disposition |
| --- | --- | --- | --- |
| A. Published experimental development baseline | Published refs, exact rebuild, V1/V2 checks, bounded same-host testing and evidence replay | Adoption of these documentation and tooling changes requires owner review and approval | **PASS** |
| B. Controlled private laboratory | Frozen binary and disposable local builds, two- and three-process loopback rehearsals, local strict comparison, distributed and crash-boundary checks | Each lab run needs restricted reachability, no gateway mapping, private controls, local resource budgets, and owner-approved topology for non-loopback use | **PASS** within those conditions |
| C. Independently administered private experimental network | Operator guide, acceptance matrix, build verification, local rehearsal and strict gate | Three authorized and independently administered machines and operators, approved private routes, independently agreed genesis, provenance, and full acceptance records | **BLOCKED** |
| D. Unrestricted public experimental testnet | Bounded development and laboratory evidence | Independent private run, external review and monitored vulnerability reporting, relevant extended endurance, evidence for aggregate resource isolation and enforceable exposure controls, public testnet authorization | **BLOCKED** |
| E. Production mainnet | Experimental baseline evidence | Production monetary policy and economic security, external security review, durability qualification including power loss, operational and upgrade readiness, governance and explicit launch authorization | **BLOCKED** |

Current-candidate four-hour and 24-hour endurance are both **NOT RUN**. The historical four-hour custom/V1 run passed on an earlier binary. The historical 24-hour failure with 560 unexplained accepted outcomes is preserved. Physical power-loss durability is unqualified. External security review is outstanding. Public-network economic security is unestablished. Production monetary policy and launch decisions are unresolved. [Endurance plan](ENDURANCE.md) · [Remaining risks](../REMAINING_RISKS.md)

## Prepared integration

The review branch `rc1-independent-verification` carries four scoped changes on top of the frozen candidate. Review the groups below before deciding whether to integrate the branch into main.

| Proposed commit | Paths |
| --- | --- |
| Verify RC I operator records | `scripts/operator-evidence.py`, `scripts/test-operator-evidence.py`, `deploy/private/operator-evidence.schema.json`, `docs/hardening/release-candidate-i/check-local-operator.sh` |
| Add bounded independent native review tests | `pkg/chain/independent_scaling_test.go`, `pkg/mempool/independent_scaling_test.go`, `pkg/sync/independent_budget_test.go` |
| Add curated RC I verification evidence | `scripts/verify-rc1-evidence.py`, `scripts/test-verify-rc1-evidence.py`, `docs/hardening/release-candidate-i/EVIDENCE.md`, `docs/hardening/release-candidate-i/evidence/` |
| Correct RC I status and prepare external review | `README.md`, `SECURITY.md`, `CONTRIBUTING.md`, `.github/ISSUE_TEMPLATE/rc1-review.md`, `docs/hardening/HANDOFF.md`, `docs/hardening/REMAINING_RISKS.md`, `docs/hardening/CAPABILITY_MATRIX.md`, `docs/hardening/NATIVE_V2_SPEC.md`, `docs/hardening/release-candidate-i/{INTEGRATION,OPERATOR,ENDURANCE,REVIEW}.md`, `docs/hardening/release-candidate-i/RELEASE_MANIFEST.json`, `docs/research/INDEPENDENT_REVIEW_XI.md` |

Before integration, confirm that main and the candidate still point to the intended base. Fetch `rc1-independent-verification` and review `git log --oneline origin/main..origin/rc1-independent-verification` and `git diff --stat origin/main...origin/rc1-independent-verification`. Rebuild the branch from committed content using the operator flags and compare the hash to RC I. Run both Python test entry points and the evidence verifier. Use the repository's normal review and protection rules for any owner-approved integration into main.
