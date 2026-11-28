#!/usr/bin/env python3
"""Reject changed, missing and inconsistent evidence from a clean directory."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

SCRIPT = Path(__file__).resolve().with_name('verify-rc1-evidence.py')
DOCS = SCRIPT.parents[1] / 'docs/hardening'
PACKAGE = DOCS / 'release-candidate-i/evidence'
RC2_PACKAGE = DOCS / 'release-candidate-ii/evidence'


class EvidenceVerificationTest(unittest.TestCase):
    def verify(self, change=None, refresh_checksum=False, candidate='rc1', package=PACKAGE, arguments=()):
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            evidence = directory / 'evidence'
            shutil.copytree(package, evidence)
            if change:
                change(evidence)
            if refresh_checksum:
                files = sorted(p for p in evidence.rglob('*') if p.is_file() and p.name != 'SHA256SUMS')
                (evidence / 'SHA256SUMS').write_text(''.join(
                    f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.relative_to(evidence).as_posix()}\n'
                    for p in files
                ))
            completed = subprocess.run(
                [sys.executable, str(SCRIPT), '--candidate', candidate, '--evidence-dir', str(evidence), *arguments],
                cwd=directory, capture_output=True, text=True, check=False,
            )
            return completed.returncode, json.loads(completed.stdout)

    def test_missing_tools_leave_gate_blocked(self):
        status, result = self.verify()
        self.assertEqual(status, 2, result)
        self.assertEqual(result['checks']['mixed_ledger_replay'], 'PASS')
        self.assertEqual(result['checks']['independent_mldsa'], 'BLOCKED')
        self.assertEqual(result['checks']['binary'], 'BLOCKED')

    def test_changed_bytes_rejected(self):
        status, result = self.verify(lambda path: (path / 'classical/block-00000000.json').write_text('{}'))
        self.assertEqual(status, 1, result)
        self.assertIn('checksum mismatch', result['reason'])

    def test_incomplete_history_rejected_after_rehash(self):
        status, result = self.verify(lambda path: (path / 'mixed/block-00000000.json').unlink(), True)
        self.assertEqual(status, 1, result)
        self.assertIn('incomplete', result['reason'])

    def test_inconsistent_operator_rejected_after_rehash(self):
        def change(path):
            record = path / 'operator-b.json'
            data = json.loads(record.read_text())
            data['utxo_count'] += 1
            record.write_text(json.dumps(data))

        status, result = self.verify(change, True)
        self.assertEqual(status, 1, result)
        self.assertIn('UTXO count mismatch', result['reason'])

    def test_agreeing_operators_must_match_replayed_state(self):
        for field in ('coinbase_paid', 'difficulty'):
            def change(path):
                for name in ('operator-a.json', 'operator-b.json'):
                    record = path / name
                    data = json.loads(record.read_text())
                    data[field] += 1
                    record.write_text(json.dumps(data))

            with self.subTest(field=field):
                status, result = self.verify(change, True)
                self.assertEqual(status, 1, result)
                self.assertIn(f'operator state does not match fixture: {field}', result['reason'])

    def test_diagnostic_summary_must_match_replay(self):
        def change(path):
            record = path / 'classical/diagnostic.json'
            data = json.loads(record.read_text())
            data['coinbase_paid'] += 1
            record.write_text(json.dumps(data))

        status, result = self.verify(change, True)
        self.assertEqual(status, 1, result)
        self.assertIn('node diagnostic mismatch: coinbase_paid', result['reason'])


    def test_rc2_rejects_rc1_package(self):
        status, result = self.verify(candidate='rc2')
        self.assertEqual(status, 1, result)
        self.assertIn('inventory identity mismatch', result['reason'])

    def test_rc2_rejects_wrong_binary(self):
        status, result = self.verify(candidate='rc2', package=RC2_PACKAGE,
                                     arguments=('--binary', sys.executable))
        self.assertEqual(status, 1, result)
        self.assertIn('candidate binary mismatch', result['reason'])

    def test_rc2_rejects_incomplete_fixture_after_rehash(self):
        status, result = self.verify(lambda path: (path / 'mixed/block-00000000.json').unlink(),
                                     True, candidate='rc2', package=RC2_PACKAGE)
        self.assertEqual(status, 1, result)
        self.assertIn('inventory identity mismatch', result['reason'])

    def test_rc2_rejects_rehashed_qualification(self):
        def change(path):
            manifest = path / 'qualification.json'
            data = json.loads(manifest.read_text())
            data['substitute_peer']['independent_mldsa']['inputs'] -= 1
            manifest.write_text(json.dumps(data))

        status, result = self.verify(change, True, candidate='rc2', package=RC2_PACKAGE)
        self.assertEqual(status, 1, result)
        self.assertIn('inventory identity mismatch', result['reason'])


if __name__ == '__main__':
    unittest.main()
