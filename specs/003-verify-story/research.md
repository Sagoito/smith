# Decisions

- Use a detached worktree after assessment. A branch per run would force a naming and delivery policy before M4. Git metadata remains shared. Snapshot the source tools before changing directories. Scope the directory change to one CLI execution.
- Reuse the installed Codex command sandbox instead of requiring a daemon. A local probe blocked a sibling write and DNS. Its workspace profile allows reads beyond the checkout. Restrict use to trusted projects.
- Fetch the [Go vulnerability database](https://go.dev/doc/security/vuln/database) before sandboxed verification. A fresh local file URL keeps the scanner active without granting the tests network access. Point the sandbox at the installed Go toolchain and a private writable cache.
- Use one fresh review invocation with a separate verdict contract. Give it the resolved story, changes and current checks, excluding the worker's conclusions. Keep the report running until the verdict and candidate fingerprint are validated. Defer automated reviewer-driven edits until we have evidence on finding quality.
