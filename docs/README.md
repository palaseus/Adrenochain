# Adrenochain documentation

Adrenochain is an experimental native proof-of-work/UTXO blockchain and a research platform. [Release Candidate II](hardening/release-candidate-ii/README.md) is the published experimental baseline for controlled private testing. Use the guide appropriate to your objective; historical records retain their original scope and identity.

## Start here

| Reader | Entry point |
| --- | --- |
| Researcher or prospective collaborator | [Research questions](research/OVERVIEW.md), [reproduction guide](research/ADRENOCHAIN_RESEARCHER_GUIDE.md) |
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
- [Release engineering](hardening/RELEASE_ENGINEERING.md), [extended qualification](hardening/EXTENDED_QUALIFICATION.md).
- [Distribution checklist and artifact inventory](research/DISTRIBUTION_CHECKLIST.md), [recorded distribution checks](research/DISTRIBUTION_REVIEW.md), [notice supplement](governance/THIRD_PARTY_NOTICE_SUPPLEMENT.md), [historical redistribution review](governance/REDISTRIBUTION_XII.md).

## Experimental extensions

Start with the [experimental modules map](research/EXPERIMENTAL_MODULES.md). It connects research questions to implementation files and separates current observations from the earlier feature guides. These components are not qualified native financial execution, production security or interoperability.

## Earlier reports and maintainer notes

These records explain how the project reached its present state. The longer legacy guides are retained at pinned Git revisions; their current paths explain the research scope and link to the relevant source. Historical figures are not current qualification results. Use the release record for present claims. The [web wallet prototype](../apps/web-wallet/README.md) and [JavaScript client](../sdk/javascript/README.md) must never receive real private keys. The [legacy web explorer](../pkg/explorer/web/README.md) is not a qualified public service.

The [unsubmitted funding plan](research/INDEPENDENT_VALIDATION_FUNDING.md) is an internal planning draft, not a research result or a request for funding.

[Comprehensive overview](COMPREHENSIVE_OVERVIEW.md) · [Project review](PROJECT_REVIEW.md) · [Benchmarking and security](BENCHMARKING_AND_SECURITY.md) · [Comprehensive testing](COMPREHENSIVE_TESTING.md) · [Race review](REVIEW_RACE_FINDINGS.md) · [Operations hardening](OPERATIONS_HARDENING.md)
