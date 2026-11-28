# Security reporting

Adrenochain RC I is an experimental native blockchain for controlled use. Consult the [current release gates](docs/hardening/release-candidate-i/INTEGRATION.md) for the qualified scope.

## Reporting status

GitHub private vulnerability reporting was disabled when checked through the authenticated repository API on 2026-11-28. An approved monitored alternative has yet to be supplied. Security outreach readiness is **PARTIAL**.

Use a public issue for a non-sensitive verification result. For a suspected vulnerability, first request a private reporting route from a known maintainer using a minimal message. Keep proof materials, affected stores, operator identities, transaction keys, configuration secrets and sensitive failure details out of public issues, discussions and pull requests. Use the private report outline below only through the approved route.

## Owner checklist

1. Assign maintainers authorized to receive and triage private reports. Confirm who can access submitted artifacts and which notifications they monitor.
2. Approve GitHub private vulnerability reporting or a monitored alternative under owner control. For GitHub, open repository Settings, select Advanced Security, and enable private vulnerability reporting. [GitHub setup documentation](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/configure-vulnerability-reporting/configure-for-a-repository)
3. Verify status with `gh api repos/palaseus/Adrenochain/private-vulnerability-reporting --jq .enabled`. Confirm the Report a vulnerability action is visible to a signed-in non-maintainer. If authorized, validate delivery to the designated maintainers using a benign test report and close it privately.
4. Publish the verified private route in this file only after the owner approves it and confirms receipt. Keep the access list and notification ownership current.

## Private report outline

- Summary, suspected impact and affected subsystem
- Exact candidate commit, tree, executable SHA-256, network profile and operating system
- Expected invariant and observed behavior
- Bounded conditions observed on a disposable local setup
- Minimal evidence, relevant exit statuses and fingerprints of supporting artifacts
- Known scope, uncertainty, and any existing mitigations
- Safe reply channel and disclosure coordination preferences

Administrative control is intended for loopback. Keep wallet and peer keys private, and use unique disposable identities for controlled tests. The private operator guide defines the supported topology and gateway restrictions. [Operator guide](docs/hardening/release-candidate-i/OPERATOR.md)
