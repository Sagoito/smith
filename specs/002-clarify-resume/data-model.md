# Run additions

- Run.Story is the submitted Markdown snapshot. Run.Models holds the resolved assessment and implementation assignments.
- Run.Workspace is the canonical checkout root. Run.Branch is the branch name or detached HEAD. Run.BaseCommit is unchanged on resume.
- Run.ActiveElapsed is cumulative active time in nanoseconds. Run.Deadline applies only to the current segment. A human wait has no deadline.
- Run.Clarifications is ordered. Clarification.Question is required. Clarification.Answer is empty only on the last unanswered question. Its one-based position is the question number.

Only needs_clarification can return to assessment. Preserve all prior attempts and the M1 terminal outcomes.
