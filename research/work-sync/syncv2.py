"""Independent encoder for one version-2 sync request frame.

This file does not import the Go node. The byte string is the interoperability
vector for docs/protocol/SYNC_V2.md.
"""

import struct
import unittest

VECTOR = (
    "0000007701011111111111111111111111111111111111111111111111111111"
    "1111111111110100000000000000002222222222222222222222222222222222"
    "2222222222222222222222222222220000000000000000000000000000000000"
    "000000000000000000000000000000000000000000004001000000"
)


def encode_request() -> bytes:
    network = b"\x11" * 32
    block_hash = b"\x22" * 32
    resume = b"\x00" * 32
    body = bytes([1, 1]) + network + bytes([1])
    body += struct.pack(">Q", 0) + block_hash + resume
    body += struct.pack(">QI", 64, 16 << 20)
    return struct.pack(">I", len(body)) + body


class SyncV2VectorTest(unittest.TestCase):
    def test_request_vector(self) -> None:
        self.assertEqual(encode_request().hex(), VECTOR)


if __name__ == "__main__":
    unittest.main()
