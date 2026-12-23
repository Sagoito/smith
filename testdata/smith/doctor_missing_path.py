"""Check missing-tool guidance and installed paths on smith doctor."""
import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile


def check(binary, root):
    tools = ("git", "go", "specify", "codex")
    for mask in range(1 << len(tools)):
        folder = root / str(mask)
        folder.mkdir()
        present = {name for i, name in enumerate(tools) if mask & (1 << i)}
        for name in present:
            path = folder / name
            path.write_text('#!/bin/sh\necho called > "$HOME/called"\nexit 1\n')
            path.chmod(0o700)
        proc = subprocess.run([binary, "doctor"], cwd=folder, timeout=5,
                              env={"HOME": str(root), "PATH": str(folder)},
                              capture_output=True, text=True, check=False)
        lines = proc.stdout.splitlines()
        expected = 0 if len(present) == len(tools) else 1
        if proc.returncode != expected or proc.stderr or (root / "called").exists():
            return f"mask {mask}: expected exit {expected}, empty stderr and no tool execution"
        for name in tools:
            matches = [line for line in lines if line.startswith(name + ":")]
            if len(matches) != 1:
                return f"mask {mask}: expected one result for {name}, got {len(matches)}"
            line = matches[0]
            if name in present:
                if line != f"{name}: {folder / name}":
                    return f"mask {mask}: resolved path changed for {name}"
            elif not ("missing" in line.lower() and re.search(r"\bPATH\b", line)
                      and re.search(r"\b(check|inspect|verify|echo|printenv|add)\b", line, re.I)):
                return f"mask {mask}: {name} needs a missing-tool message with actionable PATH guidance"
    return None


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as home:
        failure = check(Path(sys.argv[1]).resolve(strict=True), Path(home))
        if failure:
            print(failure)
            sys.exit(10)
        print(json.dumps(["smith_v1",
            ["Each missing tool is named and its output explains how to check PATH.",
             "Each missing tool had one named line with PATH guidance across all 16 availability combinations."],
            ["Doctor still checks the remaining tools and exits 1 if any are absent.",
             "Each invocation reported all four tools. All 15 partial installations exited 1. The complete installation exited 0."],
            ["Installed tools still show their resolved paths.",
             "Every installed tool retained its exact controlled executable path."],
        ]))
