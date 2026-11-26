#!/usr/bin/env python3
"""Independent document-commitment verifier.

This file does not import the Go module or the native protocol reference.
It recomputes version-1 commitments, document-set proofs, transaction
inclusion paths, and proof-bundle outcomes from frozen inputs.
"""

import argparse
import hashlib
import json
import sys

DOMAIN = b"ADRENOCHAIN_DOC_V1"
LEAF = b"ADRENOCHAIN_DOC_LEAF_V1"
NODE = b"ADRENOCHAIN_DOC_NODE_V1"
PROOF = b"ADRENOCHAIN_DOC_PROOF_V1"
BLOCK = b"ADRENOCHAIN_BLOCK_V1"
SIG = b"ADRENOCHAIN_DOC_SIG_V1"
VERSION = 1
SALT = 32
MAX_DOC = 32 * 1024 * 1024
MAX_META = 1024
MAX_LEAVES = 1024
MAX_STEPS = 32
MAX_TX = 1 << 20
MAX_BUNDLE = 64 * 1024
MAX_HEADERS = 32
MAX_TX_CANON = 48 * 1024
FLAG_BATCH = 1
FLAG_CHAIN = 2
FLAG_LINK = 4


class Reject(Exception):
    pass


def sha256(data):
    return hashlib.sha256(data).digest()


def u32(n):
    return int(n).to_bytes(4, "big")


def u64(n):
    return int(n).to_bytes(8, "big")


def pref(data):
    return u64(len(data)) + data


def commit(document, salt, metadata, present):
    if salt is None:
        salt = b""
    if metadata is None:
        metadata = b""
    if len(document) > MAX_DOC:
        raise Reject("document")
    if len(salt) not in (0, SALT):
        raise Reject("salt")
    if present:
        if len(metadata) > MAX_META:
            raise Reject("metadata")
    elif len(metadata) != 0:
        raise Reject("metadata")
    body = pref(DOMAIN) + u32(VERSION) + pref(salt) + u64(len(document)) + document
    if present:
        body += b"\x01" + pref(metadata)
    else:
        body += b"\x00"
    return sha256(body)


def leaf(commitment):
    if len(commitment) != 32:
        raise Reject("commitment")
    return sha256(pref(LEAF) + u32(VERSION) + commitment)


def node(left, right):
    if len(left) != 32 or len(right) != 32:
        raise Reject("node")
    return sha256(pref(NODE) + left + right)


def document_levels(commitments):
    if not commitments or len(commitments) > MAX_LEAVES:
        raise Reject("set")
    seen = set()
    level = []
    for item in commitments:
        if len(item) != 32 or item in seen:
            raise Reject("commitment")
        seen.add(item)
        level.append(leaf(item))
    return level


def fold_document(level):
    nxt = []
    i = 0
    while i < len(level):
        if i + 1 == len(level):
            nxt.append(level[i])
            break
        nxt.append(node(level[i], level[i + 1]))
        i += 2
    return nxt


def document_proof(commitments, index):
    level = document_levels(commitments)
    if index < 0 or index >= len(level):
        raise Reject("index")
    steps = []
    while len(level) > 1:
        if index == len(level) - 1 and len(level) % 2 == 1:
            index = (len(level) - 1) // 2
        else:
            sibling = level[index + 1] if index % 2 == 0 else level[index - 1]
            steps.append(sibling)
            index //= 2
        level = fold_document(level)
    if len(steps) > MAX_STEPS:
        raise Reject("steps")
    return steps, level[0]


def verify_document(commitment, index, count, steps, root):
    if len(commitment) != 32 or len(root) != 32:
        raise Reject("length")
    if count < 1 or count > MAX_LEAVES or index < 0 or index >= count or len(steps) > MAX_STEPS:
        raise Reject("position")
    for step in steps:
        if len(step) != 32:
            raise Reject("sibling")
    got = leaf(commitment)
    used = 0
    width = count
    while width > 1:
        if index == width - 1 and width % 2 == 1:
            index = (width - 1) // 2
            width = (width + 1) // 2
            continue
        if used >= len(steps):
            raise Reject("truncated")
        sib = steps[used]
        used += 1
        got = node(got, sib) if index % 2 == 0 else node(sib, got)
        index //= 2
        width = (width + 1) // 2
    if used != len(steps) or index != 0 or got != root:
        raise Reject("path")


def tx_root(leaves):
    if len(leaves) > MAX_TX:
        raise Reject("tx")
    if not leaves:
        return sha256(b"")
    level = []
    for leaf_hash in leaves:
        if len(leaf_hash) != 32:
            raise Reject("tx")
        level.append(leaf_hash)
    while len(level) > 1:
        for i in range(0, len(level) - 1, 2):
            if level[i] == level[i + 1]:
                raise Reject("pair")
        if len(level) % 2 == 1:
            level.append(level[-1])
        level = [sha256(level[i] + level[i + 1]) for i in range(0, len(level), 2)]
    return level[0]


def tx_proof(leaves, index):
    if not leaves or len(leaves) > MAX_TX or index < 0 or index >= len(leaves):
        raise Reject("tx")
    level = []
    for leaf_hash in leaves:
        if len(leaf_hash) != 32:
            raise Reject("tx")
        level.append(leaf_hash)
    steps = []
    while len(level) > 1:
        for i in range(0, len(level) - 1, 2):
            if level[i] == level[i + 1]:
                raise Reject("pair")
        n = len(level)
        if index == n - 1 and n % 2 == 1:
            index //= 2
        else:
            sibling = level[index + 1] if index % 2 == 0 else level[index - 1]
            steps.append(sibling)
            index //= 2
        if n % 2 == 1:
            level.append(level[-1])
        level = [sha256(level[i] + level[i + 1]) for i in range(0, len(level), 2)]
    if len(steps) > MAX_STEPS:
        raise Reject("steps")
    return steps, level[0]


def verify_tx(leaf_hash, index, count, steps, root):
    if len(leaf_hash) != 32 or len(root) != 32:
        raise Reject("length")
    if count < 1 or count > MAX_TX or index < 0 or index >= count or len(steps) > MAX_STEPS:
        raise Reject("position")
    for step in steps:
        if len(step) != 32:
            raise Reject("sibling")
    node_hash = leaf_hash
    used = 0
    width = count
    while width > 1:
        if index == width - 1 and width % 2 == 1:
            node_hash = sha256(node_hash + node_hash)
            index //= 2
            width = (width + 1) // 2
            continue
        if used >= len(steps):
            raise Reject("truncated")
        sib = steps[used]
        used += 1
        if node_hash == sib:
            raise Reject("pair")
        node_hash = sha256(node_hash + sib) if index % 2 == 0 else sha256(sib + node_hash)
        index //= 2
        width = (width + 1) // 2
    if used != len(steps) or index != 0 or node_hash != root:
        raise Reject("path")


def header_bytes(header):
    return (
        pref(BLOCK)
        + u32(header["version"])
        + pref(header["prev"])
        + pref(header["merkle"])
        + u64(header["unix"])
        + u64(header["difficulty"])
        + u64(header["nonce"])
        + u64(header["height"])
    )


def header_hash(header):
    return sha256(header_bytes(header))


class Reader:
    def __init__(self, raw):
        self.raw = raw
        self.i = 0

    def exact(self, n):
        if n < 0 or self.i + n > len(self.raw):
            raise Reject("short")
        part = self.raw[self.i : self.i + n]
        self.i += n
        return part

    def u8(self):
        return self.exact(1)[0]

    def u16(self):
        return int.from_bytes(self.exact(2), "big")

    def u32(self):
        return int.from_bytes(self.exact(4), "big")

    def u64(self):
        return int.from_bytes(self.exact(8), "big")

    def done(self):
        if self.i != len(self.raw):
            raise Reject("trailing")


def read_header(r):
    return {
        "version": r.u32(),
        "prev": r.exact(32),
        "merkle": r.exact(32),
        "unix": r.u64(),
        "difficulty": r.u64(),
        "nonce": r.u64(),
        "height": r.u64(),
    }


def parse_bundle(raw):
    if not raw or len(raw) > MAX_BUNDLE:
        raise Reject("length")
    r = Reader(raw)
    if r.u64() != len(PROOF) or r.exact(len(PROOF)) != PROOF or r.u32() != VERSION:
        raise Reject("domain")
    bundle = {"network": r.exact(32), "commitment": r.exact(32)}
    flags = r.u8()
    if flags & ~(FLAG_BATCH | FLAG_CHAIN | FLAG_LINK):
        raise Reject("flags")
    if flags & FLAG_LINK and not flags & FLAG_CHAIN:
        raise Reject("link")
    if not flags & (FLAG_BATCH | FLAG_CHAIN):
        raise Reject("empty")
    if flags & FLAG_BATCH:
        count, index = r.u32(), r.u32()
        nsteps = r.u16()
        if count == 0 or count > MAX_LEAVES or index >= count or nsteps > MAX_STEPS:
            raise Reject("batch")
        steps = [r.exact(32) for _ in range(nsteps)]
        bundle["batch"] = {"count": count, "index": index, "steps": steps, "root": r.exact(32)}
    if flags & FLAG_CHAIN:
        tx_index, tx_count = r.u32(), r.u32()
        nsteps = r.u16()
        if tx_count == 0 or tx_count > MAX_TX or tx_index >= tx_count or nsteps > MAX_STEPS:
            raise Reject("chain")
        steps = [r.exact(32) for _ in range(nsteps)]
        clen = r.u32()
        if clen == 0 or clen > MAX_TX_CANON:
            raise Reject("canon")
        bundle["chain"] = {
            "index": tx_index,
            "count": tx_count,
            "steps": steps,
            "canonical": r.exact(clen),
            "header": read_header(r),
        }
    if flags & FLAG_LINK:
        n = r.u16()
        if n == 0 or n > MAX_HEADERS:
            raise Reject("headers")
        bundle["ancestors"] = [read_header(r) for _ in range(n)]
    r.done()
    return bundle


def link_headers(first, ancestors):
    prev_hash = first["prev"]
    prev_height = first["height"]
    for header in ancestors:
        if header_hash(header) != prev_hash:
            raise Reject("link")
        if header["height"] >= prev_height or header["height"] + 1 != prev_height:
            raise Reject("height")
        prev_hash = header["prev"]
        prev_height = header["height"]


def blank_report():
    return {
        "document_commitment": "absent",
        "batch_inclusion": "absent",
        "transaction_binding": "not_anchored",
        "block_inclusion": "absent",
        "header_link": "absent",
        "genesis_reached": False,
        "canonical_membership": "not_claimed",
        "depth": "not_applicable",
        "confirmations": -1,
        "finality": "not_claimed",
    }


def verify(document, salt, metadata, present, bundle, history, minimum):
    report = blank_report()
    try:
        parsed = parse_bundle(bundle)
    except Reject:
        for key in (
            "document_commitment",
            "batch_inclusion",
            "transaction_binding",
            "block_inclusion",
            "header_link",
        ):
            report[key] = "invalid"
        return report, False
    try:
        got = commit(document, salt, metadata, present)
        report["document_commitment"] = "valid" if got == parsed["commitment"] else "invalid"
    except Reject:
        report["document_commitment"] = "invalid"
    if "batch" in parsed:
        try:
            batch = parsed["batch"]
            verify_document(parsed["commitment"], batch["index"], batch["count"], batch["steps"], batch["root"])
            report["batch_inclusion"] = "valid"
        except Reject:
            report["batch_inclusion"] = "invalid"
    have_block = False
    block_hash = None
    if "chain" in parsed:
        chain = parsed["chain"]
        try:
            leaf_hash = sha256(chain["canonical"])
            verify_tx(leaf_hash, chain["index"], chain["count"], chain["steps"], chain["header"]["merkle"])
            report["block_inclusion"] = "valid"
            report["transaction_binding"] = "not_anchored"
            have_block = True
            block_hash = header_hash(chain["header"])
        except Reject:
            report["block_inclusion"] = "invalid"
            report["transaction_binding"] = "invalid"
    ancestors = parsed.get("ancestors") or []
    if ancestors:
        if not have_block:
            report["header_link"] = "invalid"
        else:
            try:
                link_headers(parsed["chain"]["header"], ancestors)
                report["header_link"] = "valid"
                last = ancestors[-1]
                report["genesis_reached"] = last["height"] == 0 and last["prev"] == parsed["network"]
            except Reject:
                report["header_link"] = "invalid"
    if history is None or not have_block:
        return report, True
    if not history.get("available"):
        report["canonical_membership"] = "unavailable"
        return report, True
    if bytes.fromhex(history.get("network") or "") != parsed["network"]:
        report["canonical_membership"] = "wrong_network"
        return report, True
    info = None
    for block in history.get("blocks") or []:
        if bytes.fromhex(block["hash"]) == block_hash:
            info = block
            break
    if info is None:
        report["canonical_membership"] = "unknown"
        return report, True
    if not info["canonical"]:
        report["canonical_membership"] = "displaced"
        return report, True
    tip = int(history["tip_height"])
    if int(info["height"]) > tip:
        report["canonical_membership"] = "unavailable"
        return report, True
    report["canonical_membership"] = "member"
    report["confirmations"] = tip - int(info["height"])
    report["depth"] = "sufficient" if report["confirmations"] >= int(minimum) else "insufficient"
    return report, True


class _Len:
    def __init__(self, n):
        self.n = n

    def __len__(self):
        return self.n


def hx(value):
    return bytes.fromhex(value or "")


def expect_equal(got, want, name):
    if got != want:
        raise SystemExit(f"{name}: got {got} want {want}")


def check(path):
    with open(path, "r", encoding="utf-8") as handle:
        file = json.load(handle)
    if file["version"] != 1:
        raise SystemExit("version")
    count = 0
    for row in file["commitments"]:
        got = commit(hx(row["document_hex"]), hx(row["salt_hex"]), hx(row["metadata_hex"]), row["metadata_present"])
        expect_equal(got.hex(), row["commitment"], row["name"])
        count += 1
    for row in file["rejects"]:
        try:
            commit(hx(row["document_hex"]), hx(row["salt_hex"]), hx(row["metadata_hex"]), row["metadata_present"])
        except Reject:
            count += 1
            continue
        raise SystemExit(row["name"])
    try:
        commit(_Len(int(file["oversize"])), b"", b"", False)
    except Reject:
        count += 1
    else:
        raise SystemExit("oversize")
    for row in file["doc_merkle"]:
        steps, root = document_proof([hx(item) for item in row["commitments"]], row["index"])
        expect_equal(root.hex(), row["root"], row["name"])
        expect_equal([step.hex() for step in steps], row.get("steps") or [], row["name"])
        count += 1
    for row in file["doc_reject"]:
        try:
            document_levels([hx(item) for item in row.get("commitments") or []])
        except Reject:
            count += 1
            continue
        raise SystemExit(row["name"])
    for row in file["tx_merkle"]:
        steps, root = tx_proof([hx(item) for item in row["leaves"]], row["index"])
        expect_equal(root.hex(), row["root"], row["name"])
        expect_equal([step.hex() for step in steps], row.get("steps") or [], row["name"])
        count += 1
    for row in file["tx_reject"]:
        try:
            tx_root([hx(item) for item in row["leaves"]])
        except Reject:
            count += 1
            continue
        raise SystemExit(row["name"])
    sig = file["sig"]
    preimage = pref(SIG) + u32(VERSION) + hx(sig["commitment"]) + hx(sig["network"])
    expect_equal(preimage.hex(), sig["preimage_hex"], "sig")
    expect_equal(sha256(preimage).hex(), sig["message"], "sig-message")
    count += 1
    for row in file["parse_reject"]:
        try:
            parse_bundle(hx(row["hex"]))
        except Reject:
            count += 1
            continue
        raise SystemExit(row["name"])
    for row in file["verify"]:
        report, ok = verify(
            hx(row["document_hex"]),
            hx(row["salt_hex"]),
            hx(row["metadata_hex"]),
            row["metadata_present"],
            hx(row["bundle_hex"]),
            row["history"],
            row["min_confirmations"],
        )
        if bool(ok) == bool(row["error"]):
            raise SystemExit(row["name"] + " error bit")
        for key, want in row["expect"].items():
            expect_equal(report[key], want, row["name"] + " " + key)
        count += 1
    last = next(row for row in file["doc_merkle"] if row["name"] == "three_last")
    three = [hx(item) for item in last["commitments"]]
    if tx_root(three) == bytes.fromhex(last["root"]):
        raise SystemExit("document tree collapsed into transaction tree")
    print(f"VECTOR_OK count={count}")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--vectors", required=True)
    args = parser.parse_args()
    check(args.vectors)


if __name__ == "__main__":
    try:
        main()
    except BrokenPipeError:
        sys.exit(1)
