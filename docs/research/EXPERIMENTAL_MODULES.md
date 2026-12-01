# Research beyond the native protocol

Adrenochain contains experiments that extend well beyond the native ledger. I have kept them because the questions behind them are still worth pursuing. They should not be confused with features of the qualified native node.

The [capability matrix](../hardening/CAPABILITY_MATRIX.md) and [RC II record](../hardening/release-candidate-ii/README.md) define that boundary. The following map identifies places to start reading the source. The suggested experiments have not been executed as part of this editorial review.

| Subject | Source and question |
| --- | --- |
| Contract execution | [EVM engine](../../pkg/contracts/evm/evm_engine.go), [WASM engine](../../pkg/contracts/wasm/wasm_engine.go). Can execution, gas accounting and state transitions be compared against independent fixtures? Ethereum compatibility is not established. |
| Financial protocols | [AMM](../../pkg/defi/amm/amm.go), [lending](../../pkg/defi/lending/lending.go), [flash loans](../../pkg/defi/lending/advanced/flash_loans.go), [matching engine](../../pkg/exchange/orderbook/matching_engine.go). What conservation, repayment and rollback invariants must hold? No real-asset use is qualified. |
| Cross-chain communication | [IBC experiment](../../pkg/crosschain/ibc/ibc.go), [bridge](../../pkg/bridge/bridge_core.go). Which transitions rely on external proofs rather than simulated delivery? |
| Routing | [Cluster router](../../pkg/router/cluster_router.go). How do routing decisions behave under controlled node failure, stale observations and competing requests? This is not native consensus. |
| Layer 2 | [ZK rollup](../../pkg/layer2/rollups/zk_rollup.go), [optimistic rollup](../../pkg/layer2/optimistic/optimistic_rollup.go), [state channels](../../pkg/layer2/state_channels/state_channel.go). What proof and settlement mechanisms would be required for native integration? |
| Privacy | [Private DeFi](../../pkg/privacy/defi/private_defi.go), [privacy pools](../../pkg/privacy/pools/privacy_pools.go). Which authorization and confidentiality claims can actually be verified? |
| Machine learning | [Predictive analytics](../../pkg/ai/predictive/predictive_analytics.go), [market making](../../pkg/ai/market_making/ai_market_maker.go). Separate real model evaluation from simulated metrics, and measure against held-out data. |
| Governance | [Quadratic voting](../../pkg/governance/quadratic/quadratic_voting.go), [governance engine](../../pkg/governance/governance.go). What identity assumptions and adversarial behavior would a voting mechanism have to withstand? |
| Documents | [PDF transaction research](../../pkg/pdf/transaction.go). Distinguish local document processing from the [Native V2 commitment rules](../hardening/NATIVE_V2_SPEC.md). |

## Other component guides

The following are additional research entry points. They are outside the qualified native operating boundary.

| Area | Package notes |
| --- | --- |
| Key derivation and privacy | [HD wallet](../../pkg/wallet/hd/README.md), [stealth addresses](../../pkg/crypto/stealth/README.md), [retired PQ placeholders](../../pkg/crypto/pqc/README.md), [retired ZK placeholders](../../pkg/zk/README.md) |
| Account and transaction models | [Account abstraction](../../pkg/account/abstraction/README.md), [MEV ordering](../../pkg/mev/README.md), [cross-chain intents](../../pkg/xintent/README.md) |
| Asset and price models | [RWA](../../pkg/rwa/README.md), [oracle](../../pkg/oracle/README.md), [compliance](../../pkg/compliance/README.md) |
| Network services | [Multichain registry](../../pkg/multichain/README.md), [Solana connector](../../pkg/multichain/solana/README.md), [router](../../pkg/router/README.md), [circuit breaker](../../pkg/resilience/circuitbreaker/README.md) |

## Examples of boundaries visible in the source

These observations concern selected implementation files, not an audit of every research package.

- The IBC experiment simulates connection and channel establishment, packet reception and acknowledgment. A successful simulated transition is not evidence of interoperability with another chain.
- The predictive analytics package simulates training, performance metrics and prediction. Its results are not evidence of predictive accuracy or trading profitability.
- The ZK rollup defaults to unsupported proof, state and batch interfaces rather than silently installing operational-looking mocks. Mock proof generation is present for research/testing. A successful mock cannot establish proof soundness.
- Private DeFi rejects confidential processing where the placeholder verifier cannot authorize a balance update. This is a useful boundary, not evidence of a working confidential ledger.
- Quadratic voting contains simulated identity checks. It is not an adopted native governance mechanism.

The browser [wallet prototype](../../apps/web-wallet/README.md) is a separate UI experiment. It stores supplied keys without encryption and simulates balances and transactions. Do not enter real secrets or use real assets.

## Historical guides

The earlier descriptions are still available for context. They contain historical feature claims, proposed workflows and measurements that must not be read as current results.

[Contracts](../SMART_CONTRACTS.md) · [DeFi](../DEFI_DEVELOPMENT.md) · [Trading](../ADVANCED_TRADING_GUIDE.md) · [Cross-chain](../CROSS_CHAIN_INFRASTRUCTURE.md) · [Router architecture](../CLUSTER_ROUTER_ARCHITECTURE.md) · [Router API](../CLUSTER_ROUTER_API.md) · [Router deployment](../CLUSTER_ROUTER_DEPLOYMENT.md) · [Layer 2](../LAYER2_SOLUTIONS.md) · [Privacy](../PRIVACY_ZK_LAYER.md) · [AI/ML](../AI_ML_INTEGRATION.md) · [Governance](../GOVERNANCE_DAO.md) · [PDF application](../PDF_UPLOAD_GUIDE.md)

[Return to the documentation map](../README.md)
