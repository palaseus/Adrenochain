#!/usr/bin/env python3
"""Exercise qualification exit status and preserve diagnostic comparison."""
import copy
import json
import pathlib
import subprocess
import sys
import tempfile
import unittest

SCRIPT = pathlib.Path(__file__).with_name('operator-evidence.py')
BINARY, NETWORK, GENESIS, TIP, DIGEST = (c * 64 for c in 'abcde')
RECORD = dict(schema='adrenochain-operator-evidence-v1', operator_node_id='A',
              peer_id='peer-A', software='0.8.0-dev', protocol='native-v1',
              consensus_profile='native-v2', release='unreleased', peer_count=2,
              binary_sha256=BINARY, network=NETWORK, genesis=GENESIS, tip=TIP,
              state_digest=DIGEST, height=2, difficulty=1, work='6', utxo_count=3,
              outstanding=2000005, coinbase_paid=2001005, publication_reopen_required=False)


class QualificationTest(unittest.TestCase):
    def run_comparison(self, updated=None, drop=None, raw=None, diagnostic=False, count=2):
        with tempfile.TemporaryDirectory() as directory:
            a, b = (pathlib.Path(directory, name) for name in ('a.json', 'b.json'))
            other = dict(copy.deepcopy(RECORD), operator_node_id='B', peer_id='peer-B')
            other.update(updated or {})
            if drop:
                del other[drop]
            a.write_text(json.dumps(RECORD))
            b.write_text(raw if raw is not None else json.dumps(other))
            options = ['compare'] if diagnostic else [
                'qualify', '--count', str(count), '--binary-sha256', BINARY,
                '--network', NETWORK, '--genesis', GENESIS, '--consensus-profile',
                'native-v2', '--release', 'unreleased',
            ]
            return subprocess.run([sys.executable, str(SCRIPT), *options, str(a), str(b)],
                                  capture_output=True, text=True, check=False)

    def test_agreement(self):
        result = self.run_comparison()
        self.assertEqual(result.returncode, 0)
        self.assertEqual(json.loads(result.stdout)['status'], 'PASS')

    def test_qualification_rejections(self):
        cases = [
            {'updated': {'tip': '0' * 64}}, {'updated': {'binary_sha256': '0' * 64}},
            {'updated': {'publication_reopen_required': True}},
            {'updated': {'publication_reopen_required': 0}},
            {'updated': {'resource_observations': {'health': {'publication_reopen_required': True}}}},
            {'updated': {'tip': int('1' * 64)}},
            {'updated': {'state_digest': int('1' * 64)}},
            {'updated': {'utxo_count': True}}, {'updated': {'utxo_count': 4}},
            {'updated': {'operator_node_id': 'A'}}, {'updated': {'peer_id': 'peer-A'}},
            {'updated': {'height': 3}}, {'updated': {'work': '7'}},
            {'updated': {'outstanding': 0}}, {'updated': {'state_digest': '0' * 64}},
            {'updated': {'release': 'other'}}, {'updated': {'consensus_profile': 'native-v1'}},
            {'updated': {'network': '0' * 64}}, {'updated': {'genesis': '0' * 64}},
            {'drop': 'publication_reopen_required'}, {'drop': 'utxo_count'},
            {'drop': 'consensus_profile'}, {'count': 3},
            {'raw': '[]'}, {'raw': '{'}, {'raw': '{"height":NaN}'},
            {'raw': '{"tip":"one","tip":"two"}'},
        ]
        for case in cases:
            with self.subTest(case=case):
                result = self.run_comparison(**case)
                self.assertEqual(result.returncode, 1)
                self.assertEqual(json.loads(result.stdout)['status'], 'FAIL')

    def test_diagnostic_preserves_different_tips(self):
        result = self.run_comparison(updated={'tip': '0' * 64}, diagnostic=True)
        self.assertEqual(result.returncode, 0)
        self.assertEqual(json.loads(result.stdout)['result'], 'DIFFERENT_TIPS')


if __name__ == '__main__':
    unittest.main()
