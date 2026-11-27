#!/usr/bin/env python3
"""Verify committed-input exports with the separately built verify65 binary."""
import hashlib
import json
import subprocess
import sys
from pathlib import Path

CONTEXT = b"adrenochain-auth-v1"

def main():
    if len(sys.argv) != 4:
        return 2
    binary, export, dest = (Path(p).resolve() for p in sys.argv[1:])
    raw = export.read_bytes()
    record = json.loads(raw)
    if record.get("format") != "adrenochain-mldsa65-inputs-v1" or not record.get("inputs"):
        raise ValueError("missing committed PQ evidence")
    dest.mkdir()
    cases = []

    def case(ident, expect, pk, sig, msg, ctx):
        paths = [dest / f"{ident}.{ext}" for ext in ("pk", "sig", "msg")]
        for path, value in zip(paths, (pk, sig, msg), strict=True):
            path.write_bytes(value)
        cases.append("\t".join([expect, ident, *(str(path) for path in paths), ctx.hex()]))

    def flip(raw):
        return bytes([raw[0] ^ 1]) + raw[1:]

    for i, row in enumerate(record["inputs"]):
        pk, sig, msg, ctx = [bytes.fromhex(row[key]) for key in
                            ("public_key_hex", "signature_hex", "message_hex", "context_hex")]
        if (len(pk), len(sig), len(msg), ctx) != (1952, 3309, 32, CONTEXT):
            raise ValueError(f"invalid material row {i}")
        case(f"row-{i}", "accept", pk, sig, msg, ctx)
        case(f"row-{i}-sig", "reject", pk, flip(sig), msg, ctx)
        case(f"row-{i}-key", "reject", flip(pk), sig, msg, ctx)
        case(f"row-{i}-msg", "reject", pk, sig, flip(msg), ctx)
        case(f"row-{i}-ctx", "reject", pk, sig, msg, flip(ctx))
    tsv = dest / "cases.tsv"
    tsv.write_text("\n".join(cases) + "\n")
    proc = subprocess.run([str(binary), str(tsv)], capture_output=True, text=True, timeout=60)
    (dest / "verify.log").write_text(proc.stdout + proc.stderr)
    confirmed = proc.returncode == 0 and f"MLDSA_NATIVE_VERIFY_OK cases={len(cases)}" in proc.stdout.splitlines()
    result = {
        "status": "PASS" if confirmed else "FAIL",
        "exit": proc.returncode,
        "inputs": len(record["inputs"]),
        "cases": len(cases),
        "tip": record["tip"],
        "export_sha256": hashlib.sha256(raw).hexdigest(),
        "verifier_sha256": hashlib.sha256(binary.read_bytes()).hexdigest(),
    }
    (dest / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))
    return 0 if confirmed else 1

if __name__ == "__main__":
    sys.exit(main())
