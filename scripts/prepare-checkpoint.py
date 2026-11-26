#!/usr/bin/env python3
"""Prepare exact reviewed staging paths and bounded secret screening; never stage."""
import hashlib,json,pathlib,re,subprocess
ROOT=pathlib.Path(__file__).resolve().parents[1]
OUT=ROOT/'artifacts/hardening/verification/x'
def git(*args):return subprocess.check_output(['git',*args],cwd=ROOT)
def main():
    tracked={p.decode() for p in git('ls-files','-z').split(b'\0') if p}
    dirty={p.decode() for p in git('diff','--name-only','-z','HEAD').split(b'\0') if p}
    other={p.decode() for p in git('ls-files','--others','--exclude-standard','-z').split(b'\0') if p}
    files=set();excluded=[]
    derived={'artifacts/hardening/verification/x/checkpoint-inventory.json','artifacts/hardening/verification/x/checkpoint-paths.nul','artifacts/hardening/verification/x/checkpoint-screen.json','artifacts/hardening/verification/x/SHA256SUMS'}
    for name in sorted(dirty|other):
        p=ROOT/name
        if not p.is_file():continue
        reason=None
        if name in derived:continue
        if any(part in ['wallets','wallet_data','node_modules','.git'] for part in p.relative_to(ROOT).parts) or p.name in ['p2p.key','wallet.dat']:reason='runtime key/wallet path'
        elif name.startswith('artifacts/') and name not in tracked:
            if any(t in name for t in ['/adreno-tx-endurance.KHfYoV/','/ix-14400-analysis-attempt1/']):reason='duplicate/raw four-hour data; sanitized archive and compact ix-14400 evidence retained'
            elif p.suffix not in ['.json','.jsonl','.txt','.csv','.log','.sha256'] and p.name!='SHA256SUMS':reason='noncompact artifact type'
            elif p.stat().st_size>2_000_000:reason='large raw evidence; kept on disk, not ordinary checkpoint'
            elif p.name.startswith('native-replay-node'):reason='full replay UTXOs retained separately; agreement and summaries are compact'
        if reason:excluded.append(dict(path=name,reason=reason));continue
        files.add(name)
    # Include the complete compact successful log even though global *.log is ignored.
    for directory in [ROOT/'artifacts/hardening/verification/x',ROOT/'artifacts/hardening/verification/endurance/ix-14400']:
        for p in directory.glob('*.log'):
            if p.stat().st_size<=256_000:files.add(str(p.relative_to(ROOT)))
    files|=derived
    patterns={
        'private_key_pem':re.compile(rb'-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----'),
        'github_token':re.compile(rb'(?:ghp_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{60,})'),
        'aws_access_key':re.compile(rb'(?:AKIA|ASIA)[A-Z0-9]{16}'),
        'google_api_key':re.compile(rb'AIza[A-Za-z0-9_-]{35}'),
        'slack_token':re.compile(rb'xox[baprs]-[A-Za-z0-9-]{20,}')}
    findings=[];inventory=[]
    for name in sorted(files-derived):
        data=(ROOT/name).read_bytes()
        inventory.append(dict(path=name,bytes=len(data),sha256=hashlib.sha256(data).hexdigest()))
        for kind,pattern in patterns.items():
            for match in pattern.finditer(data):findings.append(dict(path=name,line=data[:match.start()].count(b'\n')+1,kind=kind))
    screen=dict(scope='Explicit proposed path list only; high-confidence credential patterns and runtime path exclusions. Not a comprehensive entropy/history scan.',findings=findings,raw_values_printed=False)
    (OUT/'checkpoint-screen.json').write_text(json.dumps(screen,indent=2)+'\n')
    (OUT/'checkpoint-paths.nul').write_bytes(b''.join(p.encode()+b'\0' for p in sorted(files)))
    report=dict(head=git('rev-parse','HEAD').decode().strip(),branch=git('branch','--show-current').decode().strip(),status='PROPOSAL_NOT_STAGED_NOT_COMMITTED',proposed_commit_message='Consolidate experimental native release and private deployment qualification',
        proposed_paths=sorted(files),content_inventory=inventory,derived_files_without_self_hash=sorted(derived),excluded=excluded,secret_screen=screen,
        tracked_diff_stat=git('diff','--stat','HEAD').decode(),staging_command='git add -f --pathspec-from-file=artifacts/hardening/verification/x/checkpoint-paths.nul --pathspec-file-nul',
        optional_commit='git commit -m "Consolidate experimental native release and private deployment qualification"',optional_push='git push origin HEAD:main',authorization='Commit and push require explicit owner authorization; neither executed.')
    (OUT/'checkpoint-inventory.json').write_text(json.dumps(report,indent=2)+'\n')
    (OUT/'SHA256SUMS').write_text(''.join(f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n' for p in sorted(OUT.iterdir()) if p.is_file() and p.name!='SHA256SUMS'))
    print(json.dumps(dict(paths=len(files),bytes=sum(i['bytes'] for i in inventory),excluded=len(excluded),screen_findings=len(findings),status=report['status']),indent=2))
    if findings:raise SystemExit('Review secret-screen path/line findings before staging; no secret values printed.')
if __name__=='__main__':main()
