# Experimental release engineering

Runtime: `0.8.0-dev`, `native-v1`, `unreleased`. Proposed package: **0.8.0-experimental-rc.1**. This is an unpublished working-tree candidate, not an official version/tag. HEAD alone cannot identify its binaries.

## Identity and verification

`python3 scripts/release-identity.py` records HEAD, branch, dirty state, the exact native/workload project dependency closures, tests/vectors, harness, operational configuration, documentation, module locks and the complete source inventory. The v3 split supplements (does not reinterpret) the older broad v2 identity. Native package closure includes Go/module/embed inputs, while dependencies outside the repository are fixed by module locks and toolchain metadata.

The four-hour run used broad v2 identity `135b39bed0d3092a6c05fe5034e4e87ee2eeca8662c6032fee9aff6e6b8331b3`; its native binary is `4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0`, workload binary `67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120`. The full corrected IX driver used broad identity `e31a73c6…`. Its delta to the successful run contains only Dockerfile and harness instrumentation; native inputs are unchanged. Continuation X must continue to compare exact inputs rather than transfer qualifications by filename/date.

## Build and independently reproduce locally

```bash
python3 scripts/resource-guard.py python3 scripts/build-experimental.py --arm64
```

The command creates a unique `artifacts/hardening/release/adreno-x-release-*/` directory and refuses to accept a changed qualified binary. It snapshots every inventoried source file twice into separate trees, verifies source checksums, runs module verification, builds both native/workload executables with Go 1.26.11 and `-trimpath -buildvcs=false`, and compares both outputs with each other and the four-hour hashes. Host builds explicitly use linux/amd64, CGO=1, GOAMD64=v1, empty GOFLAGS. Record gcc/libc and effective module metadata; different environments may require investigation rather than hash equivalence assumptions.

The package contains `bin/`, safe `config/private/`, `docs/`, operator scripts, Python reference, LICENSE, README, security/contribution policy, `BUILD_INFO.json`, `SBOM.json`, `VERIFICATION.json`, `KNOWN_LIMITATIONS.md` and `SHA256SUMS`. The sibling `source.tar.gz` contains the exact clean source for review/build; no `.git`, stores or keys. From the package directory run `sha256sum -c SHA256SUMS`. A source archive's own expected checksum is in the generated result manifest. The manifest and checksum must arrive through an independently trusted channel; unsigned checksums alone do not authenticate an author.

To independently build from source, extract `source.tar.gz` into a new directory, select the recorded toolchain/CGO/platform/flags, run `go mod verify`, then build `./cmd/gochain` and `./cmd/devnet-txwork` as in README. Compare with `BUILD_INFO.json`. A clean archive has no Git metadata; the builder's source-identity command expects a checkout, so use the explicit source list and recorded hashes rather than claiming an absent HEAD. An independent operator must report their own result before D2 can pass.

## Containers and supply chain

`deploy/private/Dockerfile` pins the locally identified Go and Alpine base content digests, builds only native/tool inputs, runs a non-root user, and defaults to loopback/no mining. Alpine apk repositories/packages remain external build inputs: complete OCI layer reproducibility is not claimed. The exact image ID, embedded native executable SHA-256, installed packages and local rehearsal result belong to the release record. The musl binary is distinct from the CGO host binary. Existing IX image/evidence remains historical and is never silently relabeled as the new recipe.

```bash
docker build -f deploy/private/Dockerfile -t adrenochain:experimental-x-local .
python3 scripts/rehearse-private-network.py --image adrenochain:experimental-x-local
```

This creates a new internal bridge and isolated persistent stores, never host port mappings. The root Dockerfile/Compose are legacy research paths. No image was pushed. If rebuilding later changes packages/image bytes, record a new identity and rerun affected checks. SBOM records module versions/sums; Go advisory scans do not scan every OS package and are not an audit.

## Checkpoint

See [checkpoint inventory](CHECKPOINT.md). Review exact files and secret-scan results before any staging. The source archive/package is not a commit. An owner-authorized commit, optional tag, remote push and publication are separate actions; none is performed here. Regenerate the source identity and package if any identified input changes after review.
