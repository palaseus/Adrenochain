#!/usr/bin/env python3
"""Three isolated local containers: explicit peers, signed spend, outage, restart.

No published ports. Creates a unique internal bridge and three named volumes.
Always stops only its own containers. Retains stores, stopped containers and
network for inspection. This is not external or independently operated evidence.
"""
import argparse,hashlib,json,pathlib,re,subprocess,tempfile,time
ROOT=pathlib.Path(__file__).resolve().parents[1]
def main():
    ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('--image',required=True);a=ap.parse_args()
    work=pathlib.Path(tempfile.mkdtemp(prefix='adreno-x-bridge-'));prefix=work.name;nodes=[]
    report=dict(scope='three container network namespaces on one host; internal Docker bridge; no host ports',work=str(work),checks=[])
    def docker(*args):return subprocess.check_output(['docker',*args],text=True,stderr=subprocess.PIPE).strip()
    def wait(fn,seconds=90):
        end=time.monotonic()+seconds;last=None
        while time.monotonic()<end:
            try:
                value=fn()
                if value:return value
            except (ValueError,KeyError,subprocess.CalledProcessError) as error:last=str(error)
            time.sleep(.3)
        raise RuntimeError('timed out: '+str(last))
    def request(n,path,data=None):
        args=['exec',n['name'],'wget','-q','-O','-','-T','5']
        if data is not None:args+=['--header=Content-Type: application/json','--post-data='+json.dumps(data)]
        return json.loads(docker(*args,'http://127.0.0.1:18080/v1/'+path))
    def diag(n):return request(n,'diagnostic')
    def record(name,**values):report['checks'].append(dict(name=name,**values));print(name,json.dumps(values),flush=True)
    def ready(n):
        log=docker('logs',n['name']);peers=re.findall(r'ADRENO_PEER (\S+)',log)
        return peers[-1].split('/p2p/')[-1] if peers else None
    def agree():
        states=[diag(n) for n in nodes]
        return states if len({(s['network'],s['tip'],s['work'],s['state_digest']) for s in states})==1 else None
    try:
        image=json.loads(docker('image','inspect',a.image))[0];report['image_id']=image['Id']
        docker('network','create','--internal','--label','adrenochain.experiment='+prefix,prefix)
        for i in range(3):
            name=prefix+f'-n{i}';volume=name+'-state';docker('volume','create','--label','adrenochain.experiment='+prefix,volume)
            node=dict(name=name,volume=volume);nodes.append(node)
            args=['run','-d','--name',name,'--label','adrenochain.experiment='+prefix,'--network',prefix,'--network-alias',f'node{i}',
                  '--no-healthcheck','--cap-drop','ALL','--security-opt','no-new-privileges:true','--mount',f'type=volume,src={volume},dst=/state',
                  report['image_id'],'--data-dir','/state','--listen-ip','0.0.0.0','--port','30303','--control','127.0.0.1:18080','--no-discovery','--network','devnet',
                  '--advertise-address',f'/dns4/node{i}/tcp/30303','--mine-interval','200ms']
            if i:args+=['--peer',f'/dns4/node0/tcp/30303/p2p/{nodes[0]["peer_id"]}']
            # Mining beneficiary is supplied after local wallet generation by restarting
            # node0 before any mining; identity/store are retained.
            docker(*args);node['peer_id']=wait(lambda:ready(node));wait(lambda:diag(node))
        a0,b,c=nodes
        wait(lambda:diag(b)['peer_count']>0 and diag(c)['peer_count']>0)
        check_network='018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4'
        assert all(diag(n)['network']==check_network for n in nodes)
        assert len({n['peer_id'] for n in nodes})==3
        record('isolated_connectivity',nodes=nodes,network=check_network)
        wallets=json.loads(docker('exec',a0['name'],'devnet-txwork','init','--dir','/tmp/demo-wallets','--count','2'))
        # Keep signed demo wallets inside this experiment only. Change mining script via
        # node0 replacement would complicate identity; use a funded external script at
        # initial creation via a separate throwaway wallet helper container instead.
        # Node0's initial default reward is not spendable. Initialize a second operator
        # node0 instance with the same persistent volume and explicit beneficiary.
        docker('stop','--time','20',a0['name'])
        original=a0['name'];a0['name']=original+'-funded'
        args=['run','-d','--name',a0['name'],'--label','adrenochain.experiment='+prefix,'--network',prefix,'--network-alias','node0','--mount',f'type=volume,src={a0["volume"]},dst=/state',report['image_id'],
              '--data-dir','/state','--listen-ip','0.0.0.0','--port','30303','--control','127.0.0.1:18080','--no-discovery','--network','devnet','--advertise-address','/dns4/node0/tcp/30303',
              '--mine-interval','200ms','--coinbase-script-hex',wallets[0]['script_hex']]
        docker(*args)
        # Copy the private wallet only between our own local containers, never to evidence.
        private=work/'private-wallet-transfer';docker('cp',original+':/tmp/demo-wallets',str(private));docker('cp',str(private),a0['name']+':/tmp/demo-wallets')
        report['retained_extra_stopped_container']=original
        assert wait(lambda:ready(a0))==a0['peer_id'];wait(lambda:diag(a0))
        wait(lambda:diag(b)['peer_count']>0 and diag(c)['peer_count']>0)
        request(a0,'mining',dict(enabled=True));wait(lambda:diag(a0)['height']>=4);request(a0,'mining',dict(enabled=False))
        prep=json.loads(docker('exec',a0['name'],'devnet-txwork','prepare','--dir','/tmp/demo-wallets','--control','127.0.0.1:18080','--allow-network',check_network,'--to',wallets[1]['address'],'--amount','1000','--fee','546','--out','/tmp/demo-signed.json'))
        submitted=json.loads(docker('exec',a0['name'],'devnet-txwork','submit','--file','/tmp/demo-signed.json','--control','127.0.0.1:18080','--allow-network',check_network))
        assert submitted['accepted'];tid=submitted['tx'];wait(lambda:tid in diag(b)['mempool'] and tid in diag(c)['mempool'])
        request(a0,'mining',dict(enabled=True));wait(lambda:request(a0,'transaction?hash='+tid)['canonical']);request(a0,'mining',dict(enabled=False));states=wait(agree)
        record('signed_transaction_peer_propagation_confirmation',tx=tid,height=states[0]['height'])
        before=diag(c);docker('stop','--time','20',c['name']);exitcode=json.loads(docker('inspect',c['name']))[0]['State']['ExitCode'];assert exitcode==0
        request(a0,'mining',dict(enabled=True));wait(lambda:diag(a0)['height']>=before['height']+3);request(a0,'mining',dict(enabled=False))
        docker('start',c['name']);wait(lambda:diag(c));assert diag(c)['peer_id']==before['peer_id'];wait(agree)
        record('restart_identity_persistence_and_catchup',peer_id=before['peer_id'],prior_height=before['height'])
        # Real bridge disconnection prevents learned addresses from bypassing the fault.
        docker('network','disconnect',prefix,b['name']);request(b,'disconnect',{});wait(lambda:diag(b)['peer_count']==0)
        request(a0,'mining',dict(enabled=True));wait(lambda:diag(a0)['height']>=diag(b)['height']+2);request(a0,'mining',dict(enabled=False))
        docker('network','connect','--alias','node1',prefix,b['name']);request(b,'bootstrap',dict(paused=False));wait(agree)
        record('bridge_outage_and_configured_peer_retry',peer_id=b['peer_id'])
        states=wait(agree)
        for i,s in enumerate(states):
            assert s['outstanding']==5+s['height']*1000000
            assert sum(u['value'] for u in s['utxos'])==s['outstanding']
            assert not s['mempool']
            (work/f'final-node{i}.json').write_text(json.dumps(s,indent=2)+'\n')
        report['final']=[{k:s[k] for k in ['network','tip','height','work','state_digest','peer_id','peer_count','outstanding','coinbase_paid']} for s in states]
        report['result']='PASS'
    except BaseException as error:report['result']='FAIL';report['error']=repr(error);raise
    finally:
        clean=[]
        for n in nodes:
            try:
                docker('stop','--time','20',n['name']);inspection=json.loads(docker('inspect',n['name']))[0]
                clean.append(dict(name=n['name'],running=inspection['State']['Running'],exit=inspection['State']['ExitCode']))
                (work/(n['name']+'.log')).write_text(docker('logs',n['name']))
            except subprocess.CalledProcessError as error:clean.append(dict(name=n['name'],error=str(error)))
        report['cleanup']=clean;report['network']=prefix
        (work/'result.json').write_text(json.dumps(report,indent=2)+'\n')
        evidence=ROOT/'artifacts/hardening/verification'/prefix;evidence.mkdir()
        for f in work.iterdir():
            if f.is_file() and f.name!='private-wallet-transfer':
                (evidence/f.name).write_bytes(f.read_bytes())
        print('RESULT',report['result'],'EVIDENCE',evidence,flush=True)
if __name__=='__main__':main()
