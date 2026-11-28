# Remediation disposition I (dated 2026-11-28)

Scope: narrowly scoped, non-consensus remediation campaign on isolated worktree `/tmp/opencode/adreno-remediation-i`. **No original historical evidence, no original audit document, no qualification record, no checksum, no failed experiment, no git history, no remote reference, no historical release candidate, no tag, no merge, no force-push.** Publication is consolidation only: changes are committed on the separate review branch `repository-integrity-remediation-i` (not merged *during remediation*; review-branch push owner-authorized). **Reconciliation note:** subsequent **main integration is separately owner-authorized**; the original remediation commits `6f8e92d`/`820e45f`/`8acf03b`/`3b0f38f` and all historical findings are preserved, not rewritten; `main` integration adds only a `docs/hardening/HANDOFF.md` entry + this reconciliation note; no force-push; no tracked-binary removal; no historical evidence deletion. No historical executable artifact is removed. No native consensus rule, monetary policy, coinbase maturity, signature rule, Native V2 encoding/genesis, network identifier, or protocol feature is added or changed. Research packages remain unwired from `cmd/gochain`. No external security review or production-readiness is claimed. PASSING TESTS ≠ PRODUCTION SECURITY.

- Baseline (reviewed): HEAD `e6d0d3b0345658803477410e39bf1d42fc813cbb`, working tree clean. Baseline development executable SHA-256 `79960181ff7fdbc3e7a48a27e192d72a6d97f01ddf90721c75ec98a1712ac743` (rebuilt with `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=go1.26.11 go build -mod=readonly -trimpath -buildvcs=false -o … ./cmd/gochain`, Go 1.26.11 Linux amd64). `git ls-remote origin HEAD` = `e6d0d3b…`. Origin `git@github.com:palaseus/Adrenochain.git`. `git ls-files | wc -l` = 2803. Corrected independent discrepancy report treated as a hypothesis, re-verified, not assumed infallible.
- Original audit (unmodified history): `docs/hardening/audit/CODEBASE_INTEGRITY_AUDIT.md`, `PLACEHOLDER_INVENTORY.md`, `FINDINGS.json`, `REMEDIATION_QUEUE.md`, dated 2026-11-26 @ `e852f5a149fc8a7ea02117cd635eef37454fbf12`. **Not rewritten.** Claims accurate at pinned revision vs stale current-facing distinguished in the campaign; not retro-edited.
- GitHub private vulnerability reporting re-checked 2026-11-28: authenticated `gh api repos/palaseus/Adrenochain/private-vulnerability-reporting` → `{"enabled":true}` (exit 0), matching `SECURITY.md`. Not proof of triage/notification; not external review.

## Before → after disposition table

Disposition vocabulary: **APPLIED / PARTIAL / NOT APPLIED / UNVERIFIED**. `baseline` = independently reproduced at `e6d0d3b`. `after` = verified in this campaign. Exactly one final disposition per item.

### “Now, without a protocol change” (12)

| # | ID | baseline | after | final | change / evidence |
|---|---|---|---|---|---|
| 1 | AUD-L2-MOCK | PARTIAL | APPLIED | **APPLIED** | `pkg/layer2/rollups/zk_rollup.go` `NewZKRollup` no longer installs `MockProofVerifier/MockStateManager/MockBatchProcessor`; installs explicit `unsupportedProofVerifier/unsupportedStateManager/unsupportedBatchProcessor` returning `ErrUnsupported*`; `Mock*` still available for explicit injection only. `TestNewZKRollupDoesNotInstallMocks`. Not native. |
| 2 | AUD-PQ-VERIFY | APPLIED | APPLIED | **APPLIED** | `pkg/security/quantum_resistant.go` `Verify→(false,ErrPlaceholder)`; unexported `verifyLattice/verifyHashBased/verifyCodeBased/verifyMultivariate/verifyIsogeny` no longer `return true,nil`, now `return false,ErrPlaceholder`. `pkg/security` builds + tests. Not native. |
| 3 | AUD-PQC-SIM | PARTIAL | PARTIAL | **PARTIAL** | `pkg/crypto/pqc` operational `SigKeyPair.Verify→false`, `HybridVerify→false`, `HybridEncrypt→ErrPlaceholder`, `HybridDecrypt/HybridSign→ErrPlaceholder`, keygen→`ErrPlaceholder`, `SigParameterConfig→nil`; not wired. **Not APPLIED because remediation says `Verify` returns an error but `SigKeyPair.Verify` is `bool` (can't); unexported `legacy*` test-only scaffolding retains documented insecurity** (`pkg/crypto/pqc/pqc_test.go` `TestLegacySharedKeyIgnoresASecret`). Fail-closed operational behavior added. Native ML-DSA-65 is `pkg/pqauth` (CIRCL), not this package. |
| 4 | AUD-ZK-RANGE | APPLIED | APPLIED | **APPLIED** | `pkg/zk/zk.go:RangeProof.Verify→false`. |
| 5 | AUD-CONTRACT-SLEEP | NOT APPLIED | APPLIED | **APPLIED** | `pkg/contracts/consensus/consensus_integration.go` `performValidation` returns `ErrValidationUnsupported`, no `time.Sleep`, no synthetic issue; `ValidateBlock` calls it only when `EnableContractValidation`, marks `ValidationStatusFailed`. `ErrValidationUnsupported`. Updated `TestBlockValidatorValidateBlock*`, added `TestUnsupportedContractValidationFailsClosed`. `TestValidateBlockFinalCoverage` (disabled) preserved. Not native. |
| 6 | AUD-EVM-CALLS | NOT APPLIED | APPLIED | **APPLIED** | `pkg/contracts/evm/evm_engine.go` `0xF2 CALLCODE`, `0xF4 DELEGATECALL`, `0xF5 CREATE2` now `return true, fmt.Errorf("%w: unimplemented …", engine.ErrInvalidOpcode)`; not aliased to CALL/CREATE. `TestUnimplementedOpcodesFailClosed`. Not full EVM; not native. |
| 7 | AUD-WASM-SUCCESS | NOT APPLIED | APPLIED | **APPLIED** | `pkg/contracts/wasm/wasm_engine.go` no-start module returns `Success:false` + explicit `unsupported WASM module: no start function executed`, no 32-byte memory; `Call` propagates. `Deploy` no-constructor (no WASM executed) `Success:true` path unaffected. Updated `TestWASMEngineExecute/Call/Deploy`. Not a full WASM runtime; not native. |
| 8 | AUD-MEV-XOR | PARTIAL | PARTIAL | **PARTIAL** | `pkg/mev/mev.go` renamed `NewPrivateTx`→`NewXORDemoPrivateTx`; `PrivateTx`/`PrivateMempool` docs no longer claim confidentiality/fair MEV/encrypted/replay-prevention; XOR+stored nonce stated insecure. Not renamed `PrivateTx`/`PrivateMempool` types; not wired; no real crypto implemented. |
| 9 | AUD-AMM-DIRECTION | NOT APPLIED | APPLIED | **APPLIED** | `pkg/defi/amm/amm.go` `Swap` updates reserve of `tokenIn` += in, reserve of `tokenOut` -= out, for both `tokenA→tokenB` and `tokenB→tokenA`. `TestAMMSwap` preserved + `TestAMMSwapTokenBDirection`. Not native monetary. |
| 10 | AUD-CONFIG-DEFI | NOT APPLIED | PARTIAL | **PARTIAL** | `config/production.yaml` marked **SAMPLE / not production-ready / not all keys read**; `defi.enable_*`/`gas_optimization`/`batch_processing` set `false` + `UNSUPPORTED: unread; no effect`; verified no Go reads `defi.*`. **Not removed** (remediation says remove); already-loopback `127.0.0.1`. |
| 11 | AUD-API-DUMMY | NOT APPLIED | APPLIED | **APPLIED** | `cmd/gochain/main.go` no `dummyWallet`; `api.ServerConfig.Wallet=nil`. `pkg/api` `getAccountsHandler`/`getBalanceHandler` `s.wallet==nil→503`. No signing/wallet-mutation routes. `api.enabled` default false. `controlBind` loopback-forcing. Live disposable loopback repro: baseline `{"accounts":[],"count":0}`/`{"balance":0}` → patched `503 Wallet not available`; chain `/api/v1/chain/info` preserved. `TestNilWallet*`, `TestNoSigningOrWalletMutationRoutes`, `TestAPIDisabledByDefault`. |
| 12 | AUD-DOCS-HISTORICAL | APPLIED | APPLIED | **APPLIED** | historical banners preserved; no historical evidence rewritten. |

**12 counts after:** APPLIED 9, PARTIAL 3, NOT APPLIED 0, UNVERIFIED 0. (baseline was APPLIED 3 / PARTIAL 3 / NOT APPLIED 6 / UNVERIFIED 0.)

### “Do not change without an authorized rule” (6) — separate; not counted in 12

AUD-COINBASE-MATURITY, AUD-LOCKTIME-SPLIT, AUD-HYBRID-FLOAT, AUD-V2-DATA-BUDGET, AUD-CONSENSUS-SIGSKIP, **Native V2 encoding/genesis/sighash**: **NOT APPLIED (owner/protocol authorization required); not silently changed.** `AUD-CONSENSUS-SIGSKIP` addressed only in docs (no consensus change). Coinbase maturity still unenforced; `ECONOMIC_SECURITY` UNRESOLVED.

### Validation-API clarity (Phase 5)

`pkg/consensus.ValidateBlock` + `validateTransaction` docs made explicit: **structural only; not signature/UTXO/contextual-auth/monetary-cap; nil ≠ full validity; `Chain.AddBlock` authoritative + `applyBlock`→`checkEconomy`+`utxo.ProcessBlock`.** No exported API change; `validateTransaction` not renamed. Evidence `pkg/chain.TestSignatureIsNetworkBoundAndReplayed` (`ValidateBlock` nil + `AddBlock` rejects wrong-network signature) + `TestSpendRevalidatedAfterReorg`. **CONSENSUS UNCHANGED.**

### Runtime reporting (Phase 7)

`cmd/gochain` `selectedProtocolName`: `Protocol: adrenochain-native-v2` for `native-v2`, else `native-v1`. Persisted `network-profile.txt` `protocol=adrenochain-native-v2` vs `native-v1`. No network id/format/genesis/encoding change. `version.Protocol` constant unchanged. `TestSelectedProtocolName`.

## Phase 2 documentation reconciliation

Corrected current-facing (not historical): `docs/hardening/HANDOFF.md:135`; `docs/hardening/REMAINING_RISKS.md` RC-I→RC-II scope + vuln-reporting; `docs/hardening/DOCUMENTATION_STATUS.md` Continuation X→RC II; `docs/hardening/NATIVE_V2_SPEC.md:77` + `:3`; `docs/protocol/NETWORK_PARAMETERS.md` native-vs-unused + `MaxBlockSize` source + `CleanupMemory` no-op + `MaxReorgDepth` + native-v2; `docs/hardening/audit/REMEDIATION_QUEUE.md` header. Original `docs/hardening/audit/*` preserved.

## Phase 6 tracked-executable hygiene (proposal; nothing deleted)

See `docs/hardening/TRACKED_EXECUTABLE_HYGIENE_PROPOSAL.md`. Inventory 7 tracked ELF. No historical evidence removed; no `.gitignore` change applied that would hide evidence. Current docs point to source builds + pinned RC I/RC II SHA. 

## Remaining unsupported capabilities & risks

See `docs/hardening/REMAINING_RISKS.md`, `docs/hardening/ECONOMIC_SECURITY.md`, `docs/hardening/CAPABILITY_MATRIX.md`. Research `pkg/crypto/pqc`, `pkg/security`, `pkg/zk`, `pkg/layer2`, `pkg/contracts/*`, `pkg/defi`, `pkg/mev`, legacy `pkg/sync`, `HybridConsensus`, `pkg/pdf`, `pkg/doccommit`, `pkg/xintent`: unwired, simulated/research, not native; remaining residuals preserved. Native V2 experimental, not frozen/qualified-production. Coinbase maturity unresolved. No external audit. No independently administered multihost. No endurance (not run). No `CGO_ENABLED=1`. No hosted CI. No production readiness. AUD-SYNC-LEGACY. `Consensus.ValidateBlock` structural ≠ acceptance. Optional API loopback-only + no auth + 503 + rate-limit; `api.enabled` default off.
