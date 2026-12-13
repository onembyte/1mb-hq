"""Tests for save-rate-limits.py. Run: /usr/bin/python3 -I statusline/test_save_rate_limits.py"""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from datetime import datetime, timedelta, timezone

SCRIPT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "save-rate-limits.py")
FIVE = {"used_percentage": 40, "resets_at": 1796482800}
WEEK = {"used_percentage": 12.5, "resets_at": 1796888286}


def status(**limits):
    """What Claude Code sends a status line: invented, with the rate limits it passes."""
    return {"session_name": "notes", "model": {"id": "claude-opus-5-5"}, "rate_limits": limits}


class SaveRateLimits(unittest.TestCase):
    def setUp(self):
        self.home = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.home, True)
        self.claude = os.path.join(self.home, ".claude")
        os.mkdir(self.claude)
        self.saved = os.path.join(self.claude, "rate-limits.json")

    def run_script(self, stdin, *command):
        env = {"HOME": self.home, "PATH": "/usr/bin:/bin"}
        args = [sys.executable, "-I", SCRIPT] + (["--", *command] if command else [])
        data = stdin if isinstance(stdin, str) else json.dumps(stdin)
        return subprocess.run(args, input=data, capture_output=True, text=True, env=env, timeout=20)

    def load(self):
        with open(self.saved, encoding="utf-8") as f:
            return json.load(f)

    def test_saves_both_windows_with_the_time_read(self):
        before = datetime.now(timezone.utc).replace(tzinfo=None, microsecond=0)
        r = self.run_script(status(five_hour=FIVE, seven_day=WEEK))
        self.assertEqual((r.returncode, r.stdout, r.stderr), (0, "", ""))
        saved = self.load()
        self.assertEqual(set(saved), {"read", "five_hour", "seven_day"})
        self.assertEqual((saved["five_hour"], saved["seven_day"]), (FIVE, WEEK))
        read = datetime.fromisoformat(saved["read"])
        self.assertIsNone(read.tzinfo)
        self.assertTrue(before <= read <= before + timedelta(seconds=30))
        self.assertEqual(sorted(os.listdir(self.claude)), ["rate-limits.json"])

    def test_keeps_only_windows_that_hold_up(self):
        self.run_script(status(five_hour={"used_percentage": 140, "resets_at": 1}, seven_day=WEEK))
        self.assertEqual(set(self.load()), {"read", "seven_day"})
        for bad in ({"used_percentage": True, "resets_at": 1}, {"used_percentage": 4, "resets_at": 1.5},
                    {"used_percentage": "4", "resets_at": 1}, "nope"):
            if os.path.exists(self.saved):
                os.unlink(self.saved)
            self.run_script(status(five_hour=bad))
            self.assertFalse(os.path.exists(self.saved), bad)

    def test_saves_nothing_without_limits_or_a_claude_folder(self):
        for stdin in ({"model": {"id": "x"}}, "not json", ""):
            r = self.run_script(stdin)
            self.assertEqual((r.returncode, r.stdout), (0, ""))
            self.assertFalse(os.path.exists(self.saved))
        os.rmdir(self.claude)
        self.assertEqual(self.run_script(status(five_hour=FIVE)).returncode, 0)
        self.assertFalse(os.path.exists(self.claude))

    def test_a_percent_never_goes_down_within_one_window(self):
        self.run_script(status(five_hour={"used_percentage": 50, "resets_at": 1796482800}))
        self.run_script(status(five_hour={"used_percentage": 30, "resets_at": 1796482800}))
        self.assertEqual(self.load()["five_hour"]["used_percentage"], 50)
        self.run_script(status(five_hour={"used_percentage": 3, "resets_at": 1796500800}))
        self.assertEqual(self.load()["five_hour"], {"used_percentage": 3, "resets_at": 1796500800})

    def test_an_unchanged_reading_is_rewritten_only_after_a_minute(self):
        self.run_script(status(five_hour=FIVE))
        first = os.stat(self.saved).st_ino
        self.run_script(status(five_hour=FIVE))
        self.assertEqual(os.stat(self.saved).st_ino, first)
        old = (datetime.now(timezone.utc).replace(tzinfo=None, microsecond=0) - timedelta(minutes=2)).isoformat()
        with open(self.saved, "w", encoding="utf-8") as f:
            json.dump({"read": old, "five_hour": FIVE}, f)
        self.run_script(status(five_hour=FIVE))
        self.assertNotEqual(self.load()["read"], old)

    def test_runs_the_status_line_after_the_dash_dash_with_the_same_input(self):
        stdin = json.dumps(status(five_hour=FIVE))
        r = self.run_script(stdin, "/bin/cat")
        self.assertEqual((r.returncode, r.stdout), (0, stdin))
        self.assertIn("five_hour", self.load())

    def test_a_status_line_that_fails_keeps_its_exit_code(self):
        r = self.run_script(status(five_hour=FIVE), "/bin/sh", "-c", "printf shown; exit 3")
        self.assertEqual((r.returncode, r.stdout), (3, "shown"))
        self.assertIn("five_hour", self.load())


if __name__ == "__main__":
    unittest.main()
