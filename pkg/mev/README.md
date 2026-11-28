> Release context: this package/application guide does not establish a supported native network capability or production assurance. See the [current release scope](../../docs/hardening/CAPABILITY_MATRIX.md) and [Continuation X](../../docs/hardening/CONTINUATION_X.md). Research features and historical package metrics do not imply validated native financial execution.

# `pkg/mev` — MEV research (NOT a confidentiality or MEV-protection guarantee)

Research types for MEV (Maximal Extractable Value) ordering experiments. **Not native-wired; not production; not a confidentiality mechanism.** `PrivateTx` is a placeholder XOR demo, NOT encryption. See `pkg/mev/mev.go`.

## What it does

MEV extraction (front-running, sandwich attacks, priority gas auctions) harms
users by reordering, inserting, or censoring transactions. This research package
provides ordering **experiments**; it does NOT guarantee privacy, fairness, or
MEV resistance on any native or production chain:

- **Private mempool (name only)**: `PrivateTx` is a placeholder XOR-demo wrapper,
  NOT confidentiality; `PrivateMempool` is not a privacy mechanism.
- **Fair ordering**: research `MEVProtector` (FIFO / FairBatch / CommitReveal);
  no consensus guarantee.
- **Bundle**: research atomic-bundle type; no execution guarantee.

## Components

| Component | Role |
|-----------|------|
| `Transaction` | signed blockchain transaction with hash computation |
| `PrivateTx` | placeholder XOR-demo wrapper; NOT encrypted/confidential; `NewXORDemoPrivateTx` |
| `PrivateMempool` | research pool; NOT a confidentiality mechanism |
| `MEVProtector` | ordering strategy (FIFO, FairBatch, CommitReveal) |
| `Bundle` | atomic transaction bundle (all-or-nothing) |

## Example

```go
// 1. Create a private mempool and MEV protector
mempool := mev.NewPrivateMempool()
protector := mev.NewMEVProtector(mev.StrategyFairBatch, 10)

// 2. Create and submit a transaction (XOR DEMO, not confidential)
tx := mev.NewTransaction(sender, recipient, 1000, 100, 21000, 1, []byte("data"))
pt := mev.NewXORDemoPrivateTx(tx)
mempool.Submit(tx, pt)

// 3. Get transactions in protected order
ordered := mempool.GetOrderedTransactions()
reordered := protector.Order(ordered)

// 4. Create an atomic bundle
bundle := mev.NewBundle([]byte("bundle1"), reordered, 3000)
```

## Research ordering strategies (not a protection guarantee)

| Strategy | Behavior |
|----------|----------|
| FIFO | First-in, first-out. Research claim only; not a guarantee. |
| FairBatch | Transactions batched and shuffled within each batch. Research claim only; not a guarantee. |
| CommitReveal | Ordered by commitment hash. Research claim only; not a guarantee. |

## Standards alignment

| Standard / concept | Detail |
|--------------------|--------|
| MEV protection | Front-running, sandwich attack prevention |
| Private mempool (name only) | NOT confidentiality; placeholder XOR demo |
| Fair ordering (research) | no consensus guarantee |

## Related

- `pkg/xintent` — Cross-chain intents can use research; no guarantee
- `pkg/rwa` — RWA transfers benefit from MEV protection (no guarantee)
