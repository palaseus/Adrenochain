# Native chain specification

Status: implemented behavior of the native node, plus the retarget and fork-choice corrections recorded in `docs/protocol/CONSENSUS_RULES.md`. This is not a claim that the chain is production-ready.

An independent validator has to implement the byte layouts below. Package paths are the reference implementation, not a substitute for the layouts.

## Scope

Authoritative for consensus:

- `pkg/block` header and transaction hashing
- `pkg/consensus.Consensus` proof of work, retarget, and block checks used by the chain
- `pkg/chain` block tree, fork choice, reorganization, and commit order
- `pkg/utxo` when a block is applied by `Chain`

Not authoritative:

- `pkg/consensus.HybridConsensus` and `hybrid_consensus_optimized.go`
- `pkg/contracts/evm`, WASM, DeFi, bridges, governance, PDF attestation, ZK, and post-quantum packages

The node entry point is `cmd/gochain`. `main` in that file builds storage, `chain.NewChain`, a mempool, a miner, and the libp2p network. It does not construct `HybridConsensus`. It does not construct a Kademlia DHT. Peer connectivity is explicit multiaddrs and optional link-local mDNS. `--no-discovery` disables mDNS. That choice is not a consensus rule and is not part of `NetworkDigest`.

## Compatibility

Header version 1, sighash version 1, canonical transaction identifiers, and the current `NetworkDigest` inputs are the supported native protocol. Earlier research histories that hashed without length prefixes, signed without the network digest, or stored a genesis previous hash other than the current digest do not validate. A data directory from one of those histories is refused at startup and is not deleted. Devnet and a custom retarget profile are different networks even when they share the devnet monetary policy. `mainnet` and `testnet` are not configured. There is no migration that rewrites an old store into the current rules.

## Genesis

`Chain.createGenesisBlock`:

| Field | Value |
| --- | --- |
| Version | 1 |
| PrevBlockHash | `consensus.NetworkDigest` of the monetary policy and the retarget parameters. Not 32 zero bytes |
| Timestamp | Unix `1231006505` (`time.Unix(1231006505, 0)`) |
| Difficulty | 1 |
| Nonce | 0 |
| Height | 0 |
| Transactions | one coinbase |

The coinbase has version 1, no inputs, fee 0, lock time 0 (the genesis height), and one output. The output value is the policy genesis allocation (devnet 5). The script is the ASCII bytes of `COINBASE_0`. The transaction hash is `CalculateHash()` and the Merkle root is computed after that assignment. Genesis is stored as-is. It is not mined, so nonce 0 is not proof of work.

The same policy and the same retarget parameters produce the same genesis hash. A different subsidy or a different target block time does not. `TestNetworkIdentityFollowsMonetaryPolicy` checks the digest. `TestIndependentNodesConvergeOnHeavierChain` checks that two fresh chains with the same config share a genesis hash. A stored chain whose genesis previous hash differs fails startup and is not deleted.

## Header hash preimage

`Block.CalculateHash` is one SHA-256 of `Header.CanonicalBytes`. Domain `ADRENOCHAIN_BLOCK_V1`. The layout, including length prefixes and the zero-time rule, is in `docs/hardening/CANONICAL_SERIALIZATION.md`. The historical concatenation without lengths is not accepted as an identifier.

## Transaction hash preimage

`Transaction.CalculateHash` is one SHA-256 of `Transaction.CanonicalBytes`. Domain `ADRENOCHAIN_TX_V1`. Counts, presence bytes, and length prefixes are required. The frozen vector is `ffe4370463deb3e74311331cb618727332f9822757bb2abf0c7f2d2dd14dd072`. Details and the legacy collision fixtures are in `docs/hardening/CANONICAL_SERIALIZATION.md`.

The wire encoding used for size checks is separate and length-prefixed. `Chain.GetBlockSize` is tested against `Serialize` in `TestBlockSizeMatchesWireEncoding`. Hashing does not use that encoding.

## Merkle root

`Block.CalculateMerkleRoot` and `Consensus.validateMerkleRoot` both call `MerkleRoot`, which hashes each transaction with `Transaction.CalculateHash`. A stored `Transaction.Hash` is not a Merkle leaf. A single transaction's Merkle root is that hash. An odd level duplicates the last hash only after the adjacent pair is checked. An identical adjacent pair is rejected. Pair hashes are a single SHA-256 of the two 32-byte digests concatenated. The known pair of 32 `0x11` bytes and 32 `0x22` bytes is `5189c77d29fe5d546a045ec46986852785fea5c13ac7da9c115ff5fb6edf817c`. Empty transaction lists fail validation. The empty-tree hash is not a valid block root.

## Monetary unit

Amounts are `uint64` base units. There is no decimal type on the consensus path and no named display unit. The devnet genesis output is 5. The devnet post-genesis subsidy is 1000000, constant, with no ceiling. Those numbers are development-network parameters, not production policy. The rule is `coinbase outputs <= authorized subsidy + actual fees`. See `docs/hardening/MONETARY_POLICY.md`.

Ordinary transactions, when checked by `UTXOSet.ValidateTransaction`, require `sum(outputs) <= sum(inputs)`. The difference is the fee. The signed fee field must be less than or equal to that difference. A fee above half the input value is rejected. Outputs below 546 base units are rejected as dust. These checks are not applied to the coinbase. The coinbase cap uses `CalculateFee`, not the declared field.

UTXO identity is `hex(txHash) + ":" + index`. A transaction whose hash collides with an unspent output is rejected by `ValidateBlockTransactions`. Coinbase uniqueness across heights comes from `LockTime == height` inside `CalculateHash`, not from distinct scripts.

The signature preimage is sighash version 1, domain `ADRENOCHAIN_SIGHASH_V1`. It commits the 32-byte `NetworkDigest`, the input index, and length-prefixed fields. Signatures and the transaction identifier are excluded. The frozen digest is `b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a`. An empty network id is not a default. See `docs/hardening/TRANSACTION_AUTHORIZATION.md`.

## Addresses

`UTXOSet.extractAddress` is the hex encoding of `ScriptPubKey`. Signature checks hash the 65-byte public key with SHA-256 and compare the last 20 bytes, hex-encoded, to that script. This is the native address form. It is not an Ethereum address and not a Base58Check address, even where other packages use Base58.

## State

On startup, `NewChain` walks from the stored tip back to genesis, checks each stored hash and height, recomputes each Merkle root, and replays every canonical block through `applyBlock`. From height 1 upward it also runs `Consensus.ValidateBlock` (proof of work, difficulty, and transaction structure). Genesis is not a mined proof of work. Its network binding is `PrevBlockHash == NetworkDigest`. A missing, mismatched, or tampered block aborts startup and is not deleted.

After that replay, `indexSideBranches` loads other stored blocks. A record is indexed only when its parent is already indexed and both the stateless checks and `applyBlock` succeed. Indexed side branches are candidates. Startup does not adopt one merely because its work is greater. Disk presence is not validity and is not canonicality.

The diagnostic state digest is `docs/hardening/STATE_DIGEST.md`. It is not a header field.

The commit marker for a new tip is `Storage.StoreChainState`. Block bodies are written before that marker. The in-memory UTXO set and canonical indexes are updated only after the marker write returns. The canonical observer, including mempool reconciliation, runs after the chain mutation lock is released and only for a commit that published. See `docs/hardening/CRASH_CONSISTENCY.md`.

## Network parameters

Defaults from `config.DefaultSystemConfig`:

| Parameter | Value |
| --- | --- |
| Target block time | 12s |
| Retarget interval | 2016 blocks |
| Min difficulty | 1 |
| Configured max difficulty | 256 |
| Effective max difficulty | 256 |
| Adjustment factor | 2 |
| Finality depth | 10 local confirmations |
| Checkpoint interval | 262974 (unused unless checkpoints are inserted) |
| Genesis allocation | 5, devnet policy `adrenochain-devnet-monetary-v1` |
| Post-genesis subsidy | 1000000, constant, development network only |
| Max block size | 1048576 bytes |
| Max reorg depth | 10, memory pruning only |

`Config.ChainID` is 1 and is not a separate field in the header or the signature. The genesis previous hash is `NetworkDigest`, so a different monetary policy or a different retarget parameter is a different chain. The CLI `network` flag (`mainnet`, `testnet`, `devnet`) still does not select that digest by itself. Two processes that share the devnet policy and the default retarget parameters are on the same development network whatever the flag says. The sighash is version 1 and includes the 32-byte `NetworkDigest`. See `docs/hardening/TRANSACTION_AUTHORIZATION.md`.
