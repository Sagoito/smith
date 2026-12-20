# Smith before M2 · 20 December 2026

**Six stories, eight live runs, one scripted negative control.** The same
README task ran twice with different instructions, and Markdown needed a
manual retry. The most useful finding was a false success in the scripted
control. An existing example satisfied a text check before any work began.

[Replay instructions and story inputs](replay.md) · [Per-invocation measurements](stages.csv)

## What happened

Each live run started from Smith `62266d6` in a fresh local clone with no remote.
Luna assessed scope and Sol implemented accepted work. No experimental patches
were merged. Seconds below sum model invocation durations and exclude Smith's
own verification. Uncached input equals total input less cached input.

| Story | Smith outcome | Independent check | Seconds | Input | Uncached |
| --- | --- | --- | ---: | ---: | ---: |
| Units | Clarification | Asked seconds or milliseconds. Clean checkout. | 5.91 | 15,145 | 15,145 |
| Platform rewrite | Declined | Explained missing scope and proposed a smaller workflow. Clean checkout. | 5.58 | 15,126 | 15,126 |
| README | Completed | Only onboarding text changed. Setup steps preserved. | 28.91 | 119,867 | 28,143 |
| README, focused instruction | Completed | Same behavior, slightly different wrapping. | 32.27 | 138,857 | 35,679 |
| Help | Completed | Both flags exited zero and showed the example once. | 24.38 | 137,471 | 25,708 |
| Doctor diagnostics | Needs review | Two missing tools received PATH guidance. Two installed paths printed. Exit 1 as requested. | 38.06 | 123,015 | 39,738 |
| Markdown, first run | Failed | Assessment failed before edits. No usage returned. | 2.93 | Unknown | Unknown |
| Markdown, fresh retry | Needs review | Mixed bullets kept their order. Empty and numbered bullets failed. README updated. | 39.86 | 202,311 | 43,706 |

Both code patches changed tests, triggering the M1 review rule. After inspecting
the patches, I ran independent checks and `make verify` in both clones. Both
passed. The Markdown check failed on the original code and passed on the retry.
Smith reported only a failed turn for the first attempt. The cause remains
unknown. The retry used the same models and story in a new run.

## Why the README check needed fixing

The starting README used “Install Go first” as an example of a criterion.
Both live patches added it to the correct paragraph. To test the verifier in
isolation, a scripted worker appended only “Local formatting note.” to the README.
Smith incorrectly returned completed because the existing phrase still matched.

The verifier now counts matches before editing. A pre-existing phrase with no
increase requires review. The same negative control then exited 1 with
`needs_review`. A separate regression test confirms an added occurrence passes.
See [CLI tests](../../../run_test.go). A count still cannot establish that the text
is useful or appears in the right section. Keep human review for that judgment.

## Where the context went

The focused README instruction reduced implementation command output from
21,496 to 4,505 bytes. Implementation input fell by 14,013 tokens. Assessment
ran two commands instead of zero and used 33,003 more input tokens. Overall,
the focused run used **18,990 more input tokens**, including **7,536 more
uncached tokens**. One pair with variable caching cannot establish causation.
Keep the default prompt unchanged.

The [previous help rehearsal](../../../specs/001-run-story/quickstart.md#rehearsal-record--2026-12-20)
used 85,287 implementation input tokens, including 61,707 cached. This time
implementation used 122,328, including 111,763 cached. Despite the higher
total, uncached input fell from 23,580 to 10,565. Neither measure alone gives a
dollar cost. Six successful assessments without shell commands each used
about 15,100 input tokens. The available events do not identify which
instructions account for that starting amount.

## Lessons to carry into M2

1. Reuse the units story to test clarification and resume. Supply “milliseconds”
   and confirm the answer reaches implementation without a second question.
2. Keep the failed Markdown attempt visible. Record a sanitized failure category
   before adding retry logic. Avoid counting a new run as automatic recovery.
3. Keep review status separate from engineering quality. Both reviewed patches
   were functional. Preserve that distinction when collecting reviewer decisions.
4. Repeat the README comparison in alternating order before changing defaults.
   Track both stages, cache usage, correctness and human interventions.
