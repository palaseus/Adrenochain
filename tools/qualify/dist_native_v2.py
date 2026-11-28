#!/usr/bin/env python3
"""Loopback native-v2 qualification profiles.

smoke, standard, adversarial, and witness use disposable keys and one miner
at a time. standard, adversarial, and witness refuse to start while the
24-hour endurance service has no exit timestamp. None of them opens that
store or copies a node database.
"""

import base64
import hashlib
import json
import os
import shutil
import signal
import subprocess
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
MIN_FREE = 2 * 1024 * 1024 * 1024
STOP_FREE = 1 * 1024 * 1024 * 1024
DOC = b"adrenochain native-v2 development anchor\n"
SALT = "42" * 32
LIVE_STORE = Path("/tmp/adreno-tx-endurance.sM9lKh")
FROZEN_V1 = "4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0"
SMOKE2 = "b2161d55d27f5189a5cac9495ddfdd7c28f44f88d12e94b8bcd7f1e107d315ce"
CANDIDATE = "91be2e1fa04b4e6be674f681fd0fa33fbc6d082ca64716c2159b9c668c2337e5"
UNSAFE = {"/", "/tmp", "/home", "/home/genius", "/var", "/usr"}


class Fail(Exception):
    pass


class ResourceLimit(Fail):
    pass


def post(base, path, payload):
    raw = json.dumps(payload).encode()
    req = urllib.request.Request(base + path, data=raw, headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=8) as response:
            return response.status, json.load(response)
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode("utf-8", "replace")
        try:
            parsed = json.loads(raw)
        except json.JSONDecodeError:
            parsed = {"error": raw}
        if not isinstance(parsed, dict):
            parsed = {"error": raw}
        return exc.code, parsed


def get(base, path):
    with urllib.request.urlopen(base + path, timeout=8) as response:
        return json.load(response)


def disk_free(path):
    return shutil.disk_usage(path).free


def wait_ready(log_path, proc, timeout=20):
    deadline = time.time() + timeout
    while time.time() < deadline:
        if proc.poll() is not None:
            raise Fail("node exited during startup")
        text = log_path.read_text(errors="replace") if log_path.exists() else ""
        if "ADRENO_READY " in text and "ADRENO_NETWORK " in text and "ADRENO_PEER " in text:
            control = network = peer = ""
            for line in text.splitlines():
                if line.startswith("ADRENO_READY "):
                    control = "http://" + line.split("=", 1)[1].strip()
                elif line.startswith("ADRENO_NETWORK "):
                    network = line.split(" ", 1)[1].strip()
                elif line.startswith("ADRENO_PEER "):
                    peer = line.split(" ", 1)[1].strip()
            return control, network, peer
        time.sleep(0.2)
    raise Fail("control address missing")


def wait_until(label, predicate, timeout):
    deadline = time.time() + timeout
    last = None
    while time.time() < deadline:
        last = predicate()
        if last is True or last == "ok":
            return
        time.sleep(0.4)
    raise Fail("%s timeout: %s" % (label, last))


def mining(base, enabled):
    status, body = post(base, "/v1/mining", {"enabled": enabled})
    if status != 200:
        raise Fail("mining switch %s on %s" % (enabled, base))
    return body


def binary_label(digest):
    return {FROZEN_V1: "FROZEN_V1", SMOKE2: "XXII_SMOKE2", CANDIDATE: "XXIIB_CANDIDATE"}.get(digest, "OTHER")


def live_store_identity():
    try:
        st = LIVE_STORE.stat()
    except OSError:
        return None
    return (st.st_dev, st.st_ino)


def refuse_data(path):
    text = str(path)
    if "adreno-tx-endurance" in text or "sM9lKh" in text:
        raise Fail("refusing endurance store")
    try:
        resolved = Path(path).resolve()
    except OSError as exc:
        raise Fail("path cannot be resolved") from exc
    if str(resolved) in UNSAFE:
        raise Fail("refusing unsafe data dir")
    try:
        st = resolved.stat()
    except FileNotFoundError:
        st = None
    identity = live_store_identity()
    if st is not None and identity is not None and (st.st_dev, st.st_ino) == identity:
        raise Fail("data dir is the live endurance store")
    if LIVE_STORE.exists():
        live = LIVE_STORE.resolve()
        if resolved == live or live in resolved.parents or resolved in live.parents:
            raise Fail("data dir contains the live endurance store")


def attribute_binary(path):
    resolved = Path(path).resolve()
    refuse_data(resolved)
    digest = hashlib.sha256(resolved.read_bytes()).hexdigest()
    label = binary_label(digest)
    if label == "FROZEN_V1":
        raise Fail("refusing to start the frozen V1 endurance executable")
    return digest, label


def stamp_binary(evidence, binary):
    digest, label = attribute_binary(binary)
    evidence["binary_sha256"] = digest
    evidence["binary_label"] = label
    evidence["binary_qualified"] = False
    if evidence["profile"] in {"standard", "adversarial", "witness"}:
        identity_path = os.environ.get("ADRENO_QUALIFICATION_IDENTITY")
        if not identity_path:
            raise Fail("qualification profile requires a sealed candidate identity record")
        raw = Path(identity_path).read_bytes()
        identity = json.loads(raw)
        if (identity.get("binary_sha256") != digest
                or identity.get("harness_sha256") != harness_id()
                or identity.get("consensus_profile") != "native-v2"
                or not identity.get("source_fingerprint")
                or not identity.get("dependencies")
                or not identity.get("network")):
            raise Fail("candidate attribution record does not match this run")
        evidence["identity"] = identity
        evidence["identity_sha256"] = hashlib.sha256(raw).hexdigest()
        evidence["binary_label"] = "SEALED_REMEDIATION_CANDIDATE"
    return digest, label


def mining_settled(node):
    """Disable mining and accept at most one block already in flight."""
    mining(node["control"], False)
    first = diag(node["control"])
    time.sleep(1.5)
    second = diag(node["control"])
    if second["tip"] == first["tip"] and second["height"] == first["height"]:
        return second
    time.sleep(1.5)
    third = diag(node["control"])
    if third["tip"] != second["tip"] or third["height"] != second["height"]:
        raise Fail("mining did not stop")
    return third


def observe_incumbents(nodes, snapshots):
    """Require indexed local validation of both competing equal-work tips."""
    if len(nodes) != 2 or len(snapshots) != 2:
        raise Fail("equal-work observation requires two branches")
    deadline = time.monotonic() + 15
    delivered = {}
    while time.monotonic() < deadline:
        for node in nodes:
            name = node["name"]
            if name in delivered:
                continue
            incumbent, height, work = snapshots[name]
            other_hash, other_height, other_work = next(
                row for peer, row in snapshots.items() if peer != name
            )
            if other_hash == incumbent or other_work != work or int(work) <= 0:
                raise Fail("competing tips must have the same positive work")
            try:
                other = get(node["control"], "/v1/block?hash=" + other_hash)
            except urllib.error.HTTPError as exc:
                if exc.code == 404:
                    continue
                raise
            if (other.get("hash") == other_hash and other.get("height") == other_height
                    and other.get("validated_work") == other_work and other.get("canonical") is False):
                delivered[name] = other_hash
        if len(delivered) == len(nodes):
            break
        time.sleep(0.2)
    else:
        raise Fail("competing equal-work branch was not positively validated on both nodes")

    end = time.time() + 3
    while time.time() < end:
        for node in nodes:
            view = diag(node["control"])
            tip, height, work = snapshots[node["name"]]
            if view["tip"] != tip or view["height"] != height or str(view["work"]) != str(work):
                raise Fail("equal work changed an incumbent")
            if view.get("peer_count", 0) < 1:
                raise Fail("peer dropped during equal-work observation")
        time.sleep(0.25)
    return delivered


def classify_rejection(reason, require, forbid):
    if not any(token in reason for token in require):
        raise Fail("rejection did not contain %s: %s" % (require, reason[:300]))
    for token in forbid:
        if token in reason:
            raise Fail("rejection contained forbidden %s: %s" % (token, reason[:300]))


def harness_self_check():
    if binary_label(FROZEN_V1) != "FROZEN_V1" or binary_label(SMOKE2) != "XXII_SMOKE2":
        raise Fail("binary labels drifted")
    if binary_label(CANDIDATE) != "XXIIB_CANDIDATE" or binary_label("abc") != "OTHER":
        raise Fail("candidate label drifted")
    classify_rejection("transaction validation failed: txauth: unauthorized", ("unauthorized", "txv2: authorization"), ("already spent in mempool",))
    classify_rejection("input 0 references UTXO already spent in mempool", ("already spent in mempool",), ("unauthorized",))
    classify_rejection("transaction validation failed: txauth: missing output", ("missing output",), ("unauthorized", "already spent in mempool", "duplicate intent"))
    classify_rejection(
        "transaction hash is not canonical",
        ("transaction hash is not canonical", "unauthorized", "txv2: authorization"),
        ("already spent in mempool", "transaction already in mempool"),
    )
    try:
        classify_rejection(
            "transaction already in mempool",
            ("transaction hash is not canonical", "unauthorized", "txv2: authorization"),
            ("already spent in mempool", "transaction already in mempool"),
        )
    except Fail:
        pass
    else:
        raise Fail("stale advertised hash was treated as a duplicate")
    try:
        classify_rejection("input 0 references UTXO already spent in mempool", ("unauthorized",), ("already spent in mempool",))
    except Fail:
        pass
    else:
        raise Fail("spent-output rejection was accepted as authorization")
    try:
        refuse_data(Path("/tmp/not-a-store-sM9lKh"))
    except Fail:
        pass
    else:
        raise Fail("name guard did not refuse")
    print("HARNESS_SELF_CHECK_OK")
    print("nodes_started=false")
    print("profiles_not_started")
    return 0


def diag(base):
    return get(base, "/v1/diagnostic")


def canonical(base, envelope):
    try:
        body = get(base, "/v1/transaction?hash=" + envelope)
    except urllib.error.HTTPError:
        return False
    return bool(body.get("canonical"))


def mempool_has(base, envelope):
    return envelope in (diag(base).get("mempool") or [])


class Nodes:
    def __init__(self, binary, run, program):
        self.binary = binary
        self.run = run
        self.program = program
        self.procs = []
        self.meta = []

    def start(self, name, data):
        refuse_data(data)
        resolved = Path(data).resolve()
        for item in self.meta:
            if Path(item["data"]).resolve() != resolved:
                continue
            proc = next(proc for proc in self.procs if proc.pid == item["pid"])
            if proc.poll() is None:
                raise Fail("data dir is owned by a live process")
        log_path = self.run / ("%s.log" % name)
        log = open(log_path, "w")
        env = os.environ.copy()
        env["GOMAXPROCS"] = "1"
        proc = subprocess.Popen(
            [
                self.binary,
                "--network", "native-v2",
                "--coinbase-script-hex", self.program,
                "--data-dir", str(data),
                "--listen-ip", "127.0.0.1",
                "--port", "0",
                "--no-discovery",
                "--control", "127.0.0.1:0",
                "--mine-interval", "1s",
            ],
            stdout=log,
            stderr=subprocess.STDOUT,
            env=env,
            start_new_session=True,
            preexec_fn=lambda: os.nice(19),
        )
        self.procs.append(proc)
        try:
            pgid = os.getpgid(proc.pid)
        except ProcessLookupError as exc:
            raise Fail("node exited before its process group was recorded") from exc
        if pgid != proc.pid:
            try:
                proc.kill()
            except ProcessLookupError:
                pass
            raise Fail("node is not its own process group leader")
        control, network, peer = wait_ready(log_path, proc)
        item = {
            "name": name, "pid": proc.pid, "pgid": pgid, "control": control,
            "network": network, "peer": peer, "data": str(resolved), "log": str(log_path),
        }
        self.meta.append(item)
        return item

    def signal_owned(self, proc, item, sig):
        if proc.poll() is not None:
            return
        try:
            pgid = os.getpgid(proc.pid)
        except ProcessLookupError:
            return
        if pgid != item.get("pgid") or pgid != proc.pid:
            try:
                proc.send_signal(sig)
            except ProcessLookupError:
                return
            return
        try:
            os.killpg(pgid, sig)
        except ProcessLookupError:
            return

    def stop(self, item):
        proc = next(proc for proc in self.procs if proc.pid == item["pid"])
        self.signal_owned(proc, item, signal.SIGINT)
        try:
            proc.wait(timeout=8)
        except subprocess.TimeoutExpired:
            self.signal_owned(proc, item, signal.SIGKILL)
            try:
                proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                pass

    def _owned(self, proc):
        return next((item for item in self.meta if item["pid"] == proc.pid), None)

    def stop_all(self):
        for proc in self.procs:
            item = self._owned(proc)
            if item is None:
                self._signal_unrecorded(proc, signal.SIGINT)
            else:
                self.signal_owned(proc, item, signal.SIGINT)
        for proc in self.procs:
            item = self._owned(proc)
            try:
                proc.wait(timeout=8)
            except subprocess.TimeoutExpired:
                if item is None:
                    self._signal_unrecorded(proc, signal.SIGKILL)
                else:
                    self.signal_owned(proc, item, signal.SIGKILL)
                try:
                    proc.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    pass

    def _signal_unrecorded(self, proc, sig):
        if proc.poll() is not None:
            return
        try:
            pgid = os.getpgid(proc.pid)
        except ProcessLookupError:
            return
        if pgid != proc.pid:
            try:
                proc.send_signal(sig)
            except ProcessLookupError:
                return
            return
        try:
            os.killpg(pgid, sig)
        except ProcessLookupError:
            return


def run_v2dev(binary, args, stdout_path):
    env = os.environ.copy()
    env["GOMAXPROCS"] = "1"
    with open(stdout_path, "w") as handle:
        proc = subprocess.run([binary, "v2dev", *args], stdout=handle, stderr=subprocess.PIPE, env=env, check=False)
    text = Path(stdout_path).read_text()
    if proc.returncode != 0:
        raise Fail("v2dev %s failed: %s" % (args[0], proc.stderr.decode("utf-8", "replace")[-500:]))
    return json.loads(text)


def key_field(path, field):
    return json.loads(Path(path).read_text())[field]


def dump_chain(base, directory):
    directory.mkdir(parents=True, exist_ok=True)
    body = diag(base)
    (directory / "diagnostic.json").write_text(json.dumps(body))
    for height in range(int(body["height"]) + 1):
        block = get(base, "/v1/block?height=%d" % height)
        (directory / ("block-%04d.json" % height)).write_text(json.dumps(block))
    return body


def agree(nodes):
    views = [diag(item["control"]) for item in nodes]
    tips = {view["tip"] for view in views}
    digests = {view["state_digest"] for view in views}
    outstanding = {view["outstanding"] for view in views}
    work = {str(view["work"]) for view in views}
    heights = {view["height"] for view in views}
    profiles = {view["consensus_profile"] for view in views}
    if len(tips) != 1 or len(digests) != 1 or len(outstanding) != 1 or len(work) != 1 or profiles != {"native-v2"}:
        raise Fail("nodes disagree %s" % json.dumps({"tips": list(tips), "heights": list(heights), "digests": list(digests)}))
    return views[0]


def relay_then_mine(nodes, miner, envelope, timeout=25):
    others = [item for item in nodes if item is not miner]
    deadline = time.time() + 12
    seen = {item["name"]: False for item in others}
    while time.time() < deadline and not all(seen.values()):
        for item in others:
            if mempool_has(item["control"], envelope):
                seen[item["name"]] = True
        time.sleep(0.3)
    mining(miner["control"], True)
    def included():
        return all(canonical(item["control"], envelope) for item in nodes)
    try:
        wait_until("canonical " + envelope[:12], lambda: "ok" if included() else "waiting", timeout)
    finally:
        mining_settled(miner)
    if not all(seen.values()):
        raise Fail("relay missing before mining: %s" % json.dumps(seen))
    agree(nodes)
    return seen


def smoke(binary, run):
    blocked = refuse_heavy("smoke", run)
    if blocked is not None:
        return blocked
    run.mkdir(parents=True, exist_ok=True)
    free = disk_free(run)
    if free < MIN_FREE:
        print("RESOURCE_LIMIT free=%d" % free)
        return 2
    keys = run / "keys"
    keys.mkdir()
    (run / "document.txt").write_bytes(DOC)
    nodes = None
    evidence = {"profile": "smoke", "nodes_started": False, "binary_qualified": False, "harness_sha256": harness_id()}
    try:
        stamp_binary(evidence, binary)
        run_v2dev(binary, ["keygen", "--kind", "classical", "--out", str(keys / "miner.json")], run / "miner.pub.json")
        run_v2dev(binary, ["keygen", "--kind", "mldsa", "--out", str(keys / "ml.json")], run / "ml.pub.json")
        run_v2dev(binary, ["keygen", "--kind", "hybrid", "--out", str(keys / "hybrid.json")], run / "hybrid.pub.json")
        program = key_field(run / "miner.pub.json", "program_hex")
        mlock = key_field(run / "ml.pub.json", "lock_body_hex")
        hlock = key_field(run / "hybrid.pub.json", "lock_body_hex")
        nodes = Nodes(binary, run, program)
        n0 = nodes.start("n0", run / "n0")
        n1 = nodes.start("n1", run / "n1")
        n2 = nodes.start("n2", run / "n2")
        group = [n0, n1, n2]
        evidence["nodes_started"] = True
        evidence["nodes"] = [{k: item[k] for k in ("name", "pid", "pgid", "control", "network", "peer")} for item in group]
        if len({item["network"] for item in group}) != 1:
            raise Fail("network digest mismatch")
        for item in (n1, n2):
            status, body = post(item["control"], "/v1/connect", {"addr": n0["peer"]})
            if status != 200:
                raise Fail("connect %s %s" % (item["name"], body))
        status, body = post(n1["control"], "/v1/connect", {"addr": n2["peer"]})
        if status != 200:
            raise Fail("connect n1 to n2 %s" % body)
        wait_until("peers", lambda: "ok" if diag(n0["control"]).get("peer_count", 0) >= 2 else diag(n0["control"]).get("peer_count"), 20)
        if disk_free(run) < STOP_FREE:
            print("RESOURCE_LIMIT")
            return 2
        mining(n0["control"], True)
        def funded():
            coins = [u for u in diag(n0["control"]).get("utxos", []) if u.get("coinbase") and u.get("value") == 1000000]
            return "ok" if coins else "waiting"
        wait_until("coinbase", funded, 30)
        mining_settled(n0)
        wait_until(
            "coinbase sync",
            lambda: "ok" if len({diag(item["control"])["tip"] for item in group}) == 1 else [diag(item["control"])["height"] for item in group],
            30,
        )
        tip = agree(group)
        evidence["after_coinbase"] = {"tip": tip["tip"], "height": tip["height"], "state_digest": tip["state_digest"]}
        post(n2["control"], "/v1/disconnect", {})
        wait_until("n2 isolated", lambda: "ok" if diag(n2["control"]).get("peer_count", 1) == 0 else diag(n2["control"]).get("peer_count"), 15)
        isolated_height = diag(n2["control"])["height"]
        mining(n0["control"], True)
        wait_until("miner advanced", lambda: "ok" if diag(n0["control"])["height"] > isolated_height else diag(n0["control"])["height"], 25)
        mining_settled(n0)
        if diag(n2["control"])["height"] != isolated_height:
            raise Fail("partition did not keep n2 behind")
        evidence["partition_height"] = isolated_height
        status, body = post(n2["control"], "/v1/connect", {"addr": n0["peer"]})
        if status != 200:
            raise Fail("reconnect %s" % body)
        wait_until("resync", lambda: "ok" if diag(n2["control"])["tip"] == diag(n0["control"])["tip"] else diag(n2["control"])["height"], 30)
        agree(group)
        evidence["partition"] = "PASS"
        coins = [u for u in diag(n0["control"]).get("utxos", []) if u.get("coinbase") and u.get("value") == 1000000]
        coins.sort(key=lambda item: item["height"])
        coin = coins[0]["tx_hash"]
        network = n0["network"]
        anchor = run_v2dev(binary, [
            "anchor", "--network", network, "--key", str(keys / "miner.json"), "--prev", coin, "--index", "0",
            "--prev-value", "1000000", "--fee", "10000", "--document", str(run / "document.txt"), "--salt-hex", SALT,
            "--change-body", program, "--change-value", "990000", "--control", n0["control"],
            "--tx-out", str(run / "anchor.tx.json"),
        ], run / "anchor.json")
        evidence["anchor_relay"] = relay_then_mine(group, n0, anchor["envelope"])
        for item, name in ((n0, "prove-n0.json"), (n1, "prove-n1.json")):
            run_v2dev(binary, [
                "prove", "--control", item["control"], "--envelope", anchor["envelope"],
                "--document", str(run / "document.txt"), "--salt-hex", SALT,
                "--min-confirmations", "0", "--require-member",
            ], run / name)
        split = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "miner.json"), "--prev", anchor["intent"], "--index", "1",
            "--prev-value", "990000", "--fee", "4000", "--control", n0["control"],
            "--out", "mldsa:%s:200000" % mlock, "--out", "hybrid:%s:200000" % hlock, "--out", "legacy:%s:586000" % program,
            "--tx-out", str(run / "split.tx.json"),
        ], run / "split.json")
        evidence["split_relay"] = relay_then_mine(group, n0, split["envelope"])
        ml = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "ml.json"), "--prev", split["intent"], "--index", "0",
            "--prev-value", "200000", "--fee", "20000", "--control", n0["control"],
            "--out", "legacy:%s:180000" % program, "--tx-out", str(run / "ml.tx.json"),
        ], run / "ml-spend.json")
        hybrid = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "hybrid.json"), "--prev", split["intent"], "--index", "1",
            "--prev-value", "200000", "--fee", "20000", "--control", n0["control"],
            "--out", "legacy:%s:180000" % program, "--tx-out", str(run / "hybrid.tx.json"),
        ], run / "hybrid-spend.json")
        # Both spends are submitted before either is mined. Relay must be visible first.
        deadline = time.time() + 12
        pending = {ml["envelope"], hybrid["envelope"]}
        seen = {item["name"]: set() for item in (n1, n2)}
        while time.time() < deadline and not all(pending <= found for found in seen.values()):
            for item in (n1, n2):
                body = diag(item["control"])
                seen[item["name"]] |= pending & set(body.get("mempool") or [])
            time.sleep(0.3)
        if not all(pending <= found for found in seen.values()):
            raise Fail("mixed relay missing: %s" % json.dumps({key: list(value) for key, value in seen.items()}))
        evidence["ml_hybrid_relay"] = "PASS"
        mining(n0["control"], True)
        wait_until("ml and hybrid canonical", lambda: "ok" if all(canonical(item["control"], env) for item in group for env in pending) else "waiting", 40)
        mining_settled(n0)
        agree(group)
        bad = json.loads((run / "ml.tx.json").read_text())
        script = bad["Inputs"][0]["ScriptSig"]
        raw = bytearray(__import__("base64").b64decode(script))
        raw[-1] ^= 0x01
        bad["Inputs"][0]["ScriptSig"] = __import__("base64").b64encode(bytes(raw)).decode()
        status, body = post(n0["control"], "/v1/transaction", bad)
        evidence["invalid_http"] = status
        evidence["invalid_accepted"] = bool(body.get("accepted"))
        if body.get("accepted"):
            raise Fail("invalid authorization was accepted")
        time.sleep(1)
        for item in group:
            if mempool_has(item["control"], ml["envelope"]) and not canonical(item["control"], ml["envelope"]):
                pass
            flipped = body.get("envelope") or body.get("tx")
            if flipped and mempool_has(item["control"], flipped):
                raise Fail("invalid transaction entered %s mempool" % item["name"])
        evidence["invalid_authorization"] = "PASS"
        final = agree(group)
        evidence["final"] = {key: final[key] for key in ("tip", "height", "work", "outstanding", "coinbase_paid", "state_digest", "consensus_profile", "network", "utxo_count")}
        for item in group:
            dump_chain(item["control"], run / item["name"] / "chain")
        nodes.stop(n2)
        restarted = nodes.start("n2b", Path(n2["data"]))
        restarted_view = diag(restarted["control"])
        if restarted_view["tip"] != final["tip"] or restarted_view["consensus_profile"] != "native-v2":
            raise Fail("restart diverged")
        evidence["restart"] = "PASS"
        nodes.stop(restarted)
        reject = subprocess.run(
            [binary, "--network", "devnet", "--data-dir", n2["data"], "--listen-ip", "127.0.0.1", "--port", "0", "--no-discovery", "--control", "127.0.0.1:0"],
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, env={**os.environ, "GOMAXPROCS": "1"}, check=False,
        )
        (run / "devnet-reject.log").write_bytes(reject.stdout)
        if reject.returncode == 0 or b"refusing" not in reject.stdout:
            raise Fail("devnet open was not refused")
        evidence["devnet_refusal"] = "PASS"
        script = genesis_script(program)
        check_proof(run, "n0", anchor["envelope"])
        for name in ("n0", "n1", "n2"):
            replay_history(run, name, script)
        evidence["replay"] = "PARTIAL_PQ_NOT_VERIFIED"
        evidence["result"] = "SMOKE_OK"
        (run / "result.json").write_text(json.dumps(evidence, indent=2))
        print("SMOKE_OK tip=%s height=%s" % (final["tip"], final["height"]))
        return 0
    except Exception as exc:
        evidence["result"] = "FAIL"
        evidence["error"] = str(exc)
        (run / "result.json").write_text(json.dumps(evidence, indent=2))
        print("FAIL", exc, file=sys.stderr)
        return 1
    finally:
        if nodes is not None:
            nodes.stop_all()


# Acceptance criteria are fixed here, before a profile is allowed to start.
# Shorter-heavier work is not in the operational profile: native-v2 rejects
# retarget overrides. That case is TestShorterHeavierBranchWins.
# Same-block parent and child is the in-process chain test. The mempool does
# not admit a child while its parent is only an unconfirmed envelope.
CRITERIA = {
    "standard": {
        "nodes": 3,
        "min_transactions": 12,
        "relay_before_mine": True,
        "per_node_canonical": True,
        "invalid_witness_rejected": True,
        "restart_same_tip": True,
        "partition_then_resume": True,
        "independent_replay": "PARTIAL_PQ_NOT_VERIFIED",
        "copies_database": False,
    },
    "adversarial": {
        "nodes": 3,
        "equal_work_keeps_incumbent": True,
        "reconnect_does_not_flip_equal_work": True,
        "strictly_greater_work_reorgs": True,
        "shorter_heavier": "unit_test_only_operational_profile_forbids_retarget",
        "winning_branch_has_document_classical_ml_hybrid": True,
        "losing_branch_conflicting_spend_rejected_after_reorg": True,
        "copies_database": False,
        "independent_replay": "PARTIAL_PQ_NOT_VERIFIED",
    },
    "witness": {
        "nodes": 3,
        "same_intent_distinct_witnesses": True,
        "child_references_intent": True,
        "alternative_witnesses_while_partitioned": True,
        "equal_work_keeps_incumbent": True,
        "heavier_branch_preserves_child": True,
        "duplicate_intent_rejected": True,
        "invalid_witness_rejected": True,
        "same_block_parent_child": "in_process_only",
        "restart_same_tip": True,
        "independent_replay": "PARTIAL_PQ_NOT_VERIFIED",
        "copies_database": False,
    },
    "extended": {
        "implemented": False,
        "reason": "endurance-length native-v2 run is not defined and was not started",
    },
}


def harness_id():
    return hashlib.sha256(Path(__file__).read_bytes()).hexdigest()


def genesis_script(program_hex):
    program = bytes.fromhex(program_hex)
    if len(program) != 20:
        raise Fail("coinbase program must be 20 bytes")
    return b"ADNV2" + (1).to_bytes(2, "big") + program


def require_free(path):
    if disk_free(path) < STOP_FREE:
        raise ResourceLimit("free space below 1GiB near %s" % path)


def view_fields(base):
    view = diag(base)
    return {key: view[key] for key in ("tip", "height", "work", "outstanding", "coinbase_paid", "state_digest")}


def mine_until(node, predicate, timeout):
    require_free(Path(node["data"]))
    if predicate() != "ok":
        mining(node["control"], True)
        try:
            wait_until("mine " + node["name"], predicate, timeout)
        finally:
            mining(node["control"], False)
    return mining_settled(node)


def align_heights(left, right, cap):
    for _ in range(3):
        left_view = mining_settled(left)
        right_view = mining_settled(right)
        if left_view["height"] == right_view["height"]:
            if str(left_view["work"]) != str(right_view["work"]):
                raise Fail("equal height did not produce equal work")
            return left_view["height"]
        if max(left_view["height"], right_view["height"]) > cap:
            raise Fail("height cap %s exceeded while aligning branches" % cap)
        if left_view["height"] < right_view["height"]:
            behind, ahead_view = left, right_view
        else:
            behind, ahead_view = right, left_view
        target = ahead_view["height"]
        ahead_tip = ahead_view["tip"]
        mine_until(
            behind,
            lambda node=behind, goal=target: "ok" if diag(node["control"])["height"] >= goal else diag(node["control"])["height"],
            60,
        )
        still = left if behind is right else right
        after = diag(still["control"])
        if after["tip"] != ahead_tip or after["height"] != ahead_view["height"]:
            raise Fail("the settled side moved while the other caught up")
    raise Fail("branch heights did not meet")


def utxo_hit(base, intent, index):
    for item in diag(base).get("utxos", []):
        if item.get("tx_hash") == intent and item.get("index") == index:
            return item
    return None


def flip_script(tx):
    copied = json.loads(json.dumps(tx))
    raw = bytearray(base64.b64decode(copied["Inputs"][0]["ScriptSig"]))
    raw[-1] ^= 0x01
    copied["Inputs"][0]["ScriptSig"] = base64.b64encode(bytes(raw)).decode()
    return copied


def reject_tx(nodes, tx, label, require, forbid):
    status, body = post(nodes[0]["control"], "/v1/transaction", tx)
    if body.get("accepted"):
        raise Fail("%s was accepted" % label)
    reason = body.get("error")
    if not isinstance(reason, str):
        reason = json.dumps(body)
    try:
        classify_rejection(reason, require, forbid)
    except Fail as exc:
        raise Fail("%s %s" % (label, exc)) from exc
    flipped = body.get("envelope")
    time.sleep(0.5)
    if flipped:
        for item in nodes:
            if mempool_has(item["control"], flipped) or canonical(item["control"], flipped):
                raise Fail("%s entered %s" % (label, item["name"]))
    return {"http": status, "error": reason[:300], "required": list(require), "forbidden": list(forbid)}


REPLAY_REQUIRED = (
    "ENCODING_OK",
    "GENESIS_IDENTITY_OK",
    "BLOCK_HASH_OK",
    "POW_OK",
    "DIFFICULTY_OK",
    "CLASSICAL_AUTH_OK",
    "MONETARY_REPLAY_OK",
    "STATE_DIGEST_OK",
    "NODE_AGREEMENT_OK",
    "PQ_AUTH_NOT_VERIFIED",
)


def replay_history(run, name, script):
    proc = subprocess.run(
        [sys.executable, str(ROOT / "tools/protocolref/v2hist.py"), str(run / name / "chain"), script.hex()],
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, check=False,
    )
    (run / ("%s-replay.txt" % name)).write_bytes(proc.stdout)
    tokens = proc.stdout.decode().split()
    for required in REPLAY_REQUIRED:
        if required not in tokens:
            raise Fail("%s replay missing %s" % (name, required))
    if "COMPLETE" in tokens or "HYBRID_AUTH_OK" in tokens or "PQ_AUTH_OK" in tokens:
        raise Fail("%s replay overclaimed verification" % name)
    if proc.returncode != 0:
        raise Fail("%s replay exit %s" % (name, proc.returncode))


def check_proof(run, name, envelope):
    proc = subprocess.run(
        [sys.executable, str(ROOT / "tools/protocolref/v2proof.py"), str(run / name / "chain"), str(run / "document.txt"), SALT, envelope],
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, check=False,
    )
    (run / "proof.txt").write_bytes(proc.stdout)
    tokens = proc.stdout.decode().split()
    for required in ("DOC_COMMIT_OK", "CANONICAL_MEMBER_OK", "DISPLACED_CANONICAL_MEMBER_REJECTED", "SIGNATURES_NOT_VERIFIED"):
        if required not in tokens:
            raise Fail("proof missing %s" % required)
    if proc.returncode != 0:
        raise Fail("independent proof failed")


def write_result(run, evidence):
    (run / "result.json").write_text(json.dumps(evidence, indent=2) + "\n")


def finish_limit(run, evidence, exc):
    evidence["result"] = "RESOURCE_LIMIT"
    evidence["error"] = str(exc)
    write_result(run, evidence)
    print("RESOURCE_LIMIT", exc, file=sys.stderr)
    return 2


def finish_fail(run, evidence, exc):
    evidence["result"] = "FAIL"
    evidence["error"] = str(exc)
    write_result(run, evidence)
    print("FAIL", exc, file=sys.stderr)
    return 1


def endurance_active():
    try:
        out = subprocess.run(
            [
                "systemctl", "--user", "show", "adreno-24h-e70825d326bf.service",
                "-p", "ActiveState", "-p", "SubState", "-p", "ExecMainExitTimestamp",
            ],
            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, timeout=5, check=False,
        )
    except (OSError, subprocess.TimeoutExpired):
        return True
    fields = dict(line.split("=", 1) for line in out.stdout.splitlines() if "=" in line)
    return fields.get("ActiveState") == "active" and fields.get("SubState") == "running" and not fields.get("ExecMainExitTimestamp")


def refuse_heavy(profile, run):
    if any(token in str(run) for token in ("adreno-tx-endurance", "sM9lKh")):
        print("refusing endurance path")
        return 2
    if endurance_active():
        run.mkdir(parents=True, exist_ok=True)
        record = {
            "profile": profile,
            "result": "BLOCKED",
            "reason": "adreno-24h-e70825d326bf.service is active and has no exit timestamp",
            "criteria": CRITERIA.get(profile, {}),
            "nodes_started": False,
            "harness_sha256": harness_id(),
        }
        (run / "result.json").write_text(json.dumps(record, indent=2) + "\n")
        print("BLOCKED")
        print("profile=%s was not started" % profile)
        print("endurance service is active")
        return 3
    free = disk_free(run if run.exists() else run.parent)
    if free < MIN_FREE:
        print("RESOURCE_LIMIT free=%d" % free)
        return 2
    return None


def relay_all(nodes, envelope):
    for item in nodes:
        if not mempool_has(item["control"], envelope):
            return False
    return True


def standard(binary, run):
    """Twelve-transaction three-process run. Not invoked while endurance is active."""
    blocked = refuse_heavy("standard", run)
    if blocked is not None:
        return blocked
    run.mkdir(parents=True, exist_ok=True)
    keys = run / "keys"
    keys.mkdir()
    (run / "document.txt").write_bytes(DOC)
    nodes = None
    evidence = {
        "profile": "standard",
        "criteria": CRITERIA["standard"],
        "harness_sha256": harness_id(),
        "nodes_started": False,
        "copies_database": False,
        "binary_qualified": False,
        "transactions": [],
    }
    try:
        stamp_binary(evidence, binary)
        run_v2dev(binary, ["keygen", "--kind", "classical", "--out", str(keys / "miner.json")], run / "miner.pub.json")
        run_v2dev(binary, ["keygen", "--kind", "mldsa", "--out", str(keys / "ml.json")], run / "ml.pub.json")
        run_v2dev(binary, ["keygen", "--kind", "hybrid", "--out", str(keys / "hybrid.json")], run / "hybrid.pub.json")
        program = key_field(run / "miner.pub.json", "program_hex")
        mlock = key_field(run / "ml.pub.json", "lock_body_hex")
        hlock = key_field(run / "hybrid.pub.json", "lock_body_hex")
        nodes = Nodes(binary, run, program)
        group = [nodes.start("n0", run / "n0"), nodes.start("n1", run / "n1"), nodes.start("n2", run / "n2")]
        evidence["nodes_started"] = True
        for item in group[1:]:
            status, _body = post(item["control"], "/v1/connect", {"addr": group[0]["peer"]})
            if status != 200:
                raise Fail("connect")
        status, _body = post(group[1]["control"], "/v1/connect", {"addr": group[2]["peer"]})
        if status != 200:
            raise Fail("connect peers")
        wait_until("peers", lambda: "ok" if diag(group[0]["control"]).get("peer_count", 0) >= 2 else "waiting", 20)
        require_free(run)
        mining(group[0]["control"], True)
        wait_until("coinbase", lambda: "ok" if any(u.get("coinbase") and u.get("value") == 1000000 for u in diag(group[0]["control"]).get("utxos", [])) else "waiting", 40)
        mining_settled(group[0])
        wait_until("sync", lambda: "ok" if len({diag(item["control"])["tip"] for item in group}) == 1 else "waiting", 30)
        network = group[0]["network"]
        coins = [u for u in diag(group[0]["control"]).get("utxos", []) if u.get("coinbase") and u.get("value") == 1000000]
        coins.sort(key=lambda item: item["height"])
        coin = coins[0]["tx_hash"]
        anchor = run_v2dev(binary, [
            "anchor", "--network", network, "--key", str(keys / "miner.json"), "--prev", coin, "--index", "0",
            "--prev-value", "1000000", "--fee", "10000", "--document", str(run / "document.txt"), "--salt-hex", SALT,
            "--change-body", program, "--change-value", "990000", "--control", group[0]["control"],
            "--tx-out", str(run / "anchor.tx.json"),
        ], run / "anchor.json")
        evidence["transactions"].append(anchor["envelope"])
        # The mempool does not admit a child of an unconfirmed intent.
        relay_then_mine(group, group[0], anchor["envelope"])
        change = anchor["intent"]
        value = 990000
        for i in range(8):
            fee = 1000
            value -= fee
            spent = run_v2dev(binary, [
                "spend", "--network", network, "--key", str(keys / "miner.json"), "--prev", change, "--index", "1" if i == 0 else "0",
                "--prev-value", str(value + fee), "--fee", str(fee), "--control", group[0]["control"],
                "--out", "legacy:%s:%d" % (program, value),
                "--tx-out", str(run / ("c%d.tx.json" % i)),
            ], run / ("c%d.json" % i))
            evidence["transactions"].append(spent["envelope"])
            relay_then_mine(group, group[0], spent["envelope"])
            change = spent["intent"]
        if len(evidence["transactions"]) < CRITERIA["standard"]["min_transactions"]:
            # Anchor plus eight classical spends is 9. The split below reaches 12.
            pass
        split = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "miner.json"), "--prev", change, "--index", "0",
            "--prev-value", str(value), "--fee", "4000", "--control", group[0]["control"],
            "--out", "mldsa:%s:200000" % mlock, "--out", "hybrid:%s:200000" % hlock,
            "--out", "legacy:%s:%d" % (program, value - 4000 - 400000),
            "--tx-out", str(run / "split.tx.json"),
        ], run / "split.json")
        evidence["transactions"].append(split["envelope"])
        relay_then_mine(group, group[0], split["envelope"])
        for name, key, prev_value, lock in (
            ("ml", keys / "ml.json", 200000, mlock),
            ("hybrid", keys / "hybrid.json", 200000, hlock),
        ):
            spent = run_v2dev(binary, [
                "spend", "--network", network, "--key", str(key), "--prev", split["intent"],
                "--index", "0" if name == "ml" else "1", "--prev-value", str(prev_value), "--fee", "20000",
                "--control", group[0]["control"], "--out", "legacy:%s:%d" % (program, prev_value - 20000),
                "--tx-out", str(run / ("%s.tx.json" % name)),
            ], run / ("%s.json" % name))
            wait_until(name, lambda env=spent["envelope"]: "ok" if relay_all(group, env) else "waiting", 20)
            evidence["transactions"].append(spent["envelope"])
        if len(evidence["transactions"]) < 12:
            raise Fail("population %d" % len(evidence["transactions"]))
        ml_env = json.loads((run / "ml.json").read_text())["envelope"]
        bad = flip_script(json.loads((run / "ml.tx.json").read_text()))
        evidence["invalid_http"] = reject_tx(
            group, bad, "invalid witness",
            ("transaction hash is not canonical", "unauthorized", "txv2: authorization"),
            ("already spent in mempool", "transaction already in mempool"),
        )
        if not all(mempool_has(item["control"], ml_env) for item in group):
            raise Fail("valid ML-DSA transaction left the mempool")
        mining(group[0]["control"], True)
        def settled():
            tips = {diag(item["control"])["tip"] for item in group}
            if len(tips) != 1:
                return "tips"
            for env in evidence["transactions"]:
                if not all(canonical(item["control"], env) for item in group):
                    return "canonical"
            return "ok"
        wait_until("canonical", settled, 90)
        mining_settled(group[0])
        for env in evidence["transactions"]:
            for item in group:
                if not canonical(item["control"], env):
                    raise Fail("%s missing canonical %s" % (item["name"], env[:16]))
        evidence["invalid_witness"] = "PASS"
        post(group[2]["control"], "/v1/disconnect", {})
        wait_until("n2 isolated", lambda: "ok" if diag(group[2]["control"]).get("peer_count", 1) == 0 else "waiting", 15)
        isolated = view_fields(group[2]["control"])
        mine_until(group[0], lambda: "ok" if diag(group[0]["control"])["height"] > isolated["height"] else "waiting", 40)
        if view_fields(group[2]["control"])["tip"] != isolated["tip"]:
            raise Fail("partition did not keep n2 behind")
        evidence["partition_height"] = isolated["height"]
        status, _body = post(group[2]["control"], "/v1/connect", {"addr": group[0]["peer"]})
        if status != 200:
            raise Fail("reconnect")
        wait_until("resync", lambda: "ok" if diag(group[2]["control"])["tip"] == diag(group[0]["control"])["tip"] else "waiting", 40)
        final = agree(group)
        evidence["partition"] = "PASS"
        for item in group:
            dump_chain(item["control"], run / item["name"] / "chain")
        script = genesis_script(program)
        check_proof(run, "n0", anchor["envelope"])
        for item in group:
            replay_history(run, item["name"], script)
        evidence["replay"] = "PARTIAL_PQ_NOT_VERIFIED"
        evidence["final"] = {key: final[key] for key in ("tip", "height", "work", "outstanding", "coinbase_paid", "state_digest", "network")}
        nodes.stop(group[2])
        restarted = nodes.start("n2b", Path(group[2]["data"]))
        restarted_view = diag(restarted["control"])
        if restarted_view["tip"] != final["tip"] or restarted_view["state_digest"] != final["state_digest"]:
            raise Fail("restart diverged")
        evidence["restart"] = "PASS"
        nodes.stop(restarted)
        if final["network"] != evidence["identity"]["network"]:
            raise Fail("actual network differs from sealed identity record")
        evidence["result"] = "PASS"
        write_result(run, evidence)
        print("STANDARD_OK tip=%s height=%s txs=%d" % (final["tip"], final["height"], len(evidence["transactions"])))
        return 0
    except ResourceLimit as exc:
        return finish_limit(run, evidence, exc)
    except Exception as exc:
        return finish_fail(run, evidence, exc)
    finally:
        if nodes is not None:
            nodes.stop_all()


def connect_pair(src, dst):
    status, body = post(src["control"], "/v1/connect", {"addr": dst["peer"]})
    if status != 200:
        raise Fail("connect %s %s" % (src["name"], body))


def wait_mempool(nodes, envelope, timeout=20):
    wait_until(
        "relay " + envelope[:12],
        lambda: "ok" if all(mempool_has(item["control"], envelope) for item in nodes) else "waiting",
        timeout,
    )


def adversarial(binary, run):
    """Competing branches with a document on the eventual winner. No database copy."""
    blocked = refuse_heavy("adversarial", run)
    if blocked is not None:
        return blocked
    run.mkdir(parents=True, exist_ok=True)
    keys = run / "keys"
    keys.mkdir()
    (run / "document.txt").write_bytes(DOC)
    nodes = None
    evidence = {
        "profile": "adversarial",
        "criteria": CRITERIA["adversarial"],
        "harness_sha256": harness_id(),
        "nodes_started": False,
        "copies_database": False,
        "binary_qualified": False,
        "shorter_heavier": "NOT_RUN_OPERATIONAL_PROFILE",
    }
    try:
        stamp_binary(evidence, binary)
        run_v2dev(binary, ["keygen", "--kind", "classical", "--out", str(keys / "miner.json")], run / "miner.pub.json")
        run_v2dev(binary, ["keygen", "--kind", "mldsa", "--out", str(keys / "ml.json")], run / "ml.pub.json")
        run_v2dev(binary, ["keygen", "--kind", "hybrid", "--out", str(keys / "hybrid.json")], run / "hybrid.pub.json")
        program = key_field(run / "miner.pub.json", "program_hex")
        mlock = key_field(run / "ml.pub.json", "lock_body_hex")
        hlock = key_field(run / "hybrid.pub.json", "lock_body_hex")
        nodes = Nodes(binary, run, program)
        n0 = nodes.start("n0", run / "n0")
        n1 = nodes.start("n1", run / "n1")
        n2 = nodes.start("n2", run / "n2")
        evidence["nodes_started"] = True
        group = [n0, n1, n2]
        for item in (n1, n2):
            connect_pair(item, n0)
        wait_until("peers", lambda: "ok" if diag(n0["control"]).get("peer_count", 0) >= 2 else "waiting", 20)
        require_free(run)
        mining(n0["control"], True)
        wait_until(
            "shared coinbase",
            lambda: "ok" if any(u.get("coinbase") and u.get("value") == 1000000 for u in diag(n0["control"]).get("utxos", [])) and len({diag(item["control"])["tip"] for item in group}) == 1 else "waiting",
            40,
        )
        mining_settled(n0)
        shared_tip = diag(n0["control"])["tip"]
        coins = [u for u in diag(n0["control"]).get("utxos", []) if u.get("coinbase") and u.get("value") == 1000000]
        coins.sort(key=lambda item: item["height"])
        coin = coins[0]["tx_hash"]
        network = n0["network"]
        post(n1["control"], "/v1/disconnect", {})
        wait_until("n1 isolated", lambda: "ok" if diag(n1["control"]).get("peer_count", 1) == 0 else "waiting", 15)
        anchor = run_v2dev(binary, [
            "anchor", "--network", network, "--key", str(keys / "miner.json"), "--prev", coin, "--index", "0",
            "--prev-value", "1000000", "--fee", "10000", "--document", str(run / "document.txt"), "--salt-hex", SALT,
            "--change-body", program, "--change-value", "990000", "--control", n0["control"],
            "--tx-out", str(run / "anchor.tx.json"),
        ], run / "anchor.json")
        wait_mempool((n0, n2), anchor["envelope"])
        if mempool_has(n1["control"], anchor["envelope"]):
            raise Fail("anchor reached the partitioned node")
        mine_until(n0, lambda: "ok" if canonical(n0["control"], anchor["envelope"]) else "waiting", 40)
        split = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "miner.json"), "--prev", anchor["intent"], "--index", "1",
            "--prev-value", "990000", "--fee", "4000", "--control", n0["control"],
            "--out", "mldsa:%s:200000" % mlock, "--out", "hybrid:%s:200000" % hlock, "--out", "legacy:%s:586000" % program,
            "--tx-out", str(run / "split.tx.json"),
        ], run / "split.json")
        wait_mempool((n0, n2), split["envelope"])
        mine_until(n0, lambda: "ok" if canonical(n0["control"], split["envelope"]) else "waiting", 40)
        ml = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "ml.json"), "--prev", split["intent"], "--index", "0",
            "--prev-value", "200000", "--fee", "20000", "--control", n0["control"],
            "--out", "legacy:%s:180000" % program, "--tx-out", str(run / "ml.tx.json"),
        ], run / "ml.json")
        hybrid = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "hybrid.json"), "--prev", split["intent"], "--index", "1",
            "--prev-value", "200000", "--fee", "20000", "--control", n0["control"],
            "--out", "legacy:%s:180000" % program, "--tx-out", str(run / "hybrid.tx.json"),
        ], run / "hybrid.json")
        wait_mempool((n0, n2), ml["envelope"])
        wait_mempool((n0, n2), hybrid["envelope"])
        mine_until(
            n0,
            lambda: "ok" if canonical(n0["control"], ml["envelope"]) and canonical(n0["control"], hybrid["envelope"]) else "waiting",
            50,
        )
        conflict = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "miner.json"), "--prev", coin, "--index", "0",
            "--prev-value", "1000000", "--fee", "1000", "--control", n1["control"],
            "--out", "legacy:%s:999000" % program, "--tx-out", str(run / "conflict.tx.json"),
        ], run / "conflict.json")
        mine_until(n1, lambda: "ok" if canonical(n1["control"], conflict["envelope"]) else "waiting", 40)
        align_heights(n0, n1, diag(n0["control"])["height"] + 3)
        wait_until("n2 caught n0", lambda: "ok" if diag(n2["control"])["tip"] == diag(n0["control"])["tip"] else "waiting", 30)
        mining_settled(n0)
        mining_settled(n1)
        if diag(n0["control"])["tip"] == diag(n1["control"])["tip"]:
            raise Fail("partition did not create distinct branches")
        evidence["before_reorg"] = {item["name"]: view_fields(item["control"]) for item in group}
        left_view = diag(n0["control"])
        right_view = diag(n1["control"])
        left = left_view["tip"]
        right = right_view["tip"]
        snapshots = {
            n0["name"]: (left, left_view["height"], str(left_view["work"])),
            n1["name"]: (right, right_view["height"], str(right_view["work"])),
        }
        connect_pair(n1, n0)
        evidence["equal_work_validated_blocks"] = observe_incumbents((n0, n1), snapshots)
        evidence["equal_work"] = "PASS"
        equal_height = diag(n0["control"])["height"]
        mine_until(n0, lambda: "ok" if diag(n0["control"])["height"] > equal_height else "waiting", 40)
        wait_until(
            "heavier convergence",
            lambda: "ok" if diag(n1["control"])["tip"] == diag(n0["control"])["tip"] and diag(n2["control"])["tip"] == diag(n0["control"])["tip"] else "waiting",
            40,
        )
        final = agree(group)
        if final["height"] <= equal_height or final["tip"] in (left, right, shared_tip):
            raise Fail("heavier branch did not replace both incumbents")
        winning = (anchor["envelope"], split["envelope"], ml["envelope"], hybrid["envelope"])
        for item in group:
            for env in winning:
                if not canonical(item["control"], env):
                    raise Fail("winning transaction missing on %s" % item["name"])
            if canonical(item["control"], conflict["envelope"]):
                raise Fail("losing spend still canonical on %s" % item["name"])
            if utxo_hit(item["control"], conflict["intent"], 0) is not None:
                raise Fail("losing output still present on %s" % item["name"])
        ghost = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "miner.json"), "--prev", conflict["intent"], "--index", "0",
            "--prev-value", "999000", "--fee", "1000", "--out", "legacy:%s:998000" % program,
            "--tx-out", str(run / "ghost.tx.json"),
        ], run / "ghost.json")
        evidence["losing_spend_http"] = reject_tx(
            group, json.loads((run / "ghost.tx.json").read_text()), "spend of losing output",
            ("missing output",),
            ("unauthorized", "already spent in mempool", "duplicate intent"),
        )
        evidence["ghost_intent"] = ghost["intent"]
        evidence["after_reorg"] = {item["name"]: view_fields(item["control"]) for item in group}
        for item in group:
            dump_chain(item["control"], run / item["name"] / "chain")
        check_proof(run, "n0", anchor["envelope"])
        script = genesis_script(program)
        for item in group:
            replay_history(run, item["name"], script)
        evidence["replay"] = "PARTIAL_PQ_NOT_VERIFIED"
        evidence["final"] = {key: final[key] for key in ("tip", "height", "work", "outstanding", "coinbase_paid", "state_digest", "network")}
        if final["network"] != evidence["identity"]["network"]:
            raise Fail("actual network differs from sealed identity record")
        evidence["result"] = "PASS"
        write_result(run, evidence)
        print("ADVERSARIAL_OK tip=%s height=%s" % (final["tip"], final["height"]))
        return 0
    except ResourceLimit as exc:
        return finish_limit(run, evidence, exc)
    except Exception as exc:
        return finish_fail(run, evidence, exc)
    finally:
        if nodes is not None:
            nodes.stop_all()


def witness(binary, run):
    """Two ML-DSA witnesses of one intent, then a child, across a real partition."""
    blocked = refuse_heavy("witness", run)
    if blocked is not None:
        return blocked
    run.mkdir(parents=True, exist_ok=True)
    keys = run / "keys"
    keys.mkdir()
    nodes = None
    evidence = {
        "profile": "witness",
        "criteria": CRITERIA["witness"],
        "harness_sha256": harness_id(),
        "nodes_started": False,
        "copies_database": False,
        "binary_qualified": False,
        "same_block_parent_child": "NOT_RUN_IN_PROCESS_ONLY",
    }
    try:
        stamp_binary(evidence, binary)
        run_v2dev(binary, ["keygen", "--kind", "classical", "--out", str(keys / "miner.json")], run / "miner.pub.json")
        run_v2dev(binary, ["keygen", "--kind", "mldsa", "--out", str(keys / "ml.json")], run / "ml.pub.json")
        program = key_field(run / "miner.pub.json", "program_hex")
        mlock = key_field(run / "ml.pub.json", "lock_body_hex")
        nodes = Nodes(binary, run, program)
        n0 = nodes.start("n0", run / "n0")
        n1 = nodes.start("n1", run / "n1")
        n2 = nodes.start("n2", run / "n2")
        evidence["nodes_started"] = True
        group = [n0, n1, n2]
        for item in (n1, n2):
            connect_pair(item, n0)
        wait_until("peers", lambda: "ok" if diag(n0["control"]).get("peer_count", 0) >= 2 else "waiting", 20)
        require_free(run)
        mining(n0["control"], True)
        wait_until(
            "shared coinbase",
            lambda: "ok" if any(u.get("coinbase") and u.get("value") == 1000000 for u in diag(n0["control"]).get("utxos", [])) and len({diag(item["control"])["tip"] for item in group}) == 1 else "waiting",
            40,
        )
        mining_settled(n0)
        coins = [u for u in diag(n0["control"]).get("utxos", []) if u.get("coinbase") and u.get("value") == 1000000]
        coins.sort(key=lambda item: item["height"])
        network = n0["network"]
        fund = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "miner.json"), "--prev", coins[0]["tx_hash"], "--index", "0",
            "--prev-value", "1000000", "--fee", "4000", "--control", n0["control"],
            "--out", "mldsa:%s:996000" % mlock, "--tx-out", str(run / "fund.tx.json"),
        ], run / "fund.json")
        wait_mempool(group, fund["envelope"])
        mine_until(n0, lambda: "ok" if all(canonical(item["control"], fund["envelope"]) for item in group) else "waiting", 40)
        parent_args = [
            "spend", "--network", network, "--key", str(keys / "ml.json"), "--prev", fund["intent"], "--index", "0",
            "--prev-value", "996000", "--fee", "20000", "--out", "legacy:%s:976000" % program,
        ]
        parent_a = run_v2dev(binary, parent_args + ["--tx-out", str(run / "parent-a.tx.json")], run / "parent-a.json")
        parent_b = run_v2dev(binary, parent_args + ["--tx-out", str(run / "parent-b.tx.json")], run / "parent-b.json")
        if parent_a["intent"] != parent_b["intent"]:
            raise Fail("hedged witnesses changed the intent")
        if parent_a["signed_txid"] == parent_b["signed_txid"] or parent_a["envelope"] == parent_b["envelope"]:
            raise Fail("hedged witnesses were not distinct")
        evidence["intent"] = parent_a["intent"]
        evidence["signed_txid_a"] = parent_a["signed_txid"]
        evidence["signed_txid_b"] = parent_b["signed_txid"]
        post(n1["control"], "/v1/disconnect", {})
        wait_until("n1 isolated", lambda: "ok" if diag(n1["control"]).get("peer_count", 1) == 0 else "waiting", 15)
        tx_a = json.loads((run / "parent-a.tx.json").read_text())
        tx_b = json.loads((run / "parent-b.tx.json").read_text())
        status, body = post(n0["control"], "/v1/transaction", tx_a)
        if not body.get("accepted"):
            raise Fail("parent A rejected: %s" % body.get("error"))
        wait_mempool((n0, n2), parent_a["envelope"])
        if mempool_has(n1["control"], parent_a["envelope"]):
            raise Fail("parent A crossed the partition")
        status, body = post(n1["control"], "/v1/transaction", tx_b)
        if not body.get("accepted"):
            raise Fail("parent B rejected: %s" % body.get("error"))
        if mempool_has(n0["control"], parent_b["envelope"]):
            raise Fail("parent B crossed the partition")
        evidence["duplicate_http"] = reject_tx(
            (n0, n2), tx_b, "duplicate outpoint",
            ("already spent in mempool",),
            ("unauthorized", "txv2: authorization"),
        )
        evidence["invalid_http"] = reject_tx(
            (n0, n2), flip_script(tx_a), "invalid parent witness",
            ("transaction hash is not canonical", "unauthorized", "txv2: authorization"),
            ("already spent in mempool", "transaction already in mempool"),
        )
        modified = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "ml.json"), "--prev", fund["intent"], "--index", "0",
            "--prev-value", "996000", "--fee", "21000", "--out", "legacy:%s:975000" % program,
            "--tx-out", str(run / "modified.tx.json"),
        ], run / "modified.json")
        if modified["intent"] == parent_a["intent"]:
            raise Fail("a changed fee kept the parent intent")
        evidence["intent_differs_locally"] = True
        evidence["same_outpoint_http"] = reject_tx(
            (n0, n2), json.loads((run / "modified.tx.json").read_text()), "same outpoint while parent A is in the mempool",
            ("already spent in mempool",),
            ("unauthorized",),
        )
        mine_until(n0, lambda: "ok" if canonical(n0["control"], parent_a["envelope"]) else "waiting", 50)
        mine_until(n1, lambda: "ok" if canonical(n1["control"], parent_b["envelope"]) else "waiting", 50)
        align_heights(n0, n1, diag(n0["control"])["height"] + 3)
        wait_until("n2 on parent A", lambda: "ok" if diag(n2["control"])["tip"] == diag(n0["control"])["tip"] else "waiting", 30)
        # The child names the intent. Each side already confirmed one witness of it.
        child = run_v2dev(binary, [
            "spend", "--network", network, "--key", str(keys / "miner.json"), "--prev", parent_a["intent"], "--index", "0",
            "--prev-value", "976000", "--fee", "4000", "--out", "legacy:%s:972000" % program,
            "--tx-out", str(run / "child.tx.json"),
        ], run / "child.json")
        if child["intent"] == parent_a["intent"]:
            raise Fail("child reused the parent intent")
        child_tx = json.loads((run / "child.tx.json").read_text())
        for node in (n0, n1):
            status, body = post(node["control"], "/v1/transaction", child_tx)
            if not body.get("accepted"):
                raise Fail("child rejected by %s while that witness was canonical: %s" % (node["name"], body.get("error")))
        wait_mempool((n0, n1), child["envelope"])
        mining_settled(n0)
        mining_settled(n1)
        left_view = diag(n0["control"])
        right_view = diag(n1["control"])
        left = left_view["tip"]
        right = right_view["tip"]
        if left == right:
            raise Fail("alternative witnesses did not form distinct branches")
        snapshots = {
            n0["name"]: (left, left_view["height"], str(left_view["work"])),
            n1["name"]: (right, right_view["height"], str(right_view["work"])),
        }
        connect_pair(n1, n0)
        evidence["equal_work_validated_blocks"] = observe_incumbents((n0, n1), snapshots)
        evidence["equal_work"] = "PASS"
        mine_until(n1, lambda: "ok" if canonical(n1["control"], child["envelope"]) else "waiting", 50)
        wait_until(
            "child convergence",
            lambda: "ok" if all(diag(item["control"])["tip"] == diag(n1["control"])["tip"] for item in group) else "waiting",
            40,
        )
        final = agree(group)
        for item in group:
            if not canonical(item["control"], parent_b["envelope"]) or not canonical(item["control"], child["envelope"]):
                raise Fail("winning witness or child missing on %s" % item["name"])
            if canonical(item["control"], parent_a["envelope"]):
                raise Fail("displaced witness still canonical on %s" % item["name"])
            got = utxo_hit(item["control"], child["intent"], 0)
            if got is None or got.get("value") != 972000:
                raise Fail("child output mismatch on %s" % item["name"])
            if utxo_hit(item["control"], parent_a["intent"], 0) is not None:
                raise Fail("parent output survived on %s" % item["name"])
        mutation = reject_tx(
            group, flip_script(tx_b), "witness bytes after the coin was spent",
            ("transaction hash is not canonical", "missing output"),
            ("unauthorized", "already spent in mempool", "duplicate intent", "transaction already in mempool"),
        )
        mutation["signature_not_reached"] = True
        evidence["mutation_http"] = mutation
        if not all(canonical(item["control"], parent_b["envelope"]) for item in group):
            raise Fail("canonical parent changed after a rejected mutation")
        for item in group:
            dump_chain(item["control"], run / item["name"] / "chain")
        script = genesis_script(program)
        for item in group:
            replay_history(run, item["name"], script)
        evidence["replay"] = "PARTIAL_PQ_NOT_VERIFIED"
        evidence["final"] = {key: final[key] for key in ("tip", "height", "work", "outstanding", "coinbase_paid", "state_digest", "network")}
        nodes.stop(n0)
        restarted = nodes.start("n0b", Path(n0["data"]))
        restarted_view = diag(restarted["control"])
        if restarted_view["tip"] != final["tip"] or restarted_view["state_digest"] != final["state_digest"]:
            raise Fail("restart diverged")
        evidence["restart"] = "PASS"
        nodes.stop(restarted)
        if final["network"] != evidence["identity"]["network"]:
            raise Fail("actual network differs from sealed identity record")
        evidence["result"] = "PASS"
        write_result(run, evidence)
        print("WITNESS_OK tip=%s intent=%s" % (final["tip"], parent_a["intent"]))
        return 0
    except ResourceLimit as exc:
        return finish_limit(run, evidence, exc)
    except Exception as exc:
        return finish_fail(run, evidence, exc)
    finally:
        if nodes is not None:
            nodes.stop_all()


def main(argv):
    if len(argv) == 2 and argv[1] == "self-check":
        try:
            return harness_self_check()
        except Fail as exc:
            print("FAIL", exc, file=sys.stderr)
            return 1
    if len(argv) != 4:
        print("usage: dist_native_v2.py self-check | smoke|standard|adversarial|witness|extended BINARY RUNDIR", file=sys.stderr)
        return 2
    profile, binary, run = argv[1:]
    if profile == "smoke":
        return smoke(binary, Path(run))
    if profile == "standard":
        return standard(binary, Path(run))
    if profile == "adversarial":
        return adversarial(binary, Path(run))
    if profile == "witness":
        return witness(binary, Path(run))
    if profile == "extended":
        print("NOT_IMPLEMENTED")
        print("profile=extended has no endurance-length scenario")
        return 2
    print("unknown profile", profile, file=sys.stderr)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv))
