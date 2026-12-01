#!/usr/bin/env python3
"""Remove MisterZine through Downloader, then clean up its local data."""
import os
from pathlib import Path
import shutil
import signal
import subprocess
import sys
import tempfile
import time
import zipfile

STARTUP_LINE = "[[ -e /media/fat/misterzine/misterzine ]] && /media/fat/misterzine/misterzine launcher start"
# Kept with "Keep favorites and preferences"; beta-unlocks holds the Patreon
# beta's saved unlocks, so a reinstalled beta does not ask for its code again.
SAVED_FILES = ("favorites.json", "settings.json", "state.json", "beta-unlocks", "unlocks")
UPDATERS = {
    "update.sh", "update_all.sh", "update_all.pyz", "downloader.sh",
    "downloader_bin", "downloader_latest.zip", "ua_downloader_bin",
    "ua_downloader_dd.pyz", "ua_downloader_latest.zip",
}


def checked_app_directory(card):
    card = Path(card).resolve(strict=True)
    app = card / "misterzine"
    if app.is_symlink() or app.resolve() != app or not app.is_dir():
        raise RuntimeError("The MisterZine folder is missing or redirects elsewhere.")
    return card, app


def downloader_archive(card):
    archive = card / "Scripts/.config/downloader/downloader_latest.zip"
    try:
        with zipfile.ZipFile(archive) as z:
            source = z.read("downloader/main.py")
    except (OSError, KeyError, zipfile.BadZipFile) as exc:
        raise RuntimeError("Run a current Downloader once before uninstalling MisterZine.") from exc
    if b"'--uninstall'" not in source and b'"--uninstall"' not in source:
        raise RuntimeError("This Downloader is too old to uninstall. Update Downloader first.")
    return archive


def cmdline(proc):
    try:
        return (proc / "cmdline").read_bytes().rstrip(b"\0").split(b"\0")
    except FileNotFoundError:
        return []


def idle_watchers(app, proc_root=Path("/proc")):
    watchers = []
    for proc in proc_root.iterdir():
        if not proc.name.isdigit() or int(proc.name) == os.getpid():
            continue
        args = cmdline(proc)
        if not args or not args[0]:
            continue
        words = [os.fsdecode(arg) for arg in args]
        if words[0] == str(app / "misterzine"):
            if words[1:] == ["launcher", "watch"]:
                watchers.append((proc, args))
            else:
                raise RuntimeError("Quit MisterZine and wait for any update to finish, then try again.")
        if any(Path(word).name in UPDATERS for word in words):
            raise RuntimeError("An updater is running. Let it finish, then try again.")
    return watchers


# The preceding newline belongs to our block, including on cards whose last
# line had no newline. Removal preserves those original bytes.
QUICK_START = b"; MisterZine fast menu start\n[MZQuickStart]\nmain=misterzine/menu-start.sh\n; End MisterZine fast menu start\n"


def edit_quick_start(card, enable):
    card = Path(card)
    ini = card / "MiSTer.ini"
    if not enable and (ini.is_symlink() or not ini.is_file()):
        return False
    if not enable and b"; MisterZine fast menu start" not in ini.read_bytes():
        return False
    import fcntl
    # Our Setup, launcher-disable, and uninstall all edit under the same lock.
    # Lock the directory because atomic replacement changes the INI's inode.
    directory = os.open(card, os.O_RDONLY | os.O_DIRECTORY)
    try:
        fcntl.flock(directory, fcntl.LOCK_EX)
        if ini.is_symlink() or not ini.is_file():
            raise RuntimeError("Fast start needs a regular MiSTer.ini on the card.")
        original = ini.read_bytes()
        eol = b"\r\n" if b"\r\n" in original else b"\n"
        # The card may have changed its preferred line endings since Setup.
        for newline in (b"\n", b"\r\n"):
            block = newline + QUICK_START.replace(b"\n", newline)
            before, found, after = original.partition(block)
            if found:
                break
        if enable:
            result = subprocess.run([str(card / "misterzine/misterzine"), "launcher", "quick-prepare"], capture_output=True, text=True)
            if result.returncode:
                raise RuntimeError(result.stdout.strip() or "Fast start is unavailable on this card.")
            if found:
                return False
            replacement = original + eol + QUICK_START.replace(b"\n", eol)
        else:
            if not found:
                # An owner may have customized the inside of our block. Remove
                # our marked assignment but keep their settings and section.
                lines = original.splitlines(keepends=True)
                keys = [line.rstrip(b"\r\n") for line in lines]
                start = b"; MisterZine fast menu start"
                end = b"; End MisterZine fast menu start"
                if keys.count(start) != 1 or keys.count(end) != 1:
                    return False
                i, j = keys.index(start), keys.index(end)
                if i + 1 >= j or keys[i + 1] != b"[MZQuickStart]" or any(
                        line.lstrip().startswith(b"[") for line in keys[i + 2:j]):
                    return False
                edited = lines[i + 1:j]
                for k, line in enumerate(edited):
                    if line.rstrip(b"\r\n") == b"main=misterzine/menu-start.sh":
                        del edited[k]
                        break
                before, after = b"".join(lines[:i]), b"".join(edited + lines[j + 1:])
                newline = eol
            # An owner may add settings below our section. Keep their scope,
            # and avoid joining two lines if the original had no final newline.
            following = next((line.strip() for line in after.splitlines()
                              if line.strip() and not line.lstrip().startswith(b";")), b"")
            separator = newline if after and before and not before.endswith(b"\n") else b""
            if following and not following.startswith(b"["):
                separator += b"[MZQuickStart]" + newline
            replacement = before + separator + after
        fd, name = tempfile.mkstemp(prefix=".misterzine-ini-", dir=card)
        try:
            with os.fdopen(fd, "wb") as output:
                output.write(replacement)
                output.flush()
                os.fsync(output.fileno())
            os.chmod(name, ini.stat().st_mode & 0o777)
            if ini.is_symlink() or ini.read_bytes() != original:
                raise RuntimeError("MiSTer.ini changed during Setup. Your changes were kept. Run Setup again.")
            os.replace(name, ini)
        finally:
            if os.path.exists(name):
                os.unlink(name)
        return True
    finally:
        os.close(directory)


def setup_quick_start(card):
    # A non-interactive Setup always keeps the current setting.
    if not sys.stdin.isatty():
        return
    card, app = checked_app_directory(card)
    ini = card / "MiSTer.ini"
    owned = False
    if ini.is_file() and not ini.is_symlink():
        owned = b"\n" + QUICK_START in ini.read_bytes().replace(b"\r\n", b"\n")
    if not owned:
        check = subprocess.run([str(app / "misterzine"), "launcher", "quick-check"], capture_output=True, text=True)
        if check.returncode:
            print("Standard menu start is active.", check.stdout.strip())
            return
    import termios
    import tty
    print("\nFast menu start lets MisterZine open earlier after power-on on stock MiSTer.")
    print("It adds a MisterZine-only section to the default MiSTer.ini.")
    print("Fast menu start is " + ("ON." if owned else "OFF."))
    print(("Turn it off?" if owned else "Turn it on?") + "   Left/Right choose   A/Enter select   B/Esc keep current", flush=True)
    # Preserve the current choice when Setup is opened and Enter is pressed.
    fd = sys.stdin.fileno()
    saved = termios.tcgetattr(fd)
    change = False
    try:
        tty.setcbreak(fd)
        while True:
            print("\r" + ("   No    > Yes" if change else ">  No      Yes"), end="", flush=True)
            key = read_key()
            if key == "back" or key == "enter" and not change:
                print()
                return
            if key in ("up", "left"):
                change = False
            elif key in ("down", "right"):
                change = True
            elif key == "enter":
                break
    finally:
        termios.tcsetattr(fd, termios.TCSADRAIN, saved)
    print()
    edit_quick_start(card, not owned)
    subprocess.run([str(app / "misterzine"), "launcher", "enable"], check=True)
    print("Fast menu start is " + ("off." if owned else "on."))


def remove_startup_hook(card):
    path = card / "linux/user-startup.sh"
    if path.is_symlink():
        raise RuntimeError("The startup script is a link; remove the MisterZine hook manually.")
    if not path.exists():
        return
    original = path.read_bytes()
    kept = []
    for line in original.splitlines(keepends=True):
        stripped = line.strip()
        code = stripped.split(b"#", 1)[0].strip()
        if stripped == b"# misterzine" or code == STARTUP_LINE.encode():
            continue
        kept.append(line)
    replacement = b"".join(kept)
    if replacement == original:
        return
    fd, name = tempfile.mkstemp(prefix=".misterzine-startup-", dir=path.parent)
    try:
        with os.fdopen(fd, "wb") as f:
            f.write(replacement)
            f.flush()
            os.fsync(f.fileno())
        os.chmod(name, path.stat().st_mode & 0o777)
        os.replace(name, path)
    finally:
        if os.path.exists(name):
            os.unlink(name)


def stop_watchers(watchers):
    for proc, expected in watchers:
        if cmdline(proc) != expected:
            continue
        try:
            os.kill(int(proc.name), signal.SIGTERM)
        except ProcessLookupError:
            continue
        deadline = time.monotonic() + 3
        while cmdline(proc) == expected:
            if time.monotonic() >= deadline:
                raise RuntimeError("The menu launcher has not stopped. Restart MiSTer and retry.")
            time.sleep(0.05)


def clean_local_files(card, keep):
    # Recheck after Downloader has run; never follow a replaced directory.
    if not (card / "misterzine").exists():
        return
    card, app = checked_app_directory(card)
    for child in app.iterdir():
        preserve = keep and any(child.name == name or child.name.startswith(name + ".") for name in SAVED_FILES)
        if preserve:
            continue
        if child.is_symlink() or not child.is_dir():
            child.unlink()
        else:
            shutil.rmtree(child)
    if not any(app.iterdir()):
        app.rmdir()


def uninstall(card, keep, run=subprocess.run, proc_root=Path("/proc")):
    card, app = checked_app_directory(card)
    archive = downloader_archive(card)
    watchers = idle_watchers(app, proc_root)
    edit_quick_start(card, False)
    remove_startup_hook(card)
    stop_watchers(watchers)
    # The installed zip handles --uninstall locally. Running it directly avoids
    # older shell launchers' unrelated clock/certificate setup.
    env = dict(os.environ, DOWNLOADER_LAUNCHER_PATH=str(card / "Scripts/update.sh"), PYTHONUTF8="1")
    result = run([sys.executable, str(archive), "--uninstall", "misterzine"], env=env)
    if result.returncode:
        raise RuntimeError("Downloader did not finish removal. Local saved data was kept. Fix the reported problem and retry; Setup can restore the menu entry.")
    clean_local_files(card, keep)
    # Also remove the main-menu entry (MisterZine Arcade, MisterZine Arcade BETA
    # for the members' Beta, and MisterZine from before the rename) and pre-release/manual launcher entries, which might
    # not be in Downloader's store. These exact paths belong to MisterZine.
    for relative in ("MisterZine Arcade.mgl", "MisterZine Arcade BETA.mgl", "MisterZine.mgl", "misterzine.mgl", "Scripts/misterzine.sh",
                     "Scripts/MisterZine-Run.sh", "Scripts/MisterZine-Setup.sh", "Scripts/MisterZine-Uninstall.sh",
                     "Scripts/MisterZine Setup.sh", "Scripts/MisterZine Uninstall.sh"):
        path = card / relative
        if path.is_symlink() or path.is_file():
            path.unlink()
    if hasattr(os, "sync"):
        os.sync()


def read_key():
    import select
    key = os.read(sys.stdin.fileno(), 1)
    if key == b"\x1b":
        if select.select([sys.stdin], [], [], 0.15)[0]:
            second = os.read(sys.stdin.fileno(), 1)
            if second == b"[" and select.select([sys.stdin], [], [], 0.15)[0]:
                return {b"A": "up", b"B": "down", b"C": "right", b"D": "left"}.get(os.read(sys.stdin.fileno(), 1), "")
        return "back"
    return {b"\r": "enter", b"\n": "enter", b"1": "up", b"2": "down", b"": "back"}.get(key, "")


def choose_removal():
    import termios
    import tty
    fd = sys.stdin.fileno()
    saved = termios.tcgetattr(fd)
    choice = 0
    try:
        tty.setcbreak(fd)
        while True:
            print("\033[2J\033[HRemove MisterZine\n")
            for i, label in enumerate(("Keep favorites and preferences", "Remove everything")):
                print(("> " if choice == i else "  ") + label)
            print("\nUp/Down choose   A/Enter select   B/Esc cancel", flush=True)
            key = read_key()
            if key == "back":
                return None
            if key in ("up", "down"):
                choice = 0 if key == "up" else 1
            if key == "enter":
                print("\nRemove MisterZine?" if choice == 0 else "\nRemove MisterZine AND all favorites, preferences and pictures?")
                print("A/Enter confirms   B/Esc cancels", flush=True)
                while True:
                    key = read_key()
                    if key == "enter":
                        return choice == 0
                    if key == "back":
                        return None
    finally:
        termios.tcsetattr(fd, termios.TCSADRAIN, saved)


def main():
    if sys.argv[1:] in (["setup-quick-start"], ["remove-quick-start"]):
        try:
            if sys.argv[1] == "setup-quick-start":
                setup_quick_start("/media/fat")
            else:
                edit_quick_start("/media/fat", False)
        except (OSError, RuntimeError, subprocess.CalledProcessError) as exc:
            print("Fast menu start:", exc, file=sys.stderr)
            return 1
        return 0
    if not sys.stdin.isatty():
        print("Open MisterZine-Uninstall from MiSTer's Scripts menu.")
        return 2
    keep = choose_removal()
    if keep is None:
        print("\nCancelled.")
        return 0
    try:
        uninstall("/media/fat", keep)
    except (OSError, RuntimeError, zipfile.BadZipFile) as exc:
        print("\nMisterZine removal stopped:", exc)
        return 1
    print("\nMisterZine removed." + (" Favorites and preferences remain in /media/fat/misterzine/." if keep else ""))
    return 0


if __name__ == "__main__":
    sys.exit(main())
