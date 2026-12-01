#!/bin/bash
# Run once after installation to enable the main-menu entry.
BIN=/media/fat/misterzine/misterzine
echo
if [ ! -x "$BIN" ]; then
  echo "MisterZine is missing. Run Update All, then try setup again."
  exit 1
fi
if "$BIN" launcher enable; then
  echo "MisterZine is ready."
  maintenance=/media/fat/misterzine/maintenance.py
  if [ -t 0 ] && [ -f "$maintenance" ] && command -v python3 >/dev/null; then
    # During a partial update the old helper can still be installed. Its
    # command line always starts Uninstall. Only dispatch a known Setup.
    python3 -c '
import runpy, sys
helper = runpy.run_path(sys.argv.pop(1))
if "setup_quick_start" in helper:
    sys.exit(helper["main"]())
' "$maintenance" setup-quick-start || exit 1
  fi
  echo "Return to the MiSTer main menu and choose MisterZine Arcade."
  echo "Setup is only needed once; the menu entry starts automatically at boot."
else
  echo "Setup could not enable the main-menu entry. See the message above."
  exit 1
fi
