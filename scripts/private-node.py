#!/usr/bin/env python3
"""Validate, initialize and run a pinned private native node. No remote actions."""
import argparse,fcntl,hashlib,ipaddress,json,os,pathlib,re,signal,socket,subprocess,sys,time,urllib.request

NETWORKS={'devnet':'018f085062046746fec23741a6cbd52f63bde293d8661474fd16c8f477ea55b4',
          'endurance-custom':'f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e'}
def validate(c):
    if c['schema']!='adrenochain-private-node-v1':raise ValueError('unsupported schema')
    if 'REPLACE' in json.dumps(c):raise ValueError('replace all configuration placeholders first')
    if not re.fullmatch(r'[a-zA-Z0-9_-]{1,64}',c['operator_node_id']):raise ValueError('invalid public node label')
    if NETWORKS.get(c['profile'])!=c['expected_network']:raise ValueError('unsupported profile or wrong NetworkDigest')
    binary=pathlib.Path(c['binary']);data=pathlib.Path(c['data_dir'])
    if not binary.is_absolute() or not data.is_absolute():raise ValueError('absolute binary and data paths required')
    if not binary.is_file() or hashlib.sha256(binary.read_bytes()).hexdigest()!=c['binary_sha256']:raise ValueError('release executable checksum mismatch')
    address=ipaddress.ip_address(c['listen_ip'])
    if not address.is_loopback and c.get('external_p2p_authorized') is not True:raise ValueError('external P2P requires operator-reviewed exposure configuration')
    host,port=c['control'].rsplit(':',1)
    if host!='127.0.0.1' or not 1<=int(port)<=65535:raise ValueError('control must be 127.0.0.1 with a fixed valid port')
    if not 1<=c['p2p_port']<=65535 or c['p2p_port']==int(port):raise ValueError('invalid/conflicting P2P port')
    if c['data_budget_bytes']<=0 or c['min_free_bytes']<64<<20:raise ValueError('positive data quota and >=64MiB free reserve required')
    if c['mining'] and not re.fullmatch(r'(?:[0-9a-f]{2}){1,128}',c['coinbase_script_hex']):raise ValueError('miner needs an explicit public coinbase script')
    for peer in c['bootstrap_peers']:
        if not re.fullmatch(r'/(ip4|dns4)/[^/]+/tcp/[0-9]+/p2p/[1-9A-HJ-NP-Za-km-z]{20,100}',peer):raise ValueError('invalid bootstrap multiaddr')
    for addr in c['advertise_addresses']:
        if not re.fullmatch(r'/(ip4|dns4)/[^/]+/tcp/[0-9]+',addr):raise ValueError('advertise address needs ip4/dns4 TCP address without peer key')
    return binary,data
def main():
    ap=argparse.ArgumentParser(description=__doc__);ap.add_argument('action',choices=['validate','init','run']);ap.add_argument('config',type=pathlib.Path);a=ap.parse_args()
    c=json.loads(a.config.read_text());binary,data=validate(c)
    if a.action=='validate':print('VALID configuration; no listener started');return
    owner=data/'operator.json'
    if a.action=='init':
        if data.exists() and any(data.iterdir()):raise ValueError('initialization refuses a nonempty data directory')
        data.mkdir(parents=True,exist_ok=True,mode=0o700)
        owner.write_text(json.dumps({k:c[k] for k in ['operator_node_id','expected_network']},indent=2)+'\n')
        print('Initialized ownership marker; peer identity is generated locally at first native startup');return
    if json.loads(owner.read_text())!={k:c[k] for k in ['operator_node_id','expected_network']}:raise ValueError('data ownership or network differs')
    # Keep the lock descriptor held in the supervisor, never transfer ownership.
    lock=(data/'operator.lock').open('a');fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
    fs=os.statvfs(data)
    if fs.f_bavail*fs.f_frsize<c['min_free_bytes'] or fs.f_favail<100000:raise ValueError('insufficient storage/inode reserve')
    for host,port in [(c['listen_ip'],c['p2p_port']),('127.0.0.1',int(c['control'].rsplit(':',1)[1]))]:
        with socket.socket() as s:
            # Match ordinary listener restart behavior: TIME_WAIT is not an
            # active conflicting owner. SO_REUSEPORT is deliberately absent.
            s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
            s.bind((host,port))
    # Explicit config blocks incidental current-directory configs and Viper env overrides.
    config=data/'native-operator.yaml';config.write_text('storage:\n  db_type: file\nmonitoring:\n  enabled: false\napi:\n  enabled: false\n')
    cmd=[str(binary),'--config',str(config),'--data-dir',str(data),'--listen-ip',c['listen_ip'],'--port',str(c['p2p_port']),'--control',c['control'],'--no-discovery','--network','custom' if c['profile']=='endurance-custom' else 'devnet','--data-budget-bytes',str(c['data_budget_bytes']),'--min-free-bytes',str(c['min_free_bytes'])]
    if c['profile']=='endurance-custom':cmd+=['--difficulty-factor','4','--retarget-interval','2','--target-block-time','10s']
    for peer in c['bootstrap_peers']:cmd+=['--peer',peer]
    for addr in c['advertise_addresses']:cmd+=['--advertise-address',addr]
    if c['mining']:cmd+=['--mining','--coinbase-script-hex',c['coinbase_script_hex']]
    env={k:v for k,v in os.environ.items() if k in ['PATH','HOME','TMPDIR','LANG','TZ']}
    child=subprocess.Popen(cmd,cwd=data,env=env)
    def stop(sig,frame):
        if child.poll() is None:child.send_signal(signal.SIGTERM)
    signal.signal(signal.SIGINT,stop);signal.signal(signal.SIGTERM,stop)
    try:
        deadline=time.monotonic()+90
        while child.poll() is None:
            try:
                with urllib.request.urlopen('http://'+c['control']+'/v1/diagnostic',timeout=2) as response:state=json.load(response)
                if state['network']!=c['expected_network']:raise ValueError('running native NetworkDigest mismatch')
                print('PINNED_NODE_READY '+state['peer_id'],flush=True);break
            except (OSError,TimeoutError):
                if time.monotonic()>deadline:raise ValueError('native node did not become ready')
                time.sleep(.2)
        code=child.wait()
        if code:raise SystemExit(code)
    finally:
        if child.poll() is None:
            child.terminate()
            try:child.wait(timeout=20)
            except subprocess.TimeoutExpired:child.kill();child.wait()
if __name__=='__main__':
    try:main()
    except (OSError,ValueError,KeyError) as error:print('REFUSED: '+str(error),file=sys.stderr);sys.exit(1)
