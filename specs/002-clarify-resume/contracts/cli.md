# CLI

- `smith run <story.md> [--headless|--interactive]` chooses interaction automatically on a terminal. Headless never reads stdin.
- `smith show <id>` displays the report summary and pending question.
- `smith resume <id> --answer "milliseconds"` answers question one. For subsequent questions include `--question N`. Explicit answers never wait for further input.
- `smith resume <id>` on a terminal prompts for the current question. Without a terminal it shows the pending question and exits 3. Use `--interactive` for line-based input on pipes.
- A paused run exits 3. Invalid arguments exit 2. Invalid state, busy or stale checkout exits 1. M1 outcomes otherwise apply. Answer text is private report data. Prefer interactive input for sensitive values.
