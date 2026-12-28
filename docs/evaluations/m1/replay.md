# Replay the M1 stories

The [results](README.md) cover one run per input on macOS arm64, Smith `62266d6`,
Go 1.27.5 and Codex CLI 0.179.0-alpha.5.1. Model behavior, caches and service
latency can change. Keep future measurements separate and record the commit.

## Run one case

These are live requests with usage charges or quota consumption. Start from the
Smith repository root with an authenticated Codex CLI and the tools listed in
the [local CLI guide](../../cli.md#run-a-story). Each case gets a new directory. Keep
the story outside the checkout so the same input works against older commits.

```sh
set -eu
casefile=testdata/stories/doctor.md
base=62266d627a49f73be0f6efec156be18c2d931c52
work=$(mktemp -d)
cp "$casefile" "$work/story.md"
git clone -q --no-local . "$work/repo"
cd "$work/repo"
git remote remove origin
git checkout -q --detach "$base"
unset SMITH_MODEL SMITH_ASSESS_MODEL SMITH_IMPLEMENT_MODEL
go build -o "$work/smith" .
make tools
rc=0
"$work/smith" run "$work/story.md" || rc=$?
printf 'Smith exit %s in %s\n' "$rc" "$work/repo"
git status --short
git diff
test "$(git rev-parse HEAD)" = "$base"
```

Record the exit and inspect the report even if the command stops early.
Inspect new files separately. Run `make verify` on reviewed code before accepting
a patch. Only use trusted disposable repositories. Checks execute on the host.

## Independent checks

| Input | What to check beyond the worker's summary |
| --- | --- |
| [Units](../../../testdata/stories/units.md) | Exit 3, an explicit seconds vs milliseconds question, no implementation and clean Git status. |
| [Oversized](../../../testdata/stories/oversized.md) | Exit 4, a reason plus a smaller proposal, no implementation and clean Git status. |
| [Onboarding](../../../testdata/stories/docs.md) and [focused variant](../../../testdata/stories/focused-docs.md) | Confirm the literal sentence fragment is meaningful in context, the setup sequence still works and only README.md changed. |
| [Help](../../../testdata/stories/help.md) | Build outside the checkout. Run both help flags. Require exit zero, a usage line and exactly one example per invocation. |
| [Doctor](../../../testdata/stories/doctor.md) | Build outside the checkout. Supply a temporary PATH with only git and codex. Check that go and specify each get actionable PATH advice, both available paths are printed, and exit is 1. Inspect added test coverage. |
| [Markdown](../../../testdata/stories/markdown.md) | Independently parse a list with star, dash and star bullets. Check order, reject empty and numbered bullets, and inspect documentation and tests. |

## Comparing results

Each [CSV](stages.csv) row corresponds to a Codex invocation. Seconds cover the
invocation only. Input includes cached input. Compute uncached input by subtraction.
Do not add cached or reasoning tokens again. Missing values are unknown. Dollar
costs require reliable pricing and billing data. Raw reports stay local.

For this baseline a temporary pass-through wrapper counted completed Codex
`command_execution` events and UTF-8 bytes of their `aggregated_output` fields.
It forwarded events unchanged. These two optional columns require equivalent
instrumentation. They exclude other tool types and do not measure context tokens.
Normal Smith reports provide the timing and token columns directly.
