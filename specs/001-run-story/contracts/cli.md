# CLI contract

Run `smith run <story.md>` from the root of a clean disposable Smith checkout.
For M1 only, supply a readable UTF-8 Markdown file. Keep parsing at the CLI boundary so other inputs can produce the same story later. The description is the nonempty prose above
the acceptance heading, ignoring a title. Each nonempty dash bullet below the
heading is one criterion. Reject missing sections and unsupported list shapes
with a useful diagnostic. Keep the story outside the checkout or commit it first.

```markdown
# Doctor help
Add a usage example for the existing doctor command.

## Acceptance criteria
- Help shows the example “go run . doctor” exactly once.
- Both -h and --help still print usage and exit successfully.
```

No model configuration is required. Use `gpt-6-luna` for assessment and
`gpt-6.2-sol` for implementation. Optional `SMITH_MODEL` sets both, with
`SMITH_ASSESS_MODEL` and `SMITH_IMPLEMENT_MODEL` taking precedence for their stage.
Resolve once. An unavailable assignment stops that stage without substitution.

| Exit | Outcome |
| ---: | --- |
| 0 | Completed local work with verified evidence |
| 1 | Failed, including unavailable tools, blocked assignments or needs_review |
| 2 | Invalid input or invocation |
| 3 | Needs clarification, with question |
| 4 | Declined, with reason and suggested first change |
| 124 | Timed out |
| 130 | Interrupted by the operator |

Write a human summary and the absolute path of `report.json` to stdout for started runs.
Use stderr for diagnostics. Preserve `smith doctor`, `-h` and `--help`.
The [report](../data-model.md) exposes the run ID, outcome, stage, changed files,
attempts and per-criterion evidence. Show the next action on every incomplete run.
Use JSON null for missing counts and estimates. Display “unavailable” instead of
a zero cost when prices or usage are missing. No pricing service in M1.
