#!/usr/bin/env python3
"""Deterministic schema-2 key vectors. This file does not open a database."""

import hashlib
import sys

NAMESPACE = b"adrenochain-schema-2"
SCHEMA = b"\x02"


def key(network, kind, body):
    if len(network) != 32 or not (0 <= kind <= 255):
        raise ValueError("key")
    return NAMESPACE + b"\x00" + network + SCHEMA + bytes([kind]) + body


def u16(value):
    return int(value).to_bytes(2, "big")


def u32(value):
    return int(value).to_bytes(4, "big")


def u64(value):
    return int(value).to_bytes(8, "big")


def pref64(data):
    return u64(len(data)) + data


def outpoint(intent, index):
    if len(intent) != 32 or not 0 <= index <= 0xFFFFFFFF:
        raise ValueError("outpoint")
    return intent + u32(index)


def lock_script(kind, body):
    if kind == 1 and len(body) != 20:
        raise ValueError("legacy lock")
    if kind in (2, 3, 4) and len(body) != 32:
        raise ValueError("digest lock")
    if kind not in (1, 2, 3, 4):
        raise ValueError("lock kind")
    return b"ADNV2" + u16(kind) + body


def utxo_value(value, height, coinbase, script):
    if coinbase not in (0, 1):
        raise ValueError("coinbase flag")
    return u64(value) + u64(height) + bytes([coinbase]) + u32(len(script)) + script


def classical_descriptor(public):
    if len(public) != 65 or public[0] != 4:
        raise ValueError("synthetic public key")
    return u32(1) + u16(1) + u16(1) + u16(0x0001) + u16(65) + public


def descriptor_commitment(descriptor):
    domain = b"ADRENOCHAIN_AUTH_DESC_V1"
    return hashlib.sha256(pref64(domain) + pref64(descriptor)).digest()


def historical_witness(descriptor, signature):
    if len(signature) != 64:
        raise ValueError("classical signature length")
    return u32(1) + u32(len(descriptor)) + descriptor + u16(1) + u16(0x0001) + u16(64) + signature


def minimal_work(value):
    if value < 0:
        raise ValueError("work")
    if value == 0:
        return b""
    return value.to_bytes((value.bit_length() + 7) // 8, "big")


def diagnostic_preimage(network, tip, height, work, utxos, outstanding, paid):
    if len(network) != 32 or len(tip) != 32:
        raise ValueError("digest")
    domain = b"ADRENOCHAIN_STATE_V1"
    work_bytes = minimal_work(work)
    buf = u32(len(domain)) + domain + u32(1) + network + tip + u64(height)
    buf += u32(len(work_bytes)) + work_bytes + u64(len(utxos))
    previous = None
    for txhash, index, value, script, coinbase, origin in utxos:
        current = (txhash, index)
        if previous is not None and current <= previous:
            raise ValueError("utxo order")
        previous = current
        buf += u32(len(txhash)) + txhash + u32(index) + u64(value)
        buf += u32(len(script)) + script + bytes([coinbase]) + u64(origin)
    return buf + u64(outstanding) + u64(paid)


def undo_value(spent, created):
    buf = u32(len(spent))
    for intent, index, coin in spent:
        buf += outpoint(intent, index) + coin
    buf += u32(len(created))
    for intent, index in created:
        buf += outpoint(intent, index)
    return buf


def generation_value(tip, height, work, outstanding, paid, digest):
    if len(tip) != 32 or len(digest) != 32:
        raise ValueError("generation")
    work_bytes = minimal_work(work)
    return u32(1) + tip + u64(height) + u32(len(work_bytes)) + work_bytes + u64(outstanding) + u64(paid) + digest


def journal_value(operations):
    buf = u32(1) + u32(len(operations))
    for tag, block_hash in operations:
        if tag not in (1, 2) or len(block_hash) != 32:
            raise ValueError("journal")
        buf += bytes([tag]) + block_hash
    return buf


def reorg_journal(incumbent_work, candidate_work, disconnect, connect):
    if candidate_work < incumbent_work:
        raise ValueError("lighter branch")
    if candidate_work == incumbent_work:
        return None
    ops = [(1, item) for item in disconnect] + [(2, item) for item in connect]
    return journal_value(ops)


def transaction_record(intent, signed_id, envelope, witness):
    if len(intent) != 32 or len(signed_id) != 32 or len(envelope) != 32:
        raise ValueError("transaction identity")
    return u32(1) + intent + signed_id + envelope + u32(len(witness)) + witness


def interface_vectors(network, intent):
    program = bytes(range(20))
    script = lock_script(1, program)
    public = b"\x04" + bytes([0x11]) * 64
    descriptor = classical_descriptor(public)
    signature = bytes([0x22]) * 64
    witness = historical_witness(descriptor, signature)
    tip = bytes([0x11]) * 32
    data_body = bytes([0x55]) * 32
    if lock_script(2, data_body)[5:7] != b"\x00\x02":
        raise ValueError("data kind")
    coin = utxo_value(1000000, 1, 1, script)
    utxos = [(intent, 0, 1000000, script, 1, 1)]
    preimage = diagnostic_preimage(network, tip, 1, 4, utxos, 1000005, 1000005)
    digest = hashlib.sha256(preimage).digest()
    signed_id = bytes([0x33]) * 32
    envelope = bytes([0x44]) * 32
    if signed_id == envelope or signed_id == intent:
        raise ValueError("identities collapsed")
    block_hash = bytes([0x66]) * 32
    parent_hash = bytes([0x77]) * 32
    journal = reorg_journal(4, 8, [block_hash], [parent_hash])
    if reorg_journal(4, 4, [block_hash], [parent_hash]) is not None:
        raise ValueError("equal work replaced the tip")
    created = [(intent, 0)]
    if any(index == 1 for _, index in created):
        raise ValueError("data output was renumbered into the utxo set")
    return {
        "outpoint": outpoint(intent, 0),
        "monetary_u64": u64(1000000),
        "lock_legacy": script,
        "utxo_value": coin,
        "descriptor_classical": descriptor,
        "descriptor_commitment": descriptor_commitment(descriptor),
        "historical_witness": witness,
        "undo": undo_value([(intent, 0, coin)], created),
        "diagnostic_preimage": preimage,
        "diagnostic_digest": digest,
        "generation": generation_value(tip, 1, 4, 1000005, 1000005, digest),
        "journal_heavier": journal,
        "transaction_record": transaction_record(intent, signed_id, envelope, witness),
    }


def main():
    network = bytes.fromhex("cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c")
    other = bytes(32)
    intent = bytes.fromhex("9a438f58bdced518149f2703e746560e4c746c685a0980f1a8fc000e62117313")
    vectors = {
        "block_height_0": key(network, 1, (0).to_bytes(8, "big")),
        "utxo": key(network, 5, intent + (0).to_bytes(4, "big")),
        "generation": key(network, 7, b""),
        "other_network_rejected": key(other, 7, b""),
    }
    # A schema-1 looking prefix must not be accepted as schema 2.
    if vectors["generation"].startswith(b"adrenochain-schema-1"):
        print("SCHEMA_PREFIX_FAIL")
        return 1
    if vectors["generation"][: len(NAMESPACE)] != NAMESPACE:
        print("SCHEMA_PREFIX_FAIL")
        return 1
    if vectors["utxo"][len(NAMESPACE) + 1 : len(NAMESPACE) + 33] != network:
        print("NETWORK_BINDING_FAIL")
        return 1
    if vectors["generation"] == vectors["other_network_rejected"]:
        print("NETWORK_ISOLATION_FAIL")
        return 1
    digest = hashlib.sha256(b"".join(vectors[name] for name in sorted(vectors))).hexdigest()
    if digest != "04e8167d80cf6bd74c36622c6d7cbc8056f27d843e40647d15cc71e1ac589af3":
        print("VECTOR_DIGEST_CHANGED", digest)
        return 1
    interfaces = interface_vectors(network, intent)
    interface_digest = hashlib.sha256(b"".join(interfaces[name] for name in sorted(interfaces))).hexdigest()
    print("SCHEMA2_VECTORS_OK")
    print("VECTOR_DIGEST", digest)
    print("INTERFACE_DIGEST", interface_digest)
    print("IMPLEMENTATION_NOT_PRESENT")
    print("MIGRATION_NOT_PERFORMED")
    print("STORAGE_NOT_EXECUTED")
    for name in sorted(vectors):
        print(name, vectors[name].hex())
    for name in sorted(interfaces):
        print("interface", name, interfaces[name].hex())
    return 0


if __name__ == "__main__":
    sys.exit(main())
