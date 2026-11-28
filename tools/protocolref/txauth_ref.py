#!/usr/bin/env python3
"""Independent authorization-preimage reference.

This file does not import Go. It recomputes the frozen V1 identifier, the
frozen V2 sample identifier and sighash, and the V2 authorization digest.
Encoding agreement is not ML-DSA verification and not native acceptance.
The XVIII sighash vector is preserved. The authorization digest is a
separate preimage that also binds the referenced output.
"""

from __future__ import annotations

import hashlib
import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from txv2_ref import (  # noqa: E402
    FROZEN_TXID,
    draft_network,
    frozen_v1,
    sample,
    sha256,
    sighash,
    u16,
    u32,
    u64,
)

AUTH_DOMAIN = b"ADRENOCHAIN_AUTH_V2"
SIGHASH_TXID = "6fc31b624869c3870d3a214d2b1a76daf2d4e9dfb1abf39e68df9c678737286e"
SIGHASH_FROZEN = "fcd702f068583d51527b43032057b861b8ac04ed3e4a15d77296f9798c37f84e"


def auth_preimage(data_byte: int) -> bytes:
    network = bytes([0x11]) * 32
    prev = bytes([0x22]) * 32
    lock = bytes([0x66]) * 20
    buf = u64(len(AUTH_DOMAIN)) + AUTH_DOMAIN
    buf += u32(1) + u32(2) + network + u32(0) + u16(1)
    buf += u16(1) + u64(1200) + u32(len(lock)) + lock
    buf += prev + u32(1) + u32(2)
    buf += u64(9) + u64(100)
    buf += u32(1) + prev + u32(1) + u32(2)
    buf += u32(2)
    buf += u16(1) + u64(1000) + bytes([0x44]) * 20
    buf += u16(2) + u64(0) + bytes([data_byte]) * 32
    return buf


def require(cond: bool, label: str) -> None:
    if not cond:
        raise SystemExit(label)


def main() -> None:
    require(sha256(frozen_v1()).hex() == FROZEN_TXID, "FROZEN_V1_MISMATCH")
    raw = sample()
    require(sha256(raw).hex() == SIGHASH_TXID, "FROZEN_V2_TXID_MISMATCH")
    fields = {
        "network": bytes([0x11]) * 32,
        "lock": 9,
        "fee": 100,
        "inputs": [(bytes([0x22]) * 32, 1, 2)],
        "outputs": [
            u16(1) + u64(1000) + bytes([0x44]) * 20,
            u16(2) + u64(0) + bytes([0x55]) * 32,
        ],
    }
    got_sighash = sighash(fields, 0, fields["network"]).hex()
    require(got_sighash == SIGHASH_FROZEN, "FROZEN_SIGHASH_MISMATCH")
    digest = sha256(auth_preimage(0x55))
    mutated = sha256(auth_preimage(0x56))
    require(digest != mutated, "DATA_MUTATION_SILENT")
    require(digest.hex() != SIGHASH_FROZEN, "AUTH_EQUALS_SIGHASH")
    require(draft_network().hex() != fields["network"].hex(), "DRAFT_IS_SAMPLE_NETWORK")
    root = pathlib.Path(__file__).resolve().parents[2]
    frozen = root / "pkg" / "txauth" / "testdata" / "auth_v2.hex"
    text = digest.hex() + "\n" + mutated.hex() + "\n"
    if "--print" in sys.argv:
        sys.stdout.write(text)
        return
    if not frozen.is_file():
        raise SystemExit("AUTH_VECTOR_MISSING")
    require(frozen.read_text() == text, "AUTH_VECTOR_MISMATCH")
    print("AUTH_VECTOR_OK")
    print("PREIMAGE_AGREEMENT_NOT_MLDSA_VERIFY")
    print("NATIVE_V2_NOT_ACTIVATED")


if __name__ == "__main__":
    main()
