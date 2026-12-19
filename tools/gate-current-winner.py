#!/usr/bin/env python3
"""Fail until the resubmit-winner regression test exists and passes."""
import pathlib
import re
import subprocess
import sys

root = pathlib.Path(__file__).resolve().parents[1]
api_dir = root / "server/internal/api"
test_name = "TestCurrentResultVersionWinsAfterResubmit"
found = False
for path in api_dir.glob("*_test.go"):
    if re.search(r"func\s+" + re.escape(test_name) + r"\s*\(", path.read_text(encoding="utf-8", errors="replace")):
        found = True
        break
if not found:
    print("FAIL: api tests do not define", test_name)
    sys.exit(1)
q = (root / "server/OPEN-QUESTIONS.md").read_text(encoding="utf-8", errors="replace")
if "Which result version is \"the current winner\" after a reopen and re-submit?" in q and "**Status:** open" in q:
    print("FAIL: server/OPEN-QUESTIONS.md still records the decision as open")
    sys.exit(1)
r = subprocess.run(["go", "test", "./internal/api", "-run", test_name, "-count=1"], cwd=root / "server")
if r.returncode != 0:
    print("FAIL: go test", test_name, "exited", r.returncode)
    sys.exit(1)
r = subprocess.run(["go", "test", "./..."], cwd=root / "server")
if r.returncode != 0:
    print("FAIL: go test ./... exited", r.returncode)
    sys.exit(1)
print("gate-current-winner: PASS")
