"""Bounded native capacity qualification, using the production 100000 byte cap."""
import hashlib
import json
import os
from pathlib import Path
import sys

import capacity_base as h

def qualify(binary, run):
    blocked = h.refuse_heavy("capacity", run)
    if blocked is not None:
        return blocked
    run.mkdir()
    digest = lambda p: hashlib.sha256(Path(p).read_bytes()).hexdigest()
    manifest = json.loads((Path(__file__).resolve().parent.parent / "MANIFEST.json").read_text())["stage2"]
    evidence = dict(result="FAIL", profile="capacity", binary_sha256=digest(binary),
                    source_fingerprint=manifest["source_sha256"], harness_sha256=digest(__file__),
                    driver_sha256=digest(h.__file__), dependency_profile="Stage 2 module manifest",
                    nodes_started=False, cap=100000)
    nodes = None
    try:
        if evidence["binary_sha256"] != manifest["binary_sha256"]:
            raise h.Fail("binary identity mismatch")
        for kind in ("classical", "mldsa"):
            h.run_v2dev(binary, ["keygen", "--kind", kind, "--out", str(run / f"{kind}.key")],
                        run / f"{kind}.pub.json")
        program = h.key_field(run/"classical.pub.json", "program_hex")
        lock = h.key_field(run/"mldsa.pub.json", "lock_body_hex")
        nodes = h.Nodes(binary, run, program)
        group = [nodes.start(name, run/name) for name in ("n0", "n1")]
        evidence["nodes_started"] = True
        miner, peer = group
        network = miner["network"]
        if peer["network"] != network:
            raise h.Fail("network mismatch")
        evidence["network"] = network
        h.connect_pair(peer, miner)
        h.mine_until(miner, lambda: "ok" if any(x.get("coinbase") and x["value"] == 1000000 for x in h.diag(miner["control"])["utxos"]) else "waiting", 40)
        h.wait_until("sync", lambda: "ok" if h.diag(miner["control"])["tip"]==h.diag(peer["control"])["tip"] else "waiting", 30)
        coin = next(x for x in h.diag(miner["control"])["utxos"] if x.get("coinbase") and x["value"] == 1000000)

        def create(name, key, intent, index, amount, fee, outputs):
            command = ["spend", "--network", network, "--key", str(run/f"{key}.key"),
                       "--prev", intent, "--index", str(index), "--prev-value", str(amount), "--fee", str(fee),
                       "--tx-out", str(run/f"{name}.tx.json")]
            for output in outputs:
                command += ["--out", output]
            return h.run_v2dev(binary, command, run/f"{name}.json")

        def submit(name, accepted):
            tx = json.loads((run/f"{name}.tx.json").read_text())
            code, reply = h.post(miner["control"], "/v1/transaction", tx)
            if (code == 200 and reply.get("accepted") is True) != accepted:
                raise h.Fail(f"{name}: unexpected admission {reply}")
            return reply

        fund = create("fund", "classical", coin["tx_hash"], 0, 1000000, 10000, [f"mldsa:{lock}:45000"]*22)
        submit("fund", True)
        h.relay_then_mine(group, miner, fund["envelope"])
        residents = []
        for index in range(18):
            name = f"resident-{index}"
            t = create(name, "mldsa", fund["intent"], index, 45000, 7000, [f"legacy:{program}:38000"])
            submit(name, True)
            h.wait_until(name, lambda: "ok" if h.relay_all(group, t["envelope"]) else "waiting", 20)
            residents.append(t)
        for name,index,fee in (("equal",18,7000),("inferior",19,6000)):
            create(name, "mldsa", fund["intent"], index, 45000, fee, [f"legacy:{program}:{45000-fee}"])
            rejected = submit(name, False)
            if "capacity" not in str(rejected) and "mempool full" not in str(rejected):
                raise h.Fail(f"{name} did not reach capacity handling")
            if not all(h.relay_all(group,t["envelope"]) for t in residents):
                raise h.Fail("rejection removed a resident")
        superior = create("superior", "mldsa", fund["intent"], 20, 45000, 14000, [f"legacy:{program}:31000"])
        submit("superior", True)
        h.wait_until("superior", lambda: "ok" if h.relay_all(group,superior["envelope"]) else "waiting", 20)
        survivors = [t for t in residents if h.mempool_has(miner["control"],t["envelope"])]
        evicted = [t for t in residents if t not in survivors]
        if len(evicted) != 1 or any(h.mempool_has(peer["control"],t["envelope"]) for t in evicted):
            raise h.Fail("expected one consistently attributed eviction")
        expected = [t["envelope"] for t in survivors + [superior]]
        h.mine_until(miner,lambda: "ok" if all(h.canonical(miner["control"],v) for v in expected) else "waiting",90)
        h.wait_until("confirmed on second node",lambda: "ok" if all(h.canonical(peer["control"],v) for v in expected) else "waiting",40)
        h.agree(group)
        for node in group:
            h.dump_chain(node["control"], run / node["name"] / "chain")
        nodes.stop_all()
        outcome={}
        for node in group:
            events=[json.loads(line) for line in (run/f"{node['name']}-lifecycle.jsonl").read_text().splitlines()]
            accepted={e["tx"] for e in events if e["state"]=="accepted"}
            terminal={e["tx"] for e in events if e["state"] in {"capacity_evicted","confirmed"}}
            unexplained=accepted-terminal
            evicted_events=[e for e in events if e["state"]=="capacity_evicted"]
            if (unexplained or {e["tx"] for e in evicted_events}!={evicted[0]["envelope"]}
                    or any(e.get("intent_id")!=evicted[0]["intent"] or e.get("signed_id")!=evicted[0]["signed_txid"] for e in evicted_events)):
                raise h.Fail(f"incomplete lifecycle attribution on {node['name']}")
            outcome[node["name"]]={"accepted":len(accepted),"capacity_evicted":len(evicted_events),"unexplained":len(unexplained)}
        evidence.update(result="PASS",lifecycle=outcome,evicted=evicted[0]["envelope"],
                        rejected_admissions=2,confirmed_payments=len(expected),
                        displaced_payment_delivery="NOT_DELIVERED",
                        recovered_parent_child_pressure="NOT_RUN")
        print("CAPACITY_OK accepted lifecycles accounted for")
        return 0
    except Exception as exc:
        evidence["error"] = str(exc)
        print(str(exc), file=sys.stderr)
        return 1
    finally:
        if nodes is not None:
            nodes.stop_all()
        (run/"result.json").write_text(json.dumps(evidence,indent=2)+"\n")

if __name__ == "__main__":
    sys.exit(qualify(sys.argv[1], Path(sys.argv[2])))
