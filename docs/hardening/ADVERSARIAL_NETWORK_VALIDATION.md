# Adversarial network validation

`TestAdversarialWorkSync` in `tests/dist/adversary_test.go` opens a local libp2p host and answers the node's existing pull on `/adrenochain/work/1.0.0`. Diagnostic HTTP is read-only observation. `POST /v1/block` is not this test.

The node working directory is its data directory, so `./config/config.yaml` is not loaded. That file now binds API, metrics, and health on `127.0.0.1`. The harness still must not inherit the repository config.

Non-race run: `/tmp/adreno-dist.test` exit 0, `TestAdversarialWorkSync` 21.51s, inside `/tmp/adreno-iv/dist-iv.log`. A race-instrumented rerun also passed this test (26.66s in `/tmp/adreno-iv/dist-race.log`, child binaries built with `-race`).

After Kademlia removal, the whole `tests/dist` package exited 0 in 52.317s (`artifacts/hardening/verification/dist-vi.txt`) and exited 0 in 81.388s with `-race` (`dist-race-vi.txt`). Those logs are the current distributed result. The per-case table below is from the earlier IV log. The VI package run did not reprint each rejection line.

Each rejected object was valid in the other header fields that the intended rule does not cover. After every rejection the tip, height, cumulative work, state digest, outstanding value, and UTXO count matched the pre-attack diagnostic. The node stayed up. A later pull delivered a missing parent and then its child, and the tip advanced to that child. A second pull of the same blocks left the tip and digest unchanged.

## Rejection lines

The log line is `work sync from <peer>: ...`. Observed text:

| Case | Logged reason |
| --- | --- |
| Invalid proof of work, with advertised work `999999999999` | `consensus validation failed: invalid proof of work` |
| Claimed difficulty 2, expected 1, proof of work valid for difficulty 2 | `block difficulty 2 does not match expected 1` |
| Header version 2, re-mined | `unsupported header version: 2` |
| Coinbase value subsidy+1 | `coinbase outputs 1000001 exceed authorized subsidy 1000000` |
| Flipped signature byte | `invalid signature for UTXO` |
| Signature under network id `0x5A` repeated | `invalid signature for UTXO` |
| Recipient changed after signing | `invalid signature for UTXO` |
| Value changed after signing | `invalid signature for UTXO` |
| Merkle root replaced, then mined | `merkle root mismatch` |
| Stored transaction hash flipped | `transaction hash is not canonical` |
| Two identical transactions | `ambiguous merkle pair at position 0` |
| Unknown previous hash | `parent block unknown` |
| Child sent before its parent | `parent block unknown` |
| Frame kind `future-protocol` | `unknown work sync frame "future-protocol"` |
| Block JSON `1` | `decode synced block: json: cannot unmarshal number into Go value of type block.Block` |

Signature failures share one error string. The cases differ by which field was changed. The node does not report a separate reason for a wrong network, a new recipient, or a new value.

Advertised cumulative work is not accepted as proof. The invalid-proof-of-work case advertised a huge work value and the tip did not move.

Direct `AddBlock`, startup replay, and side-branch validation of header version 2 are covered by `TestUnsupportedHeaderVersionFailsClosed`. The stored file is kept.

## Recovered transactions

Policy, implemented in `relayPool.CanonicalCommitted` and `pkg/sync/txrelay.go`:

After a canonical commit, the mempool drops confirmed and conflicting transactions and admits a disconnected transaction only when it validates against the new UTXO set. Coinbases are not admitted. The relay publishes only hashes that were absent before reconciliation. The receiver admits the transaction on `/adrenochain/tx/1.0.0` and does not announce it again. Gossip publication is additional and is not required for this path.

Experiment E in the non-race dist run (3.02s) and the race dist run (5.36s): a spend confirmed only on the losing branch returned to the reorganized node's mempool, the peer's mempool then contained the same hash, and a later block on the peer confirmed it on both nodes. Experiment D kept the conflicting spend out of both mempools.

## Shorter heavier history

Experiment I uses `--network custom --difficulty-factor 4 --retarget-interval 2 --target-block-time 10s` on both nodes. The default devnet interval 2016 is unchanged. One node accepted four difficulty-1 blocks (work `10`, height 4). The other accepted a difficulty-1 block and a difficulty-3 block (work `12`, height 2). After the work-sync connection, both reported height 2, work `12`, and the same state digest. Non-race 0.76s. Race-instrumented 2.90s.

Experiment J posts two height-1 difficulty-1 blocks with different coinbase scripts onto two devnet nodes. Each tip has work `4`. The work-sync server sends blocks only when its work is strictly greater, so connecting the nodes does not move either tip. A scripted peer then pushes the other block on the pull the client already applies. The first tip stays, and the state digest stays. A difficulty-1 child of that sibling has work `6`. The first node adopts it, and the second node follows over the real work-sync server. Race-instrumented children: `/tmp/adreno-iv/dist-race3-j.log`, `J-equal-work` 8.89s, exit 0, `child race instrumentation=true`. No `DATA RACE` line was recorded.

Two earlier race attempts failed in the harness. `/tmp/adreno-iv/dist-race.log` mined the same block on both nodes in one Unix second (`5e0148a5…`). `/tmp/adreno-iv/dist-race2.log` then mined work `6` on one node and work `4` on the other because `mineUntil` can append a block after the height check and before mining is disabled. Those runs are not consensus failures. A–I, `TestAdversarialWorkSync`, and `TestNetworkProfile` passed in `dist-race2.log` (adversary 24.57s, I 2.91s, profile 2.91s).

## Not shown

A signed gossip protobuf carrying a bad block was not sent as a separate case. That path calls `acceptNetworkBlock`, which experiment G also calls over loopback. Power-loss durability was not tested. A public listener was not used.
