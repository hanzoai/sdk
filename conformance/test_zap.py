"""Socket-free verification of the byte vectors shared across SDKs."""

import unittest

from runner import FIXTURES_DIR, zap_example


class ZapFixture(unittest.TestCase):
    def test_subscription(self):
        canonical = bytes.fromhex((FIXTURES_DIR / "zap-subscribe.hex").read_text())
        response = bytes.fromhex((FIXTURES_DIR / "zap-stream.hex").read_text())
        self.assertEqual(zap_example(canonical), response)
        request = bytearray(canonical)
        request[20:24] = (32769).to_bytes(4, "little")
        request[45:49] = (99).to_bytes(4, "little")
        wire = zap_example(request)
        for index, status in enumerate((200, 200, 200, 204)):
            size = int.from_bytes(wire[:4], "little")
            frame, wire = wire[4:4 + size], wire[4 + size:]
            self.assertEqual(frame[:4], b"ZAP\0")
            self.assertEqual(int.from_bytes(frame[12:16], "little"), size)
            self.assertEqual(int.from_bytes(frame[16:20], "little"), status)
            self.assertEqual(frame[20:24], request[20:24])
            if index in (0, 3):
                self.assertEqual(size, 36)
                continue
            self.assertEqual(frame[36:41], b"\x13\0\0\0\1")
            self.assertEqual(frame[41:49], bytes(8))
            self.assertEqual(frame[49:53], request[45:49])
            self.assertEqual(frame[53:71], b"\x10\0leaderboard.feed")
            self.assertEqual(int.from_bytes(frame[71:75], "little"), len(frame) - 75)
            self.assertEqual(int.from_bytes(frame[75:83], "little"), (9007199254740995, 123)[index - 1])
            self.assertIn(("Z…k", "N…x")[index - 1].encode(), frame)
        self.assertFalse(wire)

    def test_reject_invalid(self):
        req = bytes.fromhex((FIXTURES_DIR / "zap-subscribe.hex").read_text())
        for bad in (req[:-1], req + b"x", req[:20] + bytes(4) + req[24:],
                    req[:45] + bytes(4) + req[49:], req[:-1] + b"x", b"{}"):
            with self.assertRaises(ValueError):
                zap_example(bad)


if __name__ == "__main__":
    unittest.main()
