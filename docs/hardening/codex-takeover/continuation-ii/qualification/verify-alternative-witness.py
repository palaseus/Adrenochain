import hashlib
import json
from pathlib import Path
import sys

tools,run=map(Path,sys.argv[1:])
sys.path.insert(0,str(tools))
import v1store as v
import v2hist as hist
import v2auth as auth

def load(path):
    return json.loads(path.read_text())
fund=load(run/"fund.json")
diag=load(run/"n0"/"chain"/"diagnostic.json")
network=bytes.fromhex(diag["network"])
source=None
for block in sorted((run/"n0"/"chain").glob("block-*.json")):
    for row in load(block)["transaction_details"]:
        if row["envelope"]==fund["envelope"]:
            source=hist.parse_tx(bytes.fromhex(row["canonical_hex"]))
if source is None or hist.intent_id(source,network).hex()!=fund["intent"]:
    raise ValueError("funding context is not in the retained canonical dump")
rows=[]
for label in ("parent-a","parent-b"):
    raw=v.tx_bytes(load(run/f"{label}.tx.json"))
    tx=hist.parse_tx(raw)
    evidence=load(run/f"{label}.json")
    envelope=hashlib.sha256(raw).hexdigest()
    intent=hist.intent_id(tx,network).hex()
    inp=tx["inputs"][0]
    if envelope!=evidence["envelope"] or intent!=evidence["intent"] or inp["prev"].hex()!=fund["intent"]:
        raise ValueError("witness fixture attribution mismatch")
    prev=source["outputs"][inp["index"]]
    if auth.verify_input(tx,0,prev,network)!="PQ_AUTH_UNVERIFIED":
        raise ValueError("unexpected descriptor/witness status")
    witness=auth.parse_witness(inp["script"])
    pk=next(x for alg,x in witness["keys"] if alg==auth.ALG_MLDSA)
    sig=next(x for alg,x in witness["sigs"] if alg==auth.ALG_MLDSA)
    rows.append(dict(envelope=envelope,intent=intent,public_key_hex=pk.hex(),signature_hex=sig.hex(),
                     message_hex=auth.auth_digest(tx,0,prev,network).hex(),context_hex=b"adrenochain-auth-v1".hex()))
if (rows[0]["intent"]!=rows[1]["intent"] or rows[0]["message_hex"]!=rows[1]["message_hex"]
        or rows[0]["envelope"]==rows[1]["envelope"] or rows[0]["signature_hex"]==rows[1]["signature_hex"]):
    raise ValueError("witness equivalence evidence failed")
print(json.dumps(dict(format="adrenochain-mldsa65-inputs-v1",tip=diag["tip"],inputs=rows),indent=2))
