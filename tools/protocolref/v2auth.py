#!/usr/bin/env python3
"""Independent classical authorization for Native V2 envelopes.

Verification uses cryptography's secp256k1, not the Go btcec dispatcher.
The signed message is the 32-byte authorization digest. It is not hashed again.
ML-DSA signatures are recognized and left unverified.
"""

import hashlib

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import hashes
from cryptography.hazmat.primitives.asymmetric import ec, utils

AUTH_DOMAIN = b"ADRENOCHAIN_AUTH_V2"
DESC_DOMAIN = b"ADRENOCHAIN_AUTH_DESC_V1"
N = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141
HALF_N = N // 2
ALG_SECP = 0x0001
ALG_MLDSA = 0x0101


def _u16(n):
    return n.to_bytes(2, "big")


def _u32(n):
    return n.to_bytes(4, "big")


def _u64(n):
    return n.to_bytes(8, "big")


def _lp(raw):
    return _u64(len(raw)) + raw


def auth_digest(tx, index, prev, network, bound_index=None):
    """Rebuild AuthDigest. prev carries kind, value, and lock body.

    bound_index replaces the input-index field without selecting another
    input. Tests use it to show that a signature does not verify under a
    different index.
    """
    if bound_index is None:
        bound_index = index
    witness = {1: 1, 3: 2, 4: 3}[prev["kind"]]
    lock = prev["body"]
    current = tx["inputs"][index]
    parts = [
        _lp(AUTH_DOMAIN),
        _u32(1),
        _u32(2),
        network,
        _u32(bound_index),
        _u16(witness),
        _u16(prev["kind"]),
        _u64(prev["value"]),
        _u32(len(lock)),
        lock,
        current["prev"],
        _u32(current["index"]),
        _u32(current["sequence"]),
        _u64(tx["locktime"]),
        _u64(tx["fee"]),
        _u32(len(tx["inputs"])),
    ]
    for item in tx["inputs"]:
        parts.extend((item["prev"], _u32(item["index"]), _u32(item["sequence"])))
    parts.append(_u32(len(tx["outputs"])))
    for out in tx["outputs"]:
        parts.extend((_u16(out["kind"]), _u64(out["value"]), out["body"]))
    return hashlib.sha256(b"".join(parts)).digest()


def descriptor_commitment(descriptor):
    return hashlib.sha256(_lp(DESC_DOMAIN) + _lp(descriptor)).digest()


def parse_witness(script):
    if len(script) < 2:
        raise ValueError("short witness")
    kind = int.from_bytes(script[:2], "big")
    body = script[2:]
    if kind == 1:
        if len(body) != 129 or body[0] != 4:
            raise ValueError("legacy witness")
        return {"kind": 1, "pub": body[:65], "sig": body[65:]}
    if kind not in (2, 3):
        raise ValueError("witness type")
    return {"kind": kind, **_parse_pq(body)}


def _parse_pq(body):
    i = 0

    def take(n):
        nonlocal i
        if i + n > len(body):
            raise ValueError("short pq witness")
        out = body[i : i + n]
        i += n
        return out

    def u16():
        return int.from_bytes(take(2), "big")

    def u32():
        return int.from_bytes(take(4), "big")

    version = u32()
    suite = u16()
    count = u16()
    keys = []
    for _ in range(count):
        alg = u16()
        public = take(u16())
        keys.append((alg, public))
    descriptor = body[:i]
    sigs = []
    for _ in range(u16()):
        alg = u16()
        sigs.append((alg, take(u16())))
    if i != len(body) or version != 1:
        raise ValueError("pq witness")
    return {"suite": suite, "keys": keys, "sigs": sigs, "descriptor": descriptor}


def verify_secp256k1(public, digest, signature):
    """Low-S check, then verify the digest as the ECDSA message."""
    if len(public) != 65 or public[0] != 4 or len(digest) != 32 or len(signature) != 64:
        return False
    r = int.from_bytes(signature[:32], "big")
    s = int.from_bytes(signature[32:], "big")
    if not (1 <= r < N and 1 <= s <= HALF_N):
        return False
    x = int.from_bytes(public[1:33], "big")
    y = int.from_bytes(public[33:], "big")
    try:
        key = ec.EllipticCurvePublicNumbers(x, y, ec.SECP256K1()).public_key()
        key.verify(utils.encode_dss_signature(r, s), digest, ec.ECDSA(utils.Prehashed(hashes.SHA256())))
    except (InvalidSignature, ValueError):
        return False
    return True


def legacy_program(public):
    return hashlib.sha256(public).digest()[12:]


def mutations_rejected(tx, index, prev, network, public, digest, signature):
    """True when every listed mutation of a valid classical signature fails."""
    flipped = bytearray(signature)
    flipped[-1] ^= 1
    bad_digest = bytearray(digest)
    bad_digest[0] ^= 1
    bad_pub = bytearray(public)
    bad_pub[-1] ^= 1
    rich = dict(prev)
    rich["value"] = prev["value"] + 1
    other_net = bytearray(network)
    other_net[0] ^= 1
    scalar = int.from_bytes(signature[32:], "big")
    high_s = signature[:32] + (N - scalar).to_bytes(32, "big")
    attempts = (
        verify_secp256k1(public, digest, bytes(flipped)),
        verify_secp256k1(public, bytes(bad_digest), signature),
        verify_secp256k1(bytes(bad_pub), digest, signature),
        verify_secp256k1(public, auth_digest(tx, index, rich, network), signature),
        verify_secp256k1(public, auth_digest(tx, index, prev, bytes(other_net)), signature),
        verify_secp256k1(public, auth_digest(tx, index, prev, network, bound_index=index + 1), signature),
        verify_secp256k1(public, digest, high_s),
    )
    return not any(attempts)


def verify_input(tx, index, prev, network):
    """Return a status token for one input. PQ material is not verified."""
    witness = parse_witness(tx["inputs"][index]["script"])
    digest = auth_digest(tx, index, prev, network)
    if prev["kind"] == 1:
        if witness["kind"] != 1 or legacy_program(witness["pub"]) != prev["body"]:
            return "CLASSICAL_AUTH_FAIL"
        if not verify_secp256k1(witness["pub"], digest, witness["sig"]):
            return "CLASSICAL_AUTH_FAIL"
        return "CLASSICAL_AUTH_OK"
    if prev["kind"] not in (3, 4) or witness["kind"] != {3: 2, 4: 3}[prev["kind"]]:
        return "WITNESS_BINDING_FAIL"
    if descriptor_commitment(witness["descriptor"]) != prev["body"]:
        return "DESCRIPTOR_FAIL"
    secp_ok = False
    saw_secp = False
    saw_pq = False
    for alg, public in witness["keys"]:
        matched = [sig for sig_alg, sig in witness["sigs"] if sig_alg == alg]
        if len(matched) != 1:
            return "WITNESS_BINDING_FAIL"
        if alg == ALG_SECP:
            saw_secp = True
            if not verify_secp256k1(public, digest, matched[0]):
                return "CLASSICAL_AUTH_FAIL"
            secp_ok = True
        elif alg == ALG_MLDSA:
            saw_pq = True
        else:
            return "WITNESS_BINDING_FAIL"
    if prev["kind"] == 4 and not (saw_secp and saw_pq and secp_ok):
        return "HYBRID_AUTH_FAIL"
    if prev["kind"] == 3 and not saw_pq:
        return "PQ_AUTH_FAIL"
    if prev["kind"] == 4:
        return "HYBRID_SECP_OK"
    return "PQ_AUTH_UNVERIFIED"
