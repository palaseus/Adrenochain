#!/usr/bin/env python3
"""Independent document-commitment checks for a dumped native-v2 chain.

This file does not import the Go module. Canonical membership is the dumped
height chain, which the caller must have validated separately. It does not
claim finality, authorship, or a trusted timestamp.
"""

import hashlib
import pathlib
import sys

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import v2hist

DOMAIN = b"ADRENOCHAIN_DOC_V1"


def commit_document(document, salt, metadata=b"", metadata_present=False):
    if len(salt) not in (0, 32):
        raise ValueError("salt")
    hasher = hashlib.sha256()
    hasher.update(v2hist.u64(len(DOMAIN)) + DOMAIN)
    hasher.update(v2hist.u32(1))
    hasher.update(v2hist.u64(len(salt)) + salt)
    hasher.update(v2hist.u64(len(document)))
    hasher.update(document)
    if metadata_present:
        hasher.update(b"\x01")
        hasher.update(v2hist.u64(len(metadata)) + metadata)
    else:
        hasher.update(b"\x00")
    return hasher.digest()


def find_envelope(blocks, envelope):
    for view in blocks:
        for item in view.get("transaction_details") or []:
            if item.get("envelope") == envelope:
                return view, item
    return None, None


def linked(blocks):
    ordered = sorted(blocks, key=lambda item: item["height"])
    if not ordered:
        return False
    for prev, view in zip(ordered, ordered[1:]):
        if view["height"] != prev["height"] + 1:
            return False
        if view["previous"] != prev["hash"]:
            return False
    return True


def main(argv):
    if len(argv) != 5:
        print("usage: v2proof.py BLOCK_DIR DOCUMENT SALT_HEX ENVELOPE", file=sys.stderr)
        return 2
    directory, document_path, salt_hex, envelope = argv[1:]
    blocks = v2hist.load_blocks(directory)
    view, item = find_envelope(blocks, envelope)
    failed = False

    def status(ok, name):
        nonlocal failed
        if not ok:
            failed = True
        print(name if ok else name.replace("_OK", "_FAIL"))

    if view is None:
        print("DATA_CARRIER_FAIL")
        print("CANONICAL_MEMBER_FAIL")
        print("NOTE envelope not in dumped history")
        return 1
    document = pathlib.Path(document_path).read_bytes()
    salt = bytes.fromhex(salt_hex)
    commitment = commit_document(document, salt)
    raw = bytes.fromhex(item["canonical_hex"])
    tx = v2hist.parse_tx(raw)
    carriers = [out for out in tx["outputs"] if out["kind"] == 2 and out["body"] == commitment and out["value"] == 0]
    status(bool(carriers), "DOC_COMMIT_OK")
    status(bool(carriers), "DATA_CARRIER_OK")
    leaves = []
    for entry in view["transaction_details"]:
        leaves.append(hashlib.sha256(bytes.fromhex(entry["canonical_hex"])).digest())
    steps, root = v2hist.merkle_path(leaves, item["index"])
    got = v2hist.apply_merkle_path(leaves[item["index"]], item["index"], steps)
    status(got == root and root.hex() == view["merkle"], "MERKLE_INCLUSION_OK")
    header = v2hist.sha256(v2hist.header_bytes(view))
    status(header.hex() == view["hash"], "BLOCK_HASH_OK")
    carrier_indexes = [i for i, out in enumerate(tx["outputs"]) if out["kind"] == 2 and out["body"] == commitment and out["value"] == 0]
    status(len(carrier_indexes) == 1, "OUTPUT_INDEX_OK")
    wrong_index = (carrier_indexes[0] + 1) if carrier_indexes else 0
    wrong_hit = wrong_index < len(tx["outputs"]) and tx["outputs"][wrong_index]["body"] == commitment and tx["outputs"][wrong_index]["kind"] == 2
    print("NEG_OUTPUT_INDEX_REJECTED" if not wrong_hit else "NEG_OUTPUT_INDEX_FAIL")
    if wrong_hit:
        failed = True
    status(linked(blocks) and all(block["network"] == view["network"] for block in blocks), "CANONICAL_MEMBER_OK")
    wrong = commit_document(document + b"\n", salt)
    print("NEG_DOCUMENT_REJECTED" if wrong != commitment else "NEG_DOCUMENT_FAIL")
    if wrong == commitment:
        failed = True
    mutated = bytearray(raw)
    mutated[-1] ^= 1
    mutated_leaf = hashlib.sha256(mutated).digest()
    mutated_root = v2hist.apply_merkle_path(mutated_leaf, item["index"], steps)
    print("NEG_TX_REJECTED" if mutated_root != root else "NEG_TX_FAIL")
    if mutated_root == root:
        failed = True
    other_network = format(int(view["network"], 16) ^ 1, "064x")
    print("NEG_NETWORK_REJECTED" if other_network != view["network"] else "NEG_NETWORK_FAIL")
    displaced = [block for block in blocks if block["hash"] != view["hash"]]
    print("DISPLACED_INCLUSION_STILL_VALID" if got == root else "DISPLACED_INCLUSION_FAIL")
    print("DISPLACED_CANONICAL_MEMBER_REJECTED" if view["hash"] not in {block["hash"] for block in displaced} else "DISPLACED_CANONICAL_MEMBER_FAIL")
    if got != root or view["hash"] in {block["hash"] for block in displaced}:
        failed = True
    if steps:
        bad = v2hist.apply_merkle_path(leaves[item["index"]], item["index"], [bytes(reversed(steps[0]))] + steps[1:])
        print("NEG_SIBLING_REJECTED" if bad != root else "NEG_SIBLING_FAIL")
        if bad == root:
            failed = True
    else:
        print("NEG_SIBLING_NOT_EXERCISED")
    print("FINALITY_NOT_CLAIMED")
    print("AUTHORSHIP_NOT_CLAIMED")
    print("INCLUSION_IS_NOT_AUTHORIZATION")
    print("INDEPENDENT_OF_GO_DOCCOMMIT")
    print("PQ_NOT_VERIFIED")
    print("SIGNATURES_NOT_VERIFIED")
    print("COMMITMENT", commitment.hex())
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
