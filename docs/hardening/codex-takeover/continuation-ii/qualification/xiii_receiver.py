#!/usr/bin/env python3
"""XIII receiver qualification. Not executed while endurance is active.

The history comes from /tmp/adreno-xiii/cmd/syncqualify. Two serving nodes
open two independently generated copies of that history. The receiver starts
from its own empty store and catches up through /adrenochain/work/2.0.0.
Nothing in this file copies a database into the receiver.

Gate B requires a completed run at height 10000 or more. A shorter run, and
every run that has not been started, stays NOT_RUN.
"""

import hashlib
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
import urllib.request
from pathlib import Path

XIII = Path(os.environ.get("ADRENO_XIII_SOURCE", "/tmp/adreno-xiii"))
UNIT = "adreno-24h-e70825d326bf.service"
PROFILES = (130, 9999, 10000, 10001, 10301, 25000, 100000)
GATE_B_HEIGHT = 10000
INTERRUPT_AT = 64
PAGE_BLOCKS = 64
MIN_FREE = 2 * 1024 ** 3
STOP_FREE = 1 * 1024 ** 3
NODE_ARGS = [
    "--network", "custom",
    "--retarget-interval", "100000",
    "--target-block-time", "10s",
    "--listen-ip", "127.0.0.1",
    "--port", "0",
    "--no-discovery",
    "--control", "127.0.0.1:0",
    "--mining=false",
]


class Fail(Exception):
    pass


def source_manifest():
    """Record tracked and untracked build inputs, including dirty Go files."""
    paths = subprocess.check_output(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"],
        cwd=XIII,
    ).split(b"\0")
    files = {}
    for name in sorted(set(os.fsdecode(path) for path in paths if path)):
        source = XIII / name
        if name in {"go.mod", "go.sum"} or name.endswith(".go"):
            files[name] = hashlib.sha256(source.read_bytes()).hexdigest() if source.is_file() else None
    return {
        "head": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=XIII, text=True).strip(),
        "files": files,
    }


from host_guard import endurance_active


def refuse_path(path):
    text = str(path)
    if text in {"/", "/tmp", "/home", "/home/genius", "/var", "/usr"} or "adreno-tx-endurance" in text or "sM9lKh" in text:
        raise Fail("refusing unsafe path")


def disk_free(path):
    return shutil.disk_usage(path).free


def post(base, path, payload):
    raw = json.dumps(payload).encode()
    req = urllib.request.Request(base + path, data=raw, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=8) as response:
        return json.load(response)


def get(base, path):
    with urllib.request.urlopen(base + path, timeout=8) as response:
        return json.load(response)


def go_env():
    env = os.environ.copy()
    env.update(
        GOMODCACHE="/tmp/adreno-go/mod",
        GOCACHE="/tmp/adreno-go/build",
        GOTMPDIR="/tmp/adreno-go/tmp",
        GOPATH="/tmp/adreno-go/gopath",
        GOTOOLCHAIN="go1.26.11",
        GOTELEMETRY="off",
        GOMAXPROCS="1",
        CGO_ENABLED="0",
        GOFLAGS="-buildvcs=false",
    )
    return env


class Owned:
    def __init__(self):
        self.procs = []
        self.exits = []

    def spawn(self, args, log_path):
        log = open(log_path, "w")

        def child():
            os.setsid()
            os.nice(19)

        proc = subprocess.Popen(args, stdout=log, stderr=subprocess.STDOUT, env=go_env(), preexec_fn=child)
        self.procs.append((proc, log))
        return proc

    def stop_all(self):
        for proc, _log in self.procs:
            if proc.poll() is None:
                try:
                    os.killpg(proc.pid, signal.SIGINT)
                except ProcessLookupError:
                    pass
        for proc, log in self.procs:
            try:
                proc.wait(timeout=8)
            except subprocess.TimeoutExpired:
                try:
                    os.killpg(proc.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                proc.wait(timeout=5)
            self.exits.append({"log": Path(log.name).name, "exit": proc.returncode})
            log.close()
        self.procs = []


def wait_ready(log_path, proc, timeout=30):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            raise Fail(f"node exited during startup: exit={proc.returncode}, log={log_path.name}")
        text = Path(log_path).read_text(errors="replace") if Path(log_path).exists() else ""
        control = peer = network = ""
        for line in text.splitlines():
            if line.startswith("ADRENO_READY "):
                control = "http://" + line.split("=", 1)[1].strip()
            elif line.startswith("ADRENO_PEER "):
                peer = line.split(" ", 1)[1].strip()
            elif line.startswith("ADRENO_NETWORK "):
                network = line.split(" ", 1)[1].strip()
        if control and peer and network:
            return control, peer, network
        time.sleep(0.2)
    raise Fail(f"node readiness deadline {timeout}s exceeded: log={log_path.name}")


def height_of(control):
    view = get(control, "/v1/diagnostic")
    return int(view["height"]), view


def generate(binary, directory, blocks, owned_note):
    if disk_free(directory.parent) < STOP_FREE:
        raise Fail("free space below 1GiB")
    proc = subprocess.run(
        [binary, "--blocks", str(blocks), "--dir", str(directory), "--profile", "xiii-receiver", "--max-disk-bytes", str(blocks * 8192)],
        stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, check=False, env=go_env(),
    )
    (directory.parent / (directory.name + ".json")).write_text(proc.stdout)
    if proc.returncode != 0:
        raise Fail("history generator failed: %s" % proc.stderr[-400:])
    row = json.loads(proc.stdout)
    if row.get("status") != "PASS" or int(row.get("height", -1)) != blocks:
        raise Fail("history generator did not reach %s" % blocks)
    owned_note.append(str(directory))
    return row


def reuse_verified_senders(source, run, blocks):
    source = source.resolve(strict=True)
    refuse_path(source)
    if run.resolve().is_relative_to(source):
        raise Fail("new run must be outside the retained sender evidence")
    paths = [source / f"server-{side}" for side in ("a", "b")]
    verifier = Path(os.environ["ADRENO_V1_REFERENCE"])
    proc = subprocess.run(
        [sys.executable, str(verifier), *map(str, paths)],
        capture_output=True, text=True, timeout=120,
    )
    (run / "reused-sender-replay.txt").write_text(proc.stdout + proc.stderr)
    tokens = dict(line.split(" ", 1) for line in proc.stdout.splitlines() if " " in line)
    if (proc.returncode or "V1_STORE_AGREE" not in proc.stdout.splitlines()
            or tokens.get("HEIGHT") != str(blocks)):
        raise Fail("saved sender ancestry, proof of work, or requested boundary did not verify")
    for label, original in zip(("server-a", "server-b"), paths, strict=True):
        target = run / label
        target.mkdir()
        size = 0
        for path in original.iterdir():
            if path.name != "chainstate" and not re.fullmatch(r"[0-9a-f]{64}", path.name):
                continue
            if path.is_symlink() or not path.is_file():
                raise Fail(f"unsafe sender record: {path.name}")
            size += path.stat().st_size
            if size > blocks * 8192:
                raise Fail("saved sender exceeds the profile disk budget")
            shutil.copyfile(path, target / path.name)
    copycheck = subprocess.run(
        [sys.executable, str(verifier), str(run / "server-a"), str(run / "server-b")],
        capture_output=True, text=True, timeout=120,
    )
    (run / "reused-sender-copies-replay.txt").write_text(copycheck.stdout + copycheck.stderr)
    if copycheck.returncode != 0 or copycheck.stdout != proc.stdout:
        raise Fail("copied sender records differ from verified retained histories")
    return {"tip": tokens["TIP"], "work": tokens["WORK"], "supply": int(tokens["ISSUED"])}

def start_node(owned, binary, data, log_path):
    started = time.monotonic()
    proc = owned.spawn([binary, "--data-dir", str(data), *NODE_ARGS], log_path)
    control, peer, network = wait_ready(log_path, proc)
    return {"control": control, "peer": peer, "network": network, "pid": proc.pid, "data": str(data), "startup_seconds": time.monotonic()-started}


def sample_until(control, predicate, timeout, samples):
    deadline = time.monotonic() + timeout
    last = None
    while time.monotonic() < deadline:
        view = get(control, "/v1/diagnostic")
        height = int(view["height"])
        samples.append(height)
        last = view
        if predicate(view):
            return view
        time.sleep(0.2)
    raise Fail("timed out at height %s" % (None if last is None else last.get("height")))


def run_profile(blocks, run, allow_large, reuse_senders=None):
    refuse_path(run)
    if blocks not in PROFILES:
        raise Fail("height is not a declared profile")
    if blocks == 100000 and not allow_large:
        raise Fail("100000 requires --allow-100000 and is not the default gate")
    if blocks < INTERRUPT_AT + PAGE_BLOCKS:
        raise Fail("profile is too short to show a second page")
    estimate = blocks * 8192 * 3
    parent = run if run.exists() else run.parent
    if disk_free(parent) < MIN_FREE + estimate:
        raise Fail("free space does not cover the history budget")
    if endurance_active():
        run.mkdir(parents=True, exist_ok=True)
        record = {
            "result": "BLOCKED",
            "reason": "endurance supervisor has no confirmed inactive exit record",
            "nodes_started": False,
            "history_generated": False,
            "go_build": False,
            "profile_height": blocks,
            "gate_b": "NOT_RUN",
        }
        (run / "result.json").write_text(json.dumps(record, indent=2) + "\n")
        print("BLOCKED")
        print("nodes_started=false")
        return 3
    run.mkdir(parents=True)
    owned = Owned()
    evidence = {
        "result": "FAIL",
        "profile_height": blocks,
        "gate_b": "NOT_RUN",
        "nodes_started": False,
        "history_generated": False,
        "copies_receiver_database": False,
        "page_blocks": PAGE_BLOCKS,
        "interrupt_at": INTERRUPT_AT,
    }
    try:
        if reuse_senders is None:
            raise Fail("this qualification driver requires verified sender fixtures")
        manifest_path = Path(os.environ["ADRENO_XIII_MANIFEST"])
        manifest = json.loads(manifest_path.read_text())["xiii"]
        binary = Path(os.environ["ADRENO_XIII_BINARY"])
        evidence["node_sha256"] = hashlib.sha256(binary.read_bytes()).hexdigest()
        if evidence["node_sha256"] != manifest["binary_sha256"]:
            raise Fail("XIII binary identity mismatch")
        evidence["source_fingerprint"] = manifest["source_sha256"]
        evidence["source_head"] = manifest["base_commit"]
        evidence["harness_sha256"] = hashlib.sha256(Path(__file__).read_bytes()).hexdigest()
        evidence["owner_host_record_sha256"] = hashlib.sha256(Path(os.environ["ADRENO_OWNER_HOST_RECORD"]).read_bytes()).hexdigest()
        if reuse_senders is not None:
            first = reuse_verified_senders(reuse_senders, run, blocks)
            evidence["reused_verified_senders"] = str(reuse_senders.resolve())
        else:
            first = generate(str(run / "syncqualify"), run / "server-a", blocks, [])
            second = generate(str(run / "syncqualify"), run / "server-b", blocks, [])
            evidence["history_generated"] = True
            if any(first[key] != second[key] for key in ("tip", "work", "supply")):
                raise Fail("the two generated histories are not the same chain")
        server_a = start_node(owned, str(binary), run / "server-a", run / "server-a.log")
        receiver = start_node(owned, str(binary), run / "receiver", run / "receiver.log")
        evidence["nodes_started"] = True
        evidence["startup_seconds"] = {"sender_a": server_a["startup_seconds"], "receiver": receiver["startup_seconds"]}
        if server_a["network"] != receiver["network"]:
            raise Fail("receiver network does not match the server")
        transfer_started = time.monotonic()
        post(receiver["control"], "/v1/connect", {"addr": server_a["peer"]})
        samples = []
        interrupted = sample_until(
            receiver["control"],
            lambda view: INTERRUPT_AT <= int(view["height"]) < blocks,
            max(60, blocks // 10),
            samples,
        )
        post(receiver["control"], "/v1/disconnect", {})
        evidence["interrupt_height"] = int(interrupted["height"])
        if not (0 < evidence["interrupt_height"] < blocks):
            raise Fail("interruption did not land inside the history")
        progress_path = Path(receiver["data"]) / "sync-progress-v2.json"
        if not progress_path.is_file():
            raise Fail("interrupted receiver has no validated sync cursor")
        progress = json.loads(progress_path.read_text())
        if (progress.get("hash") != interrupted["tip"]
                or progress.get("height") != evidence["interrupt_height"]
                or progress.get("network") != receiver["network"]):
            raise Fail("persisted cursor does not identify the interrupted canonical tip")
        evidence["progress_before_restart"] = progress
        chainstate = json.loads((Path(receiver["data"]) / "chainstate").read_text())
        if int(chainstate["height"]) != evidence["interrupt_height"]:
            raise Fail("chainstate height did not survive the interruption")
        owned.stop_all()
        receiver = start_node(owned, str(binary), run / "receiver", run / "receiver-restart.log")
        evidence["startup_seconds"]["receiver_restart"] = receiver["startup_seconds"]
        restarted, view = height_of(receiver["control"])
        if restarted != evidence["interrupt_height"] or view["tip"] != interrupted["tip"]:
            raise Fail("restart did not keep the synced prefix")
        evidence["durable_progress"] = "PASS"
        server_b = start_node(owned, str(binary), run / "server-b", run / "server-b.log")
        evidence["startup_seconds"]["sender_b"] = server_b["startup_seconds"]
        if server_b["network"] != receiver["network"]:
            raise Fail("substitute peer is a different network")
        post(receiver["control"], "/v1/connect", {"addr": server_b["peer"]})
        final = sample_until(
            receiver["control"],
            lambda view, tip=first["tip"]: int(view["height"]) == blocks and view["tip"] == tip,
            max(120, blocks // 5),
            samples,
        )
        page_pattern = re.compile(
            r"XIII_PAGE peer=(\S+) anchor=([0-9a-f]{64}) height=(\d+) "
            r"progress=([0-9a-f]{64}) progress_height=(\d+) saved_anchor=(true|false)"
        )
        resume_log = (run / "receiver-restart.log").read_text()
        pages = list(page_pattern.finditer(resume_log))
        if not pages:
            raise Fail("no applied XIII page recorded after restart")
        first_page = pages[0]
        peer_id = server_b["peer"].rsplit("/p2p/", 1)[-1]
        peer_a = server_a["peer"].rsplit("/p2p/", 1)[-1]
        if (peer_a == peer_id or first_page[1] != peer_id
                or first_page[2] != progress["hash"]
                or int(first_page[3]) != progress["height"]
                or int(first_page[5]) <= progress["height"] or first_page[6] != "true"):
            raise Fail("first progressing page did not use the expected anchor and substitute peer")
        evidence["verified_resume_page"] = first_page.group(0)
        evidence["samples"] = len(samples)
        evidence["distinct_heights"] = sorted(set(samples))[:12]
        if len(set(samples)) < 2:
            raise Fail("pagination was not observed")
        if int(final["height"]) <= evidence["interrupt_height"]:
            raise Fail("substitute peer did not advance the receiver")
        server_view = get(server_b["control"], "/v1/diagnostic")
        for key in ("tip", "height", "work", "network"):
            if str(final[key]) != str(server_view[key]):
                raise Fail("receiver diagnostic disagrees on %s" % key)
        owned.stop_all()
        proc = subprocess.run(
            [sys.executable, str(Path(os.environ["ADRENO_V1_REFERENCE"])), str(run / "server-b"), str(run / "receiver")],
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, check=False,
        )
        (run / "reconcile.txt").write_text(proc.stdout)
        if proc.returncode != 0 or "V1_STORE_AGREE" not in proc.stdout:
            raise Fail("independent store reconciliation failed")
        evidence["owned_process_exits"] = owned.exits
        if any(item["exit"] != 0 for item in owned.exits):
            raise Fail("qualification-owned node did not exit cleanly")
        evidence["applied_page_wire_bytes"] = sum(
            int(size)
            for name in ("receiver.log", "receiver-restart.log")
            for size in re.findall(r"XIII_PAGE .* wire_bytes=(\d+)", (run / name).read_text())
        )
        evidence["reconciliation"] = "PASS"
        evidence["transfer_and_recovery_seconds"] = time.monotonic()-transfer_started
        evidence["final"] = {key: final[key] for key in ("tip","height","work","network","outstanding","state_digest")}
        evidence["disk_bytes"] = sum(p.stat().st_size for p in run.rglob("*") if p.is_file())
        evidence["gate_b"] = "PASS" if blocks >= GATE_B_HEIGHT else "NOT_RUN_PROFILE_BELOW_10000"
        evidence["result"] = "PASS" if blocks >= GATE_B_HEIGHT else "HARNESS_SMOKE"
        (run / "result.json").write_text(json.dumps(evidence, indent=2) + "\n")
        print(evidence["result"])
        print("height=%s tip=%s" % (final["height"], final["tip"]))
        return 0 if evidence["result"] == "PASS" else 2
    except Exception as exc:
        evidence["error"] = str(exc)
        (run / "result.json").write_text(json.dumps(evidence, indent=2) + "\n")
        print("FAIL", exc, file=sys.stderr)
        return 1
    finally:
        owned.stop_all()


def main(argv):
    if len(argv) < 2 or argv[1] not in {"guard", "plan", "run"}:
        print("usage: xiii_receiver.py guard|plan|run HEIGHT RUNDIR [--reuse-senders DIRECTORY]", file=sys.stderr)
        return 2
    if argv[1] == "guard":
        active = endurance_active()
        print("BLOCKED" if active else "EXIT_RECORDED_NOT_RUN")
        print("nodes_started=false")
        print("history_generated=false")
        print("gate_b=NOT_RUN")
        return 3 if active else 0
    if argv[1] == "plan":
        print("XIII_RECEIVER_PLAN")
        print("profiles", " ".join(str(item) for item in PROFILES))
        print("gate_b_height", GATE_B_HEIGHT)
        print("interrupt_at", INTERRUPT_AT)
        print("page_blocks", PAGE_BLOCKS)
        print("consensus --network custom --retarget-interval 100000 --target-block-time 10s")
        print("execution NOT_RUN")
        return 0
    if len(argv) < 4:
        print("usage: xiii_receiver.py run HEIGHT RUNDIR [--reuse-senders DIRECTORY]", file=sys.stderr)
        return 2
    extra = argv[4:]
    if extra and (len(extra) != 2 or extra[0] != "--reuse-senders"):
        return 2
    return run_profile(int(argv[2]), Path(argv[3]), False, Path(extra[1]) if extra else None)


if __name__ == "__main__":
    sys.exit(main(sys.argv))
