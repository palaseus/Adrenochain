# Release identity and custody

Use the existing 0.8.0-dev software identity and native-v1 protocol label for the frozen development executable. A later experimental candidate can use a prerelease identifier such as the manifest’s proposed `0.8.0-experimental-rc.1` after owner approval. Record NetworkDigest and genesis separately. A support-tool, documentation or packaging change produces a new artifact manifest. A database format change requires explicit restore/migration evidence. A change to accepted blocks, timestamps, monetary rules or work requires a reviewed protocol decision, new reference/vectors, compatibility plan and distributed requalification.

Publish a detached signature over the exact manifest containing package, source and SBOM hashes, platform, build inputs and verification references when release authorization exists. A trusted copy of the public-key fingerprint must arrive over a separate trusted channel. Keep the signing key off build hosts, document two-person recovery where available, and publish revocation and key-rotation procedures. A signed Git tag can bind source history separately from binary contents. Current checksums establish byte integrity relative to the chosen manifest. No signing credentials or tag were created.

## Off-device preservation procedure

Use an owner-authorized destination. Keep the sealed release, source archive, qualification/release manifests, public raw evidence archive and governance inventories together, with their existing relative paths. Review the transfer list before copying. Exclude the live temporary experiment, peer keys, wallet material, passwords and host-private configs. Keep private stopped-store backups in separate encrypted storage. Preserve trusted copies of expected digests independently of the backup.

```bash
release=artifacts/hardening/release/adreno-x-release-5det0t0c
sha256sum "$release/source.tar.gz" "$release/adrenochain-experimental-review-linux-amd64.tar.gz"
(cd "$release/adrenochain-experimental" && sha256sum -c SHA256SUMS)
(cd artifacts/hardening/verification/endurance/ix-14400 && sha256sum -c SHA256SUMS)
sha256sum artifacts/hardening/archives/ix-14400-public.tar.gz
```

Repeat these checks from the destination and compare with the independently retained values. Restore a disposable copy periodically. For a future domain, use registrar MFA, transfer lock, renewal and recovery contacts, and an HTTPS host with verified ownership. Publish static docs separately from any future explorer or private node services. Remove abandoned custom-domain records promptly and confirm certificate renewals. Proposed addresses confer no claim to a registered domain or running service.
