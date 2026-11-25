//go:build race

package advanced

// allocationBudget is the per-call ceiling for the allocation benchmark.
// The race detector adds instrumentation, so the one-millisecond product
// budget does not apply to a race-enabled run.
const allocationBudget int64 = 50_000_000
