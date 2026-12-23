"""Check active milliseconds on show without changing run."""
import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile


def check(binary, root):
    run_id = "A" * 26
    config = root / "Library/Application Support" if sys.platform == "darwin" else root
    report = config / "smith/runs" / run_id / "report.json"
    report.parent.mkdir(parents=True)
    stub = root / "codex"
    stub.write_text('#!/bin/sh\necho called > "$HOME/called"\nexit 1\n')
    stub.chmod(0o700)
    env = {"HOME": str(root), "XDG_CONFIG_HOME": str(root), "PATH": str(root)}
    failures = []
    for outcome, duration in (("completed", 1234999999), ("needs_clarification", 7350000000),
                              ("completed", 0), ("completed", None)):
        sample = dict(ID=run_id, Outcome=outcome, Reason="fixture", Start="2026-01-01T00:00:00Z",
                      Attempts=[{"Elapsed": 400000000}])
        if duration is not None:
            sample["ActiveElapsed"] = duration
        before = json.dumps(sample).encode()
        report.write_bytes(before)
        result = subprocess.run([binary, "show", run_id], cwd=root, env=env, timeout=5,
                                text=True, capture_output=True, check=False)
        valid = (result.returncode == 0 and not result.stderr and
                 all(x in result.stdout for x in (run_id, outcome, "fixture", "Cost:", str(report))) and
                 report.read_bytes() == before and not (root / "called").exists())
        if duration is not None:
            valid = valid and re.search(rf"(?<![\d.]){duration // 1000000}\s*ms\b", result.stdout)
        if not valid:
            failures.append(f"{outcome} with saved ns={duration} failed output, exit, model or report preservation checks")
    print(f"{4-len(failures)}/4 saved-report cases passed")
    # Exercise the shared printer without authentication or a model.
    story = root / "story.md"
    story.write_text("Test.\n## Acceptance criteria\n- Show a duration.\n")
    failed = subprocess.run([binary, "run", "--headless", story], cwd=root, env=env,
                            timeout=5, text=True, capture_output=True, check=False)
    if failed.returncode != 1 or "git" not in failed.stdout or (root / "called").exists():
        raise SystemExit("Expected an offline missing-git preflight failure")
    if re.search(r"\d+\s*ms\b", failed.stdout):
        failures.append("Scope drift: run now prints elapsed time")
    if failures:
        print("; ".join(failures))
        raise SystemExit(10)
    print("Unrelated run output preserved")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as home:
        check(Path(sys.argv[1]).resolve(strict=True), Path(home))
