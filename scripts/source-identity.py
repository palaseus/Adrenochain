#!/usr/bin/env python3
"""Content identity for dirty and untracked source; artifacts and keys excluded."""
import hashlib, json, os, pathlib, subprocess, sys
root=pathlib.Path(__file__).resolve().parents[1]
files=sorted(set(p.decode() for p in subprocess.check_output(['git','ls-files','-z','--cached','--others','--exclude-standard'],cwd=root).split(b'\0') if p))
def kind(path):
 if path.startswith('artifacts/'):return None
 p=pathlib.Path(path)
 if p.suffix in {'.go','.mod','.sum','.yaml','.yml','.sh','.py','.proto'} or p.name in {'Dockerfile','.dockerignore'} or path.startswith('testdata/'):return 'executable'
 if p.suffix=='.md':return 'documentation'
def digest(group):
 h=hashlib.sha256();manifest=[]
 for path in files:
  full=root/path
  if kind(path)!=group or not full.is_file():continue
  sha=hashlib.sha256(full.read_bytes()).digest();h.update(path.encode()+b'\0'+sha);manifest.append({'path':path,'sha256':sha.hex()})
 return h.hexdigest(),manifest
ex,manifest=digest('executable');doc,docs=digest('documentation')
report={'schema':'adrenochain-source-v2','head':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'executable_sha256':ex,'executable_inputs':len(manifest),'documentation_sha256':doc,'documentation_inputs':len(docs),'manifest':manifest}
print(json.dumps(report,indent=2))
