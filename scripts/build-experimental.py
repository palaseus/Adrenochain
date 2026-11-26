#!/usr/bin/env python3
"""Build a local, uniquely named experimental package from two clean source copies."""
import argparse,hashlib,importlib.util,json,os,pathlib,shutil,subprocess,tarfile,tempfile
ROOT=pathlib.Path(__file__).resolve().parents[1]
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def main():
    ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--output-root',type=pathlib.Path,default=ROOT/'artifacts/hardening/release');ap.add_argument('--arm64',action='store_true');a=ap.parse_args()
    identity=json.loads(subprocess.check_output(['python3',str(ROOT/'scripts/release-identity.py')]))
    a.output_root.mkdir(parents=True,exist_ok=True)
    work=pathlib.Path(tempfile.mkdtemp(prefix='adreno-x-release-',dir=a.output_root));package=work/'adrenochain-experimental';package.mkdir()
    for name in ['bin','config','docs','scripts','tools/protocolref']:(package/name).mkdir(parents=True)
    env=dict(os.environ,GOTOOLCHAIN='go1.26.11',GOMODCACHE=os.environ.get('GOMODCACHE','/tmp/adreno-go/mod'),GOCACHE=os.environ.get('GOCACHE','/tmp/adreno-go/build'),GOTMPDIR=os.environ.get('GOTMPDIR','/tmp/adreno-go/tmp'),GOTELEMETRY='off',GOOS='linux',GOARCH='amd64',CGO_ENABLED='1',GOFLAGS='',GOAMD64='v1')
    checks=[]
    def run(name,command,cwd=ROOT,environment=env):
        with (work/(name+'.log')).open('w') as log:r=subprocess.run(command,cwd=cwd,env=environment,stdout=log,stderr=subprocess.STDOUT)
        checks.append(dict(name=name,command=command,exit=r.returncode))
        if r.returncode:raise RuntimeError(name+' failed; see '+str(work))
    run('module-integrity',['go','mod','verify'])
    hashes=[]
    for index in [1,2]:
        snapshot=work/f'source-{index}';snapshot.mkdir()
        for entry in identity['source']['files']:
            source=ROOT/entry['path'];dest=snapshot/entry['path'];dest.parent.mkdir(parents=True,exist_ok=True);dest.write_bytes(source.read_bytes())
            if sha(dest)!=entry['sha256']:raise RuntimeError('source changed during snapshot: '+entry['path'])
        native=work/f'adrenochain-{index}';tx=work/f'devnet-txwork-{index}'
        run(f'native-build-{index}',['go','build','-trimpath','-buildvcs=false','-o',str(native),'./cmd/gochain'],snapshot)
        run(f'workload-build-{index}',['go','build','-trimpath','-buildvcs=false','-o',str(tx),'./cmd/devnet-txwork'],snapshot)
        hashes.append(dict(native=sha(native),workload=sha(tx)))
    expected=dict(native='4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0',workload='67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120')
    if hashes[0]!=hashes[1] or hashes[0]!=expected:raise RuntimeError('build does not reproduce the four-hour-qualified executables')
    for src,name in [('adrenochain-1','adrenochain'),('devnet-txwork-1','devnet-txwork')]:shutil.copyfile(work/src,package/'bin'/name);(package/'bin'/name).chmod(0o755)
    arm=dict(build='NOT_RUN',runtime='NOT_RUN')
    if a.arm64:
        cross=dict(env,GOARCH='arm64',CGO_ENABLED='0');run('arm64-build',['go','build','-trimpath','-buildvcs=false','-o',str(work/'adrenochain-linux-arm64'),'./cmd/gochain'],work/'source-1',cross)
        shutil.copyfile(work/'adrenochain-linux-arm64',package/'bin/adrenochain-linux-arm64');(package/'bin/adrenochain-linux-arm64').chmod(0o755)
        arm=dict(build='PASS',runtime='NOT_RUN',cgo_enabled=0,sha256=sha(package/'bin/adrenochain-linux-arm64'))
    # Source archive includes every explicitly inventoried source and document, no .git or runtime data.
    with tarfile.open(work/'source.tar.gz','w:gz') as archive:
        for entry in identity['source']['files']:archive.add(work/'source-1'/entry['path'],arcname='adrenochain-source/'+entry['path'],recursive=False)
    frozen=work/'source-1'
    for name in ['LICENSE','README.md','SECURITY.md','CONTRIBUTING.md']:shutil.copyfile(frozen/name,package/name)
    shutil.copytree(frozen/'docs',package/'docs',dirs_exist_ok=True)
    shutil.copytree(frozen/'deploy/private',package/'config/private')
    shutil.copytree(frozen/'site',package/'site')
    for name in ['private-node.py','operator-evidence.py','native-explorer.py','resource-guard.py','analyze-endurance.py','reconcile-money.py','audit-tx-lifecycle.py','directory-usage.py','build-experimental.py','release-identity.py','extended-qualification.py','devnet-tx-endurance.sh','demo-native.sh','source-identity.py']:
        shutil.copyfile(frozen/'scripts'/name,package/'scripts'/name)
    shutil.copyfile(frozen/'tools/protocolref/adreno_ref.py',package/'tools/protocolref/adreno_ref.py')
    shutil.copyfile(ROOT/'artifacts/hardening/verification/adreno-ix-repro.r9gj1fao/sbom.cdx.json',package/'SBOM.json')
    shutil.copyfile(frozen/'docs/hardening/REMAINING_RISKS.md',package/'KNOWN_LIMITATIONS.md')
    identity['build']=dict(toolchain=subprocess.check_output(['go','version'],env=env,text=True).strip(),environment={k:env[k] for k in ['GOOS','GOARCH','CGO_ENABLED','GOAMD64','GOFLAGS','GOTOOLCHAIN']},flags=['-trimpath','-buildvcs=false'],hashes=hashes,arm64=arm,source_archive_sha256=sha(work/'source.tar.gz'),separate_clean_trees=True)
    identity['qualification']=dict(four_hour='artifacts/hardening/verification/endurance/ix-14400',full_driver='artifacts/hardening/verification/ix/verification.json',external_review='NOT_RUN',independent_build_operator='NOT_RUN',published=False,committed=False)
    image_record=ROOT/'artifacts/hardening/verification/x/container-image.json'
    if image_record.exists():
        image=json.loads(image_record.read_text())[0]
        identity['container']=dict(image_id=image['Id'],recipe='deploy/private/Dockerfile',base_digests=['sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab','sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf'],rehearsal='artifacts/hardening/verification/adreno-x-bridge-40st3eap/result.json')
    embedded_record=ROOT/'artifacts/hardening/verification/x/container-supply-chain.json'
    if embedded_record.exists():identity['container_supply_chain']=json.loads(embedded_record.read_text())
    # Include public compact evidence referenced by the reviewer documents.
    for relative in ['artifacts/hardening/verification/endurance/ix-14400','artifacts/hardening/verification/x']:
        directory=ROOT/relative;dest=package/relative;dest.mkdir(parents=True,exist_ok=True)
        for f in directory.iterdir():
            if f.is_file() and (f.suffix in ['.json','.txt','.log','.csv','.sha256'] or f.name=='SHA256SUMS') and f.stat().st_size<=2_000_000 and f.name!='release-manifest.json':shutil.copyfile(f,dest/f.name)
    for relative in ['artifacts/hardening/verification/ix/verification.json','artifacts/hardening/verification/ix/verification-final-exits.txt','artifacts/hardening/verification/ix/vulnerability-final.json','artifacts/hardening/verification/adreno-x-bridge-40st3eap/result.json']:
        dest=package/relative;dest.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(ROOT/relative,dest)
    (package/'artifacts/hardening/verification/x/release-manifest.json').write_text(json.dumps(dict(status='LOCAL_REVIEW_CANDIDATE',package_directory='.',build_info='BUILD_INFO.json',archive_checksum_location='Sibling owner-supplied result.json outside this archive; archive cannot contain its own checksum.',published=False),indent=2)+'\n')
    (package/'BUILD_INFO.json').write_text(json.dumps(identity,indent=2)+'\n')
    (package/'VERIFICATION.json').write_text(json.dumps(dict(checks=checks,four_hour_binary_match=True,earlier_full_driver=json.load(open(ROOT/'artifacts/hardening/verification/ix/verification.json')),scope='Local operator-built candidate; not an independent audit'),indent=2)+'\n')
    for p in package.rglob('*'):
        if p.is_file() and (p.name in ['p2p.key','wallet.dat'] or 'wallets' in p.parts):raise RuntimeError('runtime secret path in package')
    (package/'SHA256SUMS').write_text(''.join(f'{sha(p)}  {p.relative_to(package)}\n' for p in sorted(package.rglob('*')) if p.is_file() and p.name!='SHA256SUMS'))
    with tarfile.open(work/'adrenochain-experimental-linux-amd64.tar.gz','w:gz') as archive:archive.add(package,arcname=package.name)
    result=dict(result='PASS',directory=str(work),package=str(package),archive_sha256=sha(work/'adrenochain-experimental-linux-amd64.tar.gz'),source_archive_sha256=sha(work/'source.tar.gz'),binary_hashes=hashes,arm64=arm,native_source=identity['native']['sha256'],source_inventory=identity['source']['sha256'],checks=checks)
    (work/'result.json').write_text(json.dumps(result,indent=2)+'\n')
    evidence=ROOT/'artifacts/hardening/verification/x';evidence.mkdir(exist_ok=True)
    with (evidence/('release-'+work.name+'.json')).open('x') as f:json.dump(result,f,indent=2);f.write('\n')
    print(json.dumps(result,indent=2))
if __name__=='__main__':main()
