#!/usr/bin/env python3
"""Three independently persisted local containers. Host network keeps control on loopback."""
import hashlib,json,os,pathlib,re,shutil,subprocess,tempfile,time,urllib.request
root=pathlib.Path(__file__).resolve().parents[1];work=pathlib.Path(tempfile.mkdtemp(prefix='adreno-ix-container.'));tag=os.environ['ADRENO_IMAGE'];prefix=work.name.replace('.','-');containers=[];report={'scope':'three containers on one host, host network, no published ports','image_tag':tag,'work':str(work),'checks':[]}
def docker(*args):return subprocess.check_output(['docker',*args],text=True).strip()
def wait(fn,seconds=60):
 end=time.monotonic()+seconds
 while time.monotonic()<end:
  try:
   value=fn()
   if value:return value
  except (OSError,ValueError):pass
  time.sleep(.2)
 raise RuntimeError('container check timed out')
def request(n,path,data=None):
 raw=json.dumps(data).encode() if data is not None else None
 req=urllib.request.Request('http://'+n['control']+'/v1/'+path,data=raw,headers={'Content-Type':'application/json'})
 with urllib.request.urlopen(req,timeout=10) as response:return json.load(response)
def diag(n):return request(n,'diagnostic')
def record(check,**kw):report['checks'].append({'name':check,**kw});print(check,json.dumps(kw),flush=True)
def ready(name):
 log=docker('logs',name);m=re.findall(r'ADRENO_READY .*control=(\S+)',log);p=re.findall(r'ADRENO_PEER (\S+)',log)
 return {'name':name,'control':m[-1],'peer':p[-1]} if m and p else None
try:
 report['image_id']=docker('image','inspect',tag,'--format','{{.Id}}')
 report['image_inspect']=json.loads(docker('image','inspect',tag))[0]
 tx='/tmp/adreno-ix-txwork';wallets=json.loads(subprocess.check_output([tx,'init','--dir',str(work/'wallets'),'--count','2'],text=True));script=wallets[0]['script_hex']
 nodes=[]
 for i in range(3):
  name=f'{prefix}-n{i}';volume=name+'-data';docker('volume','create','--label','adrenochain.experiment='+prefix,volume);containers.append(name)
  args=['run','-d','--name',name,'--label','adrenochain.experiment='+prefix,'--network','host','--no-healthcheck','--workdir','/app/data','--mount',f'type=volume,src={volume},dst=/app/data',tag,'/app/adrenochain','--data-dir','/app/data','--port','0','--control','127.0.0.1:0','--network','devnet','--no-discovery','--mine-interval','200ms','--coinbase-script-hex',script]
  if nodes:args+=['--peer',nodes[0]['peer']]
  docker(*args);n=wait(lambda:ready(name));nodes.append(n)
  state=diag(n);assert n['control'].startswith('127.0.0.1:');assert state['network']=='018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4'
  record('persistent_container_initialized',name=name,volume=volume,peer_id=state['peer_id'],control=n['control'])
 a,b,c=nodes;wait(lambda:diag(b)['peer_count']>0 and diag(c)['peer_count']>0)
 binary=work/'image-adrenochain';docker('cp',a['name']+':/app/adrenochain',str(binary));report['embedded_binary_sha256']=hashlib.sha256(binary.read_bytes()).hexdigest();(work/'embedded-build-metadata.txt').write_text(subprocess.check_output(['go','version','-m',str(binary)],text=True))
 report['os_packages']=docker('exec',a['name'],'apk','list','--installed')
 request(a,'mining',{'enabled':True});wait(lambda:diag(a)['height']>=4);request(a,'mining',{'enabled':False})
 prepare=[tx,'prepare','--dir',str(work/'wallets'),'--control',a['control'],'--allow-network',diag(a)['network'],'--to',wallets[1]['address'],'--amount','1000','--fee','546','--out',str(work/'signed.json')]
 prepared=json.loads(subprocess.check_output(prepare,text=True));submitted=json.loads(subprocess.check_output([tx,'submit','--file',str(work/'signed.json'),'--control',a['control'],'--allow-network',diag(a)['network']],text=True));assert submitted['accepted'];tid=submitted['tx']
 wait(lambda:tid in diag(b)['mempool']);request(a,'mining',{'enabled':True});wait(lambda:request(a,'transaction?hash='+tid)['canonical']);request(a,'mining',{'enabled':False})
 def agreed():
  states=[diag(n) for n in nodes];return states if len({(s['tip'],s['state_digest']) for s in states})==1 else None
 states=wait(agreed);record('signed_transaction_propagated_and_confirmed',tx=tid,states=[{k:s[k] for k in ['tip','height','state_digest','peer_id']} for s in states])
 before=diag(b);docker('stop','--time','15',b['name']);inspection=json.loads(docker('inspect',b['name']))[0];assert inspection['State']['ExitCode']==0;record('clean_sigterm',exit=inspection['State']['ExitCode'])
 docker('start',b['name']);time.sleep(1);b=wait(lambda:ready(b['name']));nodes[1]=b;after=diag(b);assert after['peer_id']==before['peer_id'];assert after['state_digest']==before['state_digest'];record('persistent_restart_reconstruction',peer_id=after['peer_id'],digest=after['state_digest'])
 states=wait(agreed)
 for s in states:assert s['outstanding']==5+s['height']*1000000;assert sum(u['value'] for u in s['utxos'])==s['outstanding']
 balance=sum(u['value'] for u in states[0]['utxos'] if u['script']==wallets[1]['script_hex']);assert balance==1000;assert states[0]['coinbase_paid']-states[0]['outstanding']==546
 record('final_state_and_monetary_agreement',recipient=balance,fees=546,height=states[0]['height'],digest=states[0]['state_digest'])
 report['result']='PASS'
except BaseException as error:report['result']='FAIL';report['error']=repr(error);raise
finally:
 for name in containers:
  try:docker('stop','--time','15',name);(work/(name+'.log')).write_text(docker('logs',name))
  except subprocess.CalledProcessError:pass
 report['containers']=containers;report['cleanup']='containers stopped; named volumes and chain data preserved'
 (work/'result.json').write_text(json.dumps(report,indent=2)+'\n');evidence=root/'artifacts/hardening/verification'/work.name;evidence.mkdir()
 for file in work.iterdir():
  if file.is_file() and file.suffix in ['.log','.txt'] or file.name=='result.json':shutil.copy2(file,evidence/file.name)
 print('EVIDENCE',evidence,flush=True)
