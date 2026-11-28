# Proposed README edits by repository

The pinned bases are in the [public repository inventory](IDENTITIES.md). Each item identifies the text or section to edit. Commands are review proposals until their evidence is recorded. Retain existing license terms and project history. The [Screech](patches/screech-README.patch), [Freehold](patches/Freehold-README.patch) and [profile](patches/palaseus-README.patch) README diffs passed `git apply --check` against the pinned snapshots.

## Priority 1

### Adrenochain

Local changes link the new guide after the status line in `README.md`. In `docs/README.md`, replace the lead pointing to Continuation X with the RC II release record and guide, and link the RC II reviewer assignments in the overview table. The guide orients reviewers to the existing pinned build and compact verifier, separates replay from a fresh distributed experiment, and gives six bounded graduate projects. Review these docs against the current remote main before integration. [Researcher guide](../ADRENOCHAIN_RESEARCHER_GUIDE.md)

### Screech

Replace the opening sentence and the decentralization guarantee in the research overview with:

> Screech is a browser messaging research prototype for peer discovery, synchronization and experimental cryptography. The chat demo sends plaintext message bytes through its backend. Use disposable local messages. End-to-end encrypted delivery and decentralized operation remain research goals; the backend's blockchain anchor path simulates submission and confirmation.

In **Quick Start**, retain `npm start` as a two-window local demo after dependency setup and remove the public deployment command from the introductory walkthrough. Move Signal-style components, mesh behavior and durable anchoring into research tracks. Invite issues with a local delivery trace or proposal for an independently testable key and trust model.

### Arbox

Replace the first paragraph, **LIVE DEMO STATUS**, **Current Performance Metrics**, and the first fork/deploy instructions with:

> Arbox is an experimental Ethereum arbitrage workbench built with Solidity and TypeScript. It explores DEX pricing, transaction costs, account abstraction and execution strategies on controlled local fixtures. Forked accounts and balances are simulation inputs. Security, MEV protection and profitability on live markets remain unverified.

Make `npm ci` followed by `npm test` on the local Hardhat test environment the first proposed verification route, after checking configured test prerequisites. Keep separate optional simulation and fork research instructions with explicit data, RPC and credential prerequisites. Remove “zero critical vulnerabilities,” the unscoped 376-test and 100% coverage claims, and the profitability percentages from current status. Preserve historical outputs with fixture and revision labels when available. Move external/testnet deployment and capital requirements out of the researcher path.

### Contrakt

Replace the introduction and **Production-Ready Infrastructure** heading with this status:

> Contrakt is a Rust and WebAssembly research workspace for contract execution, metering, compilation and developer tooling. Several cross-chain adapters use mocks or placeholders. Runtime determinism, isolation and cross-chain settlement each require their own verification.

Under **Testing**, place `cargo test -p contrakt-runtime` and `cargo test -p contrakt-sdk` before whole-workspace checks. Rename flagship contracts to “example contracts.” Remove guaranteed consistency, sandbox security and sub-second finality claims. Keep the truncated `test_report.json` as historical material pending a parseable replacement from a pinned run. Invite deterministic WASM fixture comparisons with explicit host functions and metering settings.

### Shepherd

Replace the “production-grade C++ systems” bullet and **Current Status** deployment summary with:

> Shepherd explores orchestration for edge inference, including scheduling, graph optimization, quantization and profiling. Parts of the core inference path return placeholder success and timing. Current build configuration disables the CUDA backend. Evaluate scheduler and profiler behavior on synthetic workloads and verify model outputs against a reference before reporting inference latency or readiness.

Point **Testing** to `edge_ai_engine/tests/` and put real CPU outputs, GPU builds and cross-device performance under separate validation goals. Clarify that the current CMake language declaration may still require a CUDA toolchain during configuration. Remove production-ready deployment wording and unscoped pass-rate claims.

## Priority 2

### Freehold

Keep the introduction, local-only status and rights terms. In **Development and verification**, immediately after the command block, add:

> Begin with `npm run check:migrations` for migration-file names, nonempty content and SHA-256 fingerprints. This check does not apply migrations or verify accounting. Run the disposable PostgreSQL/Redis suite with `npm test` to exercise posting, authorization, idempotency and independent journal reconciliation. See the [database trust boundaries](docs/database-trust-boundaries.md) and [production release gate](docs/production-release-gate.md) for the scope of those checks.

Change “CI also runs” to “The CI workflow defines” in the paragraph about browser and recovery checks. Remove the stray “SEE:LICENSE MARKDOWN” at the end. Keep the public contribution language consistent with the proprietary license. Invite verification questions and discussion subject to the published rights terms.

### DubChain

Keep the first two paragraphs. In **Verification**, introduce the example and focused checks as the first reviewer path:

> Start with the signed local transfer example, then run `python scripts/check_core.py` and `python scripts/check_storage.py`. Use the managed node guide for authenticated replication from a single publisher to verified followers. The channel demo covers signed local state updates; settlement and dispute orchestration remain incomplete.

Label the existing 4,610/86/92 summary “Maintainer-reported local Python 3.12 run” and add its exact commit, command and result link when preserved. Keep the managed gate count non-additive. Retain explicit compatibility/migration notes and the distinction between CPU verification and unverified accelerator kernels.

### Gillean

Replace the enterprise-grade opening and phase-completion labels with:

> Gillean is a Rust blockchain research workspace for proof-of-stake, privacy proofs, state channels, scaling and WASM execution. Implemented components vary in integration and verification. The cross-chain module includes simulated external operations. Begin with the local Rust tests and state assumptions for the feature being evaluated.

Consolidate the multiple “100% success” sections into **Verification**. Keep `cargo test --lib` and name `tests/state_integrity_tests.rs`, `tests/state_channels_tests.rs` and `tests/zkp_tests.rs` as evidence entry points. Replace unmatched test targets such as `integration_test` with actual target names after a scoped run. Keep historical totals only with revision, fixture and actual command. Put privacy and bridge assurance in open research questions.

### Hauptbuch

Immediately after the introduction add:

> Hauptbuch is a Rust prototype for comparing cryptographic, execution and consensus designs. Its crypto and proof modules include both implemented primitives and simulated paths. Label the active implementation when reporting results. Modules for aggregation, cross-chain settlement and formal verification require separate end-to-end evidence.

Under **Testing**, retain Cargo commands but label filtered commands by exact matched tests once exercised. Link the source of the library-backed primitive and mock/prototype path before claiming NIST conformance or hybrid security. Invite contributions of independent known-answer vectors and an active-call-path inventory.

### Deo

Replace “complete distributed ledger” and the production deployment label with:

> Deo is a C++17 blockchain research implementation for experimenting with ledger storage, consensus choices, gas metering, EVM-style execution and peer networking. The local CMake and GoogleTest workflow exercises implementation paths. EVM compatibility, independently operated consensus and production deployment remain open verification work.

Keep CMake, LevelDB and OpenSSL setup and the named test binary. In the performance table link benchmark definitions as procedures and replace “Benchmarked” with the fixture/measurement reported or “measurement procedure available.” Invite a reproducible storage/restart or VM fixture with recorded toolchain and flags.

### Dubby

Replace the “complete browser engine from scratch” opening and “Complete HTML5 parsing” bullet:

> Dubby is an educational Rust browser-engine prototype with modules for parsing, DOM, CSS, layout, JavaScript integration, networking and rendering. It uses Boa, reqwest and wgpu. Begin with a trusted local HTML fixture and individual crate tests. Standards coverage, secure browsing isolation and general website compatibility remain open evaluation topics.

Keep the local `cargo run --bin browser_shell -- --load-file …` walkthrough using a checked-in or fully described fixture. Relabel remote URLs as optional experiments. Preserve observed timing claims only with URL/fixture, version, cache and hardware; remove any older repository description that promises general sub-second loading.

### Coratrix

Add under the introduction:

> Coratrix explores classical simulation and compilation of quantum circuits. Performance is specific to the circuit, representation, backend, precision and hardware. Optional hardware adapters and distributed backends require their own verification.

Lead with `python -m pytest tests/test_quantum_gates.py tests/test_correctness_suite.py` after the documented compatible dependency setup. Move large-qubit numbers, 100% pass rate, Grover success and novelty claims into scoped report entries with revision, seed, circuit and environment. Use “example simulation” for demos named production features. Invite a reference cross-check for fixed known-answer circuits.

### Ledgus

Rename **Mission-Critical Quick Start** and **Mission-Critical Testing** to **Deterministic replay quick start** and **Coordinator and chaos fixtures**. Replace the 100% determinism badge and add:

> Ledgus explores whether a fixed event history yields reproducible state under simulated coordination and network faults. The Python replay and chaos fixtures cover named scenarios. Cross-machine agreement, live settlement and economic performance need separate evidence.

Keep `python tests/tools/verify_determinism.py` and link one historical report with its run context if available. Invite paired-run discrepancies with seed, input hash, partition schedule and first divergent event.

## Priority 3

### Aksis

Keep the research framing and replace “complete AI chatbot/LLM built from scratch” in the README if present and, separately, propose aligning the package description at the next metadata edit:

> Aksis implements selected decoder-only transformer, training and sampling components in Python using PyTorch. Small controlled examples support research into training dynamics and generation. Broad language-model performance and deployment scale remain to be measured.

In **Quick Start**, put `python -m pytest tests/model tests/inference` before network dataset training, with compatible PyTorch and pytest prerequisites. Remove the absent `deploy/start_api_server.py` command until a supported entry point is verified. Invite results with dataset version, seed, checkpoint and sampling parameters.

### Egdol

Replace “fully deterministic” and “determinism complete” in the behavior and status sections with:

> Egdol explores local symbolic reasoning using rule evaluation, unification, tabling and trace capture. Replay claims apply to named rulesets and execution settings. The planner, multi-agent layers and self-improvement modules are experimental.

Add a **Verification** section pointing to `python -m pytest tests/test_tabling.py tests/test_trace.py` with the declared test dependencies. Invite divergence reports across Python versions, scheduling, hash seeds or persisted states.

### Schroet

In the opening and sandbox description add:

> Schroet is a Python research framework for generating, scheduling and evaluating controlled experiments. Run only trusted local workloads. Isolation of untrusted jobs, autonomous improvement and scientific novelty are separate research questions.

In **Quick Start**, replace `python -m unittest tests.evaluation.test_fitness_calculator -v` with the actual `tests/test_fitness_calculator.py` source link. Use `python -m unittest discover -s tests -p 'test_fitness_calculator.py' -v` as the proposed focused command after checking imports. Ask contributors to report the workload, seed, scoring rule and resource limits.

### Mull

Under **Research Overview**, add:

> Mull studies semantic retrieval, knowledge graphs and provenance using an experimental API and web interface. Model-backed results depend on the embedding weights, corpus and runtime. Autonomous learning and sandbox behavior remain research areas.

In **Verification**, retain the local status and query examples and add a fixed-corpus expected-output example before citing retrieval quality. Identify model revision, download prerequisites and data rights. Describe the genesis snapshot as a historical artifact. Invite retrieval or provenance comparisons on shareable data.

### Konstantine

After the introduction add:

> Konstantine is a financial engineering prototype for comparing service boundaries across ledgers, risk, treasury and execution. PostgreSQL and Redis Streams support the local design. Kafka is a proposed migration. Reliability and compliance claims require explicit scenario and deployment evidence.

In **Quick Start**, start with the ledger service and one event consumer using disposable data before the full pnpm/Compose path. Put benchmark claims beside a workflow, revision, local services, dataset and fault conditions. Invite reproducible ordering and retry scenarios.

### Kadia

Under **Research Objectives**, add:

> Kadia uses banking domain models to explore ledger, reconciliation, payment adapters and operational controls. The documented mock security and load profiles exercise local fixtures. External settlement and regulatory compliance require separate evidence.

Replace “100% pass rate” and “Sub-second response time” in **Test Coverage Metrics** with exact scenario scope or remove those lines until a pinned run is available. Link `tests/test_transactions.py` as the first candidate local test after disposable database setup. Invite a balance or authorization invariant comparison with Freehold.

### Pazzi

Replace “complete quantitative trading research platform” and the **Running Demos** live example with:

> Pazzi is a Python laboratory for statistical arbitrage, portfolio construction, strategy backtesting and risk evaluation. Start with `scripts/demo_backtesting.py` and report the data fixture, time split and cost assumptions. Simulated outcomes are specific to those inputs.

In **Installation**, distinguish runtime dependencies from pytest required for the documented test command. Remove “100% module coverage” unless a revision-pinned coverage report supports a defined denominator. Retain the explicit educational and simulation scope.

### Cutlass

After the opening add:

> Cutlass studies the path from news and social inputs to sentiment scores, research signals and backtests. Provider rights, historical availability and release timing shape each evaluation. Profitable predictive performance and live operational readiness remain unverified.

Lead **Testing** with the backend's checked-in unit and pipeline test locations and document a cached or synthetic input fixture. Move production infrastructure and live-provider configuration after the bounded walkthrough. Invite evaluations of temporal leakage or out-of-sample signal stability.

### Palaseus profile

Fix “trrying” to “trying.” Add a short section after the experimental-status paragraph. Preserve the existing personal introduction and invitation to collaborate.

> ## Start here
>
> - [Adrenochain](https://github.com/palaseus/Adrenochain) explores proof-of-work verification, hybrid transaction authorization and document commitments. The [RC II evidence instructions](https://github.com/palaseus/Adrenochain/tree/main/docs/hardening/release-candidate-ii) give a reproducible starting point.
> - [Freehold](https://github.com/palaseus/Freehold) is a PostgreSQL-authoritative ledger for local evaluation. Its public source is proprietary.
> - [DubChain](https://github.com/palaseus/dubchain) is a Python UTXO and replication project with a local signed-transfer demo.

After the onboarding edits are integrated, point the Adrenochain profile link directly to the researcher guide. Consider doing that only after verifying it from a reviewer-equivalent session. Keep older prototypes accessible through repository navigation and project-specific cross-links. “Open-source research and development” can remain an area of interest; replace “open-source development” in the universal note with “sharing research and software” to accommodate differing licenses.

### MagiskOnWSA

Propose no README text until source and exact head are verifiable. Its owner metadata identifies a fork. Keep it out of original research cross-references. [Inventory note](IDENTITIES.md)
