#!/usr/bin/env python3
"""Collect public node evidence through loopback; compare compatible shared tips."""
import argparse,datetime,hashlib,json,pathlib,re,sys,urllib.request
FIELDS=['software','protocol','release','network','height','tip','work','difficulty','state_digest','peer_id','peer_count','outstanding','coinbase_paid']
def get(control,path):
    if not re.fullmatch(r'127\.0\.0\.1:[0-9]{1,5}',control):raise ValueError('loopback control required; use an operator-managed SSH tunnel')
    with urllib.request.urlopen('http://'+control+'/v1/'+path,timeout=10) as r:return json.load(r)
def compare(items):
    required=['schema','operator_node_id','binary_sha256','genesis']+FIELDS
    if any(any(k not in x for k in required) for x in items):raise ValueError('incomplete evidence')
    for item in items:
        if item['schema']!='adrenochain-operator-evidence-v1':raise ValueError('unsupported evidence schema')
        for key in ['binary_sha256','genesis','network','tip','state_digest']:
            if not re.fullmatch('[0-9a-f]{64}',str(item[key])):raise ValueError('invalid evidence hash: '+key)
        for key in ['height','difficulty','peer_count','outstanding','coinbase_paid']:
            if type(item[key]) is not int or item[key]<0:raise ValueError('invalid integer: '+key)
        if not re.fullmatch('[0-9]+',str(item['work'])):raise ValueError('invalid cumulative work')
    compatibility=['protocol','network','genesis']
    if any(len({str(x[k]) for x in items})>1 for k in compatibility):return dict(result='INCOMPATIBLE_NETWORK')
    if len({x['peer_id'] for x in items})!=len(items):return dict(result='DUPLICATE_PEER_IDENTITY')
    if len({x['tip'] for x in items})>1:return dict(result='DIFFERENT_TIPS',interpretation='May be synchronization lag or a competing branch; collect ancestry and resample. No state inconsistency claim.')
    if any(len({str(x[k]) for x in items})>1 for k in ['height','work','difficulty','state_digest','outstanding','coinbase_paid']):return dict(result='STATE_INCONSISTENCY_AT_SHARED_TIP')
    return dict(result='AGREEMENT_AT_SHARED_TIP',tip=items[0]['tip'],nodes=len(items),binary_identity_variants=len({x['binary_sha256'] for x in items}),independent_operator_claim='requires separate provenance, not inferred by utility')
QUALIFICATION_FIELDS = ['consensus_profile', 'utxo_count', 'publication_reopen_required']


def unique_object(pairs):
    record = {}
    for key, value in pairs:
        if key in record:
            raise ValueError('duplicate JSON field: ' + key)
        record[key] = value
    return record


def reject_constant(value):
    raise ValueError('invalid JSON constant: ' + value)


def qualify(items, expected):
    if expected.count < 2 or len(items) != expected.count:
        raise ValueError('unexpected node record count')
    for key in ('binary_sha256', 'network', 'genesis'):
        if not re.fullmatch('[0-9a-f]{64}', getattr(expected, key)):
            raise ValueError('malformed expected ' + key)
    for item in items:
        for key in ('operator_node_id', 'peer_id', 'protocol', 'release', 'consensus_profile'):
            value = item.get(key)
            if not isinstance(value, str) or not value or value != value.strip():
                raise ValueError('invalid or missing ' + key)
        for key in ('binary_sha256', 'network', 'genesis', 'consensus_profile', 'release'):
            if item.get(key) != getattr(expected, key):
                raise ValueError('unexpected ' + key)
        if item.get('publication_reopen_required') is not False:
            raise ValueError('publication health missing or reopening required')
        for key in ('tip', 'state_digest'):
            if not isinstance(item.get(key), str):
                raise ValueError('invalid or missing ' + key)
        health = item.get('resource_observations', {})
        if not isinstance(health, dict):
            raise ValueError('invalid resource observations')
        health = health.get('health')
        if health is not None and (not isinstance(health, dict) or
                                   health.get('publication_reopen_required') is not False or
                                   health.get('storage_integrity') != 'startup_replay_verified'):
            raise ValueError('inconsistent publication health')
        count = item.get('utxo_count')
        if type(count) is not int or count < 0:
            raise ValueError('invalid or missing utxo_count')
        if not isinstance(item.get('work'), str) or not re.fullmatch('[1-9][0-9]*', item['work']):
            raise ValueError('invalid cumulative work')
    if len({item['operator_node_id'] for item in items}) != len(items):
        raise ValueError('duplicate claimed operator identity')
    result = compare(items)
    if result['result'] != 'AGREEMENT_AT_SHARED_TIP':
        raise ValueError(result['result'])
    if len({item['utxo_count'] for item in items}) != 1:
        raise ValueError('UTXO count mismatch')
    return dict(status='PASS', **result)


def main():
    ap=argparse.ArgumentParser(description=__doc__);sub=ap.add_subparsers(dest='action',required=True)
    c=sub.add_parser('collect');c.add_argument('--control',required=True);c.add_argument('--node-id',required=True);c.add_argument('--binary',type=pathlib.Path,required=True);c.add_argument('--output',type=pathlib.Path,required=True);c.add_argument('--uptime-seconds',type=int);c.add_argument('--restart-result',choices=['PASS','FAIL','NOT_RUN'],default='NOT_RUN')
    c=sub.add_parser('compare');c.add_argument('files',type=pathlib.Path,nargs='+')
    strict = sub.add_parser('qualify', help='strict final-state qualification comparison')
    strict.add_argument('--count', required=True, type=int)
    strict.add_argument('--binary-sha256', required=True)
    strict.add_argument('--network', required=True)
    strict.add_argument('--genesis', required=True)
    strict.add_argument('--consensus-profile', choices=['native-v1', 'native-v2'], required=True)
    strict.add_argument('--release', required=True)
    strict.add_argument('files', type=pathlib.Path, nargs='+')
    a=ap.parse_args()
    if a.action == 'qualify':
        try:
            items = [json.loads(path.read_text(), object_pairs_hook=unique_object,
                                parse_constant=reject_constant) for path in a.files]
            if not all(isinstance(item, dict) for item in items):
                raise ValueError('each node record must be a JSON object')
            result = qualify(items, a)
        except (OSError, ValueError, TypeError, RecursionError) as error:
            print(json.dumps(dict(status='FAIL', reason=str(error))))
            return 1
        print(json.dumps(result, indent=2))
        return 0
    if a.action=='compare':
        items=[json.loads(p.read_text()) for p in a.files]
        if len(items)<2:raise ValueError('at least two node records required')
        r=compare(items);print(json.dumps(r,indent=2));return 1 if r['result'] in ['INCOMPATIBLE_NETWORK','STATE_INCONSISTENCY_AT_SHARED_TIP','DUPLICATE_PEER_IDENTITY'] else 0
    state=get(a.control,'diagnostic');genesis=get(a.control,'block?height=0')
    result=dict(schema='adrenochain-operator-evidence-v1',operator_node_id=a.node_id,sampled_at=datetime.datetime.now(datetime.timezone.utc).isoformat(),
        binary_sha256=hashlib.sha256(a.binary.read_bytes()).hexdigest(),genesis=genesis['hash'],uptime_seconds=a.uptime_seconds,uptime_provenance='operator-supplied; null when unknown',
        synchronization_result='UNKNOWN_UNTIL_COMPARED',restart_result=a.restart_result,resource_observations={'goroutines':state.get('goroutines'),'health':state.get('health')},**{k:state[k] for k in FIELDS + QUALIFICATION_FIELDS})
    with a.output.open('x') as f:json.dump(result,f,indent=2);f.write('\n')
    print(a.output);return 0
if __name__=='__main__':
    try:sys.exit(main())
    except (OSError,ValueError,KeyError) as e:print(str(e),file=sys.stderr);sys.exit(1)
