#!/usr/bin/env python3
"""Verify the RC I evidence fixtures and report each independently checked scope."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
PACKAGE = ROOT / 'docs/hardening/release-candidate-i/evidence'
COMMIT = '207b9d92260ba77eb228539a83e70e5a9c22fe21'
TREE = '0995ac3712a447d6c56bd879aca82b10f1d2b426'
BINARY = 'ba764c47a61266fc4805dfb0a70fd9017d27597c6aae289aa690c145a6c37b64'
SOURCE_INVENTORY = '0d39978d0ea3a17c6ccfd644962db5e221d058d5a92745a5f8538d6c15403994'
VERIFIER = '74b9208f67d7fa0a7ed5b176750c08152d3edcb350adf5d901989fa460accd29'


def sha256(path):
    with path.open('rb') as source:
        return hashlib.file_digest(source, 'sha256').hexdigest()


def run(*args):
    completed = subprocess.run(args, cwd=ROOT, text=True, capture_output=True, timeout=120)
    if completed.returncode:
        raise ValueError(f'{Path(args[0]).name} exit {completed.returncode}: '
                         f'{completed.stdout[-600:]} {completed.stderr[-600:]}')
    return completed.stdout.strip()


def strict_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError('duplicate JSON field: ' + key)
        result[key] = value
    return result


def reject_constant(value):
    raise ValueError('invalid JSON constant: ' + value)


def record(path):
    value = json.loads(path.read_text(), object_pairs_hook=strict_object,
                       parse_constant=reject_constant)
    if not isinstance(value, dict):
        raise ValueError(f'expected JSON object in {path.name}')
    return value


def verify_inventory(package):
    actual = {p.relative_to(package).as_posix() for p in package.rglob('*') if p.is_file()}
    entries = set()
    for line in (package / 'SHA256SUMS').read_text().splitlines():
        match = re.fullmatch(r'([a-f0-9]{64})  ([a-z0-9_.-]+(?:/[a-z0-9_.-]+)*)', line)
        if not match:
            raise ValueError('malformed checksum line')
        expected, name = match.groups()
        if name in entries or any(part in ('.', '..') for part in name.split('/')):
            raise ValueError('unsafe or duplicate checksum path')
        path = package / name
        if name not in actual or not path.resolve().is_relative_to(package) or path.is_symlink():
            raise ValueError(f'invalid evidence file {name}')
        if sha256(path) != expected:
            raise ValueError(f'checksum mismatch in {name}')
        entries.add(name)
    if entries | {'SHA256SUMS'} != actual or 'SHA256SUMS' in entries:
        raise ValueError('evidence inventory mismatch')


def python(script, *args):
    return run(sys.executable, str(ROOT / script), *(str(arg) for arg in args))


def check_fixture(package, name, configuration, extra=()):
    directory = package / name
    diagnostic = record(directory / 'diagnostic.json')
    height = configuration['height']
    if type(height) is not int or height < 1 or height > 1000:
        raise ValueError('invalid fixture height')
    files = {f'block-{i:08d}.json' for i in range(height + 1)}
    if {path.name for path in directory.glob('block-*.json')} != files:
        raise ValueError(f'incomplete or unexpected block files for {name}')
    if any(diagnostic.get(field) != configuration[field] for field in (
        'height', 'network', 'tip', 'work', 'state_digest', 'outstanding', 'utxo_count'
    )):
        raise ValueError(f'inconsistent final state for {name}')
    for index in range(height + 1):
        block = record(directory / f'block-{index:08d}.json')
        if block.get('height') != index or block.get('canonical') is not True:
            raise ValueError(f'invalid canonical block view for {name}')
    if diagnostic.get('publication_reopen_required') is not False:
        raise ValueError(f'publication health requires reopening in {name}')
    genesis = record(directory / 'block-00000000.json')
    if genesis.get('hash') != configuration['genesis']:
        raise ValueError(f'genesis mismatch for {name}')
    lines = python('tools/protocolref/v2hist.py', directory,
                   configuration['genesis_script'], *extra).splitlines()
    required = {'ENCODING_OK', 'GENESIS_IDENTITY_OK', 'POW_OK', 'MONETARY_REPLAY_OK',
                'STATE_DIGEST_OK', 'NODE_AGREEMENT_OK', 'CLASSICAL_AUTH_OK'}
    if not required.issubset(lines):
        raise ValueError(f'missing replay checks for {name}')
    return lines


def check_operators(package, configuration, names):
    strict = python('scripts/operator-evidence.py', 'qualify', '--count', len(names),
                    '--binary-sha256', BINARY, '--network', configuration['network'],
                    '--genesis', configuration['genesis'], '--consensus-profile', 'native-v2',
                    '--release', 'unreleased', *(package / name for name in names))
    agreement = json.loads(strict)
    if agreement['status'] != 'PASS' or agreement['tip'] != configuration['tip']:
        raise ValueError('operator records do not match fixture')
    for name in names:
        node = record(package / name)
        if any(node[field] != configuration[field] for field in
               ('height', 'work', 'outstanding', 'state_digest', 'utxo_count')):
            raise ValueError('operator state does not match fixture')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--evidence-dir', type=Path, default=PACKAGE)
    parser.add_argument('--binary', type=Path)
    parser.add_argument('--verify65', type=Path, help='separately acquired, pinned verifier')
    args = parser.parse_args()
    package = args.evidence_dir.resolve()
    result = {'status': 'FAIL', 'checks': {}, 'candidate': COMMIT}
    checks = result['checks']
    try:
        verify_inventory(package)
        checks['inventory'] = 'PASS'
        manifest = record(package / 'manifest.json')
        if manifest['candidate'] != {'commit': COMMIT, 'tree': TREE, 'binary_sha256': BINARY}:
            raise ValueError('candidate manifest mismatch')
        if run('git', 'rev-parse', f'{COMMIT}^{{tree}}') != TREE:
            raise ValueError('candidate Git tree mismatch')
        if sha256(package / 'implementation-files.sha256') != SOURCE_INVENTORY:
            raise ValueError('frozen implementation inventory mismatch')
        checks['source_identity'] = 'PASS'
        for filename in ('go.mod', 'go.sum'):
            frozen = subprocess.check_output(['git', 'show', f'{COMMIT}:{filename}'], cwd=ROOT, timeout=30)
            expected = manifest['dependency_files'][filename]
            if hashlib.sha256(frozen).hexdigest() != expected:
                raise ValueError(f'dependency checksum mismatch for {filename}')
        checks['dependency_manifest'] = 'PASS'
        if args.binary and sha256(args.binary) != BINARY:
            raise ValueError('candidate binary mismatch')
        checks['binary'] = 'PASS' if args.binary else 'BLOCKED'
        checklist = set(python('tools/protocolref/auth_message.py').splitlines())
        if not {'MESSAGE_EXTRACTION_OK', 'DOC_COMMIT_FIXTURE_OK'}.issubset(checklist):
            raise ValueError('authorization or document digest vector missing')
        checks['digest_vectors'] = 'PASS'
        local = manifest['fixtures']['classical']
        result['classical_replay'] = check_fixture(package, 'classical', local)
        checks['classical_replay'] = 'PASS'
        check_operators(package, local, ('operator-a.json', 'operator-b.json'))
        checks['local_operator_comparison'] = 'PASS'
        with tempfile.TemporaryDirectory(prefix='adreno-rc1-check-') as temporary:
            export = Path(temporary) / 'inputs.json'
            mixed = manifest['fixtures']['mixed']
            result['mixed_replay'] = check_fixture(package, 'mixed', mixed, (export,))
            exported = record(export)
            if len(exported['inputs']) != mixed['pq_inputs']:
                raise ValueError('unexpected number of committed PQ inputs')
            suites = sorted({row['suite'] for row in exported['inputs']})
            if suites != ['hybrid-and', 'mldsa65'] or suites != mixed['pq_suites']:
                raise ValueError('missing or unexpected PQ suite')
            if 'HYBRID_SECP_OK' not in result['mixed_replay']:
                raise ValueError('hybrid classical verification missing')
            checks['mixed_ledger_replay'] = 'PASS'
            check_operators(package, mixed, tuple(f'mixed-operator-{i}.json' for i in range(1, 4)))
            checks['mixed_loopback_comparison'] = 'PASS'
            proof = python('tools/protocolref/v2proof.py', package / 'mixed', package / 'document.txt',
                           mixed['document_salt'], mixed['document_envelope'])
            if not {'DOC_COMMIT_OK', 'MERKLE_INCLUSION_OK', 'CANONICAL_MEMBER_OK',
                    'NEG_DOCUMENT_REJECTED'}.issubset(proof.splitlines()):
                raise ValueError('document commitment proof checks missing')
            checks['document_inclusion'] = 'PASS'
            checks['independent_mldsa'] = 'BLOCKED'
            if args.verify65:
                if sha256(args.verify65) != VERIFIER:
                    raise ValueError('independent verifier identity mismatch')
                proof = python('tools/protocolref/verify_exported_mldsa.py', args.verify65,
                               export, Path(temporary) / 'verified')
                if json.loads(proof)['status'] != 'PASS':
                    raise ValueError('independent verifier failed')
                checks['independent_mldsa'] = 'PASS'
        result['status'] = 'PASS' if all(status == 'PASS' for status in checks.values()) else 'BLOCKED'
    except (OSError, ValueError, TypeError, KeyError, subprocess.SubprocessError) as error:
        result['reason'] = str(error)
    print(json.dumps(result, indent=2, sort_keys=True))
    return {'PASS': 0, 'FAIL': 1, 'BLOCKED': 2}[result['status']]


if __name__ == '__main__':
    sys.exit(main())
