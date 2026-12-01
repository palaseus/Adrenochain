> Offline list-matching research. The checker operates on supplied entries; list coverage, freshness, accuracy and regulatory obligations are not established by a matching result. See the [native capability matrix](../../../docs/hardening/CAPABILITY_MATRIX.md).

# `pkg/compliance/sanctions` — Sanctions Screening

Research into matching supplied names and wallet addresses against categorized lists. No independent regulatory or operational qualification has been completed.

## Supported regimes

| List | Regime |
|------|--------|
| OFAC SDN | US Office of Foreign Assets Control |
| UNSC | UN Security Council Consolidated List |
| EU | EU Consolidated List |
| UK | HM Treasury Consolidated List |
| VARA | UAE Virtual Assets Regulatory Authority |
| MAS | Singapore Monetary Authority |

## Usage

```go
checker := sanctions.NewSanctionsChecker()
_ = checker.LoadList(sanctions.ListOFACSDN, []sanctions.Entry{
    {ID: "12345", List: sanctions.ListOFACSDN, Name: "Blocked Party", WalletAddresses: []string{"0xdeadbeef..."}},
})

matches, _ := checker.ScreenWallet("0xdeadbeef...")
if len(matches) > 0 {
    // flag the fixture for review
}
```

Screening supports:
- Exact wallet address matching
- Exact and substring name matching (including aliases)
- Substring address matching

## Offline data

This package does not fetch sanctions lists automatically. Operators must load
official lists from the relevant authority (OFAC, UN, EU, UK, VARA, MAS) and
call `LoadList`. An operational system would need separately verified source authenticity, refresh rules and review procedures. The package does not establish those obligations.
