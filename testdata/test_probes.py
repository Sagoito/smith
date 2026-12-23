"""Offline controls for the two project-owned probes."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


class ProbeTest(unittest.TestCase):
    def run_probe(self, name, program, expected):
        script = Path(__file__).parent / "smith" / (name + ".py")
        with tempfile.TemporaryDirectory() as tmp:
            binary = Path(tmp) / "fixture"
            binary.write_text(program)
            binary.chmod(0o700)
            result = subprocess.run([sys.executable, "-I", script, binary], timeout=30,
                                    env={"TMPDIR": tmp}, text=True, capture_output=True, check=False)
            self.assertEqual(result.returncode, expected, result)
            self.assertTrue(result.stdout.strip())
            if expected == 0:
                story = ("specs/007-feature-handoff/story.md" if name == "show_active_ms"
                         else "docs/evaluations/m1/stories/doctor.md")
                criteria = [line[2:] for line in Path(story).read_text().splitlines() if line.startswith("- ")]
                version, *pairs = json.loads(result.stdout)
                self.assertEqual(version, "smith_v1")
                self.assertCountEqual([c for c, observation in pairs if observation.strip()], criteria)
                self.assertLessEqual(len(result.stdout.encode()), 2048)

    def test_doctor(self):
        doctor = """#!/bin/sh
status=0
for tool in git go specify codex; do
    if test -x "$PATH/$tool"; then echo "$tool: $PATH/$tool"
    else echo "$tool: missing, check PATH"; status=1
    fi
done
exit "$status"
"""
        self.run_probe("doctor_missing_path", doctor, 0)
        for mistake in ("exit 1", "status=0"):
            self.run_probe("doctor_missing_path", doctor.replace("status=1", mistake), 10)
        self.run_probe("doctor_missing_path", doctor.replace("check PATH", "PATH"), 10)

    def test_show(self):
        show = f"#!{sys.executable}\n" + """
import json, os, sys
from pathlib import Path
if sys.argv[1] == "run":
    print("missing git")
    sys.exit(1)
root = Path(os.environ["HOME"])
if sys.platform == "darwin":
    root /= "Library/Application Support"
path = root / "smith/runs" / sys.argv[2] / "report.json"
report = json.loads(path.read_text())
print(report["ID"], report["Outcome"] + ":", report["Reason"])
print("Cost: unavailable")
print("Report:", path)
if "NextAction" in report:
    print(report["NextAction"])
if "Delivery" in report:
    print("Candidate: /fixture/work")
    print("Review: approve (checked)")
    print("Delivery: demo (1/2 CI cycles)")
    print("PR: https://github.com/Sagoito/smith/pull/7")
    print("CI: abc run 42 attempt 1 success")
if "ActiveElapsed" in report:
    print(report["ActiveElapsed"] // 1000000, "ms")
"""
        self.run_probe("show_active_ms", show, 0)
        for wrong in (show.replace('print(report["NextAction"])', 'pass'),
                      show.replace('Review: approve', 'Review: reject'),
                      show.replace('print("missing git")', 'print("missing git 2 ms")'),
                      show.replace('if "ActiveElapsed" in report:', 'if report.get("ActiveElapsed"):'),
                      show.replace("1000000", "1000"), show + "path.write_text('mutated')\n"):
            self.run_probe("show_active_ms", wrong, 10)


if __name__ == "__main__":
    unittest.main()
