# Network parameters

Source of these native defaults: `consensus.DefaultConsensusConfig` (`pkg/consensus`) and `chain.DefaultChainConfig` (`pkg/chain`). **Not every key in `pkg/config.DefaultSystemConfig` (`pkg/config/init.go`) is read by the native node.** Non-consensus operational keys (`RPCListenAddr`, `api.*`, `PruningEnabled`, `FinalityDepth`, `CheckpointInterval`, `MaxReorgDepth`, `MiningEnabled`, `ChainID`, `MaxBlockSize` placeholder, DeFi/`defi.*`, monitoring, storage, `GasPriceOracleURL`, etc.) either are non-consensus or are **unused by `cmd/gochain` native execution** and have no effect; `defi.*` in particular is unread/unsupported. `MaxBlockSize` (1 MiB) is `pkg/block.MaxBlockSize`, enforced by `AddBlock`. Only the parameters below plus monetary policy feed `NetworkDigest`; `FinalityDepth`/`CheckpointInterval`/`MaxReorgDepth` are not consensus.

| Name | Default | Consensus effect |
| --- | --- | --- |
| TargetBlockTime | 12s | Retarget expected time |
| DifficultyAdjustmentInterval | 2016 | First retarget at height 2016 |
| MinDifficulty | 1 | Retarget floor |
| MaxDifficulty | 256 | Largest representable exponent. Values above 256 are rejected |
| DifficultyAdjustmentFactor | 2 | Smallest clamp that can change integer D. Factor below 2 is rejected. See `docs/adr/0002-integer-exponent-retarget.md` |
| FinalityDepth | 10 | `IsBlockFinal` only. Not in `NetworkDigest` |
| CheckpointInterval | 262974 | Not automatically enforced. Not in `NetworkDigest` |
| GenesisBlockReward | 5 | Must match the policy allocation when non-zero. It is not the post-genesis subsidy |
| DevNetInitialSubsidy | 1000000 | Post-genesis subsidy of `adrenochain-devnet-monetary-v1`. Not production policy |
| MaxBlockSize | 1048576 | `AddBlock` rejects larger blocks. Source `pkg/block.MaxBlockSize`, not `pkg/config` |
| MaxReorgDepth | 10 | `CleanupMemory` only; `CleanupMemory` is disabled/no-op; not fork choice |

There is no committed network magic or port in the header. CLI `--network` for Native V1 profiles does not by itself select a different monetary policy; `--network native-v2` selects a **separate experimental Native V2 profile** with `nativev2.Policy()`, `nativev2.ProtocolID`, its own `NetworkDigest`, and rejects consensus overrides. Native V1 and Native V2 use separate data directories. The genesis previous hash is `NetworkDigest` (monetary canonical bytes plus target time, interval, min difficulty, max difficulty, and the factor rational). Reusing a data directory from an older rule fails `NewChain` and does not delete the files. A development chain and any future network with different parameters must use separate data directories.

P2P defaults in the same config: listen port -1 (the node flag overrides this), mDNS on, relay off, 50 peers, 30s connection timeout. Authenticated libp2p transport does not validate blocks. `cmd/gochain` still passes received blocks to `Chain.AddBlock`.

The supported node does not construct a Kademlia DHT and does not import `go-libp2p-kad-dht`. Connectivity is explicit peer multiaddrs, plus optional link-local mDNS. `--no-discovery` turns mDNS off. Several peers can be configured. That is an availability assumption on the operator's list, not permissionless discovery, and it is not part of `NetworkDigest`. See `docs/hardening/NETWORK_DISCOVERY.md`.
