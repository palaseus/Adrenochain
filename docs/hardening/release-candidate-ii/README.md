# Adrenochain Release Candidate II

RC II is the experimental development baseline for controlled private testing on Linux amd64. It consolidates the published independent-verification branch and the qualified Focused Correctness I remediation. Its native executable is byte-for-byte equivalent to that remediation. RC I stays separately identifiable with its own evidence. Independent multihost operation remains **BLOCKED**.

| Identity | Value |
| --- | --- |
| Published RC I and main before RC II integration | `207b9d92260ba77eb228539a83e70e5a9c22fe21` |
| RC I executable SHA-256 | `ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64` |
| Published RC II commit | `6b366a9f7ca9ea1438dcd199a9c56f040392d854` |
| Published RC II tree | `dfc3a5fa33880fe49232a7873569bb7f4e0489d8` |
| RC II integration base | `8622fe2696cf580bb8243cbb89b094a261359307` |
| RC II base tree | `6a5b90d21d88b04819be9f38e59c4a57863419b4` |
| RC II native source inventory SHA-256 | `0ec7035d7459e2daafb021dfc4c3d05f0619f09a4de6e67e0f3745f506f88e1a` |
| RC II executable SHA-256 | `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9` |

The published candidate commit and pinned inventory identify the qualified executable. The inventory covers 125 paths, including local native build inputs, module files and focused test sources. Main carries the candidate history and publication documentation. To record the exact development revision and tree, use `git fetch origin main` and `git log -1 --format="%H %T" FETCH_HEAD`.

## Build and verify

Check out the published candidate directly for the qualified baseline. Use Go 1.26.11 and choose a build cache on a filesystem with sufficient space.

```bash
git clone https://github.com/palaseus/Adrenochain.git adrenochain-rc2
cd adrenochain-rc2
git switch --detach 6b366a9f7ca9ea1438dcd199a9c56f040392d854
test "$(git rev-parse HEAD^{tree})" = dfc3a5fa33880fe49232a7873569bb7f4e0489d8
BUILD="$(mktemp -d)"
export GOCACHE="$BUILD/cache"
export GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=go1.26.11
sha256sum -c docs/hardening/release-candidate-ii/evidence/native-source.sha256
go mod verify
env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
  go build -mod=readonly -trimpath -buildvcs=false -o "$BUILD/gochain" ./cmd/gochain
RC2_SHA=457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9
printf '%s  %s\n' "$RC2_SHA" "$BUILD/gochain" | sha256sum -c
```

Download the pinned C source archive using the [verifier instructions](VERIFIER.md), then run:

```bash
python3 scripts/verify-rc1-evidence.py --candidate rc2 \
  --binary "$BUILD/gochain" --upstream-archive "$BUILD/mldsa-native.tar.gz"
```

For RC I, supply its independently rebuilt executable with `--candidate rc1`. The same public C source archive works for both candidates. The selector rejects incompatible evidence or executable identity. For RC II it verifies the recorded integration-base tree, the listed source files in the current checkout, the evidence inventory and the supplied executable hash. It does not assert that the current Git HEAD is the published candidate; the separate checkout and tree checks above establish that identity. It exits 0 when all checks pass, 1 on failure, and 2 when an executable or verifier argument is omitted and the remaining checks pass. The legacy script name remains an entry point for existing RC I workflows. [RC I record](../release-candidate-i/INTEGRATION.md) · [RC II evidence inventory](evidence/SHA256SUMS)

## Corrections and evidence

RC I recovery retained a dependency chain ordinary admission would reject. RC II applies a shared 16-ancestor and 96 KiB policy to both paths. Signed fixtures cover 98,303, 98,304 and 98,305 bytes through actual reorganization. RC I explicit removal and expiration could leave a child resident. The control retained 225 bytes, included the unresolved child in a template and rejected a valid alternative child after its producer was readmitted. RC II removes affected descendants whose inputs became unavailable and keeps those whose inputs are canonical. Its ownership copies isolate admitted and recovered transactions from library callers, lookups and mining templates. The expanded invariant tests check envelope and intent identities, indexes, fees, byte accounting, heaps and lifecycle behavior. These changes apply to mempool policy and leave consensus and monetary rules intact.

Empty reconciliation skips the full snapshot after candidate filtering. The retained 100,000-UTXO benchmark median fell from about 88.5 ms and 21.39 MB allocated to 1.20 µs and 216 B. Full canonical UTXO copying remains, with the prior one-coinbase fixture measured at about 164 ms and 39 MB. Populated reconciliation and feasible eviction planning still have occupancy-dependent costs. [Focused qualification](QUALIFICATION.md) · [RC II qualification manifest](evidence/qualification.json)

The compact public evidence includes a **fresh** three-process loopback smoke on the RC II executable with two independently verified ML-DSA inputs and a document-inclusion proof. Checksummed summaries identify retained RC II runs separately. These include the 1,000-block substitute-peer run with independent ledger replay and 1,998 verified ML-DSA inputs, and native parent-child recovery after controlled process loss. Full raw histories and original logs remain private. The public verifier replays the six-block fixture (including genesis), checks the two exported ML-DSA inputs, verifies document inclusion and compares saved node records. It does not execute the supplied native binary or launch nodes. For the retained 1,000-block campaign it checks selected qualification-summary fields, not the original history or all 1,998 signatures. The 1,000-block campaign was not repeated. Each smoke block view is preserved byte for byte with normalized filenames. Diagnostics keep a canonical-state field allowlist and the three distinct peer IDs are represented by local aliases.

## Gates and owner actions

| Gate | Status |
| --- | --- |
| RC II identity, focused qualification and compact public verification | **PASS** |
| Bounded controlled private lab | **PASS**, with the operator topology and loopback controls |
| Three independent administrators and hosts | **BLOCKED** pending authorized machines, participants, and topology |
| Four-hour and 24-hour endurance | **NOT RUN** |
| External technical and security review | **NOT RUN** |
| Unrestricted public testing and production launch | **BLOCKED** |

Whole-node saturation fairness, peer identity churn and aggregate resource pressure remain unqualified. Displaced or volatile pending transactions may require operator-assisted recovery. Physical power-loss durability, public-network economic security and production monetary policy remain unqualified or unresolved. The original 24-hour failure with 560 unexplained accepted outcomes is preserved. The internal engineering and independent replay work has external scrutiny outstanding. [Remaining risks](../REMAINING_RISKS.md) · [Historical 24-hour evidence record](../release-candidate-i/evidence/history-endurance.json)

Confirm security-report triage ownership before approving reviewer invitations. The owner must approve recruitment and authorize three independent operators, their hosts and the restricted private topology before deployment. Require each participant to build the published candidate, collect strict evidence and reconcile independent replay. [Integration record](INTEGRATION.md) · [Operator guide](OPERATOR.md) · [Reviewer assignments](REVIEW.md) · [Security reporting](../../../SECURITY.md)
