#!/usr/bin/env python3
"""Reconstruct the source twice, compare immutable bytes, retain inventory and SBOM."""
import base64, hashlib, json, os, pathlib, shutil, subprocess, tempfile
root=pathlib.Path(__file__).resolve().parents[1]
out=pathlib.Path(tempfile.mkdtemp(prefix='adreno-ix-repro.'))
identity=json.loads(subprocess.check_output(['python3',str(root/'scripts/source-identity.py')],text=True))
(out/'source-identity.json').write_text(json.dumps(identity,indent=2)+'\n')
env=dict(os.environ,GOMODCACHE='/tmp/adreno-go/mod',GOCACHE='/tmp/adreno-go/build',GOTMPDIR='/tmp/adreno-go/tmp',GOTOOLCHAIN='go1.26.11',GOTELEMETRY='off',CGO_ENABLED='1',GOOS='linux',GOARCH='amd64',GOFLAGS='')
subprocess.run(['go','mod','verify'],cwd=root,env=env,check=True,stdout=(out/'mod-verify.log').open('w'))
builds=[]
for index in [1,2]:
 snapshot=out/f'source-{index}';snapshot.mkdir()
 for entry in identity['manifest']:
  source=root/entry['path'];dest=snapshot/entry['path'];dest.parent.mkdir(parents=True,exist_ok=True)
  if index==1:shutil.copyfile(source,dest)
  else:dest.write_bytes(source.read_bytes())
  assert hashlib.sha256(dest.read_bytes()).hexdigest()==entry['sha256']
 binary=out/f'adrenochain-{index}'
 command=['go','build','-trimpath','-buildvcs=false','-o',str(binary),'./cmd/gochain']
 subprocess.run(command,cwd=snapshot,env=env,check=True,stdout=(out/f'build-{index}.log').open('w'),stderr=subprocess.STDOUT)
 metadata=subprocess.check_output(['go','version','-m',str(binary)],env=env,text=True)
 (out/f'build-{index}-metadata.txt').write_text(metadata)
 builds.append({'directory':str(snapshot),'command':command,'sha256':hashlib.sha256(binary.read_bytes()).hexdigest(),'bytes':binary.stat().st_size,'metadata':metadata})
assert builds[0]['sha256']==builds[1]['sha256'],'binaries differ'
modules=subprocess.check_output(['go','list','-m','-json','all'],cwd=root,env=env,text=True);(out/'dependencies.jsonl').write_text(modules)
dec=json.JSONDecoder();items=[];rest=modules
while rest.strip():
 item,end=dec.raw_decode(rest.lstrip());items.append(item);rest=rest.lstrip()[end:]
components=[]
for item in items:
 if item.get('Main'):continue
 component={'type':'library','name':item['Path'],'version':item.get('Version',''),'purl':'pkg:golang/'+item['Path']+'@'+item.get('Version','')}
 if item.get('Sum'):component['properties']=[{'name':'go:module:h1','value':item['Sum']}]
 components.append(component)
(out/'sbom.cdx.json').write_text(json.dumps({'bomFormat':'CycloneDX','specVersion':'1.5','version':1,'metadata':{'component':{'type':'application','name':'adrenochain','version':identity['executable_sha256']}},'components':components},indent=2)+'\n')
report={'result':'PASS','source_identity':identity['executable_sha256'],'toolchain':subprocess.check_output(['go','version'],env=env,text=True).strip(),'environment':{k:env[k] for k in ['CGO_ENABLED','GOOS','GOARCH','GOFLAGS','GOTOOLCHAIN']},'builds':builds,'bit_for_bit_equal':True,'dependencies':len(components),'output':str(out)}
(out/'result.json').write_text(json.dumps(report,indent=2)+'\n')
evidence=root/'artifacts/hardening/verification'/out.name;evidence.mkdir()
for file in out.iterdir():
 if file.is_file() and not file.name.startswith('adrenochain-'):shutil.copy2(file,evidence/file.name)
print(json.dumps(report,indent=2))
