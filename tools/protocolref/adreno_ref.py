#!/usr/bin/env python3
"""Independent native-protocol reference.

This file does not import the Go implementation. Expected digests that were
frozen by earlier tests are checked first. A mismatch stops the program
before any vector file is rewritten.
"""

from __future__ import annotations

import hashlib
import json
import sys
from pathlib import Path

TX_DOMAIN = b"ADRENOCHAIN_TX_V1"
BLOCK_DOMAIN = b"ADRENOCHAIN_BLOCK_V1"
SIGHASH_DOMAIN = b"ADRENOCHAIN_SIGHASH_V1"
STATE_DOMAIN = b"ADRENOCHAIN_STATE_V1"
MONETARY_DOMAIN = b"ADRENOCHAIN_MONETARY_POLICY_V1"
NETWORK_DOMAIN = b"ADRENOCHAIN_NETWORK_V1"
SIGHASH_VERSION = 1
SIGHASH_ALL = 1
STATE_VERSION = 1
HEADER_VERSION = 1
TX_VERSION = 1

FROZEN_SIGHASH = "b4f660a3a841033c231c367a229183125d01958b4136d1b26376622ec1de595a"
FROZEN_STATE = "64177536db88240322d4f2d8da465d5ce3c54131667d949c353348a9dfb46203"
FROZEN_TXID = "ffe4370463deb3e74311331cb618727332f9822757bb2abf0c7f2d2dd14dd072"
# Observation of DefaultConsensusConfig plus DevNetMonetaryPolicy.
# It is not a hash this file is allowed to redefine.
OBSERVED_DEVNET = "018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4"
# Observation of the custom endurance profile, not the devnet constant.
OBSERVED_CUSTOM = "f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e"


def u32(n: int) -> bytes:
    return int(n).to_bytes(4, "big")


def u64(n: int) -> bytes:
    return int(n).to_bytes(8, "big")


def pref64(blob: bytes) -> bytes:
    return u64(len(blob)) + blob


def sha256(blob: bytes) -> bytes:
    return hashlib.sha256(blob).digest()


def hx(blob: bytes) -> str:
    return blob.hex()


def unhex(text: str) -> bytes:
    return bytes.fromhex(text or "")


def canonical_tx(tx: dict) -> bytes:
    buf = pref64(TX_DOMAIN)
    buf += u32(tx["version"])
    buf += u64(tx["lock_time"])
    buf += u64(tx["fee"])
    inputs = tx.get("inputs") or []
    buf += u64(len(inputs))
    for item in inputs:
        if item.get("nil"):
            buf += b"\x00"
            continue
        buf += b"\x01"
        buf += pref64(unhex(item.get("prev", "")))
        buf += u32(item["index"])
        buf += pref64(unhex(item.get("script", "")))
        buf += u32(item["sequence"])
    outputs = tx.get("outputs") or []
    buf += u64(len(outputs))
    for item in outputs:
        if item.get("nil"):
            buf += b"\x00"
            continue
        buf += b"\x01"
        buf += u64(item["value"])
        buf += pref64(unhex(item.get("script", "")))
    return buf


def txid(tx: dict) -> bytes:
    return sha256(canonical_tx(tx))


def canonical_header(header: dict) -> bytes:
    buf = pref64(BLOCK_DOMAIN)
    buf += u32(header["version"])
    buf += pref64(unhex(header.get("prev", "")))
    buf += pref64(unhex(header.get("merkle", "")))
    unix = 0 if header.get("zero_time") else int(header.get("unix", 0))
    buf += u64(unix)
    buf += u64(header["difficulty"])
    buf += u64(header["nonce"])
    buf += u64(header["height"])
    return buf


def block_id(header: dict) -> bytes:
    return sha256(canonical_header(header))


def signing_preimage(tx: dict, index: int, network: bytes) -> bytes:
    if len(network) != 32:
        raise ValueError("network digest must be 32 bytes")
    inputs = tx.get("inputs") or []
    if index < 0 or index >= len(inputs):
        raise ValueError("input index out of range")
    buf = pref64(SIGHASH_DOMAIN)
    buf += u32(SIGHASH_VERSION)
    buf += u32(SIGHASH_ALL)
    buf += pref64(network)
    buf += u32(tx["version"])
    buf += u64(tx["lock_time"])
    buf += u64(tx["fee"])
    buf += u32(index)
    buf += u64(len(inputs))
    for item in inputs:
        if item.get("nil"):
            buf += b"\x00"
            continue
        buf += b"\x01"
        buf += pref64(unhex(item.get("prev", "")))
        buf += u32(item["index"])
        buf += u32(item["sequence"])
    outputs = tx.get("outputs") or []
    buf += u64(len(outputs))
    for item in outputs:
        if item.get("nil"):
            buf += b"\x00"
            continue
        buf += b"\x01"
        buf += u64(item["value"])
        buf += pref64(unhex(item.get("script", "")))
    return buf


def sighash(tx: dict, index: int, network: bytes) -> bytes:
    return sha256(signing_preimage(tx, index, network))


def merkle_root(leaves: list[bytes]) -> bytes | None:
    """Return None when the tree is ambiguous. Empty input is SHA-256()."""
    if not leaves:
        return sha256(b"")
    level = [bytes(item) for item in leaves]
    while len(level) > 1:
        for i in range(0, len(level) - 1, 2):
            if level[i] == level[i + 1]:
                return None
        if len(level) % 2 == 1:
            level.append(level[-1])
        nxt = []
        for i in range(0, len(level), 2):
            nxt.append(sha256(level[i] + level[i + 1]))
        level = nxt
    return level[0]


def work(difficulty: int) -> int:
    if difficulty < 1 or difficulty > 256:
        return 0
    return 1 << difficulty


def pow_target(difficulty: int) -> bytes | None:
    if difficulty < 1 or difficulty > 256:
        return None
    return (1 << (256 - difficulty)).to_bytes(32, "big")


def pow_met(digest: bytes, difficulty: int) -> bool:
    target = pow_target(difficulty)
    if target is None or len(digest) != 32:
        return False
    return digest < target


def trunc_log2_ratio(numer: int, denom: int) -> int:
    if numer <= 0 or denom <= 0:
        return 0
    if numer >= denom:
        quote = numer // denom
        if quote <= 0:
            return 0
        return quote.bit_length() - 1
    quote = denom // numer
    if quote <= 0:
        return 0
    return -(quote.bit_length() - 1)


def factor_rational(factor: float) -> tuple[int, int]:
    den = 1_000_000
    if factor < 1 or factor != factor or factor in (float("inf"), float("-inf")):
        return den, den
    scaled = round(factor * den)
    if scaled < den:
        scaled = den
    return int(scaled), den


def retarget(old: int, actual_ns: int, expected_ns: int, min_d: int, max_d: int, factor: float) -> int:
    if expected_ns <= 0:
        raise ValueError("expected time must be positive")
    if actual_ns <= 0:
        actual_ns = 1
    if min_d <= 0:
        min_d = 1
    if max_d < min_d:
        raise ValueError("bounds")
    old = min(max(old, min_d), max_d)
    num, den = factor_rational(factor)
    min_actual = (expected_ns * den) // num
    if min_actual < 1:
        min_actual = 1
    max_actual = (expected_ns * num) // den
    if max_actual < min_actual:
        max_actual = min_actual
    clamped = actual_ns
    if clamped < min_actual:
        clamped = min_actual
    if clamped > max_actual:
        clamped = max_actual
    shift = trunc_log2_ratio(expected_ns, clamped)
    value = old + shift
    if value < min_d:
        value = min_d
    if value > max_d:
        value = max_d
    return value


def retarget_height(height: int, interval: int) -> bool:
    if height == 0 or interval == 0:
        return False
    if interval == 1:
        return height >= 2
    return height >= interval and height % interval == 0


def monetary_bytes(policy: dict) -> bytes:
    name = policy["name"].encode()
    buf = MONETARY_DOMAIN + pref64(name)
    buf += u64(policy["genesis"])
    buf += u64(policy["subsidy"])
    buf += u64(policy["halving"])
    buf += u64(policy["max_supply"])
    return buf


def network_digest(policy: dict, profile: dict) -> bytes:
    num, den = factor_rational(profile["factor"])
    body = monetary_bytes(policy)
    buf = pref64(NETWORK_DOMAIN)
    buf += pref64(body)
    buf += u64(profile["target_ns"])
    buf += u64(profile["interval"])
    buf += u64(profile["min"])
    buf += u64(profile["max"])
    buf += u64(num)
    buf += u64(den)
    return sha256(buf)


def encode_state(state: dict) -> bytes:
    network = unhex(state["network"])
    tip = unhex(state["tip"])
    if len(network) != 32 or len(tip) != 32:
        raise ValueError("state identity length")
    buf = u32(len(STATE_DOMAIN)) + STATE_DOMAIN
    buf += u32(STATE_VERSION)
    buf += network + tip
    buf += u64(state["height"])
    work_bytes = int(state["work"]).to_bytes((int(state["work"]).bit_length() + 7) // 8, "big") if int(state["work"]) else b""
    buf += u32(len(work_bytes)) + work_bytes
    utxos = state["utxos"]
    buf += u64(len(utxos))
    prev = None
    for item in utxos:
        txh = unhex(item["tx_hash"])
        key = (txh, item["index"])
        if prev is not None and key <= prev:
            raise ValueError("utxo list is not strictly ordered")
        prev = key
        buf += u32(len(txh)) + txh
        buf += u32(item["index"])
        buf += u64(item["value"])
        script = unhex(item.get("script", ""))
        buf += u32(len(script)) + script
        buf += b"\x01" if item.get("coinbase") else b"\x00"
        buf += u64(item["height"])
    buf += u64(state["outstanding"])
    buf += u64(state["coinbase_paid"])
    return buf


def state_digest(state: dict) -> bytes:
    return sha256(encode_state(state))


def scheduled(policy: dict, height: int) -> int:
    if height == 0:
        return policy["genesis"]
    if policy["halving"] == 0:
        return policy["subsidy"]
    era = (height - 1) // policy["halving"]
    if era >= 64:
        return 0
    return policy["subsidy"] >> era


def subsidy(policy: dict, height: int) -> int:
    now = scheduled(policy, height)
    if height == 0:
        if policy["max_supply"] and policy["genesis"] > policy["max_supply"]:
            raise ValueError("genesis exceeds ceiling")
        return policy["genesis"]
    if not policy["max_supply"]:
        return now
    issued = 0
    for h in range(height):
        if issued >= policy["max_supply"]:
            return 0
        part = scheduled(policy, h)
        room = policy["max_supply"] - issued
        if part > room:
            issued = policy["max_supply"]
            break
        issued += part
    room = policy["max_supply"] - issued
    return now if now < room else room


def devnet_policy() -> dict:
    return {
        "name": "adrenochain-devnet-monetary-v1",
        "genesis": 5,
        "subsidy": 1_000_000,
        "halving": 0,
        "max_supply": 0,
    }


def devnet_profile() -> dict:
    return {"target_ns": 12_000_000_000, "interval": 2016, "min": 1, "max": 256, "factor": 2.0}


def custom_profile() -> dict:
    return {"target_ns": 10_000_000_000, "interval": 2, "min": 1, "max": 256, "factor": 4.0}


def repeat_hex(byte: int, n: int) -> str:
    return bytes([byte]) * n


def frozen_tx() -> dict:
    return {
        "version": 1,
        "lock_time": 9,
        "fee": 0,
        "inputs": [{"prev": "11" * 32, "index": 1, "script": "aa", "sequence": 2}],
        "outputs": [{"value": 7, "script": "dd"}],
    }


def frozen_sighash_tx() -> dict:
    tx = frozen_tx()
    tx["fee"] = 3
    tx["inputs"][0]["script"] = "ee"
    return tx


def frozen_state() -> dict:
    return {
        "network": "a1" * 32,
        "tip": "b2" * 32,
        "height": 4,
        "work": str(1 << 9),
        "utxos": [
            {
                "tx_hash": "01" * 32,
                "index": 0,
                "value": 7,
                "script": "1112",
                "coinbase": True,
                "height": 1,
            },
            {
                "tx_hash": "02" * 32,
                "index": 1,
                "value": 9,
                "script": "22",
                "coinbase": False,
                "height": 3,
            },
        ],
        "outstanding": 16,
        "coinbase_paid": 12,
    }


def check_frozen() -> None:
    got = hx(txid(frozen_tx()))
    if got != FROZEN_TXID:
        raise SystemExit(f"frozen txid mismatch {got}")
    network = bytes([0xA1]) * 32
    got = hx(sighash(frozen_sighash_tx(), 0, network))
    if got != FROZEN_SIGHASH:
        raise SystemExit(f"frozen sighash mismatch {got}")
    got = hx(state_digest(frozen_state()))
    if got != FROZEN_STATE:
        raise SystemExit(f"frozen state mismatch {got}")
    got = hx(network_digest(devnet_policy(), devnet_profile()))
    if got != OBSERVED_DEVNET:
        raise SystemExit(f"devnet NetworkDigest mismatch {got}")
    got = hx(network_digest(devnet_policy(), custom_profile()))
    if got != OBSERVED_CUSTOM:
        raise SystemExit(f"custom NetworkDigest mismatch {got}")
    if retarget(1, 1_000_000_000, 10_000_000_000, 1, 256, 4.0) != 3:
        raise SystemExit("custom one-second retarget is not +2")
    if retarget(1, 1_000_000_000, 12_000_000_000, 1, 256, 2.0) != 2:
        raise SystemExit("devnet one-second retarget is not +1")
    if work(9) != 512:
        raise SystemExit("work(9) is not 512")
    target = pow_target(1)
    assert target is not None
    if pow_met(target, 1):
        raise SystemExit("hash equal to the target was accepted")
    if not pow_met(bytes([0x7F]) + bytes(31), 1):
        raise SystemExit("hash below the difficulty-1 target was rejected")


def case(kind: str, ident: str, **fields) -> dict:
    row = {"id": ident, "kind": kind}
    row.update(fields)
    return row


def build_vectors() -> dict:
    tx = frozen_tx()
    preimage = canonical_tx(tx)
    sigh_tx = frozen_sighash_tx()
    network = "a1" * 32
    header = {
        "version": 1,
        "prev": "11" * 32,
        "merkle": "22" * 32,
        "unix": 1_000,
        "difficulty": 3,
        "nonce": 4,
        "height": 5,
    }
    leaves = [txid(tx), txid(sigh_tx)]
    root = merkle_root(leaves)
    assert root is not None
    duplicate = merkle_root([leaves[0], leaves[0]])
    odd = merkle_root(leaves + [txid({**tx, "fee": 1})])
    assert odd is not None
    empty_root = merkle_root([])
    assert empty_root is not None
    nil_input = {
        "version": 1,
        "lock_time": 0,
        "fee": 0,
        "inputs": [{"nil": True}],
        "outputs": [{"value": 1, "script": "01"}],
    }
    empty_input = {
        "version": 1,
        "lock_time": 0,
        "fee": 0,
        "inputs": [{"prev": "", "index": 0, "script": "", "sequence": 0}],
        "outputs": [{"value": 1, "script": "01"}],
    }
    target = pow_target(1)
    assert target is not None
    devnet = devnet_policy()
    rows = [
        case(
            "txid",
            "tx-canonical-frozen",
            accept=True,
            tx=tx,
            canonical_hex=hx(preimage),
            txid=FROZEN_TXID,
            rejection="",
        ),
        case(
            "txid",
            "tx-nil-input-differs-from-empty",
            accept=False,
            tx=nil_input,
            canonical_hex=hx(canonical_tx(nil_input)),
            txid=hx(txid(nil_input)),
            other_txid=hx(txid(empty_input)),
            rejection="",
        ),
        case(
            "txid",
            "tx-version-two-is-not-version-one",
            accept=False,
            tx={**tx, "version": 2},
            canonical_hex=hx(canonical_tx({**tx, "version": 2})),
            txid=hx(txid({**tx, "version": 2})),
            rejection="unsupported_version",
        ),
        case(
            "txid",
            "tx-version-zero",
            accept=False,
            tx={**tx, "version": 0},
            canonical_hex=hx(canonical_tx({**tx, "version": 0})),
            txid=hx(txid({**tx, "version": 0})),
            rejection="unsupported_version",
        ),
        case(
            "sighash",
            "sighash-frozen",
            accept=True,
            tx=sigh_tx,
            input_index=0,
            network=network,
            digest=FROZEN_SIGHASH,
            rejection="",
        ),
        case(
            "sighash",
            "sighash-other-network",
            accept=True,
            tx=sigh_tx,
            input_index=0,
            network="a2" * 32,
            digest=hx(sighash(sigh_tx, 0, bytes([0xA2]) * 32)),
            differs_from=FROZEN_SIGHASH,
            rejection="",
        ),
        case(
            "block_id",
            "header-basic",
            accept=True,
            header=header,
            canonical_hex=hx(canonical_header(header)),
            block_id=hx(block_id(header)),
            rejection="",
        ),
        case(
            "block_id",
            "header-unsupported-version",
            accept=False,
            header={**header, "version": 2},
            canonical_hex=hx(canonical_header({**header, "version": 2})),
            block_id=hx(block_id({**header, "version": 2})),
            rejection="unsupported_version",
        ),
        case(
            "block_id",
            "header-zero-time-encodes-zero",
            accept=False,
            header={**header, "zero_time": True, "unix": 50},
            canonical_hex=hx(canonical_header({**header, "zero_time": True, "unix": 50})),
            block_id=hx(block_id({**header, "zero_time": True})),
            rejection="invalid_timestamp",
        ),
        case(
            "merkle",
            "merkle-two",
            accept=True,
            leaves=[hx(item) for item in leaves],
            root=hx(root),
            rejection="",
        ),
        case(
            "merkle",
            "merkle-duplicate-pair",
            accept=False,
            leaves=[hx(leaves[0]), hx(leaves[0])],
            root="",
            rejection="ambiguous_merkle",
        ),
        case(
            "merkle",
            "merkle-odd-promotes-last",
            accept=True,
            leaves=[hx(item) for item in leaves] + [hx(txid({**tx, "fee": 1}))],
            root=hx(odd),
            rejection="",
        ),
        case(
            "merkle",
            "merkle-empty",
            accept=False,
            leaves=[],
            root=hx(empty_root),
            rejection="empty_transaction_list",
        ),
        case("pow", "pow-difficulty-one-below", accept=True, difficulty=1, hash=("7f" + "00" * 31), rejection=""),
        case("pow", "pow-difficulty-one-equal-target", accept=False, difficulty=1, hash=hx(target), rejection="insufficient_work"),
        case("pow", "pow-difficulty-one-above", accept=False, difficulty=1, hash=("80" + "00" * 30 + "01"), rejection="insufficient_work"),
        case("pow", "pow-difficulty-zero", accept=False, difficulty=0, hash="00" * 32, rejection="invalid_difficulty"),
        case("pow", "pow-difficulty-257", accept=False, difficulty=257, hash="00" * 32, rejection="invalid_difficulty"),
        case("pow", "pow-difficulty-256-zero-hash", accept=True, difficulty=256, hash="00" * 32, rejection=""),
        case("pow", "pow-difficulty-256-one", accept=False, difficulty=256, hash="00" * 31 + "01", rejection="insufficient_work"),
        case("work", "work-nine", difficulty=9, work=str(work(9))),
        case("work", "work-zero", difficulty=0, work="0"),
        case("work", "work-257", difficulty=257, work="0"),
        case(
            "fork",
            "shorter-heavier",
            rule="strictly_greater_work",
            branches=[
                {"name": "short", "difficulties": [3]},
                {"name": "long", "difficulties": [1, 1, 1]},
            ],
            winner="short",
        ),
        case(
            "fork",
            "equal-work-keeps-first",
            rule="equal_work_keeps_incumbent",
            branches=[
                {"name": "first", "difficulties": [2, 2]},
                {"name": "second", "difficulties": [1, 1, 1, 1]},
            ],
            winner="first",
        ),
        case(
            "retarget",
            "custom-one-second-plus-two",
            old=1,
            actual_ns=1_000_000_000,
            expected_ns=10_000_000_000,
            min=1,
            max=256,
            factor=4.0,
            next=3,
        ),
        case(
            "retarget",
            "devnet-one-second-plus-one",
            old=1,
            actual_ns=1_000_000_000,
            expected_ns=12_000_000_000,
            min=1,
            max=256,
            factor=2.0,
            next=2,
        ),
        case(
            "retarget",
            "factor-two-exact-double-time",
            old=8,
            actual_ns=24_000_000_000,
            expected_ns=12_000_000_000,
            min=1,
            max=256,
            factor=2.0,
            next=7,
        ),
        case(
            "retarget",
            "unchanged-inside-half",
            old=8,
            actual_ns=18_000_000_000,
            expected_ns=12_000_000_000,
            min=1,
            max=256,
            factor=2.0,
            next=8,
        ),
        case(
            "network",
            "devnet-observed",
            profile="devnet",
            policy=devnet,
            consensus=devnet_profile(),
            digest=OBSERVED_DEVNET,
            note="observation of the default development profile",
        ),
        case(
            "network",
            "custom-endurance-observed",
            profile="custom",
            policy=devnet,
            consensus=custom_profile(),
            digest=OBSERVED_CUSTOM,
            note="observation of one custom profile, not the devnet constant",
        ),
        case(
            "state",
            "state-frozen",
            accept=True,
            state=frozen_state(),
            digest=FROZEN_STATE,
            rejection="",
        ),
        case("subsidy", "devnet-genesis", policy=devnet, height=0, value=5),
        case("subsidy", "devnet-height-one", policy=devnet, height=1, value=1_000_000),
        case("subsidy", "devnet-height-forty", policy=devnet, height=40, value=1_000_000),
        case(
            "supply",
            "devnet-outstanding-identity",
            formula="genesis + subsidy * height",
            height=40,
            outstanding=5 + 1_000_000 * 40,
            note="Holds when every subsidy is paid in full and fees only move existing value.",
        ),
    ]
    if duplicate is not None:
        raise SystemExit("duplicate merkle pair was accepted by the reference")
    return {
        "format": "adrenochain-protocol-vectors-v1",
        "protocol": "native-v1",
        "disclaimer": "Disposable fixtures. Not production keys. Not an external audit.",
        "frozen": {
            "sighash": FROZEN_SIGHASH,
            "state_digest": FROZEN_STATE,
            "txid": FROZEN_TXID,
        },
        "observed_network_digests": {
            "devnet": OBSERVED_DEVNET,
            "custom_factor4_interval2_target10s": OBSERVED_CUSTOM,
        },
        "cases": rows,
    }


def branch_work(difficulties: list[int]) -> int:
    return sum(work(item) for item in difficulties)


def simulate() -> dict:
    """Synthetic clock. Not native mining.

    Interval N uses gaps = N-1. The first retarget at height N compares the
    parent (height N-1) with the anchor N-1 blocks earlier (height 0).
    A one-second floor matches the consensus clamp.
    """
    profiles = {
        "devnet": {**devnet_profile(), "blocks": 4032, "label": "default development profile"},
        "custom": {**custom_profile(), "blocks": 64, "label": "accelerated custom profile used by endurance"},
    }
    def base_ns(scenario: str, height: int, target_ns: int) -> int:
        if scenario == "twofold_faster":
            return target_ns // 2
        if scenario == "twofold_slower":
            return target_ns * 2
        if scenario == "tenfold_faster":
            return target_ns // 10
        if scenario == "tenfold_slower":
            return target_ns * 10
        if scenario == "shock_then_restore":
            return target_ns // 10 if 4 <= (height % 40) < 16 else target_ns
        if scenario == "oscillate":
            return target_ns // 3 if (height // 8) % 2 == 0 else target_ns * 3
        if scenario == "same_second":
            return 0
        return target_ns

    scenarios = [
        "stable",
        "twofold_faster",
        "twofold_slower",
        "tenfold_faster",
        "tenfold_slower",
        "shock_then_restore",
        "oscillate",
        "same_second",
    ]
    out = {
        "kind": "synthetic_retarget_simulation",
        "native_mining": False,
        "note": "Hash rate is relative to difficulty 1 producing blocks at the target interval. Unix time advances by floor(seconds), and a sub-second step stays in the same second.",
        "profiles": {},
    }
    for name, profile in profiles.items():
        target_ns = int(profile["target_ns"])
        interval = int(profile["interval"])
        factor = profile["factor"]
        blocks = int(profile["blocks"])
        gaps = 1 if interval == 1 else interval - 1
        prof_rows = []
        for scenario in scenarios:
            difficulty = 1
            clock = 0
            stamps = [0]
            epochs = []
            difficulties = [1]
            for height in range(1, blocks + 1):
                # Scale the difficulty-1 interval by current work, then truncate
                # to whole Unix seconds. A result below one second stays put.
                raw_ns = base_ns(scenario, height, target_ns) * work(difficulty) // work(1)
                delta = 0 if raw_ns < 1_000_000_000 else raw_ns // 1_000_000_000
                if scenario == "same_second":
                    delta = 0
                clock += delta
                stamps.append(clock)
                if retarget_height(height, interval):
                    parent = stamps[height - 1]
                    anchor = stamps[height - 1 - gaps]
                    actual = parent - anchor
                    if actual < 1:
                        actual = 1
                    expected_ns = gaps * target_ns
                    nxt = retarget(
                        difficulty,
                        actual * 1_000_000_000,
                        expected_ns,
                        1,
                        256,
                        factor,
                    )
                    epochs.append(
                        {
                            "height": height,
                            "old": difficulty,
                            "new": nxt,
                            "actual_sec": actual,
                            "expected_sec": expected_ns // 1_000_000_000,
                            "actual_ns": actual * 1_000_000_000,
                            "expected_ns": expected_ns,
                            "shift": nxt - difficulty,
                        }
                    )
                    difficulty = nxt
                difficulties.append(difficulty)
            shifts = [row["shift"] for row in epochs]
            prof_rows.append(
                {
                    "scenario": scenario,
                    "blocks": blocks,
                    "final_difficulty": difficulty,
                    "epochs": len(epochs),
                    "max_difficulty": max(difficulties),
                    "min_difficulty": min(difficulties),
                    "shift_sum": sum(shifts),
                    "events": epochs,
                }
            )
        out["profiles"][name] = {
            "target_sec": target_ns / 1_000_000_000,
            "interval": interval,
            "factor": factor,
            "gaps": gaps,
            "scenarios": prof_rows,
        }
    by = {
        (profile, row["scenario"]): row
        for profile, body in out["profiles"].items()
        for row in body["scenarios"]
    }
    if by[("custom", "stable")]["final_difficulty"] != 1:
        raise SystemExit("custom stable hash rate moved difficulty")
    if by[("custom", "same_second")]["final_difficulty"] <= 1:
        raise SystemExit("custom same-second timestamps did not raise difficulty")
    if by[("devnet", "stable")]["final_difficulty"] != 1:
        raise SystemExit("devnet stable hash rate moved difficulty")
    if by[("devnet", "tenfold_faster")]["shift_sum"] <= 0:
        raise SystemExit("devnet tenfold speedup produced no retarget")
    return out


def main() -> None:
    check_frozen()
    root = Path(__file__).resolve().parents[2]
    vectors = build_vectors()
    for row in vectors["cases"]:
        if row["kind"] == "fork":
            works = {item["name"]: branch_work(item["difficulties"]) for item in row["branches"]}
            row["works"] = {key: str(value) for key, value in works.items()}
            best = max(works.values())
            leaders = [name for name, value in works.items() if value == best]
            if row["rule"] == "equal_work_keeps_incumbent":
                if len(leaders) < 2 or leaders[0] != row["winner"]:
                    raise SystemExit(f"fork vector {row['id']} inconsistent")
            elif leaders != [row["winner"]]:
                raise SystemExit(f"fork vector {row['id']} inconsistent")
        if row["kind"] == "retarget":
            got = retarget(row["old"], row["actual_ns"], row["expected_ns"], row["min"], row["max"], row["factor"])
            if got != row["next"]:
                raise SystemExit(f"retarget vector {row['id']} computed {got}")
    dest = root / "testdata" / "protocol" / "vectors-v1.json"
    dest.parent.mkdir(parents=True, exist_ok=True)
    dest.write_text(json.dumps(vectors, indent=2) + "\n", encoding="utf-8")
    sim = simulate()
    sim_path = root / "testdata" / "protocol" / "retarget-sim-v1.json"
    sim_path.write_text(json.dumps(sim, indent=2) + "\n", encoding="utf-8")
    print(f"vectors {dest} cases={len(vectors['cases'])}")
    print(f"simulation {sim_path}")
    for name, profile in sim["profiles"].items():
        for row in profile["scenarios"]:
            print(
                f"{name} {row['scenario']} final={row['final_difficulty']} "
                f"epochs={row['epochs']} shift_sum={row['shift_sum']}"
            )


if __name__ == "__main__":
    try:
        main()
    except BrokenPipeError:
        sys.exit(0)
