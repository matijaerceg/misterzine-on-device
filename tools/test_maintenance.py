"""Exercise removal against isolated card fixtures, never the real card."""
import importlib.util
import os
from unittest import mock
from pathlib import Path
import subprocess
import tempfile
import unittest
import zipfile

spec = importlib.util.spec_from_file_location("maintenance", Path(__file__).resolve().parents[1] / "deploy/maintenance.py")
maintenance = importlib.util.module_from_spec(spec)
spec.loader.exec_module(maintenance)


class RemovalTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix="mz-removal-")
        self.addCleanup(self.tmp.cleanup)
        self.card = Path(self.tmp.name).resolve()
        self.app = self.card / "misterzine"
        self.app.mkdir()
        self.proc = self.card / "proc"
        self.proc.mkdir()
        self.archive = self.card / "Scripts/.config/downloader/downloader_latest.zip"
        self.archive.parent.mkdir(parents=True)
        with zipfile.ZipFile(self.archive, "w") as z:
            z.writestr("downloader/main.py", "parser.add_argument('--uninstall')")
        self.startup = self.card / "linux/user-startup.sh"
        self.startup.parent.mkdir()
        self.other_hook = b"#!/bin/sh\n# another service\n/usr/bin/fan start\n"
        self.startup.write_bytes(self.other_hook + b"# misterzine\n" + maintenance.STARTUP_LINE.encode() + b"\n")
        for name in ("favorites.json", "favorites.json.bad", "settings.json", "state.json"):
            (self.app / name).write_bytes(("original " + name).encode())
        (self.app / "shots").mkdir()
        (self.app / "shots/a.png").write_bytes(b"cached picture")
        (self.app / "unlocks").mkdir()
        (self.app / "unlocks/code.receipt").write_bytes(b"unlocked\n")
        (self.app / "beta-unlocks").mkdir()
        (self.app / "beta-unlocks/arcade-1-0123.receipt").write_bytes(b"unlocked\n")
        (self.app / "misterzine").write_bytes(b"binary")
        (self.card / "unrelated.txt").write_bytes(b"keep")
        # the main-menu entry, and one still under its old name
        for name in ("MisterZine Arcade.mgl", "MisterZine Arcade BETA.mgl", "MisterZine.mgl"):
            (self.card / name).write_bytes(b"<mistergamedescription/>")
        self.calls = []

    def downloader(self, args, **kwargs):
        self.calls.append(args)
        self.assertEqual(args[-2:], ["--uninstall", "misterzine"])
        self.assertEqual(Path(args[1]), self.archive)
        (self.app / "misterzine").unlink()
        return subprocess.CompletedProcess(args, 0)

    def test_keep_preserves_originals_and_recovery_files(self):
        maintenance.uninstall(self.card, True, run=self.downloader, proc_root=self.proc)
        self.assertEqual(sorted(p.name for p in self.app.iterdir()),
                         ["beta-unlocks", "favorites.json", "favorites.json.bad", "settings.json", "state.json", "unlocks"])
        self.assertEqual((self.app / "beta-unlocks/arcade-1-0123.receipt").read_bytes(), b"unlocked\n")
        self.assertEqual((self.app / "favorites.json").read_bytes(), b"original favorites.json")
        self.assertEqual((self.app / "state.json").read_bytes(), b"original state.json")
        self.assertEqual(self.startup.read_bytes(), self.other_hook)
        self.assertEqual((self.card / "unrelated.txt").read_bytes(), b"keep")
        self.assertEqual(len(self.calls), 1)

    def test_remove_everything_stays_inside_app_directory(self):
        maintenance.uninstall(self.card, False, run=self.downloader, proc_root=self.proc)
        self.assertFalse(self.app.exists())
        self.assertFalse((self.card / "MisterZine.mgl").exists())
        self.assertFalse((self.card / "MisterZine Arcade.mgl").exists())
        self.assertFalse((self.card / "MisterZine Arcade BETA.mgl").exists())
        self.assertTrue(self.archive.exists())
        self.assertEqual((self.card / "unrelated.txt").read_bytes(), b"keep")

    def test_downloader_failure_preserves_all_local_data(self):
        with self.assertRaisesRegex(RuntimeError, "did not finish"):
            maintenance.uninstall(self.card, False,
                run=lambda *a, **k: subprocess.CompletedProcess(a, 22), proc_root=self.proc)
        self.assertTrue((self.app / "favorites.json").exists())
        self.assertTrue((self.app / "shots/a.png").exists())


    @unittest.skipUnless(os.name == "posix", "MiSTer directory locking")
    def test_quick_start_edits_round_trip_and_uninstall(self):
        path = self.card / "MiSTer.ini"
        for nl in (b"\r\n", b"\n"):
            for trailing in (b"", nl):
                original = nl.join((b"; custom comment", b"[MiSTer]", b"video_mode=6", b"[CVS2 Pinedra]", b"main=MiSTer_CVS2")) + trailing
                path.write_bytes(original)
                path.chmod(0o640)
                with mock.patch.object(maintenance.subprocess, "run", return_value=subprocess.CompletedProcess([], 0)):
                    self.assertTrue(maintenance.edit_quick_start(self.card, True))
                    self.assertFalse(maintenance.edit_quick_start(self.card, True))
                self.assertEqual(path.read_bytes(), original + nl + maintenance.QUICK_START.replace(b"\n", nl))
                self.assertTrue(maintenance.edit_quick_start(self.card, False))
                self.assertEqual(path.read_bytes(), original)
                self.assertEqual(path.stat().st_mode & 0o777, 0o640)
        path.write_bytes(original + nl + maintenance.QUICK_START.replace(b"\n", nl))
        maintenance.uninstall(self.card, True, run=self.downloader, proc_root=self.proc)
        self.assertEqual(path.read_bytes(), original)

    @unittest.skipUnless(os.name == "posix", "MiSTer directory locking")
    def test_quick_start_preserves_user_edits(self):
        path = self.card / "MiSTer.ini"
        original = b"[MiSTer]\nvideo_mode=6"
        for suffix, expected in [(b"[Other]\nmain=someone", b"\n[Other]\nmain=someone"),
                                 (b"vga_scaler=1\n", b"\n[MZQuickStart]\nvga_scaler=1\n")]:
            path.write_bytes(original + b"\n" + maintenance.QUICK_START + suffix)
            maintenance.edit_quick_start(self.card, False)
            self.assertEqual(path.read_bytes(), original + expected)
        edited = maintenance.QUICK_START.replace(b"main=misterzine", b"vga_scaler=1\nmain=misterzine")
        path.write_bytes(original + b"\n" + edited)
        maintenance.edit_quick_start(self.card, False)
        self.assertEqual(path.read_bytes(), original + b"\n[MZQuickStart]\nvga_scaler=1\n")
        user_owned = original + b"\n[MZQuickStart]\nmain=misterzine/menu-start.sh\n"
        path.write_bytes(user_owned)
        self.assertFalse(maintenance.edit_quick_start(self.card, False))
        self.assertEqual(path.read_bytes(), user_owned)

    @unittest.skipUnless(os.name == "posix", "MiSTer directory locking")
    def test_quick_start_enable_failures_keep_ini(self):
        path = self.card / "MiSTer.ini"
        original = b"[MiSTer]\nmain=MiSTer\n"
        path.write_bytes(original)
        with mock.patch.object(maintenance.subprocess, "run", return_value=subprocess.CompletedProcess([], 1, "unsupported")):
            with self.assertRaisesRegex(RuntimeError, "unsupported"):
                maintenance.edit_quick_start(self.card, True)
        self.assertEqual(path.read_bytes(), original)
        def external_edit(*args, **kwargs):
            path.write_bytes(original + b"; other installer\n")
            return subprocess.CompletedProcess([], 0)
        with mock.patch.object(maintenance.subprocess, "run", side_effect=external_edit):
            with self.assertRaisesRegex(RuntimeError, "changed during Setup"):
                maintenance.edit_quick_start(self.card, True)
        self.assertEqual(path.read_bytes(), original + b"; other installer\n")
        target = self.card / "outside.ini"
        path.rename(target)
        path.symlink_to(target)
        with self.assertRaisesRegex(RuntimeError, "regular"):
            maintenance.edit_quick_start(self.card, True)
        self.assertFalse(maintenance.edit_quick_start(self.card, False))
    def test_old_downloader_refused_before_changes(self):
        with zipfile.ZipFile(self.archive, "w") as z:
            z.writestr("downloader/main.py", "old version")
        original = self.startup.read_bytes()
        with self.assertRaisesRegex(RuntimeError, "too old"):
            maintenance.uninstall(self.card, False, run=self.downloader, proc_root=self.proc)
        self.assertEqual(self.startup.read_bytes(), original)
        self.assertFalse(self.calls)

    def test_active_app_or_updater_refused_before_changes(self):
        for args in ([str(self.app / "misterzine")], [str(self.app / "misterzine"), "update-worker"],
                     ["/bin/bash", "/media/fat/Scripts/update_all.sh"]):
            with self.subTest(args=args):
                proc = self.proc / "987654"
                proc.mkdir(exist_ok=True)
                (proc / "cmdline").write_bytes(b"\0".join(s.encode() for s in args) + b"\0")
                original = self.startup.read_bytes()
                with self.assertRaises(RuntimeError):
                    maintenance.uninstall(self.card, False, run=self.downloader, proc_root=self.proc)
                self.assertEqual(self.startup.read_bytes(), original)
                self.assertFalse(self.calls)

    def test_symlinked_install_refused(self):
        target = self.card / "elsewhere"
        self.app.rename(target)
        try:
            self.app.symlink_to(target, target_is_directory=True)
        except OSError:
            self.skipTest("symlinks unavailable")
        with self.assertRaisesRegex(RuntimeError, "redirects"):
            maintenance.uninstall(self.card, False, run=self.downloader, proc_root=self.proc)
        self.assertTrue((target / "favorites.json").exists())


if __name__ == "__main__":
    unittest.main()
