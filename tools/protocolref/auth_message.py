#!/usr/bin/env python3
"""Extract the native V2 authorization message and one document commitment.

SHA-256 only. This does not verify a secp256k1 signature or an ML-DSA
signature, and it does not print HYBRID_AUTH_OK.
"""

import hashlib
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
VECTORS = ROOT / "pkg" / "txauth" / "testdata" / "auth_v2.hex"
DOC = b"adrenochain native-v2 development anchor\n"
DOC_COMMIT = "653ccf5da3176de7013493ceb6c59acd25337f75a458ef56feaabb3360555ae8"


def u16(value):
    return int(value).to_bytes(2, "big")


def u32(value):
    return int(value).to_bytes(4, "big")


def u64(value):
    return int(value).to_bytes(8, "big")


def output(kind, value, body):
    return u16(kind) + u64(value) + body


def auth_digest(data_byte):
    domain = b"ADRENOCHAIN_AUTH_V2"
    network = bytes([0x11]) * 32
    prev = bytes([0x22]) * 32
    lock = bytes([0x66]) * 20
    buf = u64(len(domain)) + domain
    buf += u32(1) + u32(2) + network + u32(0)
    buf += u16(1) + u16(1) + u64(1200) + u32(len(lock)) + lock
    buf += prev + u32(1) + u32(2)
    buf += u64(9) + u64(100)
    buf += u32(1) + prev + u32(1) + u32(2)
    legacy = output(1, 1000, bytes([0x44]) * 20)
    data = output(2, 0, bytes([data_byte]) * 32)
    buf += u32(2) + legacy + data
    return hashlib.sha256(buf).hexdigest()


def document_commitment():
    domain = b"ADRENOCHAIN_DOC_V1"
    salt = bytes.fromhex("42" * 32)
    body = u64(len(domain)) + domain + u32(1)
    body += u64(len(salt)) + salt + u64(len(DOC)) + DOC + b"\x00"
    return hashlib.sha256(body).hexdigest()


def hybrid_token(classical_ok, pq_ok):
    if classical_ok and pq_ok:
        return "HYBRID_AUTH_OK"
    if classical_ok:
        return "HYBRID_SECP_OK"
    return "HYBRID_AUTH_NOT_RUN"


def main():
    lines = VECTORS.read_text().split()
    if auth_digest(0x55) != lines[0] or auth_digest(0x56) != lines[1]:
        print("MESSAGE_EXTRACTION_FAIL")
        return 1
    if document_commitment() != DOC_COMMIT:
        print("DOC_COMMIT_FIXTURE_FAIL")
        return 1
    if hybrid_token(False, False) == "HYBRID_AUTH_OK" or hybrid_token(True, False) != "HYBRID_SECP_OK":
        print("HYBRID_GATE_FAIL")
        return 1
    print("MESSAGE_EXTRACTION_OK")
    print("DOC_COMMIT_FIXTURE_OK")
    print("CLASSICAL_SIGNATURE_NOT_RUN")
    print("PQ_AUTH_NOT_VERIFIED")
    print(hybrid_token(False, False))
    print("MEMBERSHIP_NOT_RUN")
    print("SIGHASH_NOT_RECOMPUTED")
    return 0


if __name__ == "__main__":
    sys.exit(main())
