"""Exercise real V2 transfer into a clean receiver using bounded XIII pages."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time

import capacity_base as h

def qualify(binary, run):
    declined = h.refuse_heavy("v2-incremental-smoke",run)
    if declined is not None:
        return declined
    run.mkdir()
    digest=lambda p: hashlib.sha256(Path(p).read_bytes()).hexdigest()
    manifest=json.loads((Path(__file__).resolve().parent/"v2-incremental-manifest.json").read_text())
    evidence=dict(result="FAIL",binary_sha256=digest(binary),source_fingerprint=manifest["source_sha256"],
                  harness_sha256=digest(__file__),driver_sha256=digest(h.__file__),receiver_prepopulated=False)
    nodes=None
    try:
        if evidence["binary_sha256"]!=manifest["binary_sha256"]:
            raise h.Fail("expected incremental V2 binary")
        for kind in ("classical","mldsa","hybrid"):
            h.run_v2dev(binary,["keygen","--kind",kind,"--out",str(run/f"{kind}.key")],run/f"{kind}.pub.json")
        program=h.key_field(run/"classical.pub.json","program_hex")
        ml=h.key_field(run/"mldsa.pub.json","lock_body_hex")
        hybrid=h.key_field(run/"hybrid.pub.json","lock_body_hex")
        nodes=h.Nodes(binary,run,program)
        begin=time.monotonic()
        sender=nodes.start("n0",run/"n0")
        evidence["sender_startup_seconds"]=time.monotonic()-begin
        network=sender["network"]
        evidence["network"]=network
        h.mine_until(sender,lambda:"ok" if any(o.get("coinbase") and o["value"]==1000000 for o in h.diag(sender["control"])["utxos"]) else "waiting",30)
        coin=next(o for o in h.diag(sender["control"])["utxos"] if o.get("coinbase") and o["value"]==1000000)
        def spend(name,key,prev,index,amount,fee,outputs):
            args=["spend","--network",network,"--key",str(run/f"{key}.key"),"--prev",prev,"--index",str(index),
                  "--prev-value",str(amount),"--fee",str(fee),"--control",sender["control"],
                  "--tx-out",str(run/f"{name}.tx.json")]
            for output in outputs:
                args.extend(("--out",output))
            return h.run_v2dev(binary,args,run/f"{name}.json")
        funding=spend("fund","classical",coin["tx_hash"],0,1000000,10000,
                      [f"mldsa:{ml}:300000",f"hybrid:{hybrid}:300000",f"legacy:{program}:390000"])
        h.relay_then_mine([sender],sender,funding["envelope"])
        recipients=[spend(kind,kind,funding["intent"],i,300000,20000,[f"legacy:{program}:280000"])
                    for i,kind in enumerate(("mldsa","hybrid"))]
        h.mine_until(sender,lambda:"ok" if all(h.canonical(sender["control"],t["envelope"]) for t in recipients) else "waiting",35)
        goal=h.diag(sender["control"])
        if goal["height"]<3:
            raise h.Fail("positive transfer fixture too short")
        begin=time.monotonic()
        receiver=nodes.start("n1",run/"n1")
        evidence["receiver_startup_seconds"]=time.monotonic()-begin
        if h.diag(receiver["control"])["height"]!=0 or receiver["network"]!=network:
            raise h.Fail("receiver must independently initialize with the same genesis")
        begin=time.monotonic()
        h.connect_pair(receiver,sender)
        h.wait_until("receiver convergence",lambda:"ok" if h.diag(receiver["control"])["tip"]==goal["tip"] else "waiting",40)
        evidence["transfer_seconds"]=time.monotonic()-begin
        observed=[line for line in (run/"n1.log").read_text().splitlines() if "XIII_PAGE" in line]
        source_peer=sender["peer"].rsplit("/p2p/",1)[-1]
        if not any(f"peer={source_peer}" in line and f"progress={goal['tip']}" in line and "wire_bytes=" in line for line in observed):
            raise h.Fail("no positive incremental transfer evidence for the verified tip")
        evidence["incremental_pages"]=observed
        final=h.agree([sender,receiver])
        evidence["final"]={key:final[key] for key in ("tip","height","work","outstanding","state_digest")}
        for node in (sender,receiver):
            if not all(h.canonical(node["control"],t["envelope"]) for t in recipients):
                raise h.Fail("required authorized spend absent on receiver")
            h.dump_chain(node["control"],run/node["name"]/"chain")
        nodes.stop_all()
        evidence["owned_process_exits"]=[p.returncode for p in nodes.procs]
        if any(code!=0 for code in evidence["owned_process_exits"]):
            raise h.Fail("unclean shutdown")
        reference=h.ROOT/"tools"/"protocolref"
        script=h.genesis_script(program).hex()
        export=run/"qualification-pq.json"
        with (run/"receiver-independent-replay.log").open("w") as log:
            proc=subprocess.run([sys.executable,str(reference/"v2hist.py"),str(run/"n1"/"chain"),script,str(export)],
                                stdout=log,stderr=subprocess.STDOUT,timeout=30,check=False)
        evidence["independent_replay_exit"]=proc.returncode
        if proc.returncode:
            raise h.Fail("independent receiver replay failed")
        with (run/"receiver-independent-pq.log").open("w") as log:
            proc=subprocess.run([sys.executable,str(reference/"verify_exported_mldsa.py"),
                                "/media/genius/INTERNAL SSD/adreno-post-endurance/opt/mldsa-verify/verify65",
                                str(export),str(run/"receiver-pq")],stdout=log,stderr=subprocess.STDOUT,timeout=45,check=False)
        evidence["independent_mldsa_exit"]=proc.returncode
        if proc.returncode:
            raise h.Fail("independent receiver ML-DSA verification failed")
        evidence["result"]="PASS"
        print("V2_INCREMENTAL_SMOKE_OK")
        return 0
    except Exception as exc:
        evidence["error"]=str(exc)
        print(str(exc),file=sys.stderr)
        return 1
    finally:
        if nodes is not None:
            nodes.stop_all()
        (run/"result.json").write_text(json.dumps(evidence,indent=2)+"\n")

if __name__=="__main__":
    sys.exit(qualify(sys.argv[1],Path(sys.argv[2])))
