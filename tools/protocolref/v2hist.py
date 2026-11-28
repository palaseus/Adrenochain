#!/usr/bin/env python3
"""Independent Native V2 historical replay.

This file does not import the Go module and does not verify ML-DSA.
A successful run never prints a complete-verification status.
"""

import hashlib
import json
import pathlib
import sys

from adreno_ref import network_digest, retarget
from txv2_ref import DUST, MAX_IN, MAX_OUT, OUT_DATA, OUT_HYBRID, OUT_LEGACY, OUT_ML
import v2auth

DOMAIN_BLOCK = b"ADRENOCHAIN_BLOCK_V1"
DOMAIN_TX = b"ADRENOCHAIN_TX_V1"
DOMAIN_INTENT = b"ADRENOCHAIN_TXID_V2"
DOMAIN_STATE = b"ADRENOCHAIN_STATE_V1"
LOCK = b"ADNV2"
LOCK_LENGTHS = {OUT_LEGACY: 20, OUT_DATA: 32, OUT_ML: 32, OUT_HYBRID: 32}
GENESIS_ALLOCATION = 5
INITIAL_SUBSIDY = 1_000_000
GENESIS_UNIX = 1231006505
NATIVE_V2_PROFILE = {"target_ns": 12_000_000_000, "interval": 2016, "min": 1, "max": 256, "factor": 2}
NATIVE_V2_NETWORK = network_digest(
    {"name": "native-v2", "genesis": GENESIS_ALLOCATION, "subsidy": INITIAL_SUBSIDY,
     "halving": 0, "max_supply": 0},
    NATIVE_V2_PROFILE,
).hex()


class Reader:
    def __init__(self, raw):
        self.raw = raw
        self.i = 0

    def take(self, n):
        if self.i + n > len(self.raw):
            raise ValueError("short encoding")
        out = self.raw[self.i : self.i + n]
        self.i += n
        return out

    def u8(self):
        return self.take(1)[0]

    def u16(self):
        return int.from_bytes(self.take(2), "big")

    def u32(self):
        return int.from_bytes(self.take(4), "big")

    def u64(self):
        return int.from_bytes(self.take(8), "big")

    def lp(self):
        return self.take(self.u64())

    def done(self):
        if self.i != len(self.raw):
            raise ValueError("trailing bytes")


def u16(n):
    return n.to_bytes(2, "big")


def u32(n):
    return n.to_bytes(4, "big")


def u64(n):
    return n.to_bytes(8, "big")


def lp(raw):
    return u64(len(raw)) + raw


def sha256(raw):
    return hashlib.sha256(raw).digest()


def header_bytes(view):
    prev = bytes.fromhex(view["previous"])
    merkle = bytes.fromhex(view["merkle"])
    return b"".join(
        (
            lp(DOMAIN_BLOCK),
            u32(view["version"]),
            lp(prev),
            lp(merkle),
            u64(view["unix"]),
            u64(view["difficulty"]),
            u64(view["nonce"]),
            u64(view["height"]),
        )
    )


def parse_tx(raw):
    r = Reader(raw)
    domain = r.lp()
    if domain != DOMAIN_TX:
        raise ValueError("transaction domain")
    version = r.u32()
    if version != 1:
        raise ValueError("unsupported transaction envelope version")
    locktime = r.u64()
    fee = r.u64()
    inputs = []
    input_count = r.u64()
    if input_count > MAX_IN:
        raise ValueError("too many transaction inputs")
    for _ in range(input_count):
        if r.u8() != 1:
            raise ValueError("nil input")
        prev = r.lp()
        index = r.u32()
        script = r.lp()
        sequence = r.u32()
        inputs.append({"prev": prev, "index": index, "script": script, "sequence": sequence})
    outputs = []
    output_count = r.u64()
    if not 1 <= output_count <= MAX_OUT:
        raise ValueError("transaction output count is out of range")
    for _ in range(output_count):
        if r.u8() != 1:
            raise ValueError("nil output")
        value = r.u64()
        script = r.lp()
        if not script.startswith(LOCK) or len(script) < len(LOCK) + 2:
            raise ValueError("output is not an ADNV2 lock")
        kind = int.from_bytes(script[len(LOCK) : len(LOCK) + 2], "big")
        body = script[len(LOCK) + 2 :]
        if len(body) != LOCK_LENGTHS.get(kind):
            raise ValueError("unsupported output type or lock length")
        if kind == OUT_DATA and value != 0:
            raise ValueError("nonzero data output")
        if kind != OUT_DATA and inputs and value < DUST:
            raise ValueError("spendable output below dust threshold")
        outputs.append({"kind": kind, "value": value, "body": body, "script": script})
    r.done()
    return {"version": version, "locktime": locktime, "fee": fee, "inputs": inputs, "outputs": outputs}


def intent_id(tx, network):
    parts = [lp(DOMAIN_INTENT), u32(2), network, u64(tx["locktime"]), u64(tx["fee"]), u32(len(tx["inputs"]))]
    for inp in tx["inputs"]:
        if len(inp["prev"]) != 32:
            raise ValueError("previous output is not 32 bytes")
        parts.extend((inp["prev"], u32(inp["index"]), u32(inp["sequence"])))
    parts.append(u32(len(tx["outputs"])))
    for out in tx["outputs"]:
        parts.extend((u16(out["kind"]), u64(out["value"]), out["body"]))
    return sha256(b"".join(parts))


def merkle_root(leaves):
    if not leaves:
        return sha256(b"")
    level = [leaf[:] for leaf in leaves]
    while len(level) > 1:
        for i in range(0, len(level) - 1, 2):
            if level[i] == level[i + 1]:
                raise ValueError("ambiguous merkle pair")
        if len(level) % 2 == 1:
            level.append(level[-1])
        nxt = []
        for i in range(0, len(level), 2):
            nxt.append(sha256(level[i] + level[i + 1]))
        level = nxt
    return level[0]


def merkle_path(leaves, index):
    if index < 0 or index >= len(leaves):
        raise ValueError("leaf index")
    level = [leaf[:] for leaf in leaves]
    idx = index
    steps = []
    while len(level) > 1:
        for i in range(0, len(level) - 1, 2):
            if level[i] == level[i + 1]:
                raise ValueError("ambiguous merkle pair")
        if len(level) % 2 == 1:
            level.append(level[-1])
        steps.append(level[idx ^ 1])
        nxt = []
        for i in range(0, len(level), 2):
            nxt.append(sha256(level[i] + level[i + 1]))
        level = nxt
        idx //= 2
    return steps, level[0]


def apply_merkle_path(leaf, index, steps):
    acc = leaf
    idx = index
    for sibling in steps:
        if idx % 2 == 0:
            acc = sha256(acc + sibling)
        else:
            acc = sha256(sibling + acc)
        idx //= 2
    return acc


def pow_met(digest, difficulty):
    if difficulty < 1 or difficulty > 256 or len(digest) != 32:
        return False
    target = 1 << (256 - difficulty)
    return int.from_bytes(digest, "big") < target


def work_bytes(value):
    if value == 0:
        return b""
    length = (value.bit_length() + 7) // 8
    return value.to_bytes(length, "big")


def state_digest(network, tip, height, work, utxos, outstanding, paid):
    ordered = sorted(utxos, key=lambda item: (item["txid"], item["index"]))
    # encodeDiagnosticState length-prefixes the domain with u32, not u64.
    parts = [
        u32(len(DOMAIN_STATE)) + DOMAIN_STATE,
        u32(1),
        network,
        tip,
        u64(height),
        u32(len(work_bytes(work))),
        work_bytes(work),
        u64(len(ordered)),
    ]
    prev = None
    for item in ordered:
        key = (item["txid"], item["index"])
        if prev is not None and key <= prev:
            raise ValueError("utxo order")
        prev = key
        parts.extend(
            (
                u32(len(item["txid"])),
                item["txid"],
                u32(item["index"]),
                u64(item["value"]),
                u32(len(item["script"])),
                item["script"],
                bytes([1 if item["coinbase"] else 0]),
                u64(item["height"]),
            )
        )
    parts.extend((u64(outstanding), u64(paid)))
    return sha256(b"".join(parts))


def load_blocks(directory):
    blocks = []
    for path in sorted(pathlib.Path(directory).glob("block-*.json")):
        blocks.append(json.loads(path.read_text()))
    blocks.sort(key=lambda item: item["height"])
    return blocks


def secp_material(witness):
    if witness["kind"] == 1:
        return witness["pub"], witness["sig"]
    for alg, public in witness["keys"]:
        if alg == v2auth.ALG_SECP:
            signature = next(sig for sig_alg, sig in witness["sigs"] if sig_alg == alg)
            return public, signature
    raise ValueError("no classical signature")


def note_spend(tx, index, prev, network):
    try:
        return v2auth.verify_input(tx, index, prev, network)
    except ValueError as exc:
        return "WITNESS_FAIL %s" % exc


def genesis_faults(view):
    faults = []
    if view.get("version") != 1:
        faults.append("version")
    if view.get("unix") != GENESIS_UNIX:
        faults.append("timestamp")
    if view.get("nonce") != 0:
        faults.append("nonce")
    if view.get("difficulty") != 1:
        faults.append("difficulty")
    if view.get("height") != 0:
        faults.append("height")
    try:
        previous = bytes.fromhex(view["previous"])
        network = bytes.fromhex(view["network"])
    except (KeyError, ValueError):
        faults.append("parent")
        return faults
    if previous != network or len(network) != 32:
        faults.append("parent")
    if network.hex() != NATIVE_V2_NETWORK:
        faults.append("native-v2 network digest")
    return faults


def expected_difficulty(parent, anchor=None):
    if anchor is None:
        return parent["difficulty"]
    profile = NATIVE_V2_PROFILE
    actual_ns = max(1, parent["unix"] - anchor["unix"]) * 1_000_000_000
    expected_ns = (profile["interval"] - 1) * profile["target_ns"]
    return retarget(parent["difficulty"], actual_ns, expected_ns,
                    profile["min"], profile["max"], profile["factor"])


def replay(directory, expected_script=None, pq_export=None):
    blocks = load_blocks(directory)
    if not blocks:
        raise SystemExit("no blocks")
    diag_path = pathlib.Path(directory) / "diagnostic.json"
    diag = None
    if diag_path.exists():
        diag = json.loads(diag_path.read_text())
        if not isinstance(diag, dict):
            raise ValueError("node diagnostic must be a JSON object")
    utxos = {}
    paid = 0
    work = 0
    encoding = True
    block_hash_ok = True
    monetary = True
    pow_ok = True
    header_rules_ok = True
    genesis_ok = False
    genesis_script_ok = False
    difficulty_ok = True
    retarget_seen = False
    classical = "NOT_EXERCISED"
    hybrid = "NOT_EXERCISED"
    pq_present = False
    pq_rows = []
    classical_negatives = False
    notes = []
    previous_view = None
    interval = NATIVE_V2_PROFILE["interval"]
    for block_index, view in enumerate(blocks):
        raw_header = header_bytes(view)
        digest = sha256(raw_header)
        if digest.hex() != view["hash"]:
            encoding = False
            block_hash_ok = False
            notes.append(f"height {view['height']}: header hash mismatch")
        if previous_view is None:
            if view["height"] != 0:
                pow_ok = False
                notes.append("history does not start at height 0")
            else:
                faults = genesis_faults(view)
                if faults:
                    pow_ok = False
                    notes.append("height 0 is not the configured genesis: " + ",".join(faults))
                else:
                    genesis_ok = True
                    if not pow_met(digest, view["difficulty"]):
                        notes.append("configured genesis is exempt from proof of work")
                    else:
                        notes.append("configured genesis also meets difficulty 1")
        else:
            if view["version"] != 1 or view["unix"] < previous_view["unix"]:
                header_rules_ok = False
                notes.append(f"height {view['height']}: unsupported header version or decreasing timestamp")
            linked_parent = (
                view["height"] == previous_view["height"] + 1
                and view["previous"] == previous_view["hash"]
                and view["network"] == previous_view["network"]
            )
            if view["height"] == 0 or not linked_parent:
                pow_ok = False
                notes.append(f"height {view['height']}: parent or height does not continue the configured chain")
            elif not pow_met(digest, view["difficulty"]):
                pow_ok = False
                notes.append(f"height {view['height']}: proof of work failed")
            at_retarget = block_index % interval == 0
            retarget_seen |= at_retarget
            anchor = blocks[block_index - interval] if at_retarget else None
            expected = expected_difficulty(previous_view, anchor)
            if view["difficulty"] != expected:
                difficulty_ok = False
                notes.append(f"height {view['height']}: difficulty {view['difficulty']} does not match expected {expected}")
        details = view.get("transaction_details") or []
        leaves = []
        txs = []
        intents = set()
        for item in details:
            raw = bytes.fromhex(item["canonical_hex"])
            leaf = sha256(raw)
            if leaf.hex() != item["envelope"]:
                encoding = False
                notes.append(f"height {view['height']} index {item['index']}: envelope mismatch")
            leaves.append(leaf)
            tx = parse_tx(raw)
            got = intent_id(tx, bytes.fromhex(view["network"]))
            if got in intents:
                raise ValueError(f"height {view['height']}: duplicate transaction intent")
            intents.add(got)
            if "intent" in item and got.hex() != item["intent"]:
                encoding = False
                notes.append(f"height {view['height']} index {item['index']}: intent mismatch")
            txs.append((item, tx, got))
        if merkle_root(leaves).hex() != view["merkle"]:
            encoding = False
            notes.append(f"height {view['height']}: merkle mismatch")
        if 1 <= view["difficulty"] <= 256:
            work += 1 << view["difficulty"]
        if not txs:
            monetary = False
            notes.append(f"height {view['height']}: no transactions")
            previous_view = view
            continue
        if sum(not tx["inputs"] for _, tx, _ in txs) != 1:
            raise ValueError(f"height {view['height']}: expected exactly one coinbase")
        _, coin_tx, coin_intent = txs[0]
        if coin_tx["inputs"]:
            monetary = False
            notes.append(f"height {view['height']}: coinbase has inputs")
        if coin_tx["locktime"] != view["height"]:
            monetary = False
            notes.append(f"height {view['height']}: coinbase lock time differs from height")
        fees = 0
        for index, (item, tx, intent) in enumerate(txs):
            if index == 0:
                continue
            spent = 0
            network_id = bytes.fromhex(view["network"])
            for inp_index, inp in enumerate(tx["inputs"]):
                key = (inp["prev"], inp["index"])
                if key not in utxos:
                    monetary = False
                    notes.append(f"height {view['height']}: missing input")
                    continue
                prev = utxos[key]
                if prev["value"] < DUST:
                    monetary = False
                    notes.append(f"height {view['height']}: input below dust threshold")
                if prev["kind"] != OUT_DATA:
                    note = note_spend(tx, inp_index, prev, network_id)
                    if note == "CLASSICAL_AUTH_OK":
                        classical = "FAIL" if classical == "FAIL" else "OK"
                    elif note == "HYBRID_SECP_OK":
                        hybrid = "FAIL" if hybrid == "FAIL" else "SECP_OK"
                        pq_present = True
                        classical = "FAIL" if classical == "FAIL" else "OK"
                    elif note == "PQ_AUTH_UNVERIFIED":
                        pq_present = True
                    else:
                        classical = "FAIL"
                        if "HYBRID" in note or "PQ" in note:
                            hybrid = "FAIL" if "HYBRID" in note else hybrid
                        notes.append(f"height {view['height']}: {note}")
                    if pq_export and note in ("HYBRID_SECP_OK", "PQ_AUTH_UNVERIFIED"):
                        witness = v2auth.parse_witness(inp["script"])
                        public = next(pub for alg, pub in witness["keys"] if alg == v2auth.ALG_MLDSA)
                        signature = next(sig for alg, sig in witness["sigs"] if alg == v2auth.ALG_MLDSA)
                        if len(public) != 1952 or len(signature) != 3309:
                            raise ValueError("incorrect ML-DSA-65 material length")
                        pq_rows.append({
                            "block_hash": view["hash"],
                            "envelope": item["envelope"],
                            "intent": intent.hex(),
                            "input_index": inp_index,
                            "prevout": inp["prev"].hex(),
                            "prevout_index": inp["index"],
                            "network": network_id.hex(),
                            "suite": "hybrid-and" if note == "HYBRID_SECP_OK" else "mldsa65",
                            "public_key_hex": public.hex(),
                            "signature_hex": signature.hex(),
                            "message_hex": v2auth.auth_digest(tx, inp_index, prev, network_id).hex(),
                            "context_hex": b"adrenochain-auth-v1".hex(),
                        })
                    if note in ("CLASSICAL_AUTH_OK", "HYBRID_SECP_OK") and classical_negatives is False:
                        witness = v2auth.parse_witness(tx["inputs"][inp_index]["script"])
                        public, signature = secp_material(witness)
                        digest_auth = v2auth.auth_digest(tx, inp_index, prev, network_id)
                        classical_negatives = v2auth.mutations_rejected(
                            tx, inp_index, prev, network_id, public, digest_auth, signature
                        )
                        if not classical_negatives:
                            classical = "FAIL"
                            notes.append("classical negative vector was accepted")
                spent += utxos.pop(key)["value"]
            produced = sum(out["value"] for out in tx["outputs"])
            if produced > spent:
                monetary = False
                notes.append(f"height {view['height']}: outputs exceed inputs")
            elif not tx["fee"] <= spent - produced <= spent // 2:
                monetary = False
                notes.append(f"height {view['height']}: fee outside allowed range")
            else:
                fees += spent - produced
            for out_index, out in enumerate(tx["outputs"]):
                if out["kind"] == OUT_DATA:
                    continue
                if (intent, out_index) in utxos:
                    monetary = False
                    notes.append("output identity already exists")
                utxos[(intent, out_index)] = {
                    "txid": intent,
                    "index": out_index,
                    "value": out["value"],
                    "script": out["script"],
                    "kind": out["kind"],
                    "body": out["body"],
                    "coinbase": False,
                    "height": view["height"],
                }
        for out_index, out in enumerate(coin_tx["outputs"]):
            if out["kind"] == OUT_DATA:
                continue
            utxos[(coin_intent, out_index)] = {
                "txid": coin_intent,
                "index": out_index,
                "value": out["value"],
                "script": out["script"],
                "kind": out["kind"],
                "body": out["body"],
                "coinbase": True,
                "height": view["height"],
            }
            paid += out["value"]
        subsidy = GENESIS_ALLOCATION if view["height"] == 0 else INITIAL_SUBSIDY
        coin_value = sum(out["value"] for out in coin_tx["outputs"])
        if view["height"] == 0:
            exact = (
                len(coin_tx["outputs"]) == 1
                and coin_value == GENESIS_ALLOCATION
                and not coin_tx["inputs"]
                and coin_tx["fee"] == 0
                and fees == 0
            )
            if not exact:
                monetary = False
                genesis_ok = False
                notes.append("genesis allocation is not the configured value")
            elif expected_script is None:
                notes.append("genesis script was not supplied")
            elif coin_tx["outputs"][0]["script"] != expected_script:
                genesis_ok = False
                pow_ok = False
                notes.append("genesis script does not match the configuration")
            else:
                genesis_script_ok = True
        elif coin_value > subsidy + fees:
            monetary = False
            notes.append(f"height {view['height']}: coinbase exceeds subsidy plus fees")
        previous_view = view
    tip = bytes.fromhex(blocks[-1]["hash"])
    network = bytes.fromhex(blocks[-1]["network"])
    outstanding = sum(item["value"] for item in utxos.values())
    digest = state_digest(network, tip, blocks[-1]["height"], work, list(utxos.values()), outstanding, paid)
    identity_ok = genesis_ok and genesis_script_ok and expected_script is not None
    print("ENCODING_OK" if encoding else "ENCODING_FAIL")
    print("GENESIS_IDENTITY_OK" if identity_ok else "GENESIS_IDENTITY_FAIL")
    print("BLOCK_HASH_OK" if block_hash_ok else "BLOCK_HASH_FAIL")
    print("INTENT_RECOMPUTED")
    print("POW_OK" if pow_ok else "POW_FAIL")
    print("HEADER_RULES_OK" if header_rules_ok else "HEADER_RULES_FAIL")
    if identity_ok:
        print("GENESIS_POW_EXEMPT_CONFIGURED")
    else:
        print("GENESIS_POW_EXEMPTION_WITHHELD")
    if difficulty_ok and not retarget_seen:
        print("DIFFICULTY_OK")
        print("DIFFICULTY_RETARGET_NOT_EXERCISED")
    elif difficulty_ok:
        print("DIFFICULTY_OK")
        print("DIFFICULTY_RETARGET_OK")
    else:
        print("DIFFICULTY_FAIL")
    if classical == "OK" and classical_negatives:
        print("CLASSICAL_AUTH_OK")
    elif classical == "NOT_EXERCISED":
        print("CLASSICAL_AUTH_NOT_EXERCISED")
    else:
        print("CLASSICAL_AUTH_FAIL")
    if pq_present:
        print("PQ_AUTH_NOT_VERIFIED")
        print("PQ_NOT_VERIFIED")
    else:
        print("PQ_AUTH_NOT_EXERCISED")
    if hybrid == "SECP_OK":
        print("HYBRID_SECP_OK")
        print("HYBRID_AUTH_NOT_VERIFIED")
    elif hybrid == "NOT_EXERCISED":
        print("HYBRID_AUTH_NOT_EXERCISED")
    else:
        print("HYBRID_AUTH_FAIL")
    print("MONETARY_REPLAY_OK" if monetary else "MONETARY_REPLAY_FAIL")
    print("STATE_DIGEST", digest.hex())
    print("OUTSTANDING", outstanding)
    print("COINBASE_PAID", paid)
    print("WORK", work)
    agreed = False
    if diag is not None:
        expected = {
            "state_digest": digest.hex(), "network": network.hex(), "tip": tip.hex(),
            "height": blocks[-1]["height"], "work": str(work), "outstanding": outstanding,
            "coinbase_paid": paid, "utxo_count": len(utxos),
        }
        # Sealed compact diagnostics omit difficulty. Live diagnostics include it.
        if "difficulty" in diag:
            expected["difficulty"] = blocks[-1]["difficulty"]
        if "consensus_profile" in diag:
            expected["consensus_profile"] = "native-v2"
        # Older exports can store cumulative work as a JSON integer.
        if type(diag.get("work")) is int:
            diag["work"] = str(diag["work"])
        mismatches = [field for field, value in expected.items()
                      if type(diag.get(field)) is not type(value) or diag[field] != value]
        agreed = not mismatches
        print("STATE_DIGEST_OK" if "state_digest" not in mismatches else "STATE_DIGEST_FAIL")
        print("NODE_AGREEMENT_OK" if agreed else "NODE_AGREEMENT_FAIL")
        if not agreed:
            notes.append("node diagnostic mismatch: " + ", ".join(mismatches))
    else:
        print("STATE_DIGEST_UNCOMPARED")
        print("NODE_AGREEMENT_ABSENT")
    for note in notes:
        print("NOTE", note)
    if not (encoding and monetary and pow_ok and header_rules_ok and identity_ok and difficulty_ok and classical != "FAIL"):
        return 1
    if diag is not None and not agreed:
        return 1
    if pq_export:
        if not agreed or not pq_rows:
            raise ValueError("PQ export requires matching diagnostics and at least one committed PQ input")
        with open(pq_export, "x", encoding="utf-8") as output:
            json.dump({"format": "adrenochain-mldsa65-inputs-v1",
                       "status": "PQ_AUTH_NOT_VERIFIED", "tip": tip.hex(),
                       "inputs": pq_rows}, output, indent=2)
            output.write("\n")
    return 0


def main():
    if len(sys.argv) not in (2, 3, 4):
        print("usage: v2hist.py BLOCK_DIR [GENESIS_SCRIPT_HEX [PQ_EXPORT_JSON]]", file=sys.stderr)
        return 2
    try:
        script = bytes.fromhex(sys.argv[2]) if len(sys.argv) >= 3 else None
        return replay(sys.argv[1], script, sys.argv[3] if len(sys.argv) == 4 else None)
    except Exception as exc:
        print("ENCODING_FAIL")
        print("BLOCK_HASH_FAIL")
        print("MONETARY_REPLAY_FAIL")
        print("CLASSICAL_AUTH_NOT_VERIFIED")
        print("PQ_AUTH_NOT_VERIFIED")
        print("HYBRID_AUTH_NOT_VERIFIED")
        print("PQ_NOT_VERIFIED")
        print("CLASSICAL_NOT_VERIFIED")
        print("NOTE", type(exc).__name__, str(exc))
        return 1


if __name__ == "__main__":
    sys.exit(main())
