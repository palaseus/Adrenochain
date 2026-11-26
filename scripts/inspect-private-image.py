#!/usr/bin/env python3
"""Inventory a stopped owned rehearsal container without starting services."""
import argparse,hashlib,json,pathlib,subprocess,tempfile
ROOT=pathlib.Path(__file__).resolve().parents[1]
def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('container');a=p.parse_args()
    inspect=json.loads(subprocess.check_output(['docker','inspect',a.container]))[0]
    if inspect['State']['Running']:raise SystemExit('stop the owned rehearsal container before inventory')
    if not inspect['Config']['Labels'].get('adrenochain.experiment','').startswith('adreno-x-bridge-'):raise SystemExit('not an owned private rehearsal container')
    work=pathlib.Path(tempfile.mkdtemp(prefix='adreno-x-image-inventory-'))
    for src,name in [('/usr/local/bin/adrenochain','adrenochain'),('/usr/local/bin/devnet-txwork','devnet-txwork'),('/lib/apk/db/installed','apk-installed.txt')]:subprocess.run(['docker','cp',a.container+':'+src,str(work/name)],check=True)
    packages=[]
    for paragraph in (work/'apk-installed.txt').read_text().split('\n\n'):
        row={line[:1]:line[2:] for line in paragraph.splitlines() if len(line)>1 and line[1]==':' and line[0] in 'PVLA'}
        if row:packages.append(row)
    hashes={name:hashlib.sha256((work/name).read_bytes()).hexdigest() for name in ['adrenochain','devnet-txwork']}
    metadata=subprocess.check_output(['go','version','-m',str(work/'adrenochain')],text=True)
    old=json.load(open(ROOT/'artifacts/hardening/verification/ix/vulnerability-final.json'))
    report=dict(image_id=inspect['Image'],embedded_binary_sha256=hashes,base_digests=['sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab','sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf'],
        native_matches_scanned_ix_container=hashes['adrenochain']==old['container_binary_sha256'],go_build_metadata=metadata,apk_packages=packages,
        os_cve_scan='NOT_RUN',inventory_directory=str(work),note='Pinned bases; apk repositories/packages are recorded inputs, not bit-identical OCI reproduction evidence.')
    out=ROOT/'artifacts/hardening/verification/x/container-supply-chain.json';out.write_text(json.dumps(report,indent=2)+'\n');print(json.dumps({k:report[k] for k in ['image_id','embedded_binary_sha256','native_matches_scanned_ix_container']}))
if __name__=='__main__':main()
