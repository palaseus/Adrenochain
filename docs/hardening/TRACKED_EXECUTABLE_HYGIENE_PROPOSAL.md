# Tracked executable hygiene proposal (dated 2026-11-28)

**Proposal only. No tracked executable is removed, archived, or untracked.** This doc is committed on the review branch; **tracked-binary cleanup remains a separate owner decision and is NOT applied.** Constitution: preserve historical evidence + frozen inventories + git history; do not delete historical evidence/PDFs/logs/analysis/qualification artifacts indiscriminately. No release identity is changed. No merge/push to `main`.

Current qualified identities to preserve: RC I `207b9d92…` / `ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64`; RC II `6b366a9…` / `457cf7c742abb7de50bd6efb3ead90536e96a9907a7e2618fd67949234caa8a9`; current dev `e6d0d3b…` `79960181…` (pre-remediation). **After this campaign the development executable changes identity; see campaign result. Not attributing historical qualification to the new binary.**

## Inventory — all 7 tracked ELF executables (re-derived)

| Path | Size | mode | sha256 | Go / link | Build provenance (`go version -m`; `git log -1`) | Documented purpose / references | Mis-execution risk | Recommendation |
|---|---|---|---|---|---|---|---|---|
| `gochain` (root) | 48,745,918 | rwx | `5803c108205f4747b86a7f319ffaeedd6a71a46fe353a46f860e65a389617154` | Go1.24.6 dyn-link `cmd/gochain`, `+dirty`, not stripped | `512f95d` 2025-09-07; listed `docs/hardening/release-candidate-i/evidence/implementation-files.sha256:1968` | not release artifact; docs `bin/adrenochain`; `Makefile` `bin/adrenochain`; `go build` ignores | **operator could `./gochain`; not RC I/II; name `gochain`** | **obsolete dev binary → evidence-preserving removal/archival proposal.** Because it is hash-locked in RC-I source inventory, removal must preserve that inventory/checksum; keep historical Git commit. Not a consensus vuln. |
| `benchmark` (root) | 2,404,737 | rwx | `9f5c0162779ede32e7cfb7313a77853f78f5e0d9085ade9b0d4fbcd78d95e63f` | Go1.23.12 static `cmd/benchmark` | `0e25e1a` 2025-08-21; RC-I inv `:476` | perf; `Makefile test-bench` rebuilds; identical `cmd/benchmark/benchmark` | byte-identical twin; not release | **obsolete → propose removal/archival**; rebuild `go build ./cmd/benchmark`. Preserve inventory hash. |
| `cmd/benchmark/benchmark` | 2,404,737 | rwx | `9f5c016…` | Go1.23.12 static | `0e25e1a`; RC-I inv; codex manifests | rebuilt by scripts; benchmark source in `cmd/benchmark` | same twin | **obsolete → propose removal/archival.** |
| `bin/adrenochain-cli` | 10,060,898 | rwx | `23f857d841302404a2adc397dd16fefd7a2e8dbd888f8976ac01f5988418944e` | Go1.24.6 dyn-link `tools/cli`, `adrenochain-cli`, `…+dirty` | `512f95d` 2025-09-07 | CLI `tools/cli`; `scripts/test_and_analyze.sh` `go build -o bin/adrenochain-cli ./tools/cli` then `health/info/network`; python `sdk` `adrenochain-cli=adrenochain.cli:main` separate; `Makefile` not | `scripts/test_and_analyze.sh` would overwrite; not release; not node; no native signing | **obsolete → propose removal/archival**; rebuild `go build ./tools/cli`. Separate Python console script name not affected. |
| `cmd/simple_test/simple_test` | 2,649,824 | rwx | `7ea4f7772a338af41282d2ea319c1fea31b1f909e79454cfed5dffaab744440c` | Go1.23.12 static, **`github.com/gochain/gochain/cmd/simple_test`** | `f9b74d2` 2025-08-15; RC-I inv `:504`; **source** pkg `github.com/palaseus/adrenochain`, `go test ./cmd/simple_test` no test files | historical test; `analysis_report` says `palaseus` (historical); not operational | **stale + module-name mismatch; not release** | **obsolete → propose removal/archival**; rebuild `go build ./cmd/simple_test`. Source package unaffected. |
| `cmd/test_runner/test_runner` | 2,649,299 | rwx | `f723532738d885c0810cca7994c26c2eca3f3ab476b950e7bcadd28b3d6b2d1a` | Go1.23.12 static `github.com/gochain/gochain`, `-buildmode=exe` | `f9b74d2`; RC-I inv `:509`; source `cmd/test_runner` pkg `github.com/palaseus/adrenochain` | `scripts/test_suite.sh` builds **`-o /tmp/simple_test ./cmd/test_runner/`**; `go test ./cmd/test_runner` ok | **stale + module mismatch + name collision `/tmp/simple_test`; not release** | **obsolete → propose removal/archival**; rebuild `go build ./cmd/test_runner`. |
| `artifacts/hardening/verification/xi/qualification-24h/bin/devnet-txwork` | 10,489,482 | rwx | `67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120` | Go1.26.11 `cmd/devnet-txwork`, `(devel)`, dyn | `9ee1cac` 2026-11-25; retained XI; inventories; RC-I inv `:444` | **qualification evidence snapshot** of XI `qualification-24h` | **evidence artifact; not release; retained XI unit `failed`.** Running it would run a qualification binary on disposable nets | **genuine historical qualification artifact → PRESERVE.** No removal. |

`go test ./...` and `go build ./...` do **not** build/consume prebuilt binaries; none is a package. No other tracked ELF. Scripts (`.sh`/`.py`) not in scope of ELF inventory but are tracked +x.

## Separation

- **Obsolete development binaries** (not release, not evidence-required, rebuildable from source; currently tracked +x): `gochain`, `benchmark`, `cmd/benchmark/benchmark`, `bin/adrenochain-cli`, `cmd/simple_test/simple_test`, `cmd/test_runner/test_runner`. **Proposal: remove from tracking + ignore; keep git history; keep any referencing frozen inventory; add explicit `docs` pointer to source-built `bin/adrenochain`.**
- **Genuine historical qualification artifacts** (retain): `artifacts/hardening/verification/xi/qualification-24h/bin/devnet-txwork`, `artifacts/hardening/release/**`, `artifacts/hardening/verification/**`, `docs/hardening/release-candidate-{i,ii}/evidence/**`, retained `tests/dist`, `results.json`, `SHA256SUMS`, `native-source.sha256`, `implementation-files.sha256`, `FINDINGS.json`, failed logs. **No removal.**

## Narrowly scoped ignore rules (proposal; not applied)

Current `.gitignore` ignores `*.exe *.exe~ *.dll *.so *.dylib *.test *.out *.html`, **not** `gochain`/`benchmark`. Proposed additions (only for non-evidence roots; would not ignore `artifacts/**`, `docs/hardening/release-candidate-*/**`, `docs/hardening/release/**`, `docs/hardening/audit/**`):

```
# built node/benchmark artifacts are not evidence
/gochain
/benchmark
/cmd/benchmark/benchmark
/bin/adrenochain-cli
/cmd/simple_test/simple_test
/cmd/test_runner/test_runner
```

## Operator guidance

Build native from source with documented flags → `bin/adrenochain`; for qualified use `bin`/`$BUILD` path + verify SHA-256 against `docs/hardening/release-candidate-{i,ii}` / `docs/hardening/RELEASE_ENGINEERING.md`, not a stray tracked `./gochain`. No tracked binary here is the current RC I/RC II release. 
