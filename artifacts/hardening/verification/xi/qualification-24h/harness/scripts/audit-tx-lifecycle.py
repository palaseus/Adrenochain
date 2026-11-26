#!/usr/bin/env python3
"""Attribute every accepted workload transaction from full history and unique node events."""
import base64, collections, json, pathlib, sys
p=pathlib.Path(sys.argv[1]);summary=json.load(open(p/'tx-summary.json'));final=json.load(open(p/'final-node0.json'))
h=lambda value:base64.b64decode(value).hex() if value else ''
blocks={};events=collections.defaultdict(list);unique=set()
for node in ['n0','n1','n2']:
 for f in (p/node).iterdir():
  if len(f.name)==64:blocks[f.name]=json.load(open(f))
 journal=p/node/'lifecycle.jsonl'
 if journal.exists():
  for line in journal.open():
   event=json.loads(line);key=(node,event['session'],event['sequence'])
   if key in unique:raise RuntimeError('duplicate lifecycle event identity')
   unique.add(key);event['node']=node;events[event['tx']].append(event)
canonical=set();spent={};canonical_blocks=set();locations=collections.defaultdict(set);tip=final['tip']
for bid,b in blocks.items():
 for tx in b['Transactions']:locations[h(tx['Hash'])].add(bid)
while tip in blocks:
 b=blocks[tip]
 canonical_blocks.add(tip)
 for tx in b['Transactions']:
  tid=h(tx['Hash']);canonical.add(tid)
  for i in tx.get('Inputs') or []:spent[(h(i['PrevTxHash']),i['PrevTxIndex'])]=tid
 tip=h(b['Header']['PrevBlockHash'])
if len(canonical)==0:raise RuntimeError('canonical inventory missing')
submissions={}
for line in open(p/'tx-loop.log'):
 r=json.loads(line)
 if r.get('accepted') and r.get('tx'):submissions[r['tx']]=r
pending=set(final['mempool']);result=[];counts=collections.Counter()
for tid in summary['accepted_txs']:
 es=sorted(events[tid],key=lambda e:(e['at'],e['node'],e['sequence']));states={e['state'] for e in es}
 local=[e for e in es if e['node']=='n0'];last=local[-1] if local else None
 raw=submissions.get(tid,{}).get('transaction');conflicts=[]
 if raw:
  for i in raw.get('Inputs') or []:
   rival=spent.get((h(i['PrevTxHash']),i['PrevTxIndex']))
   if rival and rival!=tid:conflicts.append(rival)
 if tid in canonical:
  state='confirmed'
  if 'recovered' in states:
   for node in ['n0','n1','n2']:
    sequence=[e['state'] for e in es if e['node']==node and e['state'] in ['confirmed','displaced','recovered']]
    if sequence==['confirmed','displaced','recovered','confirmed'] and locations[tid]-canonical_blocks:state='reconfirmed';break
 elif tid in pending:state='recovered' if 'recovered' in states else 'pending'
 elif conflicts:state='invalidated_by_conflicting_spend'
 elif last and last['state']=='rejected_following_contextual_revalidation' and raw:
  # A rejection string alone is insufficient. Require the actual referenced
  # input's parent only on a displaced history and an input-specific reason.
  missing=[(h(i['PrevTxHash']),i['PrevTxIndex']) for i in raw.get('Inputs') or [] if h(i['PrevTxHash']) not in canonical]
  justified=any(locations[parent]-canonical_blocks and f'{parent}:{index}' in last.get('reason','') for parent,index in missing)
  state=last['state'] if justified else 'unexplained_absence'
 else:state='unexplained_absence'
 counts[state]+=1
 result.append({'tx':tid,'final_disposition':state,'canonical':tid in canonical,'in_mempool':tid in pending,'conflicts':conflicts,'events':es,'last_local_reason':last.get('reason') if last else None})
report={'accepted':len(result),'counts':dict(counts),'unique_events':len(unique),'all_attributed':counts['unexplained_absence']==0,'transactions':result}
(p/'tx-lifecycle.json').write_text(json.dumps(report,indent=2)+'\n')
print(json.dumps({k:v for k,v in report.items() if k!='transactions'}))
sys.exit(0 if report['all_attributed'] else 1)
