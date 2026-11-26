# Proposed reviewed checkpoint — not staged or committed

Actual base HEAD: `5ced7eecb0a6ace7131eb4c1c0e6502e04afacc4`, branch `main`. Native hardening from previous continuations remains dirty/untracked. Continuation X adds release/operator/evidence/documentation consolidation; it does not modify the qualified native/workload implementation inputs.

## Exact review inventory

Generate/read `artifacts/hardening/verification/x/checkpoint-inventory.json`. It contains every proposed path, SHA-256/size where non-self-referential, current tracked diff statistics, explicit exclusions, credential-screen scope/findings and optional commands. `checkpoint-paths.nul` is the exact NUL-delimited staging path list; it handles spaces safely and never expands a directory recursively.

Included categories: native implementation fixes; regression tests; independent reference and frozen vectors; verification/harness/resource scripts; safe deployment configurations; licensing/security/contribution policy; coherent current docs and local website; compact identified successful/failed verification evidence. The source inventory includes previously hidden required `pkg/config` source and narrowly unignored website/Compose sources.

Excluded: private peer/wallet keys and runtime wallets, chain databases, source/build/module caches, binaries, package archives/Docker layers, duplicate/raw large lifecycle evidence and unrelated files. Public raw history is preserved separately in the ignored sanitized archive; the successful compact log, all transaction IDs/proofs, time series and checksums remain reviewable. Secret screening checks high-confidence credential patterns and runtime paths; it is not a comprehensive entropy/history security audit. No secret values are printed.

## Review and optional staging

```bash
git status --short
git diff --check
git diff --stat HEAD
python3 scripts/prepare-checkpoint.py
python3 -c 'import json; r=json.load(open("artifacts/hardening/verification/x/checkpoint-inventory.json")); print("\n".join(r["proposed_paths"]))'
# After reviewing every proposed path and the screening report:
git add -f --pathspec-from-file=artifacts/hardening/verification/x/checkpoint-paths.nul --pathspec-file-nul
git diff --cached --check
git diff --cached --stat
```

The `-f` applies only to explicitly reviewed individual paths, including intentionally retained logs; do not replace this with `git add -A` or force-add an artifact directory. This continuation does **not** execute staging. If files change after inventory/package review, regenerate their identities, checks and inventory before staging. Inspect any preexisting staged changes separately.

Proposed commit message: **Consolidate experimental native release and private deployment qualification**.

**Only after explicit owner authorization**, optional commit:

```bash
git commit -m "Consolidate experimental native release and private deployment qualification"
```

**Only after separate explicit owner authorization**, optional push:

```bash
git push origin HEAD:main
```

Neither command was executed. No tag or official release version was created. A source archive/local package is review material, not a Git checkpoint or external publication.
