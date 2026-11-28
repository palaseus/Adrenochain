import contextlib
import io
import json
from pathlib import Path
import shutil
import tempfile
import unittest

import v2hist as ref


class NativeV2ReplayTest(unittest.TestCase):
    def test_diagnostic_agreement_checks_reported_fields(self):
        fixture = (Path(__file__).resolve().parents[2]
                   / "docs/hardening/release-candidate-ii/evidence/mixed")
        genesis = json.loads((fixture / "block-00000000.json").read_text())
        genesis_tx = ref.parse_tx(bytes.fromhex(genesis["transaction_details"][0]["canonical_hex"]))
        script = genesis_tx["outputs"][0]["script"]
        diagnostic = json.loads((fixture / "diagnostic.json").read_text())
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            for block in fixture.glob("block-*.json"):
                shutil.copyfile(block, directory / block.name)
            path = directory / "diagnostic.json"
            path.write_text(json.dumps(diagnostic))
            with contextlib.redirect_stdout(io.StringIO()) as output:
                self.assertEqual(ref.replay(directory, script), 0, output.getvalue())

            for field, wrong in (("height", 0), ("network", "0" * 64), ("utxo_count", 0),
                                 ("coinbase_paid", 0), ("difficulty", 0), ("outstanding", True)):
                with self.subTest(field=field):
                    path.write_text(json.dumps(dict(diagnostic, **{field: wrong})))
                    with contextlib.redirect_stdout(io.StringIO()) as output:
                        self.assertEqual(ref.replay(directory, script), 1, output.getvalue())
                    self.assertIn("STATE_DIGEST_OK", output.getvalue().splitlines())
                    self.assertIn(f"NOTE node diagnostic mismatch: {field}", output.getvalue().splitlines())

            path.write_text("null")
            with self.assertRaisesRegex(ValueError, "diagnostic must be a JSON object"):
                ref.replay(directory, script)

    def test_replay_across_first_retarget(self):
        script = ref.LOCK + ref.u16(1) + bytes(range(20))
        network = "cc4fbce6d50a8ffeaefb1966c72d0eda31338dce3acd0b327a14d8c7dc31627c"
        interval = 2016
        previous = network
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            for height in range(interval + 2):
                reward = ref.GENESIS_ALLOCATION if height == 0 else ref.INITIAL_SUBSIDY
                raw = (ref.lp(ref.DOMAIN_TX) + ref.u32(1) + ref.u64(height) + ref.u64(0)
                       + ref.u64(0) + ref.u64(1) + b"\x01" + ref.u64(reward) + ref.lp(script))
                leaf = ref.sha256(raw).hex()
                view = {
                    "version": 1, "height": height, "unix": ref.GENESIS_UNIX + 6 * (0 if height == 1 else height),
                    "previous": previous, "network": network, "merkle": leaf,
                    "difficulty": 1 if height < interval else 2, "nonce": 0,
                    "transaction_details": [{"index": 0, "canonical_hex": raw.hex(), "envelope": leaf}],
                }
                digest = ref.sha256(ref.header_bytes(view))
                if height:
                    while not ref.pow_met(digest, view["difficulty"]):
                        view["nonce"] += 1
                        digest = ref.sha256(ref.header_bytes(view))
                view["hash"] = previous = digest.hex()
                (directory / f"block-{height:08d}.json").write_text(json.dumps(view))

            with contextlib.redirect_stdout(io.StringIO()) as output:
                self.assertEqual(ref.replay(directory, script), 0, output.getvalue())
            lines = output.getvalue().splitlines()
            self.assertIn("DIFFICULTY_RETARGET_OK", lines)
            self.assertIn("HEADER_RULES_OK", lines)
            self.assertIn(f"WORK {2 * interval + 8}", lines)
            self.assertIn(f"OUTSTANDING {ref.GENESIS_ALLOCATION + (interval + 1) * ref.INITIAL_SUBSIDY}", lines)

            view["version"] = 2
            (directory / f"block-{interval + 1:08d}.json").write_text(json.dumps(view))
            with contextlib.redirect_stdout(io.StringIO()) as output:
                self.assertEqual(ref.replay(directory, script), 1)
            self.assertIn("HEADER_RULES_FAIL", output.getvalue().splitlines())

    def test_retarget_thresholds_and_limits(self):
        expected_seconds = (2016 - 1) * 12
        for elapsed, parent_difficulty, wanted in (
            (0, 2, 3), (expected_seconds // 2, 2, 3), (expected_seconds // 2 + 1, 2, 2),
            (expected_seconds * 2 - 1, 2, 2), (expected_seconds * 2, 2, 1),
            (expected_seconds * 2, 1, 1), (0, 256, 256),
        ):
            with self.subTest(elapsed=elapsed, parent_difficulty=parent_difficulty):
                parent = {"difficulty": parent_difficulty, "unix": ref.GENESIS_UNIX + elapsed}
                self.assertEqual(ref.expected_difficulty(parent, {"unix": ref.GENESIS_UNIX}), wanted)
                self.assertEqual(ref.expected_difficulty(parent), parent_difficulty)

    def test_envelope_requires_supported_version_and_outputs(self):
        prefix = ref.lp(ref.DOMAIN_TX)
        for version, message in ((2, "unsupported transaction"), (1, "output count")):
            with self.subTest(version=version), self.assertRaisesRegex(ValueError, message):
                ref.parse_tx(prefix + ref.u32(version) + bytes(32))

    def test_envelope_checks_typed_locks(self):
        prefix = ref.lp(ref.DOMAIN_TX) + ref.u32(1) + bytes(24) + ref.u64(1) + b"\x01"
        for kind, length, value, message in (
            (1, 19, 5, "lock length"), (5, 32, 0, "output type"), (2, 32, 1, "nonzero data output"),
        ):
            with self.subTest(kind=kind), self.assertRaisesRegex(ValueError, message):
                script = ref.LOCK + ref.u16(kind) + bytes(length)
                ref.parse_tx(prefix + ref.u64(value) + ref.lp(script))


if __name__ == "__main__":
    unittest.main()
