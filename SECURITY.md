# Security reporting

Adrenochain is experimental and unreleased. The proposed `0.8.0-experimental-rc.1` package is a review candidate; runtime software still identifies as `0.8.0-dev`, `native-v1`, `unreleased`. No production version is supported or recommended. Older development snapshots have no promised security maintenance.

## Reporting

**A private reporting channel has not yet been approved by the owner.** Before inviting public security reports, the owner must configure GitHub private vulnerability reporting for this repository or provide an approved monitored security address. Do not send sensitive details to an invented address. For a sensitive finding, first request a private channel from the repository maintainer without disclosing exploitation details in a public issue. Non-sensitive defects can use repository issues.

Include the source/content fingerprint and binary hash, platform/toolchain, affected profile, minimal reproduction, expected and actual result, impact, and sanitized logs. Do not send private peer keys, wallet files, administrative credentials, personal data, or funds. Avoid testing against infrastructure without its operator's permission.

Maintainers should acknowledge reports when available, reproduce them in isolation, preserve evidence, assess financial/consensus impact, agree a disclosure plan with the reporter, and publish a fix and affected-version statement when appropriate. There is no guaranteed response deadline, paid bounty, or financial reward. Coordinated disclosure should allow investigation without suppressing legitimate security discussion indefinitely.

## Boundaries

Administrative control has no authentication beyond local access. Bind it and monitoring to loopback and use an operator-managed secure tunnel when necessary. Keep each peer/wallet key private and unique. Development test assets have no intended financial value; these wallets are not production custody. Do not run legacy production configs or broad port-publishing Compose examples as supported deployments.

No external security audit has been completed. Advisory scans and AI-assisted internal review are limited evidence. The current limitations and unresolved clock/economic policy are in [remaining risks](docs/hardening/REMAINING_RISKS.md). Public exposure, launch, upgrades, and permanent monetary policy require separate review and authorization.
