#!/usr/bin/env python3
"""Focused regressions for the CLI-01 checker itself."""

import errno
import os
import runpy
import stat
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

CHECKER = runpy.run_path(str(Path(__file__).with_name("check-native-cli.py")))


class CheckerTests(unittest.TestCase):
    def test_explicit_target_is_independent_of_interpreter_architecture(self):
        with patch("platform.machine", return_value="x86_64"):
            self.assertEqual(
                CHECKER["expected_identity"]("darwin/arm64"),
                b'{"version":"4.0.0-dev","stage":"foundation","os":"darwin","arch":"arm64"}\n',
            )

    def test_posix_unicode_argv_survives_ascii_filesystem_encoding(self):
        text = "日本語 📚"
        argv = CHECKER["process_argv"]("skelepress", ["info", text], posix=True)
        # Model the parent interpreter's POSIX conversion of str argv values.
        wire = [arg if isinstance(arg, bytes) else arg.encode("ascii") for arg in argv]
        self.assertEqual(wire, [b"skelepress", b"info", text.encode("utf-8")])

    def test_windows_argv_keeps_strings(self):
        args = ["info", "日本語 📚"]
        self.assertEqual(CHECKER["process_argv"]("skelepress.exe", args, posix=False),
                         ["skelepress.exe", *args])

    def test_snapshot_detects_names_types_and_contents(self):
        snapshot = CHECKER["filesystem_snapshot"]
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            item = root / "chapter one.md"
            item.write_bytes(b"first")
            original = snapshot(root)
            item.write_bytes(b"other")
            self.assertNotEqual(snapshot(root), original)
            item.write_bytes(b"first")
            item.rename(root / "renamed.md")
            self.assertNotEqual(snapshot(root), original)
            (root / "renamed.md").unlink()
            item.mkdir()
            self.assertNotEqual(snapshot(root), original)

    def assert_permission_mutation_detected(self, root, item):
        snapshot = CHECKER["filesystem_snapshot"]
        mode = stat.S_IMODE(item.stat().st_mode)
        original = snapshot(root)
        reason = "chmod left the fixture mode unchanged"
        try:
            item.chmod(mode ^ stat.S_IXUSR)
        except OSError as exc:
            if exc.errno not in (errno.EACCES, errno.EPERM, errno.ENOSYS, errno.ENOTSUP, errno.EOPNOTSUPP):
                raise
            reason = f"fixture chmod unavailable: {exc}"
        if stat.S_IMODE(item.stat().st_mode) == mode:
            self.skipTest(reason)
        self.assertEqual(item.read_bytes(), b"unchanged")
        self.assertNotEqual(snapshot(root), original)

    @unittest.skipUnless(os.name == "posix", "meaningful POSIX permission bits required")
    def test_snapshot_detects_permission_only_change(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            item = root / "chapter one.md"
            item.write_bytes(b"unchanged")
            self.assert_permission_mutation_detected(root, item)

    def test_permission_control_skips_unavailable_mode_change(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            item = root / "chapter one.md"
            item.write_bytes(b"unchanged")
            for error, reason in ((None, "chmod left the fixture mode unchanged"),
                                  (OSError(errno.ENOTSUP, "not supported"), "fixture chmod unavailable")):
                chmod = patch.object(Path, "chmod", side_effect=error)
                with self.subTest(reason=reason), chmod, self.assertRaisesRegex(unittest.SkipTest, reason):
                    self.assert_permission_mutation_detected(root, item)

    def test_permission_control_propagates_unexpected_errors(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            item = root / "chapter one.md"
            item.write_bytes(b"unchanged")
            chmod = patch.object(Path, "chmod", side_effect=OSError(errno.EIO, "I/O failure"))
            with chmod, self.assertRaisesRegex(OSError, "I/O failure"):
                self.assert_permission_mutation_detected(root, item)

    def test_snapshot_records_link_target_without_following_it(self):
        snapshot = CHECKER["filesystem_snapshot"]
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp) / "fixture"
            root.mkdir()
            outside = Path(temp) / "outside"
            outside.write_bytes(b"first")
            link = root / "chapter link.md"
            try:
                link.symlink_to("../outside")
            except (NotImplementedError, OSError) as exc:
                self.skipTest(f"symlinks unavailable: {exc}")
            original = snapshot(root)
            outside.write_bytes(b"other")
            self.assertEqual(snapshot(root), original)
            link.unlink()
            link.symlink_to("../missing")
            self.assertNotEqual(snapshot(root), original)


if __name__ == "__main__":
    unittest.main()
