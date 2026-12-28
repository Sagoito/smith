# Working on Smith

- Start with README.md and .specify/memory/constitution.md. Consult docs/architecture.md for decisions.
- Use the issue and its acceptance criteria for routine changes. When .specify/feature.json points to a relevant active spec, consult it. When the file is absent, use the issue and relevant repository decisions.
- Resolve questions from the repository first. Ask for consequential decisions. Decline unbounded requests with a smaller testable proposal.
- Use Spec Kit skills for significant features and keep their specs, plans and tasks in Git. Routine development does not require the Spec Kit CLI.
- Keep the Go CLI small and use standard library facilities first.
- Follow the [Google Go Style Guide](https://google.github.io/styleguide/go/guide) and [Style Decisions](https://google.github.io/styleguide/go/decisions) when writing or reviewing Go code, including tests. Use [Best Practices](https://google.github.io/styleguide/go/best-practices) for additional guidance. Format changed Go files with `gofmt`.
- Keep role instructions in agents/ and reusable procedures in skills/. Keep permissions, budgets and completion gates in Go. Pair guidance changes with a regression case.
- Add a test for changed behavior. Run make test during development and make verify before handoff. Install missing check tools with make tools.
- Keep credentials, raw agent transcripts and runtime state out of Git. Do not send private context to research services.
- Explain missing evidence. Never change a gate to pass the current task. A human owns merge decisions.
