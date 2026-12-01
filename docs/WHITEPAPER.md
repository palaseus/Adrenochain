# Adrenochain: experimental native protocol and validation program

> Historical Native V1 whitepaper draft. The following text describes Continuation X on November 25, 2026; it has not been rewritten as an RC II specification. For Native V2 and the current experimental baseline, start with the [research overview](research/OVERVIEW.md).

Technical whitepaper draft, Continuation X, 2026-11-25. Runtime `0.8.0-dev`, protocol `native-v1`, unreleased. This describes implemented native behavior and its limits. It is not an external audit, claim of novelty, economic-security assurance, or mainnet specification. The [normative protocol rules](protocol/CONSENSUS_RULES.md) and frozen encodings/vectors take precedence over this overview.

## 1. Abstract

Adrenochain is an experimental proof-of-work blockchain with a UTXO financial model, network-bound signatures and cumulative-work canonical history selection. Its release-engineering program emphasizes inspectable rules, independent calculation, reproducible executables, transaction-level experiment evidence and private operator usability. A completed four-hour controlled three-process experiment provides bounded local evidence; independently operated internet deployment and external review remain future qualification requirements.

## 2. Motivation

A repository containing many blockchain research components does not establish a coherent financial protocol. The current program narrows the supported boundary to a native chain that another engineer can reproduce, inspect and challenge. Small explicit rules, full history replay and truthful limitations are more useful at this stage than unsupported performance or compatibility claims.

## 3. Design objectives

Every validator should derive compatible native state from the same valid history. Financial authorization must bind the intended network and transaction fields. A valid heavier branch must be able to replace the incumbent, including recovery of eligible displaced transactions. Operational limits should refuse work without silently inventing consensus rules. Release claims should refer to exact executable/source inputs, not merely a dirty repository's HEAD.

## 4. Native architecture

`cmd/gochain` constructs native consensus, chain, file storage, mempool, miner, libp2p network and native sync/relay. The canonical chain path is the financial authority. Wallet signing is local. Loopback diagnostic/control operations support experiments and operators. Contract, bridge, hybrid/PoS, AI, privacy and L2 packages are separate research; the native startup does not activate them as financial execution engines.

## 5. UTXO financial model

An output is identified by transaction identifier and output index and carries an unsigned integer value and authorization script. A normal transaction consumes existing authorized outputs and creates new ones. Duplicate inputs, unavailable outputs, invalid authorization, excess output value and arithmetic overflow must fail. Coinbase is the special issuance transaction. Development units have no intended financial value; permanent denomination, subsidy schedule and other economic parameters remain unresolved.

## 6. Transaction representation

Version 1 transactions commit their version, ordered inputs/outputs, scripts, sequences, lock-time and declared fee through domain-separated length-prefixed canonical encoding. Transaction identifiers are single SHA-256 digests of that encoding. Admission and canonical validation are distinct: a mempool acceptance can later become invalid when the canonical history changes. Declared fee is checked against input/output-derived fees; it is not permission to create value. The normative serialization and contextual rules are in the authorization/canonical specifications and vectors.

## 7. Network-bound signatures

Sighash version 1 includes a fixed domain, signing mode, NetworkDigest, input index, transaction fields and input/output structure. Authorization uses the supported native key/script format, with strict signature checks on the canonical application path. This binds a signed spend to its intended network and input, reducing replay/field substitution ambiguity. Private keys remain in local wallets; nodes receive signed transaction bodies. These test wallet workflows are not a production custody claim.

## 8. Block representation

Version 1 headers commit predecessor, Merkle root, whole-second timestamp, difficulty exponent, nonce and height under a domain-separated length-prefixed encoding. The block identifier is one SHA-256 of the canonical header, not Bitcoin's header layout or double-SHA-256. Unsupported header/transaction versions fail closed. Genesis commits network configuration through its previous-hash field and is not mined as an ordinary block.

## 9. Merkle commitments

Merkle leaves are recomputed canonical transaction identifiers. Internal nodes use single SHA-256 of ordered pairs; odd levels duplicate the last leaf. Identical adjacent real pairs are rejected under the documented ambiguity rule. Stored transaction hashes do not replace recomputation. The Merkle commitment concerns transaction membership; it does not turn the diagnostic UTXO digest into a consensus state root or validate document-application receipts.

## 10. Proof of work

Difficulty is an integer exponent D in 1…256. The target is `2^(256-D)` and a header hash must be strictly smaller. Expected work is `2^D`; comparison at exact target fails. Arbitrary-precision cumulative work avoids substituting height or a sum of exponents for computational work. Local development mining demonstrates protocol execution, not economically meaningful attack resistance.

## 11. Difficulty adjustment

At eligible heights the parent-to-anchor committed timestamp window supplies elapsed seconds, floored at one second. Expected window time is the number of gaps times the configured target. After clamping the work ratio to the adjustment factor, the new exponent adds `trunc(log2(expected/clampedActual))`, toward zero, within exponent bounds. Default devnet uses 2016-block epochs, a 12-second target and factor 2. The short endurance profile instead uses interval 2, target 10s and factor 4. It must not be represented as default-network performance. Short windows, integer quantization and equal timestamps can produce oscillation and long stalls; no silent redesign is proposed.

## 12. Cumulative-work fork selection

The canonical branch changes only when a valid competing branch has strictly greater cumulative work. Equal work retains the incumbent. Nodes receiving equally valid histories in different orders can therefore temporarily disagree. A strictly heavier continuation resolves the tie if delivered and valid under the same profile. Local confirmation-depth helpers do not freeze fork choice or provide irreversible finality.

## 13. Reorganization semantics

Canonical changes replace committed financial state and reconcile the mempool. Newly confirmed transactions leave the pool; conflicting spends become invalid; eligible displaced non-coinbase transactions can return. Their recovered announcements are relayed to peers. Mining replays ordered candidates in a cloned UTXO state to account correctly for parent/child dependencies and fees. Lifecycle evidence distinguishes acceptance, inclusion, displacement, recovery, reconfirmation and transaction-specific rejection, rather than assuming every accepted transaction settles.

## 14. Monetary accounting

The development policy authorizes genesis allocation 5 and post-genesis subsidy 1,000,000 without halving or ceiling. Those constants are reproducible test policy, not permanent tokenomics. Genesis must pay its allocation exactly; subsequent coinbase payments may not exceed permitted subsidy plus actual fees. Unpaid subsidy is never created and unpaid fees are not recreated. Fees transfer existing value. Full-claim histories satisfy coinbase payments = subsidy issuance + fees and outstanding UTXO value = issuance. Underclaim histories must account for the actual uncreated/burned difference. Canonical input/output and aggregate arithmetic are checked.

## 15. Persistence and recovery

The supported file store retains block records and a canonical tip marker. Startup reconstructs canonical financial state and validates stored history; valid side branches can be indexed without automatically adopting uncommitted data. Incomplete or incompatible stores fail closed rather than becoming empty genesis stores. Tests include process-kill points and restoration scenarios; they do not establish power-loss durability, a full storage-level transactional API or live-backup safety. LevelDB remains operationally unsupported because capacity protections are absent.

## 16. Peer discovery and synchronization

Libp2p identities are generated per node and persist locally. Reviewed configured-peer addresses drive bootstrap and bounded retry; optional mDNS is local discovery. There is no constructed Kademlia DHT in the supported node. Native work synchronization supplies histories that every receiver validates. Peer lists, transport/resource behavior, clock policy and adversarial catch-up remain review surfaces. Three loopback processes or containers are not independent internet operators.

## 17. Transaction propagation

A locally accepted signed transaction is queued for bounded propagation. Acceptance does not wait indefinitely on a paused peer stream. Queue saturation is observable and does not undo local acceptance; guaranteed delivery is not claimed. Recovered eligible transactions can be reannounced after a canonical change. The native lookup searches canonical history and current mempool; it does not misrepresent an absent/displaced transaction as final.

## 18. Operational safeguards

File-store quotas and free-space thresholds are operational refusals, not hidden consensus caps. The resource guard checks relevant filesystems and terminates only its experiment's processes on reserve failure. Administrative/health/metrics/wallet/debug interfaces remain loopback; P2P exposure is explicit operator configuration. Monitoring health indicates local liveness/known integrity, not network-wide synchronization. Restart preserves a node's key; copying that key to another live operator creates a duplicate identity.

## 19. Independent protocol reference

`tools/protocolref/adreno_ref.py` calculates encodings, identifiers, Merkle roots, proof-of-work/work, retargets, network identity and diagnostic digest without importing production Go helpers. Frozen portable vectors anchor expected values. Independent integer history replay reconstructs inputs, outputs and monetary totals. This is implementation independence within the same AI-assisted engineering effort; external authorship/audit independence has not been established.

## 20. Empirical validation

The corrected native inputs passed module verification, build, vet, full repository tests/race, distributed and race-instrumented native process checks, bounded fuzzing, protocol vectors and advisory scans, with retained failure history and exact exits. Clean reconstructed source trees reproduced the qualified executable bytes. These are scoped internal tests, not proof of security.

The consolidated custom-profile experiment measured 14,402 steady seconds across three loopback nodes, partitions, equal-work distinct tips, conflicting authorized spends and two identity-preserving restarts. It accepted 6,001 unique workloads: 5,998 ended canonical (four reconfirmed); three specific spends lost their input parents after a reorganization. No unexplained accepted-transaction absence remains. Independent replay of all three final stores reconciles 539 blocks, 5,999 ordinary canonical transactions including the winning conflict, 538,000,005 outstanding units, 3,275,454 fees and 6,538 UTXOs. Final canonical identifiers/work/state match. Original full live final diagnostics exist only for node0; per-node retrospective reconstruction closes the stored-state comparison without inventing live snapshots.

Combined RSS ranged approximately 92–184 MiB and grew with history/UTXOs. Header intervals had median 11s, mean 26.87s and maximum 722s, with 179 difficulty changes across 269 epochs. These results do not establish leak absence, default-network throughput, long-term liveness or economic security. Detailed artifact identities and caveats appear in [the final experiment report](hardening/FOUR_HOUR_FINAL.md).

## 21. Limitations

Local future-time acceptance uses the machine clock with a 7200-second window; skew can temporarily split acceptance and needs explicit external qualification. Full 24-hour and independent seven-day tests, independent build reproduction, external review and public-service hardening are incomplete. Permanent monetary/economic policy, upgrade activation and launch governance are unresolved. The diagnostic digest is not a header-enforced state root. No mainnet or public testnet is authorized; production readiness is NOT_ESTABLISHED.

## 22. Future research

The immediate path is owner review of the checkpoint/package, an explicitly authorized 24-hour local run, independent builds and a seven-day independently hosted private network, followed by external technical review and remediation. Economic assurance needs observed mining participation, concentration, propagation and reorganization risk under actual operators. Broader cryptographic, contract and modular research can continue separately, with compatibility/evidence requirements before native graduation. No launch date, investment return or asset allocation is implied.
