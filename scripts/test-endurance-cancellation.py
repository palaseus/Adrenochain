#!/usr/bin/env python3
"""Exercise graceful cancellation of only a new owned loopback experiment."""
import argparse,json,os,pathlib,re,signal,subprocess,time
ROOT=pathlib.Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--node-bin',required=True);parser.add_argument('--txwork-bin',required=True);args=parser.parse_args()
out=ROOT/'artifacts/hardening/verification/x';log=out/'cancellation.log'
env=dict(os.environ,ADRENO_NODE_BIN=str(pathlib.Path(args.node_bin).resolve()),ADRENO_TXWORK_BIN=str(pathlib.Path(args.txwork_bin).resolve()),ADRENO_ENDURANCE_SECONDS='240',ADRENO_TX_MIN_CONFIRMED='20',ADRENO_DRAIN_SECONDS='90')
with log.open('x') as f:
    child=subprocess.Popen(['bash',str(ROOT/'scripts/devnet-tx-endurance.sh')],cwd=ROOT,env=env,stdout=f,stderr=subprocess.STDOUT)
    work=None
    try:
        end=time.monotonic()+45
        while time.monotonic()<end:
            text=log.read_text()
            found=re.search(r'START .* dir=(\S+)',text)
            if found:work=pathlib.Path(found[1])
            if 'STEADY_START' in text:break
            if child.poll() is not None:raise RuntimeError('premature exit; see cancellation log')
            time.sleep(.2)
        else:raise RuntimeError('startup timeout')
        child.send_signal(signal.SIGTERM);code=child.wait(timeout=55)
        status=json.loads((work/'exit-status.json').read_text());cleanup=json.loads((work/'cleanup.json').read_text())
        assert code!=0 and status['completed'] is False and cleanup['owned_processes_exited'] is True
        result=dict(result='PASS',scope='intentional cancellation, never an endurance PASS',supervisor_exit=code,measurement=status,cleanup=cleanup,directory=str(work))
        (out/'cancellation-result.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result))
    finally:
        if child.poll() is None:
            child.terminate()
            try:child.wait(timeout=55)
            except subprocess.TimeoutExpired:child.kill();child.wait()
