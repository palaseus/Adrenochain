#!/usr/bin/env python3
"""Independent integer replay of canonical monetary accounting from retained file records."""
import base64,json,pathlib,sys
p=pathlib.Path(sys.argv[1]);final=json.load(open(p/'final-node0.json'));tip=final['tip'];blocks=[];seen=set()
hexraw=lambda value:base64.b64decode(value).hex() if value else ''
while True:
 if tip in seen:raise RuntimeError('cyclic history')
 seen.add(tip);b=json.load(open(p/'n0'/tip));blocks.append(b)
 if b['Header']['Height']==0:break
 tip=hexraw(b['Header']['PrevBlockHash'])
blocks.reverse();utxos={};fees=0;coinbase_paid=0;subsidies=0;ordinary=0
for height,b in enumerate(blocks):
 assert height==b['Header']['Height'];blockfees=0
 for index,tx in enumerate(b['Transactions']):
  tid=hexraw(tx['Hash']);output=sum(o['Value'] for o in tx['Outputs'])
  assert output<=2**64-1
  if index==0:
   assert not tx.get('Inputs');coinbase_paid+=output
  else:
   ordinary+=1;inputs=tx.get('Inputs') or [];assert inputs
   keys=[(hexraw(i['PrevTxHash']),i['PrevTxIndex']) for i in inputs];assert len(keys)==len(set(keys))
   total=sum(utxos[k][0] for k in keys);assert total<=2**64-1 and output<=total
   actual=total-output;assert actual>=tx['Fee'];blockfees+=actual
   for key in keys:del utxos[key]
  for i,o in enumerate(tx['Outputs']):
   key=(tid,i);assert key not in utxos;utxos[key]=(o['Value'],hexraw(o['ScriptPubKey']))
 subsidy=5 if height==0 else 1000000
 assert sum(o['Value'] for o in b['Transactions'][0]['Outputs'])==subsidy+blockfees
 subsidies+=subsidy;fees+=blockfees
observed={(u['tx_hash'],u['index']):(u['value'],u['script']) for u in final['utxos']}
assert observed==utxos
outstanding=sum(value for value,script in utxos.values())
assert outstanding==subsidies==final['outstanding'];assert coinbase_paid==final['coinbase_paid']==subsidies+fees
print(json.dumps({'result':'PASS','blocks':len(blocks),'ordinary_transactions':ordinary,'issued':subsidies,'fees':fees,'coinbase_paid':coinbase_paid,'outstanding':outstanding,'utxo_count':len(utxos),'final_tip':final['tip'],'method':'Python integer replay of all canonical inputs and outputs; no Go monetary implementation imported'},indent=2))
