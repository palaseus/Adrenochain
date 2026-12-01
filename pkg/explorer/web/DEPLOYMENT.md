# Explorer deployment

The web explorer in this directory is an experimental application. Public deployment is not qualified. The earlier production instructions referred to an executable and a deployment topology that are not the supported RC II onboarding path.

Use the [native interface guide](../../../docs/API.md) for local read-only inspection. Keep the native control listener on loopback; it also exposes privileged operations and has no application-level authentication. Do not publish that listener or the legacy explorer as a public service.

The [original deployment guide](https://github.com/palaseus/Adrenochain/blob/cbfbbcd76973876a9cf242c3828ece75f70c11d8/pkg/explorer/web/DEPLOYMENT.md) is retained in Git history for research context, not as a current runbook.

[RC II operator procedure](../../../docs/hardening/release-candidate-ii/OPERATOR.md)
