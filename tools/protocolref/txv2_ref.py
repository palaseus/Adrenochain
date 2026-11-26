#!/usr/bin/env python3
"""Independent Native V2 codec reference.

This file does not import the Go packages. It recomputes the frozen V1
transaction identifier from the published preimage and encodes one V2
sample. Encoding agreement is not ML-DSA verification and not consensus
acceptance.
"""

from __future__ import annotations

import hashlib
import pathlib
import sys

V1_DOMAIN = b"ADRENOCHAIN_TX_V1"
V2_DOMAIN = b"ADRENOCHAIN_TX_V2"
SIGHASH_DOMAIN = b"ADRENOCHAIN_SIGHASH_V2"
FROZEN_TXID = "ffe4370463deb3e74311331cb618727332f9822757bb2abf0c7f2d2dd14dd072"
OBSERVED_DEVNET = "018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4"

OUT_LEGACY, OUT_DATA, OUT_ML, OUT_HYBRID, OUT_PROOF = 1, 2, 3, 4, 5
WIT_LEGACY, WIT_ML, WIT_HYBRID, WIT_PROOF = 1, 2, 3, 4
ALG_SECP, ALG_ML = 0x0001, 0x0101
DUST = 546
MAX_IN, MAX_OUT, MAX_TX = 64, 64, 65536
LEGACY_WIT = 129
ML_PUB, ML_SIG = 1952, 3309


def u16(n: int) -> bytes:
    return int(n).to_bytes(2, "big")


def u32(n: int) -> bytes:
    return int(n).to_bytes(4, "big")


def u64(n: int) -> bytes:
    return int(n).to_bytes(8, "big")


def pref64(blob: bytes) -> bytes:
    return u64(len(blob)) + blob


def sha256(blob: bytes) -> bytes:
    return hashlib.sha256(blob).digest()


def frozen_v1() -> bytes:
    buf = pref64(V1_DOMAIN)
    buf += u32(1) + u64(9) + u64(0)
    buf += u64(1)
    buf += b"\x01" + pref64(bytes([0x11]) * 32) + u32(1) + pref64(b"\xaa") + u32(2)
    buf += u64(1)
    buf += b"\x01" + u64(7) + pref64(b"\xdd")
    return buf


def legacy_witness() -> bytes:
    return bytes([0x33]) * LEGACY_WIT


def sample() -> bytes:
    net = bytes([0x11]) * 32
    buf = pref64(V2_DOMAIN) + u32(2) + net + u64(9) + u64(100)
    buf += u32(1)
    buf += bytes([0x22]) * 32 + u32(1) + u32(2) + u16(WIT_LEGACY) + legacy_witness()
    buf += u32(2)
    buf += u16(OUT_LEGACY) + u64(1000) + bytes([0x44]) * 20
    buf += u16(OUT_DATA) + u64(0) + bytes([0x55]) * 32
    if len(buf) > MAX_TX:
        raise SystemExit("sample exceeds max")
    return buf


def sighash(raw_fields: dict, index: int, network: bytes) -> bytes:
    if network != raw_fields["network"]:
        raise SystemExit("WRONG_NETWORK")
    buf = pref64(SIGHASH_DOMAIN) + u32(2) + u32(1) + network
    buf += u32(2) + u64(raw_fields["lock"]) + u64(raw_fields["fee"]) + u32(index)
    buf += u32(len(raw_fields["inputs"]))
    for prev, ix, seq in raw_fields["inputs"]:
        buf += prev + u32(ix) + u32(seq)
    buf += u32(len(raw_fields["outputs"]))
    buf += b"".join(raw_fields["outputs"])
    return sha256(buf)


INTENT_DOMAIN = b"ADRENOCHAIN_TXID_V2"


def draft_network() -> bytes:
    return sha256(b"ADRENOCHAIN_NETWORK_V2" + b"native-v2-draft")


def intent_preimage() -> bytes:
    """Witness-free identifier. It is not the XVIII transaction identifier."""
    net = bytes([0x11]) * 32
    buf = pref64(INTENT_DOMAIN) + u32(2) + net + u64(9) + u64(100)
    buf += u32(1)
    buf += bytes([0x22]) * 32 + u32(1) + u32(2)
    buf += u32(2)
    buf += u16(OUT_LEGACY) + u64(1000) + bytes([0x44]) * 20
    buf += u16(OUT_DATA) + u64(0) + bytes([0x55]) * 32
    return buf


def require(cond: bool, label: str) -> None:
    if not cond:
        raise SystemExit(label)


def main() -> None:
    got = sha256(frozen_v1()).hex()
    require(got == FROZEN_TXID, f"FROZEN_V1_MISMATCH {got}")
    raw = sample()
    require(raw[25:29] == b"\x00\x00\x00\x02", "VERSION_OFFSET")
    mutated = bytearray(raw)
    mutated[-1] ^= 1
    require(sha256(bytes(mutated)) != sha256(raw), "MUTATION_SILENT")
    require(draft_network().hex() != OBSERVED_DEVNET, "DRAFT_NETWORK_COLLIDES")

    # Unknown version inside a V2 envelope.
    bad_ver = bytearray(raw)
    bad_ver[25:29] = b"\x00\x00\x00\x01"
    # Structural rejects are rechecked by the Go codec. Here we only lock
    # the byte positions the tests patch. Domain length is 17.
    count_at = 25 + 4 + 32 + 8 + 8
    require(int.from_bytes(raw[count_at:count_at + 4], "big") == 1, "INPUT_COUNT_OFFSET")

    root = pathlib.Path(__file__).resolve().parents[2]
    frozen = root / "pkg" / "txv2" / "testdata" / "sample.hex"
    if "--print" in sys.argv:
        print(raw.hex())
        print("txid=" + sha256(raw).hex())
        fields = {
            "network": bytes([0x11]) * 32,
            "lock": 9,
            "fee": 100,
            "inputs": [(bytes([0x22]) * 32, 1, 2)],
            "outputs": [
                u16(OUT_LEGACY) + u64(1000) + bytes([0x44]) * 20,
                u16(OUT_DATA) + u64(0) + bytes([0x55]) * 32,
            ],
        }
        print("sighash=" + sighash(fields, 0, fields["network"]).hex())
        print("draft=" + draft_network().hex())
        print("intent=" + sha256(intent_preimage()).hex())
        return
    if not frozen.is_file():
        raise SystemExit("FROZEN_SAMPLE_MISSING")
    require(frozen.read_text().strip() == raw.hex(), "FROZEN_SAMPLE_MISMATCH")
    intent_path = root / "pkg" / "txv2" / "testdata" / "intent_v2.hex"
    if not intent_path.is_file():
        raise SystemExit("INTENT_VECTOR_MISSING")
    require(intent_path.read_text().strip() == sha256(intent_preimage()).hex(), "INTENT_MISMATCH")
    require(sha256(intent_preimage()).hex() != sha256(raw).hex(), "INTENT_EQUALS_TXID")
    print("VECTOR_OK")
    print("ENCODING_AGREEMENT_NOT_CRYPTO_VERIFY")
    print("INTENT_ID_EXCLUDES_WITNESS")
    print("NATIVE_V2_NOT_ACTIVATED")


if __name__ == "__main__":
    main()
