#!/usr/bin/env python3
"""Read-only inventory of retained file-store branches and workload submissions."""
import base64, collections, json, pathlib, sys
p=pathlib.Path(sys.argv[1]); summary=json.load(open(p/'tx-summary.json'))
hexraw=lambda x:base64.b64decode(x).hex() if x else ''
blocks={}; locations=collections.defaultdict(list); txs={}
for directory in ['n0','n1','n2']:
 for file in (p/directory).iterdir():
  if len(file.name)!=64:continue
  b=json.load(open(file));blocks[file.name]=b
  for tx in b['Transactions']:
   tid=hexraw(tx['Hash']);txs[tid]=tx;locations[tid].append({'node':directory,'block':file.name,'height':b['Header']['Height']})
state=json.load(open(p/'final-node0.json'));tip=state['tip'];canonical=set();spent={}
while tip in blocks:
 b=blocks[tip]
 for tx in b['Transactions']:
  tid=hexraw(tx['Hash']);canonical.add(tid)
  for i in tx.get('Inputs') or []:spent[(hexraw(i['PrevTxHash']),i['PrevTxIndex'])]=tid
 tip=hexraw(b['Header']['PrevBlockHash'])
utxos={(x['tx_hash'],x['index']) for x in state['utxos']}
submissions={}
for line in open(p/'tx-loop.log'):
 try:record=json.loads(line)
 except ValueError:continue
 if 'tx' in record:submissions[record['tx']]=record
records=[]
for item in summary['disposition']:
 if item['state']!='absent':continue
 tid=item['tx']; tx=txs.get(tid);submission=submissions[tid]
 inputs=[(hexraw(x['PrevTxHash']),x['PrevTxIndex']) for x in tx['Inputs']] if tx else [(submission['outpoint'].split(':')[0],int(submission['outpoint'].split(':')[1]))]
 detail=[{'transaction':h,'index':i,'canonical_parent':h in canonical,'available_final':(h,i) in utxos,'canonical_conflicting_spend':spent.get((h,i)),'parent_branch_locations':locations[h]} for h,i in inputs]
 eligible=all(x['available_final'] for x in detail)
 records.append({'tx':tid,'submission':submission,'initial_acceptance':True,'peer_propagation_evidence':sorted(set(x['node'] for x in locations[tid])),'historical_inclusion':locations[tid],'displaced':bool(locations[tid]),'inputs':detail,'recovery_amounts_eligible':eligible,'final_canonical':tid in canonical,'final_mempool':tid in state['mempool'],'disposition':'unexplained_absence' if eligible else 'rejected_following_contextual_revalidation','reason':'final inputs remain available; no retained rejection trace proves removal cause' if eligible else 'input exists only on a displaced history; contextual admission cannot spend it','limitation':'No unique lifecycle events or rejection reason were retained. Branch stores prove inclusion, not exact peer mempool delivery. Amount eligibility is not a signature revalidation.'})
print(json.dumps({'source_directory':str(p),'final_tip':state['tip'],'accepted':summary['unique_accepted'],'confirmed_by_full_history':sum(x in canonical for x in summary['accepted_txs']),'six_absent':records},indent=2))
