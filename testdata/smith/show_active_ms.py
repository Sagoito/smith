"""Check active milliseconds on show without changing run."""
import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile


def check(binary, root):
    checkout = root / "checkout"
    checkout.mkdir()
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
        expected_lines = [f"{run_id} {outcome}: fixture", "Cost: unavailable", f"Report: {report}"]
        if outcome == "needs_clarification":
            sample["NextAction"] = "Choose units"
            expected_lines.append("Choose units")
        elif duration:
            sample.update(Candidate="/fixture/work", Review=dict(Decision="approve", Reason="checked"),
                          Delivery=dict(Branch="demo", Number=7, Cycles=[
                              dict(Commit="abc", RunID=42, Attempt=1, Result="success")]))
            expected_lines.extend(["Candidate: /fixture/work", "Review: approve (checked)",
                                   "Delivery: demo (1/2 CI cycles)", "PR: https://github.com/Sagoito/smith/pull/7",
                                   "CI: abc run 42 attempt 1 success"])
        if duration is not None:
            sample["ActiveElapsed"] = duration
        before = json.dumps(sample).encode()
        report.write_bytes(before)
        result = subprocess.run([binary, "show", run_id], cwd=checkout, env=env, timeout=5,
                                text=True, capture_output=True, check=False)
        if result.returncode or result.stderr:
            failures.append(f"{outcome}: expected exit 0 and empty stderr")
        if not set(expected_lines).issubset(result.stdout.splitlines()):
            failures.append(f"{outcome}: original fields missing")
        if report.read_bytes() != before or (root / "called").exists():
            failures.append(f"{outcome}: saved bytes changed or Codex invoked")
        if duration is not None:
            expected = duration // 1000000
            values = re.findall(r"(?<![\d.\-])(\d+)\s*ms\b", result.stdout)
            if values != [str(expected)]:
                failures.append(f"{outcome}: expected {expected} ms once for saved ns={duration}")
    # Exercise the shared printer without authentication or a model.
    story = root / "story.md"
    story.write_text("Test.\n## Acceptance criteria\n- Show a duration.\n")
    failed = subprocess.run([binary, "run", "--headless", story], cwd=checkout, env=env,
                            timeout=5, text=True, capture_output=True, check=False)
    if failed.returncode != 1 or "git" not in failed.stdout or (root / "called").exists():
        raise SystemExit("Expected an offline missing-git preflight failure")
    if re.search(r"\d+\s*ms\b", failed.stdout):
        failures.append("Scope drift: run now prints elapsed time")
    if failures:
        print("; ".join(failures))
        raise SystemExit(10)
    print(json.dumps(["smith_v1",
        ["smith show <id> prints active elapsed time in whole milliseconds with an ms unit for completed and paused runs.",
         "Completed and paused reports printed one duration in ms, including zero. The neighboring run command did not add a duration."],
        ["Use the saved active duration, excluding human waits. Truncate fractional milliseconds.",
         "Saved durations yielded 1234, 7350 and 0 ms independently of start time and model elapsed time. The fractional part was discarded."],
        ["Preserve existing output fields, exit behavior and stored report bytes. Reports without a duration remain readable.",
         "All four reports, including the legacy report, retained summary fields, exit 0, empty stderr and identical stored bytes."],
        ["Showing a saved report does not invoke a model.",
         "The Codex recording stub was never invoked during the four show calls."],
    ]))


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as home:
        check(Path(sys.argv[1]).resolve(strict=True), Path(home))
