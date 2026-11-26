#!/usr/bin/env python3
"""Content identities with native build inputs separated from tests and tooling."""
import hashlib,json,os,pathlib,subprocess
ROOT=pathlib.Path(__file__).resolve().parents[1]

def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT)
def manifest(paths):
    entries=[dict(path=p,sha256=hashlib.sha256((ROOT/p).read_bytes()).hexdigest()) for p in sorted(set(paths)) if (ROOT/p).is_file()]
    h=hashlib.sha256()
    for e in entries:h.update(e['path'].encode()+b'\0'+bytes.fromhex(e['sha256']))
    return dict(sha256=h.hexdigest(),files=entries)
def build_inputs(target):
    env=dict(os.environ,GOTOOLCHAIN='go1.26.11',GOMODCACHE=os.environ.get('GOMODCACHE','/tmp/adreno-go/mod'),GOCACHE=os.environ.get('GOCACHE','/tmp/adreno-go/build'),GOOS='linux',GOARCH='amd64',CGO_ENABLED='1',GOAMD64='v1',GOFLAGS='')
    raw=subprocess.check_output(['go','list','-deps','-json',target],cwd=ROOT,env=env,text=True)
    dec=json.JSONDecoder();paths=['go.mod','go.sum']
    while raw.strip():
        item,end=dec.raw_decode(raw.lstrip());raw=raw.lstrip()[end:]
        directory=pathlib.Path(item.get('Dir','/'))
        if directory.is_relative_to(ROOT):
            for key in ['GoFiles','CgoFiles','CFiles','HFiles','SFiles','EmbedFiles','SysoFiles']:
                paths.extend(str((directory/f).relative_to(ROOT)) for f in item.get(key,[]))
    return manifest(paths)
def identity():
    files=[p.decode() for p in git('ls-files','-z','--cached','--others','--exclude-standard').split(b'\0') if p and not p.startswith(b'artifacts/')]
    files=[p for p in files if (ROOT/p).is_file()]
    env=dict(os.environ,GOTOOLCHAIN='go1.26.11',GOMODCACHE=os.environ.get('GOMODCACHE','/tmp/adreno-go/mod'),GOCACHE=os.environ.get('GOCACHE','/tmp/adreno-go/build'))
    raw=subprocess.check_output(['go','list','-m','-json','all'],cwd=ROOT,env=env,text=True);dec=json.JSONDecoder();modules=[]
    while raw.strip():
        item,end=dec.raw_decode(raw.lstrip());raw=raw.lstrip()[end:]
        selected={k:item[k] for k in ['Path','Version','Sum','GoModSum','GoVersion','Main'] if k in item}
        if 'Replace' in item:selected['Replace']={k:item['Replace'][k] for k in ['Path','Version','Sum','GoModSum'] if k in item['Replace']}
        modules.append(selected)
    effective=json.dumps(sorted(modules,key=lambda x:x['Path']),sort_keys=True,separators=(',',':')).encode()
    return dict(schema='adrenochain-release-identity-v3',head=git('rev-parse','HEAD').decode().strip(),branch=git('branch','--show-current').decode().strip(),
        working_tree_status=git('status','--porcelain=v1').decode().splitlines(),software='0.8.0-dev',protocol='native-v1',release='unreleased',
        proposed_package_version='0.8.0-experimental-rc.1',native=build_inputs('./cmd/gochain'),workload=build_inputs('./cmd/devnet-txwork'),
        tests=manifest(p for p in files if p.endswith('_test.go') or p.startswith('testdata/')),
        harness=manifest(p for p in files if p.startswith(('scripts/','tests/','tools/'))),
        operations=manifest(p for p in files if p.startswith(('config/','deploy/','.github/')) or p in ['Dockerfile','.dockerignore']),
        documentation=manifest(p for p in files if p.endswith('.md') or p.startswith('site/')),
        dependency_locks=manifest(['go.mod','go.sum']),dependency_graph=dict(sha256=hashlib.sha256(effective).hexdigest(),modules=modules),source=manifest(files))
if __name__=='__main__':print(json.dumps(identity(),indent=2))
