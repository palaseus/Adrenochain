# Security reporting

Adrenochain RC II is the experimental development baseline for controlled use. Consult the [current release gates](docs/hardening/release-candidate-ii/README.md) for the qualified scope.

## Reporting status

The authenticated repository API reported GitHub private vulnerability reporting enabled when checked during baseline closeout on 2026-11-28. Owner confirmation of triage assignments and notification monitoring is pending. Security outreach readiness is **PARTIAL**.

Use a public issue for a non-sensitive verification result. For a suspected vulnerability, use **Report a vulnerability** on the repository’s [security advisories page](https://github.com/palaseus/Adrenochain/security/advisories). If you cannot access that action, including during a repository-access interruption, request a private route from a known maintainer through an established contact channel with a minimal message. Do not send exploit details until the route and recipient have been confirmed. Keep proof materials, affected stores, operator identities, transaction keys, configuration secrets and sensitive failure details out of public issues, discussions and pull requests. Use the private report outline below only through the approved route.

## Owner checklist

1. Assign maintainers authorized to receive and triage private reports. Confirm who can access submitted artifacts and which notifications they monitor.
2. Confirm the enabled private reporting route remains under owner control and designate maintainers responsible for monitoring. [GitHub setup documentation](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/configure-vulnerability-reporting/configure-for-a-repository)
3. Verify status with `gh api repos/palaseus/Adrenochain/private-vulnerability-reporting --jq .enabled`. Confirm the Report a vulnerability action is visible to a signed-in non-maintainer. If authorized, validate delivery to the designated maintainers using a benign test report and close it privately.
4. Keep the access list and notification ownership current. Confirm triage coverage before authorizing reviewer invitations. Approve private operator recruitment separately.

## Private report outline

- Summary, suspected impact and affected subsystem
- Exact candidate commit, tree, executable SHA-256, network profile and operating system
- Expected invariant and observed behavior
- Bounded conditions observed on a disposable local setup
- Minimal evidence, relevant exit statuses and fingerprints of supporting artifacts
- Known scope, uncertainty, and any existing mitigations
- Safe reply channel and disclosure coordination preferences

Administrative control is intended for loopback. Keep wallet and peer keys private, and use unique disposable identities for controlled tests. The private operator guide defines the supported topology and gateway restrictions. [Operator guide](docs/hardening/release-candidate-ii/OPERATOR.md)
