# Independent ML-DSA-65 pin

**NOT_COMPILED. NOT_INSTALLED. TARBALL_SHA256_NOT_FETCHED. GIT_COMMIT_UNSIGNED. PQ_AUTH_NOT_VERIFIED.**

This note pins a candidate verifier. It does not build it, and it does not verify an Adrenochain signature. CIRCL v1.6.5 is the library inside the node. It is not this pin. OpenSSL 3.0.13 on this host has no ML-DSA, and the installed `cryptography` package is bound to that OpenSSL.

## Selected source

| Item | Value |
| --- | --- |
| Project | `pq-code-package/mldsa-native` |
| Release | `v2.1.0`, published 2026-11-26T09:40:39Z, release id 459207268 |
| Tag | lightweight tag, no release assets |
| Commit | `c9999d77599a9f0f0281ad745ad59a83f177b22c` |
| Tree | `8228fc54345f5d15f0a3a399c17928e10ed316a8` |
| Parent | `0f192a4eb3c2bf1ccefafd7c8e1d53eea65dfa1c` |
| Commit message | `Add release notes for v2.1` |
| GitHub signature | `verified: false`, unsigned |
| Archive URL | `https://api.github.com/repos/pq-code-package/mldsa-native/tarball/v2.1.0` |
| HTML tag | `https://github.com/pq-code-package/mldsa-native/releases/tag/v2.1.0` |

The release-notes comparison ends at `42e60d0f4d912306b436f5258c6cdc5aeed1b29e`. That commit is not the tag. Pin the commit and the tree above.

The API observation recorded the tag commit as authored by Hanno Becker on 2026-11-25T06:12:55Z and committed by Matthias J. Kannwischer on 2026-11-26T07:23:21Z. This window did not download the archive, so `SOURCE_ARCHIVE_SHA256_NOT_COMPUTED`.

## License and prefix

The `LICENSE` blob observed on `main` is the triple license Apache-2.0 OR ISC OR MIT. Its Git blob id on `main` was `85aabdecaabae5367d7c88ed271af4eb9e7a4f9f`. That id is a Git blob id, not a file SHA-256, and it was not proven to be the blob at tag `v2.1.0`. Confirm the tag's `LICENSE` after the archive is fetched. Do not install before that check.

The isolated prefix is reserved and was not created:

`/media/genius/INTERNAL SSD/adreno-xxii-b/opt/mldsa-native-v2.1.0`

Do not install into `/usr`, `/usr/local`, or a path shared with the endurance store. liboqs 0.15.0 was not selected. No `SHA256SUMS` file was retrieved for it.

## What was checked without that library

`tools/protocolref/auth_message.py` recomputed the two `pkg/txauth/testdata/auth_v2.hex` digests with SHA-256 and printed `MESSAGE_EXTRACTION_OK`. The message is `ADRENOCHAIN_AUTH_V2`, format 1, transaction version 2, and it excludes witnesses. The same run printed `DOC_COMMIT_FIXTURE_OK` for the anchor `adrenochain native-v2 development anchor\n` with salt `42` repeated to 32 bytes and no metadata. Commitment `653ccf5da3176de7013493ceb6c59acd25337f75a458ef56feaabb3360555ae8`.

It printed `CLASSICAL_SIGNATURE_NOT_RUN`, `PQ_AUTH_NOT_VERIFIED`, `HYBRID_AUTH_NOT_RUN`, `MEMBERSHIP_NOT_RUN`, and `SIGHASH_NOT_RECOMPUTED`. `HYBRID_AUTH_OK` is produced only when both the classical check and the ML-DSA check succeeded. This run did not satisfy that gate.

The earlier smoke-2 classical check remains `CLASSICAL_AUTH_OK` and `HYBRID_SECP_OK` for binary `b2161d55…`. It was not repeated. The earlier `v2proof.py` inclusion result on that anchor was not repeated. Neither result is an ML-DSA verification.

## Later build, not this window

After endurance has an exit record, fetch the tag archive outside `/tmp`, record its SHA-256, compare the tag `LICENSE` with the triple license, and configure the build with `--prefix` set to the reserved directory. Do not replace system OpenSSL. Do not point the node at this prefix until an interoperability test verifies one known ML-DSA-65 signature and rejects a changed message. Until that test prints a success token of its own, the status stays `PQ_AUTH_NOT_VERIFIED`.
