# Independent reviewer start here

No external review has occurred. Implementation, reference code, tests and documentation were substantially AI-assisted in one engineering program. Treat every classification as a claim to challenge against source and actual artifacts.

1. Read [the whitepaper](../WHITEPAPER.md), [normative rules](../protocol/CONSENSUS_RULES.md), [canonical encoding](CANONICAL_SERIALIZATION.md), [authorization](TRANSACTION_AUTHORIZATION.md) and [monetary invariants](MONETARY_INVARIANTS.md).
2. Inspect [the capability freeze](CAPABILITY_MATRIX.md), [current defects](DEFECT_REGISTER.md), [threat model](THREAT_MODEL.md), [limitations](REMAINING_RISKS.md) and [four-hour report](FOUR_HOUR_FINAL.md).
3. Use [the developer source map](../DEVELOPER_GUIDE.md), [reference/vectors](PROTOCOL_REFERENCE.md), [release reproduction](RELEASE_ENGINEERING.md) and [operator runbook](MULTI_HOST_RUNBOOK.md).
4. Obtain the exact source archive/package and SHA-256 from the owner. Confirm native/workload input fingerprints rather than relying on HEAD. Reproduce the binaries and preserve your own commands/exits/environment.

## Consensus checklist

Inspect `pkg/consensus/{consensus,difficulty}.go`, `pkg/chain/{chain,forkchoice,recovery}.go`, block serialization and future-time tests. Is the exclusive PoW target intended? Does every branch validate difficulty on its own ancestry? Does first-seen equal work converge only after greater work, as specified? Can local future-window disagreement become persistent? Can timestamp/difficulty behavior induce unacceptable stalls? Are operational quotas kept out of hidden consensus? Can a heavier valid history survive/recover all persistence boundaries?

## Monetary checklist

Inspect `pkg/consensus/monetary.go`, `pkg/chain/economy.go`, `pkg/utxo`, `pkg/miner`. Challenge duplicate input handling, uint64 overflow, actual versus declared fees, sequential dependent candidates, coinbase underclaim, nonexistent inputs and double spends across alternate histories. Reproduce `go test ./pkg/utxo ./pkg/miner ./pkg/chain` and independently replay raw sanitized experiment histories. Does every final UTXO match? Are the three rejected workloads truly tied to missing displaced parents? Are the four reconfirmations proven by inclusion/displacement/recovery/new inclusion?

## Cryptographic checklist

Inspect `pkg/block/{canonical,sighash,merkle}.go` and wallet/UTXO authorization. Are all relevant fields, input index and network committed? Are lengths/domains/version rules unambiguous? Are signature format, low-S, pubkey validation and script matching correct? Can cached hashes or Merkle duplicate handling diverge? Frozen Python vectors must remain unchanged unless an explicitly reviewed compatibility change is approved.

## Distributed checklist

Inspect `pkg/net`, `pkg/sync`, mempool reconciliation and `tests/dist`. Can malicious or unavailable peers block local acceptance, bypass the fault topology through learned addresses, induce unbounded sync/resource use, or corrupt history? Are dependent recovered spends mined and relayed? Can stale/displaced transactions be called canonical by lookup? Test wrong peer IDs, retry, partition/reconnect, equal-work forks, late heavier branches and restart identity. Local bridge/proxy results do not cover geographic links or kernel packet loss.

## Operational security checklist

Inspect `cmd/gochain`, local controls, `cmd/devnet-txwork`, `scripts/private-node.py` and deployment examples. Control has no remote auth: can any deployment accidentally publish it? Is source/config discovery controlled? Are keys kept out of archives? Can a missing/corrupt marker destroy a store? Are package inputs complete and executable bytes reproducible? Does shutdown/cancellation preserve evidence and stop only owned processes? Faucet locking/idempotency does not eliminate its broadcast/state-save crash window; challenge that boundary before public service use.

## Reproduction and feedback

Run the targeted tests above, the independent reference, the local demo and source/package reproduction before broad conclusions. Full driver: `bash scripts/verify-release.sh /tmp/NEW_REVIEW_DIRECTORY`; budget disk/time explicitly. Review [actual exits](../../artifacts/hardening/verification/ix/verification-final-exits.txt), retained failed attempts and new-tool checks. Private vulnerability handling is in [SECURITY.md](../../SECURITY.md); the owner must approve a monitored private channel before a public review invitation. Non-sensitive reproducible findings can use repository issues. No response deadline or bounty is promised.
