"""Summarize current immutable run records. Missing results remain incomplete."""
import json
from pathlib import Path

root=Path(__file__).resolve().parent
runs=root/"evidence"
names = [
    "xiii-smoke-1", "xiii-smoke-host-1", "xiii-integrated-smoke-1",
    *[f"xiii-integrated-{h}-1" for h in (9999,10000,10001,10301)],
    *[f"stage2-{p}-1" for p in ("standard","adversarial","witness","dependent")],
    "stage2-capacity-1","stage2-capacity-2",
    *[f"stage2b-{p}-1" for p in ("dependent_capacity","capacity","standard","adversarial","witness")],
    "v2-incremental-smoke-1",
    *[f"v2-incremental-{p}-1" for p in ("dependent_capacity","capacity","standard","adversarial","witness")],
    "v2-integrated-smoke-1",
    *[f"v2-integrated-{p}-1" for p in ("dependent_capacity","capacity","standard","adversarial","witness")],
]
rows={}
for name in names:
    loc=runs/name
    result=loc/"result.json"
    status=loc/"exit"
    if not result.is_file():
        rows[name]={"result":"INCOMPLETE" if loc.exists() else "NOT_RECORDED","exit":int(status.read_text()) if status.is_file() else None}
        continue
    evidence=json.loads(result.read_text())
    row={k:evidence[k] for k in ("result","gate_b","profile_height","binary_sha256","node_sha256",
                                "source_fingerprint","harness_sha256","durable_progress","reconciliation",
                                "applied_page_wire_bytes","transfer_and_recovery_seconds","startup_seconds",
                                "disk_bytes","final","error","unexplained_accepted","lifecycle",
                                "confirmed_payments","final_confirmed_payments") if k in evidence}
    row["source_fingerprint"]=row.get("source_fingerprint",evidence.get("identity",{}).get("source_fingerprint"))
    row["exit"]=int(status.read_text()) if status.is_file() else None
    row["record"]=str(result.relative_to(root))
    timefile=next(iter(loc.glob("*resources.txt")),None)
    if timefile:
        lookup={"User time (seconds)":"cpu_user_seconds","System time (seconds)":"cpu_system_seconds",
                "Maximum resident set size (kbytes)":"max_rss_kib","Elapsed (wall clock) time (h:mm:ss or m:ss)":"wall_time"}
        for line in timefile.read_text().splitlines():
            key,sep,value=line.strip().partition(": ")
            if sep and key in lookup:
                row[lookup[key]]=value
    for filename,key in (("independent-state.json","independent_state"),("qualification-pq-result.json","independent_mldsa"),
                         ("pq-result.json","independent_mldsa"),
                         ("alternative-pq-results/result.json","alternative_witness_mldsa")):
        if (loc/filename).is_file():
            row[key]=json.loads((loc/filename).read_text())
    rows[name]=row
(root/"QUALIFICATION_LEDGER.json").write_text(json.dumps(rows,indent=2)+"\n")
