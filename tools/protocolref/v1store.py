#!/usr/bin/env python3
"""Walk a stopped V1 file store without calling the Go node.

Height 0 is the locally constructed genesis: nonce 0, difficulty 1, Unix
time 1231006505. Later blocks must meet proof of work. This is the XIII
baseline rule. It is not the XXII-B configured-genesis check, and it does
not verify signatures.
"""

import base64
import datetime
import hashlib
import json
import shutil
import sys
from pathlib import Path

GENESIS_UNIX = 1231006505
GENESIS_ALLOCATION = 5
SUBSIDY = 1000000


def u32(value):
    return int(value).to_bytes(4, "big")


def u64(value):
    return int(value).to_bytes(8, "big")


def prefixed(value):
    raw = value if isinstance(value, bytes) else bytes(value)
    return u64(len(raw)) + raw


def b64(value):
    if not value:
        return b""
    return base64.b64decode(value)


def header_bytes(header):
    unix = header_unix(header.get("Timestamp") or "")
    return (
        prefixed(b"ADRENOCHAIN_BLOCK_V1")
        + u32(header["Version"])
        + prefixed(b64(header["PrevBlockHash"]))
        + prefixed(b64(header["MerkleRoot"]))
        + u64(unix)
        + u64(header["Difficulty"])
        + u64(header["Nonce"])
        + u64(header["Height"])
    )


def header_unix(stamp):
    # Go emits RFC3339. Only Unix seconds are part of the header hash.
    parsed = datetime.datetime.fromisoformat(stamp)
    if parsed.utcoffset() is None:
        raise ValueError("header timestamp must include an RFC3339 offset")
    return int(parsed.replace(microsecond=0).timestamp())


def tx_bytes(tx):
    buf = prefixed(b"ADRENOCHAIN_TX_V1") + u32(tx["Version"]) + u64(tx["LockTime"]) + u64(tx["Fee"])
    inputs = tx.get("Inputs") or []
    buf += u64(len(inputs))
    for item in inputs:
        if item is None:
            buf += b"\x00"
            continue
        buf += b"\x01" + prefixed(b64(item.get("PrevTxHash"))) + u32(item["PrevTxIndex"]) + prefixed(b64(item.get("ScriptSig"))) + u32(item["Sequence"])
    outputs = tx.get("Outputs") or []
    buf += u64(len(outputs))
    for item in outputs:
        if item is None:
            buf += b"\x00"
            continue
        buf += b"\x01" + u64(item["Value"]) + prefixed(b64(item.get("ScriptPubKey")))
    return buf


def merkle(transactions):
    if not transactions:
        return hashlib.sha256(b"").digest()
    level = [hashlib.sha256(tx_bytes(tx)).digest() for tx in transactions]
    while len(level) > 1:
        for i in range(0, len(level) - 1, 2):
            if level[i] == level[i + 1]:
                raise ValueError("ambiguous merkle pair")
        if len(level) % 2 == 1:
            level.append(level[-1])
        nxt = []
        for i in range(0, len(level), 2):
            nxt.append(hashlib.sha256(level[i] + level[i + 1]).digest())
        level = nxt
    return level[0]


def block_hash(block):
    return hashlib.sha256(header_bytes(block["Header"])).digest()


def pow_met(digest, difficulty):
    if not 1 <= int(difficulty) <= 256:
        return False
    return int.from_bytes(digest, "big") < (1 << (256 - int(difficulty)))


def load_chain(directory):
    state = json.loads((Path(directory) / "chainstate").read_text())
    tip = b64(state["best_block_hash"])
    blocks = []
    seen = set()
    while True:
        name = tip.hex()
        if name in seen:
            raise ValueError("cyclic history")
        seen.add(name)
        path = Path(directory) / name
        block = json.loads(path.read_text())
        digest = block_hash(block)
        if digest != tip:
            raise ValueError("block file %s does not match its header hash" % name)
        root = merkle(block.get("Transactions") or [])
        if root != b64(block["Header"]["MerkleRoot"]):
            raise ValueError("merkle mismatch at %s" % name)
        blocks.append((digest, block))
        if int(block["Header"]["Height"]) == 0:
            break
        tip = b64(block["Header"]["PrevBlockHash"])
    blocks.reverse()
    return state, blocks


def account(blocks):
    work = 0
    issued = 0
    for height, (digest, block) in enumerate(blocks):
        header = block["Header"]
        if int(header["Height"]) != height:
            raise ValueError("height discontinuity")
        if height == 0:
            if int(header["Nonce"]) != 0 or int(header["Difficulty"]) != 1 or header_unix(header["Timestamp"]) != GENESIS_UNIX:
                raise ValueError("genesis template mismatch")
            if len(b64(header["PrevBlockHash"])) != 32:
                raise ValueError("genesis parent is not 32 bytes")
        elif not pow_met(digest, header["Difficulty"]):
            raise ValueError("proof of work failed at height %s" % height)
        txs = block.get("Transactions") or []
        if not txs or txs[0].get("Inputs"):
            raise ValueError("missing coinbase at height %s" % height)
        paid = sum(int(item["Value"]) for item in txs[0]["Outputs"])
        subsidy = GENESIS_ALLOCATION if height == 0 else SUBSIDY
        if paid != subsidy:
            raise ValueError("coinbase %s != subsidy %s at height %s" % (paid, subsidy, height))
        issued += subsidy
        difficulty = int(header["Difficulty"])
        work += 1 << difficulty
        if height > 0:
            parent = blocks[height - 1][0]
            if b64(header["PrevBlockHash"]) != parent:
                raise ValueError("parent link broken at height %s" % height)
    return {"height": len(blocks) - 1, "tip": blocks[-1][0].hex(), "work": work, "issued": issued, "blocks": len(blocks)}


def reconcile(server, receiver):
    left = account(load_chain(server)[1])
    right = account(load_chain(receiver)[1])
    if left != right:
        raise ValueError("server and receiver histories differ: %s %s" % (left, right))
    print("V1_STORE_AGREE")
    print("TIP", left["tip"])
    print("HEIGHT", left["height"])
    print("WORK", left["work"])
    print("ISSUED", left["issued"])
    print("POW_HEIGHT0_LOCAL_GENESIS")
    print("SIGNATURES_NOT_VERIFIED")
    print("GO_VALIDATION_NOT_CALLED")
    return left


def write_block(directory, block):
    digest = block_hash(block)
    (directory / digest.hex()).write_text(json.dumps(block))
    return digest


def fixture_block(height, parent, nonce, value, script):
    tx = {
        "Version": 1,
        "Inputs": [],
        "Outputs": [{"Value": value, "ScriptPubKey": base64.b64encode(script).decode()}],
        "LockTime": height,
        "Fee": 0,
        "Hash": "",
    }
    tx["Hash"] = base64.b64encode(hashlib.sha256(tx_bytes(tx)).digest()).decode()
    header = {
        "Version": 1,
        "PrevBlockHash": base64.b64encode(parent).decode(),
        "MerkleRoot": base64.b64encode(merkle([tx])).decode(),
        "Timestamp": "2009-01-03T18:15:05Z" if height == 0 else "2009-01-03T18:15:15Z",
        "Difficulty": 1,
        "Nonce": nonce,
        "Height": height,
    }
    return {"Header": header, "Transactions": [tx], "MerkleRoot": header["MerkleRoot"]}


def self_test(directory):
    directory.mkdir(parents=True)
    script = b"syncqualify"
    genesis = fixture_block(0, bytes(32), 0, GENESIS_ALLOCATION, script)
    digest = block_hash(genesis)
    nonce = 0
    child = None
    while True:
        child = fixture_block(1, digest, nonce, SUBSIDY, script)
        if pow_met(block_hash(child), 1):
            break
        nonce += 1
        if nonce > 64:
            raise RuntimeError("difficulty-1 search exceeded 64 hashes")
    tip = write_block(directory, child)
    write_block(directory, genesis)
    (directory / "chainstate").write_text(json.dumps({
        "best_block_hash": base64.b64encode(tip).decode(),
        "height": 1,
    }))
    other = directory.parent / (directory.name + "-copy")
    if other.exists():
        shutil.rmtree(other)
    shutil.copytree(directory, other)
    got = reconcile(directory, other)
    if got["height"] != 1 or got["issued"] != GENESIS_ALLOCATION + SUBSIDY or got["work"] != 4:
        raise RuntimeError("self-test accounting %s" % got)
    bad = json.loads((directory / tip.hex()).read_text())
    bad_nonce = int(bad["Header"]["Nonce"]) + 1
    while pow_met(block_hash({"Header": {**bad["Header"], "Nonce": bad_nonce}, "Transactions": bad["Transactions"]}), 1):
        bad_nonce += 1
        if bad_nonce > int(bad["Header"]["Nonce"]) + 64:
            raise RuntimeError("could not find a failing nonce")
    bad["Header"]["Nonce"] = bad_nonce
    moved = directory.parent / (directory.name + "-bad")
    if moved.exists():
        shutil.rmtree(moved)
    shutil.copytree(directory, moved)
    renamed = block_hash(bad)
    (moved / renamed.hex()).write_text(json.dumps(bad))
    (moved / "chainstate").write_text(json.dumps({
        "best_block_hash": base64.b64encode(renamed).decode(),
        "height": 1,
    }))
    try:
        account(load_chain(moved)[1])
    except ValueError as exc:
        if "proof of work" not in str(exc):
            raise
        print("POW_NEGATIVE_OK")
    else:
        raise RuntimeError("mutated nonce was accepted")
    print("V1_STORE_SELF_TEST_OK")
    print("NATIVE_SYNC_NOT_RUN")


def main(argv):
    if len(argv) == 2 and argv[1] == "self-test":
        root = Path("/tmp/adreno-xxii-b-v1store-selftest")
        if root.exists():
            shutil.rmtree(root)
        try:
            self_test(root / "a")
        finally:
            if root.exists():
                shutil.rmtree(root)
        return 0
    if len(argv) != 3:
        print("usage: v1store.py self-test | v1store.py SERVER_DIR RECEIVER_DIR", file=sys.stderr)
        return 2
    for path in argv[1:]:
        if "adreno-tx-endurance" in path or "sM9lKh" in path:
            print("refusing endurance path", file=sys.stderr)
            return 2
    reconcile(argv[1], argv[2])
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main(sys.argv))
    except (OSError, ValueError, KeyError, json.JSONDecodeError) as exc:
        print("V1_STORE_FAIL", exc, file=sys.stderr)
        sys.exit(1)
