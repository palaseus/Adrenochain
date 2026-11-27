# Storage findings for synchronization

No pruning change was made. Disk history is still required for independent reconstruction from genesis.

Canonical blocks and accepted side blocks are stored as files. Restart walks the canonical parent links, rebuilds the height map, replays every canonical block into the UTXO set, and then indexes side branches. That restart cost grows with canonical height. It is linear in the current code, and it is repeated in full because there is no verified snapshot or undo record.

`blockByHeight` is a derived memory index. Extension and reorganization already replace the affected heights. A miss used to walk from the tip without remembering the intermediate blocks, so a cold scan of the whole chain was quadratic. A miss now stores the walked range, and a broken link rebuilds the map from the tip once. The map is not a second source of consensus. `RepairCanonicalIndex` only rebuilds it.

`GetBlockByHeight` still takes the exclusive chain lock because a miss writes the index. A warm hit is one map lookup. Synchronization status uses `SyncView`, which copies the network, tip, height, and locally stored work. It does not call `DiagnosticView`. The diagnostic path still walks every canonical coinbase and copies every UTXO. Leave that off the exchange path.

Memory keeps at most 128 non-canonical blocks and 64 orphans. Eviction does not delete their files. An attacker who can produce valid proof-of-work can still grow side-history bytes on disk. The sync page limits slow how fast one peer can deliver that history. They do not delete ancestors a heavier branch may need. A disk budget already exists for the file store and does not cover a LevelDB path.

Not implemented, because each one is larger than the sync fix: a durable canonical-hash index checked against the tip on open, undo records for rollback, a verified UTXO snapshot that removes the full replay, and an archival prune that still proves retained headers. Those remain separate designs.
