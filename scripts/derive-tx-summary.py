#!/usr/bin/env python3
"""Recover known workload receipts on an incomplete run; never label it successful."""
import json,pathlib,sys
p=pathlib.Path(sys.argv[1]);accepted=set();receipts=set();excluded=set()
for name in ['conflict0.json','conflict2.json']:
 try:r=json.load(open(p/name))
 except (OSError,ValueError):continue
 if r.get('tx'):excluded.add(r['tx'])
try:
 for line in open(p/'tx-loop.log'):
  try:r=json.loads(line)
  except ValueError:continue
  if r.get('accepted') and r.get('tx'):receipts.add(r['tx'])
except FileNotFoundError:pass
accepted.update(receipts)
try:
 for line in open(p/'n0/lifecycle.jsonl'):
  try:e=json.loads(line)
  except ValueError:continue
  if e['state']=='accepted' and e['tx'] not in excluded:accepted.add(e['tx'])
except FileNotFoundError:pass
summary={'schema':'incomplete-run-derived-receipts','run_result':'INCOMPLETE','accepted_txs':sorted(accepted),'unique_accepted':len(accepted),'accepted':len(accepted),'receipt_count':len(receipts),'additional_node_observed_acceptances':len(accepted-receipts),'note':'Only the controlled workload and two explicitly excluded conflict probes submit ordinary transactions in this isolated harness.'}
(p/'tx-summary.json').write_text(json.dumps(summary,indent=2)+'\n')
