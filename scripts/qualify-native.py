#!/usr/bin/env python3
"""Disposable loopback native faucet, participant, bootstrap and TCP-fault qualification."""
import concurrent.futures, hashlib, json, os, pathlib, re, shutil, signal, socket, subprocess, sys, tempfile, time, urllib.request, urllib.error

ROOT=pathlib.Path(__file__).resolve().parents[1]
WORK=pathlib.Path(tempfile.mkdtemp(prefix='adreno-ix-native.'))
BIN=os.environ.get('ADRENO_NODE','/tmp/adreno-ix-node'); TX=os.environ.get('ADRENO_TXWORK','/tmp/adreno-ix-txwork'); PROXY=os.environ.get('ADRENO_PROXY','/tmp/adreno-ix-proxy')
processes=[];results={'work':str(WORK),'scope':'single host loopback','binary_sha256':hashlib.sha256(pathlib.Path(BIN).read_bytes()).hexdigest(),'checks':[]}

def record(name,**detail):
 results['checks'].append({'name':name,**detail});print(name,json.dumps(detail),flush=True)
 (WORK/'result.json').write_text(json.dumps(results,indent=2)+'\n')

def wait(fn,timeout=45):
 deadline=time.monotonic()+timeout;last=None
 while time.monotonic()<deadline:
  try:
   value=fn()
   if value:return value
  except (OSError,ValueError,urllib.error.HTTPError) as error:last=error
  time.sleep(.15)
 raise RuntimeError(f'timed out: {last}')

def request(node,path,data=None):
 raw=json.dumps(data).encode() if data is not None else None
 req=urllib.request.Request('http://'+node['control']+'/v1/'+path,data=raw,headers={'Content-Type':'application/json'})
 with urllib.request.urlopen(req,timeout=10) as r:return json.load(r)

def diag(n):return request(n,'diagnostic')
def stop(p):
 if p.poll() is None:
  p.terminate()
  try:p.wait(timeout=12)
  except subprocess.TimeoutExpired:p.kill();p.wait()

def port():
 with socket.socket() as s:s.bind(('127.0.0.1',0));return s.getsockname()[1]

def start(name,peers=(),fixed_port=0,advertise=None):
 d=WORK/name;d.mkdir(exist_ok=True);suffix=len(list(d.glob('stdout*')));out=d/f'stdout{suffix}.log'
 args=[BIN,'--data-dir',str(d),'--port',str(fixed_port),'--control','127.0.0.1:0','--no-discovery','--network','custom','--retarget-interval','1000','--target-block-time','10s','--mine-interval','200ms','--coinbase-script-hex',wallets[0]['script_hex'],'--tx-events',str(d/'lifecycle.jsonl')]
 for peer in peers:args+=['--peer',peer]
 if advertise:args+=['--advertise-address',advertise]
 p=subprocess.Popen(args,cwd=d,stdout=out.open('w'),stderr=(d/f'stderr{suffix}.log').open('w'));processes.append(p)
 def ready():
  if p.poll() is not None:raise RuntimeError(f'node {name} exited {p.returncode}')
  text=out.read_text();m=re.search(r'ADRENO_READY .*control=(\S+)',text);peer=re.search(r'ADRENO_PEER (\S+)',text)
  return {'name':name,'process':p,'control':m[1],'peer':peer[1],'dir':d} if m and peer else None
 return wait(ready)

def txcmd(args,success=True):
 cp=subprocess.run([TX]+args,text=True,capture_output=True,timeout=35)
 try:body=json.loads(cp.stdout)
 except ValueError:body={'error':cp.stderr.strip() or cp.stdout.strip()}
 if success and cp.returncode:raise RuntimeError(f'tx command failed {args[0]}: {body}')
 if success is False and cp.returncode==0:raise RuntimeError(f'negative request accepted: {args}')
 return body

def mine(n,target):
 request(n,'mining',{'enabled':True});wait(lambda:diag(n)['height']>=target);request(n,'mining',{'enabled':False});return diag(n)

def converge(nodes,timeout=60):
 def same():
  states=[diag(n) for n in nodes]
  return states if len({(s['tip'],s['state_digest']) for s in states})==1 else None
 return wait(same,timeout)

def faucet(node,ident,**kwargs):
 args=['faucet','--dir',str(WORK/'wallets'),'--control',node['control'],'--allow-network',kwargs.get('network',network),'--to',kwargs.get('to',wallets[1]['address']),'--amount',str(kwargs.get('amount',1000)),'--request-id',ident,'--min-interval',kwargs.get('interval','0s'),'--from',str(kwargs.get('from_index',0))]
 return txcmd(args,kwargs.get('success',True))

try:
 wallets=txcmd(['init','--dir',str(WORK/'wallets'),'--count','3'])
 (WORK/'wallets-public.json').write_text(json.dumps(wallets,indent=2))
 a=start('n0',fixed_port=port());b=start('n1',[a['peer']]);c=start('n2',[a['peer']])
 wait(lambda:diag(b)['peer_count']>0 and diag(c)['peer_count']>0)
 network=diag(a)['network'];record('automatic_initial_bootstrap',n1=diag(b)['bootstrap_dials'],n2=diag(c)['bootstrap_dials'])
 funded=mine(a,5);converge([a,b,c]);record('authorized_funding',height=funded['height'],outstanding=funded['outstanding'])
 payout=faucet(a,'funded-first');tid=payout['tx'];assert payout['accepted']
 wait(lambda:tid in diag(b)['mempool']);record('faucet_peer_propagation',tx=tid,peer='n1')
 before=diag(a);mine(a,before['height']+1);converge([a,b,c])
 found=request(b,'transaction?hash='+tid);assert found['canonical']
 balance=txcmd(['balance','--dir',str(WORK/'wallets'),'--index','1','--control',b['control']]);assert balance['confirmed_utxo_sum']==1000
 record('funded_faucet_confirmed',tx=tid,recipient_balance=1000,fee=546,lookup=found)
 assert faucet(a,'funded-first')['tx']==tid
 record('faucet_duplicate_request',same_tx=tid)
 for name,options in [('wrong_network',{'network':'00'*32}),('invalid_recipient',{'to':'invalid'}),('excessive',{'amount':1001}),('insufficient',{'from_index':2})]:
  reply=faucet(a,name,success=False,**options);record('faucet_'+name,reply=reply)
 limited=faucet(a,'rate-limit',interval='1h',success=False);record('faucet_rate_limit',reply=limited)
 with concurrent.futures.ThreadPoolExecutor(2) as ex:
  # Same request ID proves at most one payout even across simultaneous processes.
  jobs=[ex.submit(faucet,a,'concurrent',success=None) for _ in range(2)];replies=[j.result() for j in jobs]
 accepted={r.get('tx') for r in replies if r.get('accepted')};assert len(accepted)==1
 record('faucet_concurrent',replies=replies)
 mine(a,diag(a)['height']+1);converge([a,b,c])
 prepared=txcmd(['prepare','--dir',str(WORK/'wallets'),'--control',a['control'],'--allow-network',network,'--to',wallets[1]['address'],'--amount','2000','--fee','546','--out',str(WORK/'reviewed.json')]);assert not prepared['broadcast']
 txcmd(['submit','--file',str(WORK/'reviewed.json'),'--control',a['control'],'--allow-network','00'*32],False)
 submitted=txcmd(['submit','--file',str(WORK/'reviewed.json'),'--control',a['control'],'--allow-network',network]);assert submitted['accepted']
 wait(lambda:submitted['tx'] in diag(b)['mempool']);mine(a,diag(a)['height']+1);states=converge([a,b,c]);assert request(c,'transaction?hash='+submitted['tx'])['canonical']
 record('ordinary_prepare_review_submit_confirm',prepared=prepared,submitted=submitted)
 final=states[0];recipient=sum(x['value'] for x in final['utxos'] if x['script']==wallets[1]['script_hex']);funder=sum(x['value'] for x in final['utxos'] if x['script']==wallets[0]['script_hex'])
 assert recipient==4000;assert final['outstanding']==5+1000000*final['height'];assert funder==final['outstanding']-5-recipient;assert final['coinbase_paid']-final['outstanding']==3*546
 record('faucet_and_workflow_accounting',recipient=recipient,faucet_remaining=funder,fees=3*546,height=final['height'],outstanding=final['outstanding'])
 oldid=final['peer_id'];ap=int(a['peer'].split('/tcp/')[1].split('/')[0]);stop(a['process']);wait(lambda:diag(b)['peer_count']==0 or diag(b)['bootstrap_dials']>1,timeout=15)
 time.sleep(5);unavailable=diag(b);a=start('n0',fixed_port=ap);assert diag(a)['peer_id']==oldid
 wait(lambda:diag(b)['peer_count']>0,timeout=70);states=converge([a,b,c]);assert faucet(a,'funded-first')['tx']==tid
 record('persistent_identity_restart_automatic_reconnect_and_faucet_restart',peer_id=oldid,before_return_dials=unavailable['bootstrap_dials'],after_return_dials=diag(b)['bootstrap_dials'],state=states[0]['state_digest'])
 # Intentionally isolated partitions pause configured bootstrap retries.
 request(b,'disconnect',{});request(c,'disconnect',{});request(a,'disconnect',{});time.sleep(1);pause=diag(b)['bootstrap_dials'];time.sleep(3);assert diag(b)['peer_count']==0 and diag(b)['bootstrap_dials']==pause
 request(b,'bootstrap',{'paused':False});request(c,'bootstrap',{'paused':False});wait(lambda:diag(b)['peer_count']>0)
 record('intentional_partition_does_not_redial',paused_dials=pause)
 # Multiple unavailable identities plus an incorrect identity for a reachable address.
 ghost=start('ghost');ghostid=diag(ghost)['peer_id'];stop(ghost['process'])
 wrong=a['peer'].rsplit('/p2p/',1)[0]+'/p2p/'+ghostid
 unavailable=a['peer'].replace('/tcp/'+str(ap)+'/', '/tcp/1/');bad=start('bad',[wrong,ghost['peer'],unavailable,wrong]);time.sleep(12);bd=diag(bad);assert bd['peer_count']==0;assert 1<=bd['bootstrap_dials']<=12
 record('multiple_unavailable_incorrect_identity_bounded_retry',attempts=bd['bootstrap_dials'],peers=bd['peer_count'],configured_peers=[wrong,ghost['peer'],unavailable,wrong]);stop(bad['process'])
 duplicate=WORK/'duplicate';duplicate.mkdir();shutil.copy2(WORK/'n0'/'p2p.key',duplicate/'p2p.key');dup=start('duplicate',[a['peer']]);time.sleep(3);assert diag(dup)['peer_id']==oldid and diag(dup)['peer_count']==0;record('duplicate_identity_cannot_peer_with_itself',peer_id=oldid);stop(dup['process'])
 # All new native traffic for node proxy-client crosses this relay. No loss setting.
 pp=port();up='127.0.0.1:'+str(ap);proxylog=WORK/'proxy.log'
 for n in [a,b,c]:stop(n['process'])
 a=start('proxy-source',fixed_port=ap,advertise=f'/ip4/127.0.0.1/tcp/{pp}');mine(a,8)
 def proxy_start(delay,reverse):
  process=subprocess.Popen([PROXY,'--listen',f'127.0.0.1:{pp}','--upstream',up,'--delay',delay,'--reverse-delay',reverse],stdout=proxylog.open('a'),stderr=(WORK/'proxy.err').open('a'));processes.append(process);time.sleep(.2);return process
 proxy=proxy_start('40ms','120ms');proxied=a['peer'];d=start('proxy-client',[proxied]);wait(lambda:diag(d)['peer_count']>0);converge([a,d]);record('proxy_slow_sync_asymmetric_chunk_delay',client_to_upstream_ms=40,upstream_to_client_ms=120,height=diag(d)['height'])
 # Pause byte forwarding. This is TCP stream interruption, not packet loss.
 proxy.send_signal(signal.SIGUSR1);time.sleep(.4);old=diag(d)['tip'];mine(a,diag(a)['height']+2);time.sleep(2);assert diag(d)['tip']==old
 proxy.send_signal(signal.SIGUSR2);converge([a,d]);record('proxy_delayed_blocks_and_recovery',before=old,after=diag(d)['tip'])
 proxy.send_signal(signal.SIGUSR1);time.sleep(.4)
 delayed=faucet(a,'proxy-delayed');time.sleep(1);assert delayed['tx'] not in diag(d)['mempool']
 proxy.send_signal(signal.SIGUSR2);wait(lambda:delayed['tx'] in diag(d)['mempool']);record('proxy_delayed_transaction_delivery',tx=delayed['tx'])
 mine(a,diag(a)['height']+1);converge([a,d])
 # Repeated transport interruption; configured retry restores native connectivity.
 for i in range(3):
  stop(proxy);wait(lambda:diag(d)['peer_count']==0,timeout=15);mine(a,diag(a)['height']+1);proxy=proxy_start('20ms','80ms');wait(lambda:diag(d)['peer_count']>0,timeout=70);converge([a,d]);record('proxy_connection_churn',cycle=i+1,height=diag(d)['height'])
 stop(proxy);wait(lambda:diag(d)['peer_count']==0);request(d,'bootstrap',{'paused':True})
 mine(d,diag(d)['height']+1);mine(a,diag(a)['height']+3);assert diag(a)['tip']!=diag(d)['tip'];tips=[diag(a)['tip'],diag(d)['tip']]
 proxy=proxy_start('30ms','100ms');request(d,'bootstrap',{'paused':False});wait(lambda:diag(d)['peer_count']>0,timeout=70);states=converge([a,d],90)
 for state in states:assert state['outstanding']==5+1000000*state['height'];assert sum(x['value'] for x in state['utxos'])==state['outstanding']
 record('proxy_competing_histories_recovery_monetary_integrity',competing_tips=tips,final_tip=states[0]['tip'],height=states[0]['height'],outstanding=states[0]['outstanding'],digest=states[0]['state_digest'])
 stop(proxy);text=proxylog.read_text();assert re.search(r'PROXY_STOP bytes=[1-9][0-9]*',text);record('proxy_native_traffic_observed',stats=re.findall(r'PROXY_STOP.*',text))
 results['result']='PASS'
except BaseException as error:
 results['result']='FAIL';results['error']=repr(error);raise
finally:
 for process in reversed(processes):stop(process)
 (WORK/'result.json').write_text(json.dumps(results,indent=2)+'\n')
 evidence=ROOT/'artifacts/hardening/verification'/WORK.name;evidence.mkdir()
 shutil.copy2(WORK/'result.json',evidence/'result.json')
 if (WORK/'proxy.log').exists():shutil.copy2(WORK/'proxy.log',evidence/'proxy.log')
 print('EVIDENCE',evidence,flush=True)
