"""Native reorganization recovers a parent/child; capacity removes their pair."""
import hashlib
import json
from pathlib import Path
import sys

import capacity_base as h

def qualify(binary, run):
    block = h.refuse_heavy("dependent_capacity", run)
    if block is not None:
        return block
    run.mkdir()
    digest = lambda p: hashlib.sha256(Path(p).read_bytes()).hexdigest()
    manifest = json.loads((Path(__file__).resolve().parent.parent / "MANIFEST.json").read_text())["stage2"]
    evidence = dict(result="FAIL", profile="dependent_capacity", binary_sha256=digest(binary),
                    source_fingerprint=manifest["source_sha256"], harness_sha256=digest(__file__),
                    driver_sha256=digest(h.__file__), nodes_started=False)
    nodes = None
    try:
        if evidence["binary_sha256"] != manifest["binary_sha256"]:
            raise h.Fail("binary identity mismatch")
        for kind in ("classical", "mldsa"):
            h.run_v2dev(binary, ["keygen", "--kind", kind, "--out", str(run/f"{kind}.key")],
                        run/f"{kind}.pub.json")
        program = h.key_field(run/"classical.pub.json", "program_hex")
        lock = h.key_field(run/"mldsa.pub.json", "lock_body_hex")
        nodes = h.Nodes(binary, run, program)
        left, right = [nodes.start(name, run/name) for name in ("n0","n1")]
        evidence["nodes_started"] = True
        net = left["network"]
        if right["network"] != net:
            raise h.Fail("network mismatch")
        evidence["network"] = net
        group = [left, right]
        h.connect_pair(right,left)
        h.mine_until(left,lambda:"ok" if any(x.get("coinbase") and x["value"]==1000000 for x in h.diag(left["control"])["utxos"]) else "waiting",40)
        def synced():
            return "ok" if h.diag(left["control"])["tip"]==h.diag(right["control"])["tip"] else "waiting"
        h.wait_until("sync",synced,30)
        coin=next(x for x in h.diag(left["control"])["utxos"] if x.get("coinbase") and x["value"]==1000000)

        def send(name,key,intent,index,amount,fee,outputs):
            args=["spend","--network",net,"--key",str(run/f"{key}.key"),"--prev",intent,
                  "--index",str(index),"--prev-value",str(amount),"--fee",str(fee),
                  "--tx-out",str(run/f"{name}.tx.json"),"--control",left["control"]]
            for output in outputs:
                args += ["--out",output]
            return h.run_v2dev(binary,args,run/f"{name}.json")
        fund=send("fund","classical",coin["tx_hash"],0,1000000,10000,[f"mldsa:{lock}:45000"]*22)
        h.relay_then_mine(group,left,fund["envelope"])
        h.post(left["control"],"/v1/disconnect",{})
        h.post(right["control"],"/v1/disconnect",{})
        h.wait_until("partition",lambda:"ok" if all(h.diag(n["control"])["peer_count"]==0 for n in group) else "waiting",15)
        parent=send("parent","mldsa",fund["intent"],0,45000,6000,[f"legacy:{program}:39000"])
        h.mine_until(left,lambda:"ok" if h.canonical(left["control"],parent["envelope"]) else "waiting",40)
        child=send("child","classical",parent["intent"],0,39000,350,[f"legacy:{program}:38650"])
        h.mine_until(left,lambda:"ok" if h.canonical(left["control"],child["envelope"]) else "waiting",40)
        old=h.diag(left["control"])
        target=old["height"]+2
        h.mine_until(right,lambda:"ok" if h.diag(right["control"])["height"]>=target else "waiting",60)
        h.connect_pair(right,left)
        h.wait_until("heavier branch",synced,35)
        h.wait_until("recovered pair",lambda:"ok" if all(h.mempool_has(left["control"], t["envelope"]) for t in (parent,child)) else "waiting",20)
        evidence["displaced_tip"]=old["tip"]
        evidence["heavier_tip"]=h.diag(left["control"])["tip"]
        residents=[]
        for i in range(1,18):
            t=send(f"resident-{i}","mldsa",fund["intent"],i,45000,15000,[f"legacy:{program}:30000"])
            residents.append(t)
        superior=send("superior","mldsa",fund["intent"],18,45000,20000,[f"legacy:{program}:25000"])
        if any(h.mempool_has(left["control"],t["envelope"]) for t in (parent,child)):
            raise h.Fail("capacity did not evict the recovered pair")
        expected=[t["envelope"] for t in residents+[superior]]
        if not all(h.mempool_has(left["control"],v) for v in expected):
            raise h.Fail("unexpected resident lost")
        h.mine_until(left,lambda:"ok" if all(h.canonical(left["control"],v) for v in expected) else "waiting",90)
        h.wait_until("second-node confirmation",lambda:"ok" if all(h.canonical(right["control"],v) for v in expected) else "waiting",45)
        final=h.agree(group)
        for n in group:
            h.dump_chain(n["control"],run/n["name"]/"chain")
        nodes.stop_all()
        records={}
        for n in group:
            events=[json.loads(line) for line in (run/f"{n['name']}-lifecycle.jsonl").read_text().splitlines()]
            pending=set()
            for e in events:
                if e["state"] in {"accepted","recovered"}:
                    pending.add(e["tx"])
                elif e["state"] in {"capacity_evicted","confirmed","invalidated_by_conflicting_spend","rejected_following_contextual_revalidation"}:
                    pending.discard(e["tx"])
            if pending:
                raise h.Fail(f"unexplained accepted txs on {n['name']}: {len(pending)}")
            records[n["name"]]=events
        evictions=[e for e in records["n0"] if e["state"]=="capacity_evicted"]
        if [e["tx"] for e in evictions]!=[child["envelope"],parent["envelope"]]:
            raise h.Fail("dependent eviction order was not child then parent")
        for event,t in zip(evictions,(child,parent),strict=True):
            if (event.get("intent_id"),event.get("signed_id"))!=(t["intent"],t["signed_txid"]):
                raise h.Fail("eviction event identity mismatch")
            if not any(e["state"]=="recovered" and e["tx"]==event["tx"] for e in records["n0"]):
                raise h.Fail("evicted transaction lacks positive recovery evidence")
        evidence.update(result="PASS",dependent_evictions=evictions,unexplained_accepted=0,
                        final_tip=final["tip"],height=final["height"],
                        final_confirmed_payments=len(expected),displaced_pair_delivered=False)
        print("DEPENDENT_CAPACITY_OK")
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
