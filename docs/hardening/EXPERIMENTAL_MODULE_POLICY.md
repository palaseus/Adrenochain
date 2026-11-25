# Experimental module policy

A package is experimental until it is listed as validated core in `CAPABILITY_MATRIX.md`.

Rules:

- Experimental code stays in the tree. It is not deleted as part of this policy.
- It must not be constructed by `cmd/gochain` `runNode`.
- If a type has a `ValidateBlock` method and its rules are not the native proof-of-work rules, non-native modes fail closed. `HybridConsensus` does this for proof-of-stake and hybrid mode.
- Config flags, RPC methods, and protocol negotiation must not switch the node onto an experimental consensus engine. There is no such switch in `runNode` today. Do not add one that defaults on.
- Documentation may describe the package as research. It must not call the package production-ready, Ethereum-complete, or a security boundary for the native asset.

`CALLCODE`, `DELEGATECALL`, and `CREATE2` in the EVM engine are still implemented as other opcodes. That is experimental behavior and must not be described as EVM compatibility.
