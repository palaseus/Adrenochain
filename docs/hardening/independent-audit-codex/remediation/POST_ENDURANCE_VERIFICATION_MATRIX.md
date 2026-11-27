# Post-endurance verification matrix

**All commands here are prepared, not run.** The authoritative `adreno-xxii-b/docs/hardening/POST_ENDURANCE_QUEUE.md` stays first. Require a formal service exit record and the owner's post-endurance authorization. Run its stopped-copy closeout first and stop unless it meets the frozen V1 criteria. Its historical distributed profiles retain the historical executable and harness identities. Their equal-work and XIII resume results alone cannot establish the stronger predicates below. Flag that evidence scope before using the original queue. The new qualification track requires separate authorization and candidate pins. XIV crash/race and the independent verifier are outside the original queue.

## Restore candidates

Set `AUDIT` to this directory, `REPO` to the existing baseline repository, and `RUN` to a fresh approved output/scratch directory. Create one clean checkout per record in PATCH_MANIFEST.json at its exact base commit. Use the archive to overlay candidate dirty paths and verify every patch preimage before applying. Overlay tracked/untracked paths selected by candidate only, with modes restored from the ZIP. Remove a recorded path only if the manifest calls for absence, within the fresh checkout. No endurance path is a destination.

```bash
git -C "$REPO" worktree add --detach "$RUN/main" e852f5a149fc8a7ea02117cd635eef37454fbf12
git -C "$REPO" worktree add --detach "$RUN/remediation" e852f5a149fc8a7ea02117cd635eef37454fbf12
git -C "$REPO" worktree add --detach "$RUN/xiii" 9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea
git -C "$REPO" worktree add --detach "$RUN/xiv" 9ee1cacd3d42c0e2e2a74690fb82984f4e1231ea
git -C "$REPO" worktree add --detach "$RUN/xxii-b" aabefb4d9b993a135f1635ba13d196045dd66bec
sha256sum "$AUDIT/BASELINE_PREIMAGES.zip" "$AUDIT"/revised/*.patch
# After overlay and preimage verification, run for each candidate separately.
git -C "$RUN/$CANDIDATE" apply --check --whitespace=error "$AUDIT/revised/$CANDIDATE.patch"
git -C "$RUN/$CANDIDATE" apply "$AUDIT/revised/$CANDIDATE.patch"
```

Use this recovery check for each candidate inside its fresh checkout after setting the three variables. Run it once with `RECOVERY_PHASE=base` before applying the patch and once with `RECOVERY_PHASE=post` afterward.

```bash
AUDIT="$AUDIT" DEST="$RUN/$CANDIDATE" CANDIDATE="$CANDIDATE" RECOVERY_PHASE="$RECOVERY_PHASE" python3 - <<'PYTHON'
import hashlib, json, os, subprocess, zipfile
from pathlib import Path

audit = Path(os.environ["AUDIT"])
dest = Path(os.environ["DEST"]).resolve()
name = os.environ["CANDIDATE"]
phase = os.environ["RECOVERY_PHASE"]
assert phase in {"base", "post"}
manifest = json.loads((audit / "PATCH_MANIFEST.json").read_text())
record = manifest["candidates"][name]
patch = record["patches"]["revised"]
digest = lambda blob: hashlib.sha256(blob).hexdigest()
assert digest((audit / patch["path"]).read_bytes()) == patch["sha256"]
head = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=dest, text=True).strip()
assert head == record["base_commit"]
if phase == "base":
    archive = audit / manifest["base_archive"]
    assert digest(archive.read_bytes()) == manifest["base_archive_sha256"]
    with zipfile.ZipFile(archive) as saved:
        for rel, entry in record["dirty_paths"].items():
            target = dest / rel
            assert target.resolve().is_relative_to(dest)
            if entry["sha256"] is None:
                target.unlink(missing_ok=True)
                continue
            key = f"{name}/{rel}"
            data = saved.read(key)
            assert digest(data) == entry["sha256"]
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(data)
            target.chmod((saved.getinfo(key).external_attr >> 16) & 0o777)
expected = patch["preimage" if phase == "base" else "postimage"]
for rel, wanted in expected.items():
    target = dest / rel
    got = digest(target.read_bytes()) if target.is_file() else None
    assert got == wanted, (rel, got, wanted)
print("CANDIDATE_FILE_HASHES_OK", name, phase)
PYTHON
```

Invoke the snippet with ordinary Python, without optimization flags or PYTHONOPTIMIZE. Verify every postimage hash, added/removed path and checkout HEAD. Capture the full tracked and untracked build-input manifest before and after builds, including go.mod, go.sum, embedded inputs, toolchain, flags and modules. A mismatch, undocumented dirty path, missing binary, failed test, unexpected skip, no executed scenarios, mismatched identity, missing evidence or insufficient resource headroom stops the respective stage. Preserve failed logs. Use fresh distinct stores and serial runs. Where current metadata prevents new worktrees, use owner-approved clean clones of the exact Git parents and the same archive, never the live store.

## Verification steps

| Candidate and cwd | Exact command or entry point | Dependency, acceptance and stop |
| --- | --- | --- |
| main and remediation separately, `$RUN/$CANDIDATE` | `go test -count=1 ./pkg/chain ./pkg/storage ./pkg/utxo ./pkg/consensus ./pkg/mempool ./pkg/miner ./pkg/wallet ./cmd/gochain` | Exact revised postimages. Require all relevant tests, especially main's GenesisCommitment, FailedTipPersistence and VisibleMarker regressions. Repeat post-rename error test for reorg and actual directory-sync fault before claiming recovery closure. |
| Grok-based remediation, `$RUN/remediation` | `python3 scripts/check-research-imports.py` and `go test -count=1 ./pkg/crypto/pqc ./pkg/layer2/rollups ./pkg/contracts/wasm ./pkg/defi/amm ./pkg/contracts/evm ./pkg/privacy/... ./pkg/security ./pkg/api ./pkg/zk` | Complete Grok overlay plus matching patch. Require zero boundary violations and unsupported behavior fail-closed. Preserve test inventory. The standalone main's selected research tests may also run on main, without the Grok-only script. |
| XIII, `$RUN/xiii` | `go test -count=1 ./pkg/sync ./pkg/chain ./cmd/syncqualify ./cmd/gochain` | Require frame boundary, locator, malformed metadata, partial progress, resource and chain regressions. No height qualification follows from this step. |
| XIV, `$RUN/xiv` | `go test -count=1 ./pkg/storage/txledger ./pkg/chain` then `go test -race -count=1 ./pkg/storage/txledger` | Separate authorization and resource window. Confirm one same-generation winner, matching reopened UTXO and monetary state, and correct journal phase. Any race, panic or stale-state mutation stops. |
| XIV crash, `$RUN/xiv` | `bash scripts/qualify-txledger.sh crash` | Only after concurrent/unit suite, separate approval, and disposable scope. Harness kills its own processes. Review resulting recovery evidence and keep physical-power claims out of scope. |
| XXII-B, `$RUN/xxii-b` | `go test -count=1 ./pkg/chain ./pkg/block ./pkg/utxo ./pkg/mempool ./pkg/nativev2 ./pkg/miner ./pkg/txauth ./pkg/pqauth ./cmd/gochain` | Require configured genesis, classical/PQ/hybrid, budget reservation, exact header/coinbase size and authorization regressions. Add signed mixed dependency/fee tests before template qualification. |
| Each applicable node source directory | `go build -trimpath -o "$RUN/bin/$CANDIDATE" ./cmd/gochain` then `go version -m "$RUN/bin/$CANDIDATE"` and `sha256sum "$RUN/bin/$CANDIDATE"` | Focused tests pass. Record a new binary identity, preserve exact module/toolchain record, and select only the relevant candidate binary for each profile. |
| Revised V2, `$RUN/xxii-b` | `python3 tools/qualify/dist_native_v2.py self-check` | Require HARNESS_SELF_CHECK_OK. Seal a JSON record with binary_sha256, harness_sha256, source_fingerprint, dependencies, network, consensus_profile set to native-v2. Audit these fields against actual build evidence before using the file. |
| Revised V2, same cwd | `ADRENO_QUALIFICATION_IDENTITY="$RUN/v2-identity.json" python3 tools/qualify/dist_native_v2.py standard "$RUN/bin/xxii-b" "$RUN/v2-standard"` | Require exit 0, PASS, nodes_started, exact identity and expected positive and negative evidence. |
| Revised V2, same cwd | `ADRENO_QUALIFICATION_IDENTITY="$RUN/v2-identity.json" python3 tools/qualify/dist_native_v2.py adversarial "$RUN/bin/xxii-b" "$RUN/v2-adversarial"` | Standard passes first. Require validated competing side-work evidence on both incumbents and subsequent heavier-branch convergence. Missing delivery is failure. |
| Revised V2, same cwd | `ADRENO_QUALIFICATION_IDENTITY="$RUN/v2-identity.json" python3 tools/qualify/dist_native_v2.py witness "$RUN/bin/xxii-b" "$RUN/v2-witness"` | Adversarial passes first. Require two committed envelope variants, stable intent/child, restart and the stronger equal-work gate. Independent PQ remains separate. |
| Revised receiver harness, `$RUN/xxii-b` | `ADRENO_XIII_SOURCE="$RUN/xiii" python3 tools/qualify/xiii_receiver.py run 10000 "$RUN/xiii-receiver-10000"` | XIII unit tests pass, approved queue order and resource thresholds met. Receiver builds its own identified XIII binaries. Require actual interruption/restart, saved cursor reuse in first progressing page from substitute peer, final independent V1 reconciliation and exact digest field. Run 10001 separately if the claim is above 10,000. No PASS for other binaries. |

## Independent ML-DSA follow-up

Use the selected local pin record `adreno-xxii-b/docs/hardening/MLDSA_NATIVE_PIN.md`. Commit `c9999d77599a9f0f0281ad745ad59a83f177b22c`, tree `8228fc54345f5d15f0a3a399c17928e10ed316a8`, tag v2.1.0. Unsigned commit and archive SHA-256 still unmeasured. With separate authorization, retrieve the commit into an isolated prefix, verify `git rev-parse HEAD HEAD^{tree}`, hash the received archive and exact license, and confirm the tag's license rather than assuming the observed Apache-2.0 OR ISC OR MIT file on main. Record compiler, backend, flags, binary hash and API/ABI contract. Stop on any mismatch. The exact build invocation depends on the pinned upstream build interface and remains unresolved until inspected after authorized acquisition. No local installation, download or build was performed here.

After a successful audited V2 witness or standard run, use the run's exact configured coinbase script hex and chain directory:

```bash
python3 tools/protocolref/auth_message.py
python3 tools/protocolref/v2hist.py "$RUN/v2-witness/n0/chain" "$GENESIS_SCRIPT_HEX" "$RUN/v2-mldsa-inputs.json"
sha256sum "$RUN/v2-mldsa-inputs.json"
```

The extractor requires matching diagnostics and at least one committed PQ input. Inputs include block hash, envelope, intent, network, input index and prevout, suite, the raw packed public key (1952 bytes), raw signature (3309 bytes), exact 32-byte SHA-256 AuthDigest message and the UTF-8 context bytes of `adrenochain-auth-v1`. Decode hex once. The external harness must use the pure ML-DSA-65 API with the separate context, with no extra hash or prehash variant. The signed digest begins from the length-prefixed `ADRENOCHAIN_AUTH_V2` domain, format 1 and logical version 2. Actual outputs, input identity, amount, index and network are bound. Verify each committed PQ row with the second implementation and require classical verification for the same hybrid digest independently. Include positive ML and hybrid rows, two randomized signatures for the same intent if retained in identified branch evidence, and failures for changed context, digest, signature and public key. Record exit code and row-level result. Absence of an adapter or failed interop leaves PQ_AUTH_NOT_VERIFIED. Encoding and extraction alone do not satisfy Q02.
