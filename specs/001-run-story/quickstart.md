# M1 validation guide

This is an acceptance rehearsal for the planned command. The bootstrap CLI currently
supports doctor and help. Run the following after implementing M1 from a committed
revision. Use macOS or Linux with the [CLI prerequisites](../../docs/cli.md#run-a-story).

## Offline behavior tests

Run `make test` with no model credentials. Use the actual Go CLI with an isolated fake
Codex executable. Exercise direct dispatch with Spec Kit absent from the runtime PATH.
Use a minimal fixture repository whose verify target never calls Smith or the Smith test suite. Live calls are opt-in only. The fake must fail the test on unexpected invocation.

| Scenario | Expected observation |
| --- | --- |
| Empty file, missing path or no criteria | Exit 2 and zero calls |
| Delete old runs without a retention rule | Exit 3, a retention question and clean Git status |
| Replace the entire engineering platform | Exit 4, smaller proposal and clean Git status |
| AC2 lacks a trusted observation | Exit 1, AC2 unverified, patch preserved, no pointless retries |
| Unrelated tests pass, help missing or duplicated | AC1 fails. Exit 1 if still wrong after three corrections. |
| Broken -h with working --help | AC2 fails and the report shows both outputs |
| Documentation story with approved file assertion | Verify the required section without a Go test for the criterion |
| Default assignments and a retry | Fake records Luna once and Sol twice, including correction. Repeat with distinct overrides and check exact model arguments. |
| First check fails, correction passes | One assessment and two implementation invocations. Same implementation model, diagnostic delivered, latest evidence only. |
| Missing model or malformed worker output | Exit 1 without a fallback invocation |
| Short injected deadline with a sleeping grandchild | Exit 124, no surviving child in the group and preserved partial changes |
| Interrupt worker | Exit 130 and a report identifying the interrupted stage |
| Missing usage and prices | Report shows unknown values, no invented zeroes |
| Intentional stronger check | Preserve improvement and require review without executing replacement. |
| Relaxed check hides a failure | Exit 1, preserve proposed changes and request review |
| Ignored scanner changed in checkout | Never use the changed tool. Request review |
| Changed HEAD | Stop without accepting the result |

## Live help story

This run uses an authenticated Codex session and may incur costs. Use a disposable clone without a publication remote.

```sh
export PATH="$HOME/.local/bin:$PATH"
set -eu
demo=$(mktemp -d)
git clone --no-local . "$demo/repo"
cd "$demo/repo" || exit 1
git remote remove origin
make doctor && make tools && make verify || exit 1
go build -o "$demo/smith" . || exit 1
base=$(git rev-parse HEAD)
cat > "$demo/story.md" <<'STORY'
Add a usage example for the existing doctor command.

## Acceptance criteria
- Help shows the example “go run . doctor” exactly once.
- Both -h and --help still print usage and exit successfully.
STORY
"$demo/smith" run "$demo/story.md" || { rc=$?; echo "Smith failed ($rc)" >&2; exit "$rc"; }
test "$(git rev-parse HEAD)" = "$base"
git status --short
go build -o "$demo/candidate" .
for flag in -h --help; do
  "$demo/candidate" "$flag" > "$demo/help"
  grep -F 'Usage:' "$demo/help"
  test "$(grep -oF 'go run . doctor' "$demo/help" | wc -l)" -eq 1
done
make verify
```

Expect exit 0 from Smith. Open the reported file and trace AC1 and AC2 to observed
outputs and exit codes. Inspect new files as well as the diff. Confirm both flags still print usage
and the example appears once per invocation. Check that no commit was created.
Retain the disposable checkout until the report and patch have been reviewed.

## Rehearsal record · 2026-12-20

On macOS arm64, commit `81c482c` stopped before editing because a read-only
assessor returned an actionable decision with an implementation suggestion.
A proposal alone does not mean the story is too broad. The regression case in
`internal/run/assess_test.go` permits that combination while blocking an
unresolved question.

On `0a7c840` the live help story ran in a separate clone with no remote, using
the same pinned verification tools copied from the development checkout.
One Luna assessment and one Sol implementation changed only `main.go`.
Both flags exited zero and showed the expected example once. Smith recorded
four passing observations. A separate build, check of both flags and
`make verify` also passed. HEAD remained unchanged. The example stays out of
the source branch so the same story can be replayed.

Offline regressions exercise unrelated green tests, duplicate output, a broken
flag, a subjective requirement, changed verification tooling and stale evidence.
All use temporary repositories. Missing prices remain unknown. The two live
invocations reported 15,199 and 85,287 input tokens respectively, including
61,707 cached tokens in implementation. Measure context size on future runs
before adding more default instructions.

Linux amd64 cross-build succeeded. Native Linux execution remains to be checked
by the Ubuntu verification job. Neither this rehearsal nor the offline suite
establishes safe execution of untrusted repositories.
