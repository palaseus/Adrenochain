# Native incremental sync, version 2

Protocol ID: `/adrenochain/work/2.0.0`.

The legacy protocol `/adrenochain/work/1.0.0` remains registered. It still sends JSON block frames and still stops serving once local height exceeds 10,000. That stop is an incomplete result, not a consensus rule. A peer that does not negotiate version 2 cannot use the legacy protocol to pass the old ceiling, and a shared process limiter counts legacy bytes and streams when the node installs one.

Version 2 does not add a height ceiling. It also does not trust a remote work value, height, or cursor. Cumulative work is recalculated from validated native headers. Canonical adoption remains strictly greater local work. Equal work does not replace the current canonical chain.

## Wire

Integers are unsigned and big-endian. A frame is a 4-byte length followed by that many payload bytes. A length of zero, or a length above 8 MiB, is rejected before the payload is allocated. Each payload starts with a kind byte.

Request kind `1`, version `1`:

- 32-byte NetworkDigest
- one-byte locator count, from 1 through 65
- that many locators: 8-byte height and 32-byte hash
- 32-byte resume hash, or zeros
- 8-byte requested block limit
- 4-byte requested byte limit

The server clamps the requested limits to 64 blocks and 16 MiB. The native maximum block size is 1 MiB, so one consensus-valid block fits in one 8 MiB frame and in one page. A larger future block would be an explicit incomplete result, not a silently skipped block.

Page kind `3`:

- 32-byte NetworkDigest
- anchor height and hash
- snapshot tip height and hash
- one-byte work-hint length, then that many bytes, at most 66
- one flag byte; bit 0 means this snapshot tip was reached
- 2-byte block count
- repeated blocks: height, hash, parent hash, 4-byte native payload length, `block.Serialize` bytes

Incomplete kind `4`: reason `1` network, `2` no ancestor, `3` budget, `4` oversized or no fitting block, `5` malformed.

The work hint is optional operational metadata. Receivers ignore it. A page is applied only after its NetworkDigest matches, its anchor was requested and is already validated locally, and its blocks form a parent-linked height sequence. Each native payload is deserialized and its computed hash is compared with the page hash before `Chain.AddBlock`.

## Behavior

Locators are the ten newest canonical hashes, then exponential steps, then genesis. A validated side-branch resume hash may be offered first. The server uses the first locator that is on its own canonical chain at that height. It copies one stable span while holding the chain lock. A later reorganization needs a new request.

One call moves at most one page. The resume hint is the last locally validated hash, stored as JSON version 1 at `sync-progress-v2.json` when a path is configured. A missing file is reconstructed from the chain. A corrupt file is not treated as a tip. The hint is bound to the NetworkDigest, not to a peer, so another peer can continue it. A hash the local node cannot find is ignored.

An invalid block stops the page. Earlier blocks in that page that already validated remain. Overlapping or duplicate blocks are not errors. Resource exhaustion, a stall, a wrong network, and a missing ancestor are incomplete outcomes. They do not change consensus validity.

The independent request vector is `research/work-sync/syncv2.py`. The Go encoder must match it.
