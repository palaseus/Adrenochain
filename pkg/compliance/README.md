> This package combines experimental transfer validation and list screening. Its decisions refer to the checks implemented in the package, not a legal determination or authorization to move funds. See the [native capability matrix](../../docs/hardening/CAPABILITY_MATRIX.md).

# `pkg/compliance` — Unified Compliance Engine

Combines FATF Travel Rule validation (`travelrule`) with sanctions screening
(`sanctions`) into a single decision engine for cross-border and
multi-jurisdiction operation.

## Decision model

| Decision | Meaning |
|----------|---------|
| ALLOW | Transfer passes the checks implemented in this model |
| BLOCK | Transfer must be blocked (sanctions match, invalid Travel Rule data) |
| REVIEW | Transfer requires manual review (unhosted wallet, threshold proximity) |

## Usage

```go
checker := sanctions.NewSanctionsChecker()
_ = checker.LoadList(sanctions.ListOFACSDN, sanctionedEntries)

engine := compliance.NewEngine(checker)
result, err := engine.Evaluate(travelrule.EU, travelrule.US, tx)

switch result.Decision {
case compliance.DecisionAllow:
    // proceed
case compliance.DecisionBlock:
    // halt transfer
case compliance.DecisionReview:
    // escalate to compliance officer
}
```

## Jurisdiction coverage

The model includes jurisdiction-specific settings. Their legal accuracy, applicability and currency have not been verified. A package result cannot establish compliance with a jurisdiction's laws.

## Related

- `pkg/compliance/travelrule` — FATF Rec 16 / IVMS 101 / EU TFR
- `pkg/compliance/sanctions` — OFAC, UN, EU, UK, VARA, MAS screening
