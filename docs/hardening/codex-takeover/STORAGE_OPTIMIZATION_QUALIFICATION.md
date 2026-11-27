# Storage-accounting stage

The existing cached-accounting prototype was already wired into Grok's dirty candidate. Review found that exclusive Open did not serialize the admission check with the rename and cache update, and generic Write, Delete and RemoveBlockFile could bypass accounting. The stage serializes quota check, mutation, replacement accounting and Close, accounts generic writes and removals, checks quota without signed addition overflow, and invalidates the cache when directory sync leaves durability uncertain. Startup reconstructs from directory entries and charges crash leftovers. The file and directory sync barriers remain. Independent enumeration in the focused test matched the cached total after overwrite, rejected admission and deletion. A second cooperative opener is rejected. The lock is advisory and arbitrary external file mutation behind an open store is outside this guarantee. Broader external mutation detection and actual crash/power-loss evidence remain open.

| Local test sample | 32 cached durable writes | 32 forced-rescan durable writes | Directory scans |
| --- | ---: | ---: | --- |
| Project filesystem | 2613.80 ms | 2620.99 ms | 1 at open versus 33 cumulative |
| /tmp | 596.41 ms | 627.17 ms | 1 versus 33 cumulative |

This small sequential sample demonstrates eliminated scans. It does not establish native block-admission throughput or a meaningful project-filesystem speedup. The forced-rescan pass ran second against a larger directory. Prior /dev/shm component figures remain historical. Separate staged native measurements, variance, and a comparison at larger populations are outstanding.

Chain code also avoids a full state copy when a block has no paid transactions and removes a duplicated validation call from applyBlock. ProcessBlock still performs contextual authorization and checked mutation. Other whole-state copies and full reconstruction remain. The long-history startup probe used the old executable and does not measure the revised source.

Evidence: [project filesystem](evidence/storage-project-fs.log), [/tmp and accounting tests](evidence/storage-ssd.log), [focused unit tests](evidence/final-tests.log).
