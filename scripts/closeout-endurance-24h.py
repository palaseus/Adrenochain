#!/usr/bin/env python3
"""Close out the frozen 24-hour endurance run.

guard asks systemd for the supervisor exit record and does not open a store.
reconcile requires that record, a stopped disposable copy, and the frozen
acceptance criteria. It refuses the live store by name, by path, and by
device and inode. It does not apply the four-hour analyzer.
"""

import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

UNIT = "adreno-24h-e70825d326bf.service"
LIVE = Path("/tmp/adreno-tx-endurance.sM9lKh")
PROFILE = Path("/media/genius/INTERNAL SSD/Adrenochain/artifacts/hardening/verification/xi/qualification-24h/profile.json")
ROOT = Path(__file__).resolve().parents[1]

# Frozen before this run is reconciled. The workload's 86360-second flag is
# the steady window minus the 40-second quiet period. It is not the floor.
CRITERIA = {
    "steady_seconds": 86400,
    "min_steady_confirmed": 12000,
    "drain_seconds": 600,
    "seed": 20261125,
    "every": "2s",
    "amount": 1000,
    "fee": 546,
    "unexplained_absences": 0,
    "network": "f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e",
    "node_sha256": "4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0",
    "txwork_sha256": "67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120",
}
HARNESS = {
    "scripts/audit-tx-lifecycle.py": "07f1d818b013ddf17a6058571501d0c8721415f6d55c90c301439a481217e657",
    "scripts/derive-tx-summary.py": "99093a6752d0ff7b36b5b8abd8d1ac658b5762e671ab95b884a9b68344e5fdeb",
    "scripts/devnet-tx-endurance.sh": "92524efa0083f0d1e5fcdd88dabf2bbfca2bddf355e73f4ce4552a498bf89934",
    "scripts/directory-usage.py": "217ed2c5483886678f3ac07807708914b055a17d3ac7e7a9ee49316bacaf1859",
    "scripts/reconcile-money.py": "35ebfb5209e096e3c4e18db262be6bc8fec51a87aa4b104c72c588cfa0dc9403",
    "scripts/resource-guard.py": "787114e2b897c48a8e08bb0504dc51dd8b1f163797de515a29b3af6afc3e1f92",
    "scripts/source-identity.py": "b663620e36d0e3b39040a9573b50e9e16be8689fd1df4112ee68a6d5f5151c8d",
    "source-fingerprint.json": "b2e1e17b9bcf65661274f69a4bf784d1e2108bdc5deb9f31c1d5ab78d79dffb9",
}
AGREE = (
    "network", "tip", "height", "work", "difficulty", "state_digest",
    "outstanding", "coinbase_paid", "utxos",
)
UNSAFE = {"/", "/tmp", "/home", "/home/genius", "/var", "/usr"}


class Refuse(Exception):
    pass


def sha256(path):
    digest = hashlib.sha256()
    with Path(path).open("rb") as handle:
        for chunk in iter(lambda: handle.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


def supervisor():
    try:
        out = subprocess.run(
            ["systemctl", "--user", "show", UNIT, "-p", "ActiveState", "-p", "SubState",
             "-p", "ExecMainExitTimestamp", "-p", "ExecMainStatus", "-p", "Result", "-p", "NRestarts"],
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, timeout=5, check=False,
        )
    except (OSError, subprocess.TimeoutExpired) as exc:
        return {"query": "FAILED", "error": str(exc), "exit_recorded": False}
    if out.returncode != 0:
        return {"query": "FAILED", "error": out.stderr.strip(), "exit_recorded": False}
    fields = dict(line.split("=", 1) for line in out.stdout.splitlines() if "=" in line)
    stamp = fields.get("ExecMainExitTimestamp", "")
    return {
        "query": "OK",
        "active": fields.get("ActiveState", ""),
        "sub": fields.get("SubState", ""),
        "exit_timestamp": stamp,
        "exit_recorded": bool(stamp),
        "exec_status": fields.get("ExecMainStatus", ""),
        "result": fields.get("Result", ""),
        "restarts": fields.get("NRestarts", ""),
        "running": fields.get("ActiveState") == "active" and fields.get("SubState") == "running",
    }


def live_identity():
    try:
        st = LIVE.stat()
    except OSError:
        return None
    return (st.st_dev, st.st_ino)


def refuse_store(path):
    text = str(path)
    if "adreno-tx-endurance" in text or "sM9lKh" in text:
        raise Refuse("refusing live endurance path")
    try:
        resolved = Path(path).resolve()
    except OSError as exc:
        raise Refuse("path cannot be resolved: %s" % exc) from exc
    if str(resolved) in UNSAFE:
        raise Refuse("refusing unsafe path")
    try:
        st = resolved.stat()
    except FileNotFoundError:
        st = None
    identity = live_identity()
    if st is not None and identity is not None and (st.st_dev, st.st_ino) == identity:
        raise Refuse("path is the live endurance store")
    if LIVE.exists():
        live = LIVE.resolve()
        if resolved == live or live in resolved.parents or resolved in live.parents:
            raise Refuse("path contains the live endurance store")


def processes_using(path):
    found = []
    needle = str(path)
    proc = Path("/proc")
    for entry in proc.iterdir():
        if not entry.name.isdigit():
            continue
        try:
            raw = (entry / "cmdline").read_bytes()
        except OSError:
            continue
        text = raw.replace(b"\x00", b" ").decode("utf-8", "replace")
        if needle in text or "adreno-tx-endurance" in text or "sM9lKh" in text:
            found.append(int(entry.name))
    return found


def read_json(path):
    return json.loads(Path(path).read_text())


def one(pattern, text):
    found = re.findall(pattern, text, re.M)
    if len(found) != 1:
        raise ValueError("%s matched %d times" % (pattern, len(found)))
    return found[0]


def configuration_ok(payload):
    expected = {
        "steady_seconds": CRITERIA["steady_seconds"],
        "drain_seconds": CRITERIA["drain_seconds"],
        "min_steady_confirmed": CRITERIA["min_steady_confirmed"],
        "seed": CRITERIA["seed"],
        "every": CRITERIA["every"],
        "amount": CRITERIA["amount"],
        "fee": CRITERIA["fee"],
        "network": CRITERIA["network"],
    }
    for key, value in expected.items():
        got = payload.get(key)
        if str(got) != str(value):
            raise ValueError("configuration %s is %s" % (key, got))


def binaries_ok(text):
    node = CRITERIA["node_sha256"]
    txwork = CRITERIA["txwork_sha256"]
    if node not in text or txwork not in text:
        raise ValueError("binary fingerprint mismatch")


def harness_status(profile_dir):
    snapshot = Path(profile_dir) / "harness"
    missing = []
    mismatch = []
    for name, digest in HARNESS.items():
        path = snapshot / name
        if path.is_symlink() or not path.is_file():
            missing.append(name)
            continue
        if sha256(path) != digest:
            mismatch.append(name)
    return missing, mismatch


def free_ok(path):
    if shutil.disk_usage(path).free < 1024 ** 3:
        raise OSError("free space below 1GiB")


def require_frozen_script(path, expected):
    digest = sha256(path)
    if digest != expected:
        raise ValueError("replay script does not match the frozen harness")
    return digest


def replay(copy, profile_dir):
    snapshot = Path(profile_dir) / "harness"
    money = snapshot / "scripts" / "reconcile-money.py"
    life = snapshot / "scripts" / "audit-tx-lifecycle.py"
    money_hash = require_frozen_script(money, HARNESS["scripts/reconcile-money.py"])
    life_hash = require_frozen_script(life, HARNESS["scripts/audit-tx-lifecycle.py"])
    monetary = subprocess.run([sys.executable, str(money), str(copy)], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, check=False)
    lifecycle = subprocess.run([sys.executable, str(life), str(copy)], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, check=False)
    return {
        "replay_source": "frozen harness snapshot",
        "reconcile_money_sha256": money_hash,
        "audit_sha256": life_hash,
        "frozen_reconcile_money_sha256": HARNESS["scripts/reconcile-money.py"],
        "frozen_audit_sha256": HARNESS["scripts/audit-tx-lifecycle.py"],
        "monetary_exit": monetary.returncode,
        "monetary_stdout": monetary.stdout[-2000:],
        "monetary_stderr": monetary.stderr[-1000:],
        "lifecycle_exit": lifecycle.returncode,
        "lifecycle_stdout": lifecycle.stdout[-2000:],
        "lifecycle_stderr": lifecycle.stderr[-1000:],
    }


def reconcile(copy, profile):
    refuse_store(copy)
    state = supervisor()
    if not state["exit_recorded"] or state["running"]:
        return 3, {"result": "BLOCKED", "reason": "supervisor exit record is absent or the unit is still running", "supervisor": state, "store_opened": False}
    copy = Path(copy).resolve()
    if not copy.is_dir():
        return 3, {"result": "BLOCKED", "reason": "stopped disposable copy is missing", "store_opened": False}
    live_hits = processes_using(LIVE)
    copy_hits = processes_using(copy)
    if live_hits or copy_hits:
        return 3, {"result": "BLOCKED", "reason": "a node process still names the live store or the copy", "pids": live_hits + copy_hits, "store_opened": False}
    profile = Path(profile)
    missing, mismatch = harness_status(profile.parent)
    if missing:
        return 3, {"result": "BLOCKED", "reason": "frozen harness snapshot is incomplete", "missing": missing, "store_opened": False}
    if mismatch:
        return 1, {"result": "FAIL", "reason": "frozen harness snapshot does not match the recorded hashes", "mismatch": mismatch, "store_opened": False, "experiment": "FROZEN_V1_NOT_V2"}
    supervisor_path = profile.parent / "supervisor-result.json"
    if not supervisor_path.is_file():
        return 3, {"result": "BLOCKED", "reason": "supervisor-result.json is missing", "store_opened": False}
    free_ok(copy)
    report = {
        "result": "FAIL",
        "experiment": "FROZEN_V1_NOT_V2",
        "criteria": CRITERIA,
        "supervisor": state,
        "supervisor_result": read_json(supervisor_path),
        "store_opened": True,
        "live_store_opened": False,
        "copy": str(copy),
    }
    failures = []
    log = (copy / "run.log").read_text(errors="replace")
    if "FAILED" in log:
        failures.append("run log contains FAILED")
    elapsed = int(one(r"^STEADY_END .* STEADY_ELAPSED (\d+)s$", log))
    report["steady_elapsed"] = elapsed
    if elapsed < CRITERIA["steady_seconds"]:
        failures.append("steady elapsed %s is below 86400" % elapsed)
    one(r"^DRAIN_START ", log)
    one(r"^DRAIN_END ", log)
    one(r"^COMPETING ", log)
    one(r"^RETARGET old=\d+ new=\d+ ", log)
    one(r"^RESTART node=1 ", log)
    configuration_ok(read_json(copy / "configuration.json"))
    binaries_ok((copy / "binaries.sha256").read_text())
    cleanup = read_json(copy / "cleanup.json")
    exit_record = read_json(copy / "exit-status.json")
    if not cleanup.get("owned_processes_exited") or exit_record.get("exit_status") != 0 or report["supervisor_result"].get("exit_code") != 0:
        failures.append("exit record is not a stopped zero-status run")
    finals = [read_json(copy / ("final-node%d.json" % i)) for i in range(3)]
    for key in AGREE:
        if any(item.get(key) != finals[0].get(key) for item in finals):
            failures.append("final nodes disagree on %s" % key)
    if any(item.get("mempool") for item in finals):
        failures.append("final mempool is not empty")
    height = int(finals[0]["height"])
    outstanding = int(finals[0]["outstanding"])
    paid = int(finals[0]["coinbase_paid"])
    utxo_sum = sum(int(item["value"]) for item in finals[0]["utxos"])
    subsidy = 5 + 1000000 * height
    report["monetary_diagnostic"] = {
        "height": height, "outstanding": outstanding, "coinbase_paid": paid,
        "utxo_sum": utxo_sum, "subsidy": subsidy, "fees": paid - outstanding,
    }
    if utxo_sum != outstanding or outstanding != subsidy or paid < outstanding:
        failures.append("diagnostic monetary identity failed")
    if finals[0].get("network") != CRITERIA["network"]:
        failures.append("network digest mismatch")
    summary = read_json(copy / "tx-summary.json")
    confirmed = int(summary.get("steady_confirmed", summary.get("confirmed", -1)))
    report["steady_confirmed"] = confirmed
    if confirmed < CRITERIA["min_steady_confirmed"]:
        failures.append("steady confirmations %s are below 12000" % confirmed)
    lifecycle = read_json(copy / "lifecycle-result.json")
    unexplained = int(lifecycle.get("counts", {}).get("unexplained_absence", -1))
    if not lifecycle.get("all_attributed") or unexplained != 0:
        failures.append("lifecycle has unexplained absences")
    for name in ("conflict0.json", "conflict2.json"):
        row = read_json(copy / name)
        if row.get("accepted") is not True or len(str(row.get("tx", ""))) != 64:
            failures.append("%s was not an accepted conflict" % name)
    played = replay(copy, profile.parent)
    report["independent_replay"] = played
    if played["monetary_exit"] != 0 or played["lifecycle_exit"] != 0:
        failures.append("independent replay of the copy failed")
    if '"result": "PASS"' not in played["monetary_stdout"] and '"result":"PASS"' not in played["monetary_stdout"]:
        failures.append("monetary replay did not report PASS")
    report["failures"] = failures
    if failures:
        return 1, report
    report["result"] = "PASS"
    report["scope"] = "frozen V1 24-hour criteria on a stopped disposable copy"
    return 0, report


def emit(code, payload):
    payload["vocabulary"] = "PASS FAIL BLOCKED RESOURCE_LIMIT"
    payload["not_native_v2"] = True
    print(json.dumps(payload, indent=2))
    return code


def main(argv):
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    sub.add_parser("guard")
    sub.add_parser("self-check")
    rec = sub.add_parser("reconcile")
    rec.add_argument("copy", type=Path)
    rec.add_argument("--profile", type=Path, default=PROFILE)
    args = parser.parse_args(argv)
    if args.action == "self-check":
        for sample in (Path("/tmp/not-a-store-sM9lKh"), LIVE):
            try:
                refuse_store(sample)
            except Refuse:
                pass
            else:
                return emit(1, {"result": "FAIL", "reason": "store guard did not refuse"})
        if CRITERIA["steady_seconds"] != 86400 or CRITERIA["min_steady_confirmed"] != 12000:
            return emit(1, {"result": "FAIL", "reason": "criteria mutated"})
        probe = Path("/tmp/adreno-xxii-b-closeout-probe.py")
        probe.write_text("not the frozen harness\n")
        try:
            require_frozen_script(probe, HARNESS["scripts/reconcile-money.py"])
        except ValueError:
            pass
        else:
            return emit(1, {"result": "FAIL", "reason": "hash guard did not refuse"})
        finally:
            probe.unlink(missing_ok=True)
        return emit(0, {"result": "CLOSEOUT_SELF_CHECK_OK", "reconcile": "NOT_RUN", "store_opened": False})
    if args.action == "guard":
        state = supervisor()
        payload = {
            "result": "IN_PROGRESS" if not state["exit_recorded"] else "EXIT_RECORDED_NOT_RECONCILED",
            "supervisor": state,
            "criteria": CRITERIA,
            "store_opened": False,
            "qualification": "NOT_ESTABLISHED",
        }
        return emit(3 if not state["exit_recorded"] or state.get("running") else 0, payload)
    try:
        code, payload = reconcile(args.copy, args.profile)
    except Refuse as exc:
        return emit(2, {"result": "REFUSED", "reason": str(exc), "store_opened": False})
    except FileNotFoundError as exc:
        return emit(3, {"result": "BLOCKED", "reason": "evidence missing: %s" % exc.filename, "store_opened": False})
    except (OSError, ValueError, KeyError, json.JSONDecodeError) as exc:
        kind = "RESOURCE_LIMIT" if isinstance(exc, OSError) else "FAIL"
        return emit(2 if kind == "RESOURCE_LIMIT" else 1, {"result": kind, "reason": str(exc)})
    return emit(code, payload)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
