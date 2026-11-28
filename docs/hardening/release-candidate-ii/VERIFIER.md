# Independent ML-DSA-65 verification

The public verifier builds a small MIT-licensed repository wrapper against the pinned upstream mldsa-native C implementation. The wrapper reads a context, public key, signature and 32-byte authorization digest, and invokes the published C verification API. The Go implementation stays outside this check.

## Public source build

Use GCC on Linux amd64 with Bash, GNU tar, coreutils and Python 3.11 or later. From the repository root:

```bash
curl -fLsS https://api.github.com/repos/pq-code-package/mldsa-native/tarball/c9999d77599a9f0f0281ad745ad59a83f177b22c \
  -o "$BUILD/mldsa-native.tar.gz"
printf '%s  %s\n' 27254e84170bd296ad9e1c8082350d5761a8e5ee2e81404d12ce2e4b9765aa19 \
  "$BUILD/mldsa-native.tar.gz" | sha256sum -c
bash tools/protocolref/independent-mldsa/build.sh \
  "$BUILD/mldsa-native.tar.gz" "$BUILD/public-verify65"
```

The pinned source is v2.1.0, commit `c9999d77599a9f0f0281ad745ad59a83f177b22c`, tree `8228fc54345f5d15f0a3a399c17928e10ed316a8`. The archive checksum binds the fetched bytes. The library sources used in this build offer Apache-2.0, ISC, or MIT terms. Upstream files outside the library can have separate terms. The procedure fetches the upstream archive and builds it locally. No upstream source archive, binary, or historical wrapper is included in the proposal. [Upstream release](https://github.com/pq-code-package/mldsa-native/releases/tag/v2.1.0) · [Pinned upstream license](https://github.com/pq-code-package/mldsa-native/blob/c9999d77599a9f0f0281ad745ad59a83f177b22c/LICENSE)

The script uses `gcc -O2 -std=c99 -Wall -Wextra -Werror`, with ML-DSA parameter set 65, namespace prefix `mldsa`, and the randomized API disabled. Two fresh builds using Ubuntu GCC `13.3.0-6ubuntu2~24.04.1` and GNU binutils 2.42 matched SHA-256 `e1ee04b7afbd263e009cea3f4e9ef48ff5bb44067c75a56d9ffe1492c39b4511`. Other compiler and runtime environments may yield different bytes. The public evidence gate builds from the pinned source and checks the actual signed vectors and rejection behavior.

For a separate operator export, run `python3 tools/protocolref/independent-mldsa/check.py "$BUILD/public-verify65" "$EXPORT/pq-inputs.json"`. The checks compare the committed signature and mutations of the signature, key, digest, and context, plus two malformed-input framing cases. Both public manifests passed on their compact fixtures. The public-source verifier also agreed on all 1,998 retained RC II inputs and the four mutations per input, yielding 9,990 signature cases. The retained export SHA-256 was `93bcb992c34e3617e8fbdf58d1e5171ceeb4ca022d84f2d88d34ce903dd4cd81`.

## Historical executable provenance

The historical wrapper source SHA-256 is `19be11e9676b3bd7d9a95d6643180ce5ee5a816b18f425bf0fcfa533b5a5ab76`. The retained executable is an unstripped dynamically linked x86-64 ELF with libc and GCC 13.3.0 compiler notes. Using the same fetched upstream source and privately retained wrapper, this command reproduced SHA-256 `74b9208f67d7fa0a7ed5b176750c08152d3edcb350adf5d901989fa460accd29` exactly:

```bash
gcc -O2 -std=c99 -DMLD_CONFIG_PARAMETER_SET=65 -DMLD_CONFIG_NAMESPACE_PREFIX=mldsa \
  -I "$UPSTREAM/mldsa" "$HISTORICAL_WRAPPER" "$UPSTREAM/mldsa/mldsa_native.c" \
  -o "$BUILD/historical-verify65"
```

The historical wrapper has no cleared public distribution route. Its exact public reconstruction therefore remains **BLOCKED** on availability and redistribution authorization for that specific source input. The new public wrapper is functionally equivalent on the verified cases and has its own executable identity. Use the evidence script’s `--verify65` only for the historical executable, and `--upstream-archive` for the public source build.
