# Decisions

- Lock the run directory with nonblocking flock on macOS and Linux. Locking report.json would lose exclusion when the file is replaced. No lock service needed.
- Persist cumulative active time measured per segment with a monotonic clock. Subtracting timestamps would include user waits.
- Reassess after an answer. Starting implementation immediately would accept unrelated answers. A maximum of three answered questions keeps costs bounded.
- Retain the original story and answers as a private run specification. Avoid editing tracked files while a question is open.
- Verify explicit answer delivery. Both unit names occur in the input, so substring matching the prompt cannot prove the selected choice reached implementation.
