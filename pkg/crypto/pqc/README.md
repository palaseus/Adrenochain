> Release context: this package does not implement FIPS 203, 204, or 205 and is not a supported native capability. See [Continuation XVII](../../../docs/hardening/CONTINUATION_XVII.md).

# `pkg/crypto/pqc` — retired placeholders

Public `Generate*`, `Encapsulate`, `Decapsulate`, `Sign`, `Verify`, `HybridEncrypt`, `HybridDecrypt`, `KEMParams`, and `SigParameterConfig` return `ErrPlaceholder` or nil.

Unexported `legacy*` functions keep the old behavior so tests can show the defect:

- `legacyVerify` accepts a signature rebuilt by `wotsSign` from the bytes stored as the public key. That is not a Winternitz one-time signature and not SLH-DSA.
- `legacyDecapsulate` recomputes the shared secret from public key fields and the ciphertext. It does not use a secret the encapsulator withheld.

The current native ML-DSA-65 implementation is separate: see [`pkg/pqauth`](../../pqauth/) and the [Native V2 specification](../../../docs/hardening/NATIVE_V2_SPEC.md). Its presence does not rehabilitate the retired primitives in this package or establish network-wide quantum resistance.
