# Validation

1. Run `make test` and `make verify`. Run `go test ./agents ./internal/orchestrator`
   while iterating. The [case matrix](../../docs/agent-handoff-research.md#cases-to-run-before-adopting-the-change)
   describes the expected prompt boundaries and negative controls.
2. Build baseline and revised runners outside the target checkout. Pin and
   record both revisions. For each opt-in trial follow the [fresh clone
   procedure](../../docs/cli.md#run-a-story) with the same target at `a66a38d`,
   an external copy of story.md and identical model assignments and tools.
   Run each runner with `run --headless /absolute/path/to/story.md` without
   delivery. Alternate order for three matched pairs as an exploratory pilot.
3. Validate each candidate with a disposable user configuration directory
   and synthetic saved reports. Compare the base, storage-only control and
   candidate using the same inputs. Require the exact expected milliseconds,
   unchanged report bytes and no Codex call. Record evidence even on stops.
4. Preview [run metrics](../../docs/run-metrics.md) and record correctness,
   intervention time and delivery separately. Compare individual pairs and
   missing values. Report repeated reads only if independently observable.
   Stop on scope regressions. Extend the sample before claiming improvement.
