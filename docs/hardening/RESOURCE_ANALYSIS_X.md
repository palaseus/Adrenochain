# Four-hour resource and retarget analysis

Inputs: all **1,440** CSV samples across 14,400 sampled seconds, final persisted canonical records, and independent Python replay. The steady harness window was 14,402 seconds. Summary calculations and all epochs are retained in `ix-14400/resources.json` and `retarget-analysis.json`.

## Resident memory

| Node | Minimum MiB | Median MiB | p95 MiB | Maximum MiB |
| --- | ---: | ---: | ---: | ---: |
| node0 | 32.46 | 45.18 | 54.66 | 66.34 |
| node1 | 28.32 | 46.19 | 58.51 | 65.95 |
| node2 | 28.39 | 47.01 | 59.12 | 63.84 |
| Combined | 92.46 | 138.85 | 172.56 | 184.39 |

Node0 quarter medians rise 38.45 → 43.23 → 47.69 → 51.66 MiB; node1 38.01 → 43.23 → 49.16 → 55.08; node2 38.99 → 44.56 → 50.01 → 55.79. First/last RSS rises about 26–31 MiB per node. This is significant increasing retained state, not evidence of a flat memory bound. UTXO/history indexes also grow, so a leak cannot be diagnosed or excluded from this correlation alone. A longer run needs heap snapshots at comparable workload phases and retained-object/UTXO attribution. No production scalability or leak-free claim is made. VSZ is address-space reservation, not resident memory.

## Other resources

Node0 goroutines min/median/p95/max: **74 / 81 / 81 / 97**. File descriptors: node0 **16–24**, node1 **12–20**, node2 **11–20**; medians 17/12/12. Node0 mempool min/median/p95/max: **0 / 28 / 202 / 387**. Its sampled UTXOs grow from 5 to 6,529; the final post-drain value is 6,538. Node directories grow from 108 KiB to 24,636 KiB combined. These directory samples exclude much of the separately stored executable/evidence data and are not total filesystem usage.

Observed positive CPU-counter deltas: node0 **21,872.02 CPU seconds**, node1 **261.04**, node2 **365.64**. At host `CLK_TCK=100`, these correspond to lower-bound whole-window averages of **151.89%**, **1.81%**, **2.54%** of one logical CPU. They are cumulative user+system process time, not instantaneous utilization. Multiple threads can exceed 100%; sampled resets omit restart gaps. CPU totals cannot be interpreted as elapsed wall time.

Minimum available reserve: tmp **54,631,424,000 bytes**, workspace **93,164,208,128 bytes**; minimum free inodes 7,360,087 / 91,415,985. No reserve breach is shown. Other host users can affect free-space measurements. No unrelated data or Docker resources were pruned.

Longest sampled interval without node0 canonical advancement: **723 seconds** (sampling-based upper interval). Maximum actual non-genesis header gap: **722 seconds**. Sampled tip disagreement: 10–40s, 550–570s and 13753–13763s. Only node0 digest, nodes0/1 work, and node0 mempool are in the historical CSV; do not infer per-node resource/state fields that were not sampled. Final equality is independently reconstructed from each store.

## Retarget behavior

Independent verification: **269 epochs**, **179 changes** = 95 upward + 84 downward; **90 unchanged**. Every required canonical difficulty equals the independently calculated value. Maximum difficulty **28**, longest consecutive upward epoch run **11**. Custom profile interval 2, factor 4, target 10s; default devnet is interval 2016, factor 2, target 12s.

Non-genesis-to-non-genesis intervals: min **0s**, median **11s**, p95 **98s**, maximum **722s**, arithmetic mean **26.87s**; **30** same-second gaps. The historical genesis-to-first-live-block gap (564,628,825s) is excluded from interval summaries and included where the protocol actually uses it at the first retarget. All timestamps are committed whole Unix seconds.

| Difficulty | Canonical blocks | Header-gap seconds labeled by current block (not solve time) |
| --- | ---: | ---: |
| 1 | 4 | 1 |
| 3 | 2 | 0 |
| 5 | 2 | 0 |
| 7 | 2 | 1 |
| 9 | 2 | 0 |
| 11 | 2 | 1 |
| 13 | 2 | 0 |
| 15 | 2 | 0 |
| 17 | 2 | 1 |
| 19 | 2 | 0 |
| 21 | 2 | 3 |
| 22 | 32 | 165 |
| 23 | 109 | 1170 |
| 24 | 176 | 3850 |
| 25 | 140 | 5302 |
| 26 | 44 | 2192 |
| 27 | 12 | 1661 |
| 28 | 2 | 83 |

Time attribution uses each nongensis mined block’s preceding header interval, excludes genesis→first-live-block, and is descriptive; it does not estimate hashrate. The initial same-second burst quickly raises difficulty; two-block windows sample one prior gap and quantize complete doublings. Later blocks oscillate mostly around exponents 23–26, with excursions to 28. Partitions can add competing miners and history changes; the initial partition overlaps the fast startup climb. Node1/2 restarts do not stop the primary miner. The final quiet period deliberately interrupts node0 mining and precedes a separate drain; intervals can therefore include operator-designed pauses. Observations do not isolate those effects causally.

The long tail and mean far above the 10s nominal target are material operational/economic limitations of this custom profile and host workload. Downward retargets resume as eligible blocks arrive, but a wall-clock delay alone does not change difficulty. Sustained hashrate loss may stall production until another valid block. The longest gap/epoch records are retained for scrutiny. No retarget rule or consensus parameter was changed. Any redesign requires explicit compatibility analysis, a new compatible network identity strategy and owner approval.

## Timestamp attribution and observed recovery detail

Source inspection adds an important timing boundary: `Miner.createNewBlock` fixes the whole-second timestamp at candidate creation; `Consensus.MineBlock` varies the nonce without refreshing that timestamp. Consequently header gaps are candidate-creation gaps and can lag a predecessor’s solve, rather than measuring the currently labeled block’s solve time. The per-difficulty header-gap table above is therefore an encoding-based description, not actual time mining that same exponent. `x/difficulty-time-observation.json` separately allocates the 14,400 sampled seconds to node0’s observed tip difficulty and independently calculated chain-required next difficulty. Actual active stale-candidate work/intentional pauses cannot be fully reconstructed from the historical sampler.

The largest header gap is height 454 at difficulty 25, after height 453 difficulty 27: 23:01:43Z → 23:13:45Z (722s); following difficulties are 25, 24, 24, 25. Another 634s gap reaches height 204 (difficulty 27 after 28), followed by 27, 25, 25, 23. With creation-time timestamps, the high predecessor exponent and delayed feedback are relevant explanations to investigate; they are not proof of a particular hashrate cause. The sampled canonical stall independently confirms the operational delay. Two-block one-gap adjustment, delayed timestamp feedback, PoW variance and host contention can all matter; the record cannot isolate them experimentally. This strengthens the need for liveness/economic review without changing the frozen consensus.
