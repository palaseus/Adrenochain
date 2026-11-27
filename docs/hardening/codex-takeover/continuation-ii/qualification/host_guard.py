"""Accept the recorded owner host observation only when the local bus is unavailable."""
import json
import os
from pathlib import Path
import subprocess

def endurance_active():
    unit = "adreno-24h-e70825d326bf.service"
    try:
        result = subprocess.run(
            ["systemctl", "--user", "show", unit, "-p", "ActiveState", "-p", "ExecMainExitTimestamp", "-p", "ControlGroup"],
            capture_output=True, text=True, timeout=5,
        )
    except (OSError, subprocess.TimeoutExpired):
        result = None
    if result is not None and result.returncode == 0:
        fields = dict(line.split("=", 1) for line in result.stdout.splitlines() if "=" in line)
        return (fields.get("ActiveState") not in {"inactive", "failed"}
                or fields.get("ExecMainExitTimestamp", "") in {"", "n/a"}
                or bool(fields.get("ControlGroup")))
    try:
        record = json.loads(Path(os.environ["ADRENO_OWNER_HOST_RECORD"]).read_text())
        return not (record["source"] == "owner host terminal, supplied in the qualification request"
                    and record["unit"] == unit and record["ActiveState"] in {"failed", "inactive"}
                    and record["ExecMainExitTimestamp"] not in {"", "n/a"}
                    and record["ControlGroup"] == "" and record["matching_processes"] == [])
    except (KeyError, ValueError, OSError):
        return True
