"""Construct disposable sender prefix pairs from one verified native extension."""
import base64
import json
from pathlib import Path
import shutil
import sys

source, target = map(Path,sys.argv[1:])
target.mkdir()
rows={}
tip=json.loads((source/"chainstate").read_text())
index=tip["best_block_hash"]
if tip["height"]!=10301:
    raise ValueError("expected native extension to 10301")
for h in range(10301,-1,-1):
    name=base64.b64decode(index,validate=True).hex()
    file=source/name
    record=json.loads(file.read_text())
    if record["Header"]["Height"]!=h:
        raise ValueError("invalid ancestry")
    rows[h]=(index,file)
    if h==9999 and name!="58890b9711755894278eab62718dfca208fb1aae4f4223b049e8dc66cb62f625":
        raise ValueError("extension does not match the verified historical tip")
    index=record["Header"]["PrevBlockHash"]
for h in (10000,10001,10301):
    for side in ("a","b"):
        dst=target/str(h)/f"server-{side}"
        dst.mkdir(parents=True)
        for i in range(h+1):
            file=rows[i][1]
            shutil.copyfile(file,dst/file.name)
        (dst/"chainstate").write_text(json.dumps({"height":h,"best_block_hash":rows[h][0]}))
