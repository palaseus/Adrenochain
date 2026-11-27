# Redistribution checklist after Continuation XII

MIT stays the repository license. No AGPL adoption, contributor agreement, notice file, image, or sealed-binary redistribution was performed. The prospective AGPL notes in `docs/governance/REDISTRIBUTION_XII.md` remain available and unadopted.

These items are still missing before an owner could ship a package:

- A package-level pointer to the exact Yamux module source that matches the Go lock, plus the existing BSD and MPL texts.
- A file-level MIT versus Apache selection for go-libp2p-pubsub v0.19.0, including any NOTICE obligations for modified files.
- The go-buffer-pool BSD disclaimer beside its MIT grant.
- An attribution check for go-base36 before copying its Apache-2.0 or MIT terms into a notice.
- Corresponding source, Alpine patches, and BusyBox GPL material for image packages BusyBox 1.37.0-r31, apk-tools 3.0.9-r0, musl, OpenSSL, zlib, and the CA bundle. Package names are not delivery of source.
- A separate notice review for the identified ARM64 executable. Cross-compilation is not a physical ARM64 run.
- Confirmation that the sealed host binary's dynamic `libc.so.6` dependency is not bundled.

Until that review, do not redistribute `artifacts/hardening/release/` or the container image. The version-2 sync candidate is an uncommitted worktree and is not a release artifact.

Independent operators can still prepare a short ceremony below the legacy sync ceiling from `docs/hardening/MULTI_HOST_RUNBOOK.md` and `docs/hardening/CONTINUATION_XI_OPERATIONS.md`. Use distinct peer keys and data directories, loopback control, and an allowlisted overlay address. Verify the frozen binary hash and NetworkDigest before starting. Physical ARM64 still needs its own checksum, sync, signature, state, restart, and resource record. Seven-day qualification stays blocked until native synchronization above height 10,000 is demonstrated on the candidate executable.
