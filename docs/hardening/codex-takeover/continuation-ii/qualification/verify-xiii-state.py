"""Independently reproduce the native diagnostic state digest for coinbase-only profiles."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

reference, run = map(Path, sys.argv[1:])
spec = importlib.util.spec_from_file_location("v1store",reference)
v = importlib.util.module_from_spec(spec)
spec.loader.exec_module(v)
u32=lambda n: n.to_bytes(4,"big")
u64=lambda n: n.to_bytes(8,"big")
lp=lambda raw: u32(len(raw))+raw
domain=b"ADRENOCHAIN_STATE_V1"

def read(directory):
    marker, blocks=v.load_chain(directory)
    account=v.account(blocks)
    rows={}
    network=v.b64(blocks[0][1]["Header"]["PrevBlockHash"])
    for height,(_,block) in enumerate(blocks):
        txs=block["Transactions"]
        if len(txs)!=1 or txs[0]["Inputs"] or txs[0]["LockTime"]!=height or txs[0]["Fee"]:
            raise ValueError(f"invalid coinbase-only fixture at {height}")
        tx=txs[0]
        if len(tx["Outputs"])!=1:
            raise ValueError("unexpected output count")
        out=tx["Outputs"][0]
        script=v.b64(out["ScriptPubKey"])
        if script!=(b"syncqualify" if height else b"COINBASE_0"):
            raise ValueError("unexpected coinbase lock")
        key=hashlib.sha256(v.tx_bytes(tx)).digest()
        if key in rows or key!=v.b64(tx["Hash"]):
            raise ValueError("duplicate or inconsistent outpoint")
        rows[key]=(out["Value"],script,height)
    balance=sum(row[0] for row in rows.values())
    work=account["work"]
    raw=lp(domain)+u32(1)+network+blocks[-1][0]+u64(account["height"])
    raw+=lp(work.to_bytes((work.bit_length()+7)//8,"big"))+u64(len(rows))
    for key,(amount,script,height) in sorted(rows.items()):
        raw+=lp(key)+u32(0)+u64(amount)+lp(script)+b"\x01"+u64(height)
    raw+=u64(balance)+u64(account["issued"])
    if marker["height"]!=account["height"] or balance!=account["issued"]:
        raise ValueError("store marker or monetary state mismatch")
    return dict(height=account["height"],tip=account["tip"],work=str(work),outstanding=balance,
                network=network.hex(),state_digest=hashlib.sha256(raw).hexdigest(),utxos=len(rows))

sender=read(run/"server-b")
receiver=read(run/"receiver")
evidence=json.loads((run/"result.json").read_text())
if sender!=receiver or any(receiver[k]!=evidence["final"][k] for k in evidence["final"]):
    raise ValueError("independent state disagrees with sender or receiver")
print(json.dumps(dict(result="PASS",**receiver),indent=2))
