#!/usr/bin/env python3
"""Read-only, independent reconciliation of retained native file-store experiments.

Writes a new evidence directory; never opens wallet/peer keys or changes a store.
The Python protocol reference imports no production Go code. Signature validation
is a separate native replay check, not a claim made by this integer replay.
"""
import argparse
import base64
import collections
import csv
import datetime as dt
import hashlib
import importlib.util
import json
import math
import os
from pathlib import Path
import re
import shutil
import statistics
import tarfile

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('reference', ROOT / 'tools/protocolref/adreno_ref.py')
ref = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ref)
MAX = (1 << 64) - 1


def check(condition, message):
    if not condition:
        raise ValueError(message)


def hx(value):
    return base64.b64decode(value).hex() if value else ''


def stamp(value):
    return dt.datetime.fromisoformat(value.replace('Z', '+00:00')).timestamp()


def normalized(tx):
    return dict(version=tx['Version'], lock_time=tx['LockTime'], fee=tx['Fee'],
                inputs=[dict(prev=hx(i['PrevTxHash']), index=i['PrevTxIndex'],
                             script=hx(i['ScriptSig']), sequence=i['Sequence']) for i in tx.get('Inputs') or []],
                outputs=[dict(value=o['Value'], script=hx(o['ScriptPubKey'])) for o in tx['Outputs']])


def replay(directory, network):
    marker = json.loads((directory / 'chainstate').read_text())
    tip = hx(marker['best_block_hash'])
    chain, seen = [], set()
    while True:
        check(tip not in seen, 'cyclic history')
        seen.add(tip)
        b = json.loads((directory / tip).read_text())
        h = b['Header']
        header = dict(version=h['Version'], prev=hx(h['PrevBlockHash']), merkle=hx(h['MerkleRoot']),
                      unix=int(stamp(h['Timestamp'])), difficulty=h['Difficulty'], nonce=h['Nonce'], height=h['Height'])
        check(ref.block_id(header).hex() == tip, 'block identifier mismatch')
        if h['Height']:
            check(ref.pow_met(bytes.fromhex(tip), h['Difficulty']), 'proof of work')
        chain.append((tip, b))
        if h['Height'] == 0:
            break
        tip = header['prev']
    chain.reverse()
    utxos, txs, spent, events = {}, {}, {}, []
    fees = paid = authorized = ordinary = work = 0
    claimed_issuance = 0
    for height, (bid, b) in enumerate(chain):
        head = b['Header']
        check(head['Height'] == height, 'height gap')
        leaves = []
        blockfees = 0
        for index, tx in enumerate(b['Transactions']):
            tid = hx(tx['Hash'])
            check(ref.txid(normalized(tx)).hex() == tid, 'tx identifier mismatch')
            leaves.append(bytes.fromhex(tid))
            check(tid not in txs, 'duplicate canonical transaction identifier')
            txs[tid] = dict(block=bid, height=height, transaction=tx)
            amounts = [o['Value'] for o in tx['Outputs']]
            check(all(isinstance(v, int) and 0 <= v <= MAX for v in amounts), 'output range')
            output = sum(amounts)
            check(output <= MAX, 'output overflow')
            if index == 0:
                check(not tx.get('Inputs'), 'coinbase inputs')
                coinbase = output
                paid += coinbase
            else:
                ordinary += 1
                keys = [(hx(i['PrevTxHash']), i['PrevTxIndex']) for i in tx.get('Inputs') or []]
                check(keys and len(keys) == len(set(keys)), 'empty or duplicate inputs')
                check(all(k in utxos for k in keys), 'nonexistent or spent input')
                total = sum(utxos[k]['value'] for k in keys)
                check(total <= MAX and output <= total, 'input overflow or unauthorized value')
                fee = total - output
                check(0 <= tx['Fee'] <= fee <= MAX, 'fee commitment')
                blockfees += fee
                check(blockfees <= MAX, 'block fee overflow')
                for key in keys:
                    del utxos[key]
                    spent[key] = tid
            for i, o in enumerate(tx['Outputs']):
                key = (tid, i)
                check(key not in utxos, 'duplicate UTXO')
                utxos[key] = dict(tx_hash=tid, index=i, value=o['Value'], script=hx(o['ScriptPubKey']), coinbase=index == 0, height=height)
        check(ref.merkle_root(leaves).hex() == hx(head['MerkleRoot']), 'merkle mismatch')
        subsidy = 5 if height == 0 else 1000000
        check(coinbase == subsidy if height == 0 else coinbase <= subsidy + blockfees, 'coinbase ceiling')
        authorized += subsidy
        claimed_issuance += coinbase - blockfees
        fees += blockfees
        work += ref.work(head['Difficulty'])
        if height > 0:
            parent = chain[height - 1][1]['Header']
            expected = parent['Difficulty']
            check(stamp(head['Timestamp']) >= stamp(parent['Timestamp']), 'backwards timestamp')
            if height % 2 == 0:
                anchor = chain[height - 2][1]['Header']
                raw = int(stamp(parent['Timestamp']) - stamp(anchor['Timestamp']))
                expected = ref.retarget(parent['Difficulty'], max(1, raw) * 10**9, 10 * 10**9, 1, 256, 4)
                events.append(dict(height=height, old=parent['Difficulty'], new=expected, actual_sec=raw,
                                   shift=expected-parent['Difficulty'], block=bid))
            check(head['Difficulty'] == expected, 'retarget mismatch')
    state = dict(network=network, tip=chain[-1][0], height=len(chain)-1, work=str(work),
                 difficulty=chain[-1][1]['Header']['Difficulty'], utxos=[utxos[k] for k in sorted(utxos)],
                 outstanding=sum(u['value'] for u in utxos.values()), coinbase_paid=paid)
    check(state['height'] == marker['height'], 'marker height')
    check(state['outstanding'] == claimed_issuance, 'net issuance accounting')
    check(paid == claimed_issuance + fees, 'coinbase accounting')
    state['state_digest'] = ref.state_digest(state).hex()
    money = dict(result='PASS', blocks=len(chain), ordinary_transactions=ordinary, authorized_subsidies=authorized,
                 net_issued=claimed_issuance, unclaimed_subsidy_and_fees=authorized-claimed_issuance,
                 fees=fees, coinbase_paid=paid, outstanding=state['outstanding'], utxo_count=len(utxos),
                 exact_full_subsidy_and_fees_claimed=paid == authorized+fees,
                 method='Python integers and independent Python protocol encoding; no Go helpers')
    return state, money, chain, txs, spent, events


def stats(values):
    values = sorted(values)
    return dict(min=min(values), median=statistics.median(values), p95=values[max(0, math.ceil(.95*len(values))-1)], max=max(values))


def analyze(source, out, archive):
    out.mkdir(parents=True, exist_ok=False)
    def save(name, value):
        (out / name).write_text(json.dumps(value, indent=2) + '\n')
    log = (source / 'run.log').read_text()
    network = re.search(r'network=([0-9a-f]{64})', log)[1]
    check(network == ref.network_digest(ref.devnet_policy(), ref.custom_profile()).hex(), 'network profile')
    report = dict(source_directory=str(source), historical_scope='three loopback processes on one physical host',
                  exit_status=json.loads((source/'exit-status.json').read_text()),
                  steady_start=re.search(r'STEADY_START (\S+)', log)[1],
                  steady_end=re.search(r'STEADY_END (\S+)', log)[1],
                  actual_elapsed_seconds=int(re.search(r'STEADY_ELAPSED (\d+)s', log)[1]),
                  target_seconds=14400, minimum_steady_confirmed=2000, workload_seed=20261124,
                  submission_interval='2s', amount=1000, fee=546, network=network,
                  profile=ref.custom_profile(), original_final_diagnostic_nodes=[0],
                  retrospective_evidence='Independent replay of each separately persisted final chainstate and block history',
                  implementation_intervention='No native-input delta found against the retained run source manifest. Absence of operator intervention cannot be proved from these records alone.')
    check(report['exit_status'] == dict(exit_status=0, completed=True), 'nonzero exit')
    check(report['actual_elapsed_seconds'] >= 14400, 'short run')
    states, monies = [], []
    for n in range(3):
        state, money, chain, txs, spent, epochs = replay(source/f'n{n}', network)
        save(f'replayed-node{n}.json', {k:v for k,v in state.items() if k!='utxos'})
        save(f'monetary-node{n}.json', money)
        states.append(state); monies.append(money)
    check(states[0] == states[1] == states[2], 'independent final node disagreement')
    final = json.loads((source/'final-node0.json').read_text())
    for key in states[0]:
        check(states[0][key] == final[key], 'native node0 mismatch: '+key)
    report['final_agreement'] = {k:v for k,v in states[0].items() if k!='utxos'}
    report['monetary'] = monies[0]
    # Audit all unique submissions against full canonical membership, never UTXO presence.
    submissions = [json.loads(line) for line in (source/'tx-loop.log').read_text().splitlines()]
    submitted = [r for r in submissions if r.get('tx')]
    accepted = {r['tx']:r for r in submitted if r.get('accepted') is True}
    check(len(accepted)==6001 and len(submitted)==6001, 'workload identity/count mismatch')
    summary = json.loads((source/'tx-summary.json').read_text())
    check(set(summary['accepted_txs'])==set(accepted), 'accepted inventory mismatch')
    events = collections.defaultdict(list); identities=set(); blocks={}; locations=collections.defaultdict(list)
    for n in range(3):
        for line in (source/f'n{n}/lifecycle.jsonl').read_text().splitlines():
            e=json.loads(line);key=(n,e['session'],e['sequence'])
            check(key not in identities, 'duplicate event identity');identities.add(key)
            e['node']=n;events[e['tx']].append(e)
        for f in (source/f'n{n}').iterdir():
            if re.fullmatch('[0-9a-f]{64}',f.name):
                b=json.loads(f.read_text());blocks[f.name]=b
                for t in b['Transactions']:
                    locations[hx(t['Hash'])].append(dict(node=n,block=f.name,height=b['Header']['Height']))
    counts=collections.Counter(); details=[]; exceptions=[]
    for tid, record in accepted.items():
        es=sorted(events[tid],key=lambda e:(e['at'],e['node'],e['sequence']))
        local=[e for e in es if e['node']==0]
        state='confirmed' if tid in txs else 'unexplained_absence'
        proof={}
        if tid in txs and any(e['state']=='recovered' for e in local):
            timeline=[e for e in local if e['state'] in ['confirmed','displaced','recovered']]
            check([e['state'] for e in timeline]==['confirmed','displaced','recovered','confirmed'], 'incomplete reconfirmation sequence')
            check(any(x['block'] not in {bid for bid,b in chain} for x in locations[tid]), 'no displaced block')
            state='reconfirmed';proof=dict(timeline=timeline,block_membership=locations[tid],final_block=txs[tid]['block'])
        elif tid not in txs:
            reasons=[e for e in local if e['state']=='rejected_following_contextual_revalidation']
            check(reasons, 'absent without contextual event')
            inputs=[]
            for i in record['transaction']['Inputs']:
                parent=hx(i['PrevTxHash']);index=i['PrevTxIndex']
                missing=parent not in txs
                check(missing, 'rejection needs more detailed spent-input proof')
                check(locations[parent], 'missing parent not found on displaced branch')
                check(f'{parent}:{index}' in reasons[-1]['reason'], 'reason does not identify actual input')
                inputs.append(dict(parent=parent,index=index,canonical_parent=False,parent_branch_locations=locations[parent]))
            state='rejected_following_contextual_revalidation';proof=dict(inputs=inputs,rejection_events=reasons)
        counts[state]+=1
        item=dict(tx=tid,disposition=state,canonical_block=txs[tid]['block'] if tid in txs else None)
        details.append(item)
        if proof:exceptions.append(dict(**item,proof=proof))
    extras=[tid for tid,t in txs.items() if t['transaction'].get('Inputs') and tid not in accepted]
    conflicts=[json.loads((source/f'conflict{n}.json').read_text()) for n in [0,2]]
    check(len(extras)==1 and extras[0] in [c['tx'] for c in conflicts], 'unexplained extra canonical transaction')
    check(sum(c['tx'] in txs for c in conflicts)==1, 'conflicting double spend')
    life=dict(accepted=len(accepted),counts=dict(counts),unique_events=len(identities),unexplained_absences=counts['unexplained_absence'],
              final_confirmed=sum(t in txs for t in accepted),extra_ordinary_canonical_transactions=extras,
              conflicting_spends=[dict(tx=c['tx'],canonical=c['tx'] in txs,outpoint=c['outpoint']) for c in conflicts])
    check(dict(counts)==dict(confirmed=5994,reconfirmed=4,rejected_following_contextual_revalidation=3), 'lifecycle counts')
    check(len(identities)==54038, 'event count')
    save('transaction-dispositions.json',dict(summary=life,transactions=details,exceptions=exceptions))
    report['lifecycle']=life
    rows=list(csv.DictReader((source/'metrics.csv').open()))
    numeric={k:[int(r[k]) for r in rows] for k in rows[0] if k not in ['wall','tip0','tip1','tip2','digest0']}
    res=dict(samples=len(rows),sampled_elapsed_seconds=numeric['mono'][-1]-numeric['mono'][0],rss_unit='KiB',
             rss={f'node{n}':stats(numeric[f'rss{n}_kb']) for n in range(3)},
             combined_rss=stats([sum(int(r[f'rss{n}_kb']) for n in range(3)) for r in rows]),
             goroutines_node0=stats(numeric['goroutine0']),file_descriptors={f'node{n}':stats(numeric[f'fd{n}']) for n in range(3)},
             mempool_node0=stats(numeric['mempool0']),utxo_node0=dict(start=numeric['utxo0'][0],end=numeric['utxo0'][-1]),
             disk_KiB=dict(start=numeric['dir_kb'][0],end=numeric['dir_kb'][-1],max=max(numeric['dir_kb'])),
             available_reserve={k:stats(numeric[k]) for k in ['tmp_free_bytes','tmp_free_inodes','workspace_free_bytes','workspace_free_inodes']})
    # Counters reset on restart; sum positive deltas, explicitly avoid instantaneous interpretation.
    hz=os.sysconf('SC_CLK_TCK');elapsed=res['sampled_elapsed_seconds']
    res['cpu']={f'node{n}':dict(ticks_per_second=hz,observed_positive_delta_seconds=sum(max(0,b-a) for a,b in zip(numeric[f'cpu_ticks{n}'],numeric[f'cpu_ticks{n}'][1:]))/hz) for n in range(3)}
    for v in res['cpu'].values():v['average_one_core_percent_lower_bound']=100*v['observed_positive_delta_seconds']/elapsed
    res['cpu_caveat']='Cumulative process ticks, sampled deltas; restart gaps omit work. One-core average, not instantaneous CPU utilization.'
    res['rss_growth_KiB']={f'node{n}':dict(first=numeric[f'rss{n}_kb'][0],last=numeric[f'rss{n}_kb'][-1],delta=numeric[f'rss{n}_kb'][-1]-numeric[f'rss{n}_kb'][0]) for n in range(3)}
    res['rss_quarter_medians_KiB']={f'node{n}':[statistics.median(numeric[f'rss{n}_kb'][i*len(rows)//4:(i+1)*len(rows)//4]) for i in range(4)] for n in range(3)}
    runs=[];start=None
    for r in rows:
        different=len({r['tip0'],r['tip1'],r['tip2']})>1
        if different and start is None:start=int(r['mono'])
        if not different and start is not None:runs.append(dict(start_seconds=start-833852,end_seconds=int(r['mono'])-833852,observed_seconds=int(r['mono'])-start));start=None
    if start is not None:runs.append(dict(start_seconds=start-833852,end_seconds=None))
    res['sampled_tip_disagreement_intervals']=runs
    res['sampled_agreement_caveat']='Tip identifiers on all three nodes; digest and work sampled only for node0 / nodes0-1 respectively. Sampling does not capture every transient.'
    last_change=int(rows[0]['mono']);longest=0
    for a,b in zip(rows,rows[1:]):
        if a['tip0']!=b['tip0']:longest=max(longest,int(b['mono'])-last_change);last_change=int(b['mono'])
    res['longest_sampled_no_tip_advance_seconds_upper_bound']=max(longest,int(rows[-1]['mono'])-last_change)
    res['memory_conclusion']='RSS grows alongside UTXO/history size; four hours cannot establish absence of leaks or production scalability. VSZ is not RSS.'
    save('resources.json',res)
    times=[int(stamp(b['Header']['Timestamp'])) for bid,b in chain]
    gaps=[b-a for a,b in zip(times[1:],times[2:])]
    diffs=[b['Header']['Difficulty'] for bid,b in chain]
    up=sum(e['shift']>0 for e in epochs);down=sum(e['shift']<0 for e in epochs)
    run=maximum=0
    for e in epochs:
        run=run+1 if e['shift']>0 else 0;maximum=max(maximum,run)
    duration=collections.Counter()
    for index in range(2,len(chain)):duration[diffs[index]]+=times[index]-times[index-1]
    ret=dict(result='PASS',epochs=len(epochs),changes=up+down,upward=up,downward=down,unchanged=len(epochs)-up-down,
             difficulty_block_counts=dict(collections.Counter(diffs)),max_difficulty=max(diffs),max_consecutive_upward_epochs=maximum,
             nongensis_block_interval_seconds=stats(gaps),mean_interval_seconds=statistics.mean(gaps),same_second_intervals=gaps.count(0),
             time_by_mined_block_difficulty_seconds=dict(duration),genesis_to_first_block_gap_excluded=times[1]-times[0],
             events=epochs,profile=ref.custom_profile(),interpretation='Quantized exponent steps and two-block sampling produce oscillation. Header intervals include pauses and partitions; time attribution is descriptive, not a hash-rate estimate. No consensus parameter changed.')
    check(len(epochs)==269 and up+down==179, 'retarget count')
    save('retarget-analysis.json',ret)
    report['result']='PASS_RECONCILED_SINGLE_HOST_FOUR_HOUR'
    save('result.json',report)
    # Preserve bounded original outputs, including actual logs. Never wallet/peer files.
    for name in ['run.log','metrics.csv','source-fingerprint.json','binaries.sha256','build-metadata.txt','exit-status.json','monetary-replay.json','retarget.json','lifecycle-result.json','tx-summary.json','conflict0.json','conflict2.json','competing-work.txt']:
        shutil.copyfile(source/name,out/name)
    for n in range(3):shutil.copyfile(source/f'n{n}/chainstate',out/f'node{n}-chainstate.json')
    inventory=[]
    archive.parent.mkdir(parents=True,exist_ok=True)
    with archive.open('xb') as handle, tarfile.open(fileobj=handle,mode='w:gz') as tar:
        for f in sorted(source.rglob('*')):
            rel=f.relative_to(source)
            if not f.is_file() or 'wallets' in rel.parts or f.name in ['p2p.key','wallets.json','adrenochain','devnet-txwork']:continue
            inventory.append(dict(path=str(rel),bytes=f.stat().st_size,sha256=hashlib.sha256(f.read_bytes()).hexdigest()))
            tar.add(f,arcname=str(rel),recursive=False)
    save('raw-evidence.json',dict(archive=str(archive),sha256=hashlib.sha256(archive.read_bytes()).hexdigest(),bytes=archive.stat().st_size,
                                  excluded=['wallets/','wallets.json','p2p.key','native/workload executables'],files=inventory,
                                  retention='Local sanitized archive; excluded from ordinary checkpoint. Back up to owner-controlled offline storage before clearing this host.'))
    (out/'SHA256SUMS').write_text(''.join(f'{hashlib.sha256(f.read_bytes()).hexdigest()}  {f.name}\n' for f in sorted(out.iterdir()) if f.is_file()))
    print(json.dumps(dict(result=report['result'],evidence=str(out),archive=str(archive),money=monies[0],lifecycle=life),indent=2))


if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('source',type=Path)
    parser.add_argument('output',type=Path)
    parser.add_argument('--archive',type=Path,required=True)
    args=parser.parse_args()
    analyze(args.source.resolve(),args.output.resolve(),args.archive.resolve())
