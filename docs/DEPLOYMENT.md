# Deployment boundary

Use the [RC II controlled private-network procedure](hardening/release-candidate-ii/OPERATOR.md) and its [release record](hardening/release-candidate-ii/README.md) for the current experimental baseline. Independent hosts and operators require separate owner authorization and a restricted topology. The [multi-host runbook](hardening/MULTI_HOST_RUNBOOK.md) and [release engineering notes](hardening/RELEASE_ENGINEERING.md) supply earlier supporting context.

The prepared example under `deploy/private/` is a controlled local configuration. The root Docker Compose stack and generic deployment scripts are historical or research configurations; do not treat them as supported production or public-network onboarding. Keep privileged controls on loopback and use disposable keys only.

Local process and container qualification does not establish independently administered network operation. Public testnet and production launch remain blocked.
