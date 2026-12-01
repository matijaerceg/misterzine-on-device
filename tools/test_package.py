import hashlib
import importlib.util
from pathlib import Path
import re
import tempfile
import unittest
import zipfile
import json
import subprocess
import os
from unittest import mock
from urllib.parse import unquote

from verify_package import verify

spec = importlib.util.spec_from_file_location("make_db", Path(__file__).with_name("make-db.py"))
make_db = importlib.util.module_from_spec(spec)
spec.loader.exec_module(make_db)


class PackageTest(unittest.TestCase):
    @unittest.skipUnless(os.name == "posix", "requires MiSTer's POSIX shell behavior")
    def test_scripts_launch_with_mister_shell_command(self):
        with tempfile.TemporaryDirectory(prefix="mz-scripts-") as tmp:
            root = Path(tmp)
            card, package = root / "card", root / "package"
            app = card / "misterzine"
            app.mkdir(parents=True)
            binary = app / "misterzine"
            binary.write_text('#!/bin/bash\nprintf "%s\\n" "$*" > "' + str(app / "setup-called") + '"\n')
            binary.chmod(0o700)
            (app / "maintenance.py").write_text(
                "from pathlib import Path\nPath(" + repr(str(app / "uninstall-called")) + ").touch()\n"
            )
            database = package / "misterzine.json.zip"
            make_db.build("v1.0.2-test", str(binary), str(database))
            with zipfile.ZipFile(database) as z:
                files = json.loads(z.read("misterzine.json"))["files"]
            for path, entry in files.items():
                if not path.startswith("Scripts/"):
                    continue
                target = card / path
                target.parent.mkdir(exist_ok=True)
                asset = unquote(entry["url"].rsplit("/", 1)[1])
                target.write_text((package / asset).read_text().replace("/media/fat", str(card)))
                target.chmod(0o700)
                # Main's MENU_SCRIPTS_FB command does not quote the script path.
                # Its final echo can mask a failed invocation with exit status 0.
                command = f"cd $(dirname {target})\n{target}\necho 'Press any key to continue'\n"
                result = subprocess.run(["bash", "-c", command], text=True, capture_output=True, timeout=5)
                if "Run" in path:
                    # No launch.sh on this card: the entry must say so, not hang or fail silently.
                    self.assertIn("MisterZine is missing", result.stdout, path + ": " + result.stderr)
                    continue
                marker = app / ("setup-called" if "Setup" in path else "uninstall-called")
                self.assertTrue(marker.exists(), path + ": " + result.stderr)
            self.assertEqual((app / "setup-called").read_text(), "launcher enable\n")

    @unittest.skipUnless(os.name == "posix", "MiSTer Scripts terminal")
    def test_setup_does_not_open_old_uninstaller_during_partial_update(self):
        import pty
        with tempfile.TemporaryDirectory() as tmp:
            card = Path(tmp)
            app = card / "misterzine"
            app.mkdir()
            binary = app / "misterzine"
            binary.write_text("#!/bin/sh\nexit 0\n")
            binary.chmod(0o755)
            setup = card / "Setup.sh"
            source = Path(__file__).resolve().parents[1] / "deploy/Scripts/MisterZine-Setup.sh"
            setup.write_text(source.read_text().replace("/media/fat", str(card)))
            marker = app / "operation"
            helper = app / "maintenance.py"
            # Older maintenance.py ignored argv and opened the uninstall UI.
            old = "from pathlib import Path\nif __name__ == '__main__':\n    Path(" + repr(str(marker)) + ").write_text('uninstall')\n"
            master, slave = pty.openpty()
            try:
                helper.write_text(old)
                subprocess.run(["bash", str(setup)], stdin=slave, capture_output=True, timeout=5, check=True)
                self.assertFalse(marker.exists(), "Setup entered the previous release's uninstall UI")
                helper.write_text("import sys\ndef setup_quick_start(card): pass\ndef main():\n    open(" + repr(str(marker)) + ", 'w').write(sys.argv[1])\n")
                subprocess.run(["bash", str(setup)], stdin=slave, capture_output=True, timeout=5, check=True)
                self.assertEqual(marker.read_text(), "setup-quick-start")
            finally:
                os.close(master)
                os.close(slave)

    def test_exact_assets_and_no_user_state(self):
        with tempfile.TemporaryDirectory(prefix="mz-package-") as tmp:
            directory = Path(tmp)
            binary = directory / "input"
            binary.write_bytes(b"device binary fixture")
            database = directory / "misterzine.json.zip"
            make_db.build("v1.0.0-rc.1", str(binary), str(database))
            verify(directory, "v1.0.0-rc.1")
            with zipfile.ZipFile(database) as z:
                paths = set(json.loads(z.read("misterzine.json"))["files"])
            self.assertIn("Scripts/MisterZine-Run.sh", paths)
            self.assertIn("Scripts/MisterZine-Setup.sh", paths)
            self.assertIn("Scripts/MisterZine-Uninstall.sh", paths)
            self.assertIn("misterzine/LICENSE-CATALOGUE", paths)
            self.assertIn("misterzine/SPLEEN-LICENSE", paths)
            self.assertIn("misterzine/SCIENTIFICA-LICENSE", paths)
            self.assertFalse(any(Path(p).name in ("debug.flag", "settings.json", "favorites.json", "state.json") for p in paths))
            (directory / "launch.sh").write_bytes(b"damaged download")
            with self.assertRaisesRegex(ValueError, "does not match"):
                verify(directory, "v1.0.0-rc.1")


class UnifiedPackageTest(unittest.TestCase):
    def test_beta_release_is_refused(self):
        with self.assertRaisesRegex(ValueError, "retired"):
            make_db.build("v1.2.3-beta.1", "unused", "unused")

    def test_official_package_keeps_private_licence(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            binary = root / "binary"
            binary.write_bytes(b"fixture")
            notice = root / "MEMBERS-LICENSE.txt"
            notice.write_text("Private extras licence")
            release = root / "release"
            with mock.patch.object(make_db, "MEMBERS_LICENSE", (str(notice), "MEMBERS-LICENSE.txt")):
                make_db.build("v1.2.3", binary, release / "misterzine.json.zip")
            verify(release, "v1.2.3")
            with zipfile.ZipFile(release / "misterzine.json.zip") as z:
                db = json.loads(z.read("misterzine.json"))
            self.assertIn("misterzine/MEMBERS-LICENSE.txt", db["files"])

if __name__ == "__main__":
    unittest.main()
