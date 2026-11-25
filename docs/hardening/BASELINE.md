# Baseline

## Repository

| Item | Value |
| --- | --- |
| Remote | https://github.com/palaseus/Adrenochain |
| Branch | `main`, tracking `origin/main` |
| HEAD at start | `e21d8b8716d5f3cd25a3be5569d96affd87ff2bd` |
| Subject | Fix core chain, wallet, mining, and storage correctness |
| Working tree at start | clean (`git status --short` empty) |
| Date | 2026-11-24 |
| OS | Linux, from `uname` collected with the verification run |
| Go | `go1.23.12 linux/amd64`. `go.mod` says `go 1.23.8` and `toolchain go1.23.12` |

No push, reset, or history rewrite was performed.

## Commands

Pre-change, started before the patch was written:

```text
go test ./pkg/chain/ ./pkg/consensus/ ./pkg/utxo/ -count=1 -timeout 8m
```

Exit 0. Package times reported by that process: chain 20.036s, consensus 0.271s, utxo 0.088s. This was not a full `go test ./...`.

Post-change, observed in this session:

```text
go test ./pkg/chain/ ./pkg/consensus/ ./pkg/contracts/evm/ -count=1 -timeout 10m
```

Exit 0. chain 21.325s, consensus 0.335s, evm 0.071s.

```text
go test ./pkg/chain/ ./pkg/consensus/ -race -count=1
go vet ./pkg/chain/ ./pkg/consensus/ ./pkg/utxo/ ./pkg/contracts/evm/
go build -o /tmp/adrenochain-node ./cmd/gochain/
```

Exit 0. Race times: chain 22.875s, consensus 1.299s. Vet produced no output. The build printed `BUILD_OK`. The binary was deleted. `go test ./pkg/pdf/ -count=1 -timeout 3m` later exited 0 in 15.099s.

Full-module `go test ./...`, race of `./...`, fuzz, `govulncheck`, coverage, and `go mod verify` were not run. Remote GitHub Actions was not re-executed.

`go.mod` contains `replace github.com/klauspost/compress => github.com/klauspost/compress v1.15.15` while the require graph lists v1.18.0. The replace was not changed. `go mod verify` was not run.

The CI workflow (`.github/workflows/ci.yaml`) builds, vets, tests, and race-tests `./...`, then uploads `coverage.out` and `coverage.html`. The test step does not write those files. The upload step now sets `if-no-files-found: ignore` so a missing coverage file is not reported as a failed artifact. That change is local. Remote CI success is not claimed.

## Confirmed before the patch

Confirmed by reading the source at `e21d8b8`:

- `Chain.AddBlock` returned `block does not extend the canonical tip; fork reorganization is unsupported`.
- `calculateExpectedDifficulty` and `adjustDifficulty` set `new = old * actual / expected`. Larger difficulty is a smaller target (`2^(256-D)`), so that product made fast blocks easier.
- `StoreBlock` and `StoreChainState` ran before `UTXOSet.ProcessBlock`. A failure in `ProcessBlock` left the new tip on disk. The existing regression test only covered a failed `StoreChainState`.
- `HybridConsensus.validateValidatorSignature` accepted a non-zero nonce. `validateStakeRequirements` used the first 8 bytes of the block hash as a validator id. `cmd/gochain` does not construct this type.
- `EVMEngine.executeInstruction` defaulted to consuming gas and returning success for opcodes that were in the instruction table but absent from the switch.
- README and `docs/COMPREHENSIVE_TESTING.md` state 84.3% coverage, 2140+ tests, 1000+ TPS, and a 9.5/10 security score. No artifact in this session reproduces those numbers. They are historical claims, not current evidence.

## Not established

- Whether current GitHub Actions on `e21d8b8` is red or green. The mandate's November 2026 CI note was not re-checked against GitHub.
- Module checksum status (`go mod verify`).
- Full-module `go test ./...` and `govulncheck`.
