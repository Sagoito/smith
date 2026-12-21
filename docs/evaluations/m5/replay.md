# Replay the pre-M5 observations

Use [the live replay instructions](../m1/replay.md) for each story, substituting
base `cd1d78987cb333b0204fa07ae38dc40a04c59afb` and either `doctor.md` or
`markdown.md`. Use `--headless`, no delivery, a fresh clone per story, and
no remote. Record the first outcome before supplying any answers. The observed
Markdown run used one evaluation decision allowing all-asterisk lists.
Model calls use quota and reruns may differ.

## Separate behavior checks

These are research fixtures for these specific change shapes. They cannot
establish the correctness of a different layout or any other changed file.
They are outside Smith's production gates. Inspect the retained diff first.
The Doctor check uses a simulated lookup and expects the existing line format.
It checks for the word PATH. Inspect the actual guidance for usefulness.
The parser check calls the private parser directly. Inspect README separately.

From the research checkout, set `candidate` to the retained worktree and
`story` to `doctor` or `markdown`. Use a fresh copy for each run. Run once
on the base and again after copying only the candidate production file.

```sh
set -eu
d=$(mktemp -d)
git clone -q --no-local . "$d/repo"
git -C "$d/repo" remote remove origin
git -C "$d/repo" checkout -q --detach cd1d78987cb333b0204fa07ae38dc40a04c59afb
case "$story" in
  doctor) file=main.go; probe=independent_test.go; set -- main.go cli.go "$probe" ;;
  markdown) file=internal/run/story.go; probe=internal/run/independent_test.go; set -- "$file" "$probe" ;;
  *) exit 2 ;;
esac
cp "docs/evaluations/m5/testdata/${story}/probe_test.go" "$d/repo/$probe"
mkdir "$d/cache"
export GOCACHE="$d/cache"
cd "$d/repo"
if codex sandbox -P :workspace -- go test -count=1 -run Probe "$@" > "$d/base.log" 2>&1; then
  echo 'Unexpected base success'
  exit 1
fi
cat "$d/base.log"
case "$story" in
  doctor) grep -q 'mask 1 incorrect output for git' "$d/base.log" ;;
  markdown) grep -q 'use dash bullets under' "$d/base.log" ;;
esac
cp "$candidate/$file" "$file"
codex sandbox -P :workspace -- go test -count=1 -run Probe "$@"
```

For the preservation check, use a second clean base clone without the research
fixture. Copy only the production file and run the original package tests
under the same sandbox with `go test -count=1 .` or `go test -count=1 ./internal/run`.
In another clean copy apply only the candidate's changed test file, leaving
production code on the base, and run the newly added test by name.
Check for the expected assertion failure. Build errors, a missing named test
or sandbox failures are inconclusive. Keep runtime files and reports private.
