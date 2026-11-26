"""Meaningful refusal/comparison and live local operator-interface regressions."""
import hashlib,importlib.util,json,os,pathlib,signal,socket,subprocess,sys,tempfile,time,unittest,urllib.error,urllib.request
ROOT=pathlib.Path(__file__).resolve().parents[2]
def module(name,file):
    spec=importlib.util.spec_from_file_location(name,ROOT/'scripts'/file);m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);return m
operator=module('operator','operator-evidence.py');private=module('private','private-node.py')
def port():
    with socket.socket() as s:s.bind(('127.0.0.1',0));return s.getsockname()[1]
def get(url):
    with urllib.request.urlopen(url,timeout=3) as response:return json.load(response)
class ReleaseTools(unittest.TestCase):
    def test_shared_tip_inconsistency_differs_from_lag(self):
        state={k:'x' for k in operator.FIELDS};state.update(schema='adrenochain-operator-evidence-v1',operator_node_id='a',binary_sha256='a'*64,genesis='b'*64,peer_id='a',network='c'*64,tip='d'*64,state_digest='e'*64,height=0,difficulty=1,peer_count=0,outstanding=5,coinbase_paid=5,work='2')
        other=dict(state,operator_node_id='b',peer_id='b')
        self.assertEqual(operator.compare([state,other])['result'],'AGREEMENT_AT_SHARED_TIP')
        self.assertEqual(operator.compare([state,dict(other,tip='f'*64)])['result'],'DIFFERENT_TIPS')
        self.assertEqual(operator.compare([state,dict(other,state_digest='f'*64)])['result'],'STATE_INCONSISTENCY_AT_SHARED_TIP')
        self.assertEqual(operator.compare([state,dict(other,network='f'*64)])['result'],'INCOMPATIBLE_NETWORK')
        self.assertEqual(operator.compare([state,dict(other,peer_id='a')])['result'],'DUPLICATE_PEER_IDENTITY')
        with self.assertRaises(ValueError):operator.compare([state,dict(other,state_digest='malformed')])
    def test_placeholder_refuses_before_launch(self):
        with self.assertRaisesRegex(ValueError,'placeholders'):private.validate(json.loads((ROOT/'deploy/private/node.example.json').read_text()))
    @unittest.skipUnless(os.environ.get('ADRENO_TEST_BIN'),'set ADRENO_TEST_BIN for live loopback checks')
    def test_live_node_ownership_restart_and_readonly_inspection(self):
        binary=pathlib.Path(os.environ['ADRENO_TEST_BIN']).resolve();children=[]
        with tempfile.TemporaryDirectory(prefix='adreno-x-operator-test-') as tmp:
            p=pathlib.Path(tmp);c=json.loads((ROOT/'deploy/private/node.example.json').read_text())
            c.update(operator_node_id='local-test',binary=str(binary),binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest(),data_dir=str(p/'state'),p2p_port=port(),control='127.0.0.1:'+str(port()))
            cfg=p/'node.json';cfg.write_text(json.dumps(c))
            command=[sys.executable,str(ROOT/'scripts/private-node.py')]
            def run(*args):return subprocess.run([*command,*args,str(cfg)],capture_output=True,text=True)
            self.assertEqual(run('validate').returncode,0)
            for bad in [dict(c,binary_sha256='0'*64),dict(c,listen_ip='0.0.0.0'),dict(c,expected_network='0'*64)]:
                with self.assertRaises(ValueError):private.validate(bad)
            self.assertEqual(run('init').returncode,0);self.assertNotEqual(run('init').returncode,0)
            def start():
                child=subprocess.Popen([*command,'run',str(cfg)],stdout=subprocess.DEVNULL,stderr=subprocess.PIPE);children.append(child)
                end=time.monotonic()+20
                while time.monotonic()<end:
                    try:return child,get('http://'+c['control']+'/v1/diagnostic')
                    except OSError:
                        if child.poll() is not None:raise AssertionError(child.stderr.read().decode())
                        time.sleep(.1)
                raise AssertionError('node startup timed out')
            try:
                child,state=start();self.assertEqual(state['network'],c['expected_network'])
                # Second supervisor cannot take the store/process ownership lock.
                self.assertNotEqual(run('run').returncode,0)
                evidence=p/'evidence.json';result=subprocess.run([sys.executable,str(ROOT/'scripts/operator-evidence.py'),'collect','--control',c['control'],'--node-id','test','--binary',str(binary),'--output',str(evidence)],capture_output=True)
                self.assertEqual(result.returncode,0,result.stderr)
                record=json.loads(evidence.read_text());self.assertEqual(record['peer_id'],state['peer_id']);self.assertIsNone(record['uptime_seconds'])
                explorer_port=port();explorer=subprocess.Popen([sys.executable,str(ROOT/'scripts/native-explorer.py'),'--control',c['control'],'--port',str(explorer_port)],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);children.append(explorer)
                end=time.monotonic()+10
                while True:
                    try:
                        with urllib.request.urlopen(f'http://127.0.0.1:{explorer_port}/',timeout=2) as response:page=response.read().decode()
                        break
                    except OSError:
                        if time.monotonic()>end:raise
                        time.sleep(.1)
                self.assertIn(state['tip'],page)
                with self.assertRaises(urllib.error.HTTPError) as error:urllib.request.urlopen(urllib.request.Request(f'http://127.0.0.1:{explorer_port}/',data=b'{}'))
                self.assertEqual(error.exception.code,501)
                with self.assertRaises(urllib.error.HTTPError):urllib.request.urlopen(f'http://127.0.0.1:{explorer_port}/?tx=invalid')
                child.terminate();self.assertEqual(child.wait(timeout=25),0)
                child,after=start();self.assertEqual(after['peer_id'],state['peer_id']);self.assertEqual(after['state_digest'],state['state_digest'])
                self.assertFalse(after['health']['mining'])
            finally:
                for child in children:
                    if child.poll() is None:
                        child.terminate()
                        try:child.wait(timeout=25)
                        except subprocess.TimeoutExpired:child.kill();child.wait()
                    if child.stderr:child.stderr.close()
if __name__=='__main__':unittest.main(verbosity=2)
