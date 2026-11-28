"""Run the independent public C verifier on committed and mutated inputs."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

CONTEXT = b'adrenochain-auth-v1'


def check(binary, export):
    raw = export.read_bytes()
    evidence = json.loads(raw)
    if evidence.get('format') != 'adrenochain-mldsa65-inputs-v1' or not evidence.get('inputs'):
        raise ValueError('missing committed ML-DSA inputs')
    binary = str(Path(binary).resolve())
    for index, row in enumerate(evidence['inputs']):
        context, key, signature, message = (
            bytes.fromhex(row[field])
            for field in ('context_hex', 'public_key_hex', 'signature_hex', 'message_hex')
        )
        if context != CONTEXT or (len(key), len(signature), len(message)) != (1952, 3309, 32):
            raise ValueError(f'invalid committed input {index}')
        canonical = [context, key, signature, message]
        for modified in range(-1, len(canonical)):
            fields = canonical.copy()
            if modified >= 0:
                value = fields[modified]
                fields[modified] = bytes([value[0] ^ 1]) + value[1:]
            data = bytes([len(fields[0])]) + b''.join(fields)
            expected = 0 if modified == -1 else 1
            actual = subprocess.run([binary], input=data, timeout=5, check=False).returncode
            if actual != expected:
                raise ValueError(f'ML-DSA input {index}, mutation {modified}: exit {actual}, expected {expected}')
    for malformed in (data[:-1], data + b'\x00'):
        if subprocess.run([binary], input=malformed, timeout=5, check=False).returncode != 2:
            raise ValueError('verifier did not reject malformed framing')
    return {
        'status': 'PASS', 'inputs': len(evidence['inputs']), 'cases': 5 * len(evidence['inputs']),
        'malformed_cases': 2, 'verifier_sha256': hashlib.sha256(Path(binary).read_bytes()).hexdigest(),
        'export_sha256': hashlib.sha256(raw).hexdigest(),
    }


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('binary', type=Path)
    parser.add_argument('export', type=Path)
    args = parser.parse_args()
    print(json.dumps(check(args.binary, args.export), sort_keys=True))
