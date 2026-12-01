# Adrenochain documentation

Adrenochain is an experimental native proof-of-work/UTXO blockchain and a research platform. [Release Candidate II](hardening/release-candidate-ii/README.md) is the published experimental baseline for controlled private testing. Use the guide appropriate to your objective; historical records retain their original scope and identity.

## Start here

| Reader | Entry point |
| --- | --- |
| Researcher or prospective collaborator | [Research overview](research/OVERVIEW.md), [researcher guide](research/ADRENOCHAIN_RESEARCHER_GUIDE.md) |
| Developer | [Quick start](../QUICKSTART.md), [developer guide](DEVELOPER_GUIDE.md), [native architecture](ARCHITECTURE.md) |
| Independent reviewer | [RC II review assignments](hardening/release-candidate-ii/REVIEW.md), [public verifier](hardening/release-candidate-ii/VERIFIER.md) |
| Authorized private operator | [RC II operator procedure](hardening/release-candidate-ii/OPERATOR.md), [deployment boundary](DEPLOYMENT.md) |
| Maintainer | [Contribution guide](../CONTRIBUTING.md), [security reporting](../SECURITY.md), [publication conventions](PUBLICATION_CONVENTIONS.md) |

## Protocol and implementation

- [Native V1 consensus rules](protocol/CONSENSUS_RULES.md) and [Native V2 protocol candidate](hardening/NATIVE_V2_SPEC.md).
- [Protocol reference and vectors](hardening/PROTOCOL_REFERENCE.md), [native interfaces](API.md).
- [Capability matrix](hardening/CAPABILITY_MATRIX.md), [remaining risks](hardening/REMAINING_RISKS.md), [threat model](hardening/THREAT_MODEL.md).

## Evidence and historical records

- [RC II identity, build and gates](hardening/release-candidate-ii/README.md), [RC I integration](hardening/release-candidate-i/INTEGRATION.md).
- [Historical four-hour report](hardening/FOUR_HOUR_FINAL.md), [historical endurance record](hardening/release-candidate-i/evidence/history-endurance.json).
- [Native V1 whitepaper draft, Continuation X](WHITEPAPER.md), [historical assessment](../ASSESSMENT_REPORT.md).
- [Release engineering](hardening/RELEASE_ENGINEERING.md), [extended qualification](hardening/EXTENDED_QUALIFICATION.md), [unsubmitted funding proposal](research/INDEPENDENT_VALIDATION_FUNDING.md).
- [Redistribution review](governance/REDISTRIBUTION_XII.md).

## Experimental extensions

The following guides describe research and design context, not qualified native financial execution, production security or interoperability. Their package-level tests do not establish native integration.

| Area | Research material |
| --- | --- |
| Contracts and finance | [Smart contracts](SMART_CONTRACTS.md), [DeFi](DEFI_DEVELOPMENT.md), [advanced trading](ADVANCED_TRADING_GUIDE.md) |
| Interoperability | [Cross-chain infrastructure](CROSS_CHAIN_INFRASTRUCTURE.md), [router architecture](CLUSTER_ROUTER_ARCHITECTURE.md), [router API](CLUSTER_ROUTER_API.md), [router deployment](CLUSTER_ROUTER_DEPLOYMENT.md) |
| Scaling and privacy | [Layer 2](LAYER2_SOLUTIONS.md), [privacy and ZK](PRIVACY_ZK_LAYER.md) |
| AI and governance | [AI/ML](AI_ML_INTEGRATION.md), [governance and DAO](GOVERNANCE_DAO.md) |
| Historical application interfaces and experiments | [PDF upload](PDF_UPLOAD_GUIDE.md), [document commitment tool notes](DOC_COMMITMENTS.md), [testing](TESTING.md), [performance](PERFORMANCE.md) |

## Earlier reports and guides

These records explain how the project reached its present state. Their original figures and claims remain visible for comparison, but they are not current qualification results. Use the release record for present claims. The [web wallet prototype](../apps/web-wallet/README.md) is a UI experiment and must never receive real private keys.

[Comprehensive overview](COMPREHENSIVE_OVERVIEW.md) · [Project review](PROJECT_REVIEW.md) · [Benchmarking and security](BENCHMARKING_AND_SECURITY.md) · [Comprehensive testing](COMPREHENSIVE_TESTING.md) · [Race review](REVIEW_RACE_FINDINGS.md) · [Operations hardening](OPERATIONS_HARDENING.md)
