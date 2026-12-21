---
name: code-review
description: Compare a proposed Git change with a resolved engineering story and check evidence during independent review.
---

Inspect `git diff HEAD` and read new files listed in the changed paths.
Account for staged, unstaged and untracked changes. Compare the candidate
with the original request and confirmed decisions.

Look for regressions, scope creep and weakened checks. For each criterion,
identify the observation that supports it or explain the gap. A passing
build alone cannot establish a user-facing outcome. Report concrete findings
with the relevant file location or check ID.
