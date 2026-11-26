#!/usr/bin/env python3
"""Prepare a pinned 24-hour profile; start only in an explicitly authorized window."""
import argparse,datetime,hashlib,json,os,pathlib,signal,shutil,subprocess,sys,uuid
ROOT=pathlib.Path(__file__).resolve().parents[1]
NODE='4c2170c3c8030a565f925feca86ac1335b1997f5f61feb2db249c125bf870ac0'
TX='67306b1f5847b09fadaaf535f2bb9c6615d47175e63b1bfdc6c666137fe25120'
NETWORK = 'f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e'
SETTINGS = dict(seconds=86400, min_steady_confirmed=12000, drain_seconds=600,
                seed=20261125, every='2s', amount=1000, fee=546, unexplained_absences=0,
                network=NETWORK, node_sha256=NODE, txwork_sha256=TX)
BINARIES = {'adrenochain': NODE, 'devnet-txwork': TX}
HARNESS = ('audit-tx-lifecycle.py', 'derive-tx-summary.py', 'directory-usage.py',
           'reconcile-money.py', 'source-identity.py', 'resource-guard.py', 'devnet-tx-endurance.sh')
HARNESS_PATHS = {'source-fingerprint.json', *(f'scripts/{name}' for name in HARNESS)}

def sha(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()

def verify(file):
    profile = json.loads(file.read_text())
    if profile.get('schema') != 'adrenochain-24h-v2':
        raise ValueError('prepare a new portable v2 profile')
    if any(profile.get(key) != expected for key, expected in SETTINGS.items()):
        raise ValueError('altered declared qualification inputs')
    import re
    if not re.fullmatch(r'adreno-24h-[0-9a-f]{12}', profile['unit']):
        raise ValueError('invalid systemd unit name')
    binaries = {name: file.parent / 'bin' / name for name in BINARIES}
    for name, path in binaries.items():
        if path.is_symlink() or sha(path) != BINARIES[name]:
            raise ValueError(f'binary identity mismatch: {name}')
    snapshot = file.parent / 'harness'
    if set(profile['harness_files']) != HARNESS_PATHS:
        raise ValueError('unexpected harness inputs')
    for name, digest in profile['harness_files'].items():
        path = snapshot / name
        if path.is_symlink() or sha(path) != digest:
            raise ValueError(f'harness identity mismatch: {name}')
    return profile, snapshot, binaries

def main():
    p=argparse.ArgumentParser(description=__doc__);sub=p.add_subparsers(dest='action',required=True)
    prepare=sub.add_parser('prepare');prepare.add_argument('--bin-dir',type=pathlib.Path,required=True);prepare.add_argument('--output',type=pathlib.Path,required=True)
    start=sub.add_parser('start');start.add_argument('profile',type=pathlib.Path);start.add_argument('--authorized-window',action='store_true');start.add_argument('--detach',action='store_true')
    for action in ('check', 'run'):
        command = sub.add_parser(action)
        command.add_argument('profile', type=pathlib.Path)
        if action == 'run':
            command.add_argument('--authorized-window', action='store_true')
    a = p.parse_args()
    if a.action == 'prepare':
        for name, digest in BINARIES.items():
            if sha(a.bin_dir / name) != digest:
                raise ValueError(f'qualified binary required: {name}')
        a.output.mkdir(parents=True, exist_ok=False)
        (a.output / 'bin').mkdir()
        for name in BINARIES:
            shutil.copyfile(a.bin_dir / name, a.output / 'bin' / name)
            (a.output / 'bin' / name).chmod(0o555)
        identity = subprocess.check_output([sys.executable, ROOT / 'scripts/release-identity.py'])
        (a.output / 'source-identity.json').write_bytes(identity)
        snapshot = a.output / 'harness'
        (snapshot / 'scripts').mkdir(parents=True)
        for name in HARNESS:
            shutil.copyfile(ROOT / 'scripts' / name, snapshot / 'scripts' / name)
        v2 = subprocess.check_output([sys.executable, ROOT / 'scripts/source-identity.py'])
        (snapshot / 'source-fingerprint.json').write_bytes(v2)
        (snapshot / 'scripts/source-identity.py').write_text(
            'import pathlib,sys\nsys.stdout.write((pathlib.Path(__file__).resolve().parents[1]/"source-fingerprint.json").read_text())\n')
        profile = dict(SETTINGS, schema='adrenochain-24h-v2',
                       created=datetime.datetime.now(datetime.timezone.utc).isoformat(),
                       target_kind='qualification minimum',
                       harness_files={name: sha(snapshot / name) for name in sorted(HARNESS_PATHS)},
                       result='NOT_RUN', unit='adreno-24h-'+uuid.uuid4().hex[:12])
        file = a.output / 'profile.json'
        file.write_text(json.dumps(profile, indent=2)+'\n')
        verify(file)
        print(file)
        return
    if a.action in ('run', 'start') and not a.authorized_window:
        raise ValueError('launch requires an owner-authorized 24h execution window')
    file = a.profile.resolve()
    out = file.parent
    c, snapshot, binaries = verify(file)
    env = {key: value for key, value in os.environ.items() if not key.startswith('ADRENO_')}
    env.update(ADRENO_EVIDENCE_DIR=str(out), ADRENO_NODE_BIN=str(binaries['adrenochain']),
               ADRENO_TXWORK_BIN=str(binaries['devnet-txwork']), ADRENO_EXPECT_NODE_SHA256=NODE,
               ADRENO_EXPECT_TXWORK_SHA256=TX, ADRENO_EXPECT_NETWORK=NETWORK,
               ADRENO_ENDURANCE_SECONDS=str(c['seconds']), ADRENO_TX_MIN_CONFIRMED=str(c['min_steady_confirmed']),
               ADRENO_DRAIN_SECONDS=str(c['drain_seconds']), ADRENO_TX_SEED=str(c['seed']),
               ADRENO_TX_EVERY=c['every'], ADRENO_TX_AMOUNT=str(c['amount']), ADRENO_TX_FEE=str(c['fee']))
    subprocess.run([sys.executable, str(snapshot/'scripts/resource-guard.py'), '--check'], env=env, check=True)
    if a.action == 'check':
        print(f'CHECK PASS profile_sha256={sha(file)} unit={c["unit"]}')
        return
    if a.action == 'start':
        if (out/'started.json').exists():
            raise ValueError('profile already started; prepare a unique new profile')
        command=[sys.executable,str(pathlib.Path(__file__).resolve()),'run',str(file),'--authorized-window']
        if a.detach:
            command=['systemd-run','--user','--unit',c['unit'],'--property=KillMode=mixed','--property=TimeoutStopSec=60','--working-directory',str(ROOT),*command]
        subprocess.run(command,env=env,check=True)
        return
    marker=out/'started.json'
    with marker.open('x') as f:json.dump(dict(start=datetime.datetime.now(datetime.timezone.utc).isoformat(),supervisor_pid=os.getpid()),f)
    with (out/'supervisor.log').open('x') as log:
        child=subprocess.Popen(['bash',str(snapshot/'scripts/devnet-tx-endurance.sh')],cwd=ROOT,env=env,stdout=log,stderr=subprocess.STDOUT)
        def stop(sig,frame):
            if child.poll() is None:child.send_signal(signal.SIGTERM)
        signal.signal(signal.SIGTERM,stop);signal.signal(signal.SIGINT,stop)
        code=child.wait()
    (out/'supervisor-result.json').write_text(json.dumps(dict(exit_code=code,completed=code==0,
        artifact_directory=str(snapshot/'artifacts/hardening/verification/endurance'),finish=datetime.datetime.now(datetime.timezone.utc).isoformat()),indent=2)+'\n')
    raise SystemExit(code)
if __name__=='__main__':
    try:main()
    except (OSError,ValueError,KeyError,TypeError,subprocess.CalledProcessError) as e:print('REFUSED: '+str(e),file=sys.stderr);sys.exit(1)
