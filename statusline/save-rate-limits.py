#!/usr/bin/env python3
"""Save Claude Code's rate limits for the hq board's Usage tab.

Claude Code passes its status line command the account's limits (five_hour and seven_day, each used_percentage and
resets_at). Nothing else it keeps on disk holds them, so this saves them, with the time read in UTC, to
~/.claude/rate-limits.json, which hq reads. It saves only the two windows: nothing else from the status line's input.

Use it as the status line command, with your own status line after `--`; that command gets the same input and its
output is shown unchanged:

    "statusLine": {"type": "command", "command": "python3 /path/to/save-rate-limits.py -- ~/.claude/statusline.sh"}

Without `--` it prints nothing. It never fails the status line: a bad input or an unwritable folder saves nothing.
Standard library only (Python 3.9 or newer).
"""
import json
import os
import subprocess
import sys
import tempfile
from datetime import datetime, timezone

WINDOWS = ("five_hour", "seven_day")


def windows_in(data):
    """The windows that hold up: a number from 0 to 100 used, and a whole number of seconds for the reset."""
    limits = data.get("rate_limits") if isinstance(data, dict) else None
    found = {}
    for name in WINDOWS:
        window = limits.get(name) if isinstance(limits, dict) else None
        if not isinstance(window, dict):
            continue
        percent, reset = window.get("used_percentage"), window.get("resets_at")
        if type(percent) in (int, float) and 0 <= percent <= 100 and type(reset) is int:
            found[name] = {"used_percentage": percent, "resets_at": reset}
    return found


def save(windows, folder):
    if not windows or not os.path.isdir(folder):
        return
    path = os.path.join(folder, "rate-limits.json")
    now = datetime.now(timezone.utc).replace(tzinfo=None, microsecond=0)
    try:
        with open(path, encoding="utf-8") as saved_file:
            saved = json.load(saved_file)
        old_windows = {name: saved[name] for name in WINDOWS if name in saved}
        for name, old in old_windows.items():
            # An idle session can redraw with its own older numbers: within one window the percent only grows.
            new = windows.get(name)
            if new and old.get("resets_at") == new["resets_at"] and old.get("used_percentage", -1) > new["used_percentage"]:
                windows[name] = old
        read = datetime.fromisoformat(saved["read"])
        if old_windows == windows and (now - read).total_seconds() < 60:
            return
    except Exception:
        pass
    temp_path = None
    try:
        with tempfile.NamedTemporaryFile("w", encoding="utf-8", dir=folder, prefix=".rate-limits-", suffix=".tmp",
                                         delete=False) as temp:
            temp_path = temp.name
            json.dump({"read": now.isoformat(timespec="seconds"), **windows}, temp)
        os.replace(temp_path, path)
    finally:
        if temp_path and os.path.exists(temp_path):
            os.unlink(temp_path)


def main(argv):
    raw = sys.stdin.read()
    code = 0
    if "--" in argv:
        command = argv[argv.index("--") + 1:]
        if command:
            shown = subprocess.run(command, input=raw, stdout=subprocess.PIPE, text=True)
            sys.stdout.write(shown.stdout)
            sys.stdout.flush()
            code = shown.returncode
    try:
        data = json.loads(raw)
    except ValueError:
        data = {}
    try:
        save(windows_in(data), os.path.join(os.environ.get("HOME", os.path.expanduser("~")), ".claude"))
    except Exception:
        pass
    return code


if __name__ == "__main__":
    try:
        sys.exit(main(sys.argv[1:]))
    except SystemExit:
        raise
    except Exception:
        sys.exit(0)
