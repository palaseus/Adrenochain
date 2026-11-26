#!/usr/bin/env python3
"""Evidence inventory, not a legal compatibility determination. Never alters notices."""
import collections,hashlib,json,os,pathlib,re,subprocess
ROOT=pathlib.Path(__file__).resolve().parents[1]
OUT=ROOT/'artifacts/hardening/verification/xi'
ENV=dict(os.environ,GOTOOLCHAIN='go1.26.11',GOMODCACHE='/tmp/adreno-go/mod',GOCACHE='/tmp/adreno-go/build',GOTMPDIR='/tmp/adreno-go/tmp')
def command(args):return subprocess.check_output(args,cwd=ROOT,env=ENV,text=True)
def objects(raw):
    dec=json.JSONDecoder();result=[]
    while raw.strip():item,end=dec.raw_decode(raw.lstrip());result.append(item);raw=raw.lstrip()[end:]
    return result
def classify(text):
    s=' '.join(text.lower().split())
    if 'apache license' in s and 'version 2.0' in s:return 'Apache-2.0'
    if 'mozilla public license' in s and '2.0' in s:return 'MPL-2.0'
    if 'gnu lesser general public license' in s:return 'LGPL-family: version and scope require review'
    if 'gnu general public license' in s:return 'GPL-family: version and scope require review'
    if 'permission is hereby granted, free of charge' in s and 'deal' in s and 'without restriction' in s:return 'MIT'
    if 'redistribution and use in source and binary forms' in s:
        return 'BSD-3-Clause' if 'neither the name' in s else 'BSD-2-Clause candidate: manually verify two conditions'
    if 'isc license' in s or ('permission to use, copy, modify' in s and 'for any purpose with or without fee' in s and 'provided that' in s):return 'ISC'
    if 'free and unencumbered software released into the public domain' in s:return 'Unlicense'
    if 'the unlicense' in s:return 'Unlicense reference: inspect full text'
    return 'UNRESOLVED'
def main():
    OUT.mkdir(exist_ok=True)
    modules=objects(command(['go','list','-m','-json','all']))
    m=json.load(open(ROOT/'artifacts/hardening/verification/x/release-manifest.json'))
    linked={}
    for name in ['adrenochain','devnet-txwork']:
        metadata=command(['go','version','-m',str(pathlib.Path(m['package_directory'])/'bin'/name)])
        linked[name]={line.split()[1] for line in metadata.splitlines() if line.strip().startswith('dep\t')}
    tested=objects(command(['go','list','-deps','-test','-json','./cmd/gochain','./cmd/devnet-txwork']))
    testmods={p['Module']['Path'] for p in tested if p.get('Module')}
    rows=[];notices=[]
    for mod in modules:
        if mod.get('Main'):continue
        directory=pathlib.Path(mod.get('Dir','/__not_present__'));docs=[]
        candidates=[]
        if directory.is_dir():
            candidates=[p for p in directory.iterdir() if p.is_file() and re.match(r'^(licen[sc]e|copying|notice|copyright|unlicense)([._-]|$)',p.name,re.I)]
        for f in sorted(candidates):
            data=f.read_bytes();text=data.decode(errors='replace');label=classify(text)
            docs.append(dict(file=f.name,sha256=hashlib.sha256(data).hexdigest(),candidate_identifier=label,source=str(f),source_url='https://pkg.go.dev/'+mod['Path']+'@'+mod.get('Version','')+'?tab=licenses'))
            notices.append('## '+mod['Path']+' '+mod.get('Version','')+' — '+f.name+'\n\n'+text.strip()+'\n')
        native=mod['Path'] in linked['adrenochain'];workload=mod['Path'] in linked['devnet-txwork']
        labels=sorted({d['candidate_identifier'] for d in docs if d['candidate_identifier']!='UNRESOLVED'})
        rows.append(dict(module=mod['Path'],version=mod.get('Version'),sum=mod.get('Sum'),direct=not mod.get('Indirect',False),native_linked=native,workload_linked=workload,
            native_workload_test_closure=mod['Path'] in testmods,
            scope='linked native/workload' if native or workload else ('native/workload test closure only' if mod['Path'] in testmods else 'other repository/build/test graph; exact role not inferred'),
            license_candidates=labels or ['UNRESOLVED'],license_documents=docs,multiple_license_files=len(docs)>1,
            compatibility='PERMISSIVE_CANDIDATE_SUBJECT_TO_FILE_SCOPE_AND_NOTICE_REVIEW' if len(labels)==1 and labels[0] in ['MIT','Apache-2.0','BSD-3-Clause','ISC'] else 'REVIEW_REQUIRED',replace=mod.get('Replace')))
    report=dict(schema='adrenochain-license-inventory-v1',effective_modules_including_main=len(modules),dependencies=rows,linked_counts={k:len(v) for k,v in linked.items()},
        caveat='Text heuristics are candidate labels only. Module root terms can differ from individual source files. Multiple files do not establish OR versus AND. No legal clearance inferred.',
        unresolved=[r['module'] for r in rows if r['compatibility']=='REVIEW_REQUIRED'])
    (OUT/'dependency-licenses.json').write_text(json.dumps(report,indent=2)+'\n')
    # Exact upstream license/NOTICE texts for examination, not an adopted root NOTICE.
    p=ROOT/'docs/governance/proposals';p.mkdir(parents=True,exist_ok=True)
    (p/'THIRD_PARTY_NOTICES.review.txt').write_text('DRAFT EVIDENCE BUNDLE — NOT AN ADOPTED NOTICE FILE\nCopied from the exact local module versions. Review file-level scope and combined terms before distribution.\n\n'+'\n'.join(notices))
    commits=command(['git','rev-list','--all','--reverse']).splitlines();history=[];blobs={}
    for commit in commits:
        row=command(['git','ls-tree',commit,'LICENSE']).strip()
        if not row:history.append(dict(commit=commit,license_blob=None));continue
        blob=row.split()[2]
        if blob not in blobs:
            text=command(['git','cat-file','-p',blob]);blobs[blob]=dict(sha256=hashlib.sha256(text.encode()).hexdigest(),text=text)
        history.append(dict(commit=commit,license_blob=blob))
    authors=collections.Counter(command(['git','log','--all','--format=%aN']).splitlines())
    provenance=dict(local_commits=len(commits),license_versions=blobs,commit_license_inventory=history,author_labels=[dict(label=k,commits=v,ownership='UNRESOLVED: metadata is not title or identity proof',human_or_ai_authorship='NOT_INFERRED') for k,v in authors.items()],
        tags=command(['git','tag','-n']).splitlines(),known_current_ai_assistance='Human-directed AI-assisted continuations documented in repository/session. Per-line human authorship not established.',
        first_license_commit=next((v['commit'] for v in history if v['license_blob']),None),distribution_caveat='Local Git chronology does not prove public release dates, contributor authority, or external release assets.')
    (OUT/'licensing-history.json').write_text(json.dumps(provenance,indent=2)+'\n')
    print(json.dumps(dict(modules=len(rows),linked=report['linked_counts'],needs_manual_review=len(report['unresolved']),local_commits=len(commits),first_license_commit=provenance['first_license_commit']),indent=2))
if __name__=='__main__':main()
