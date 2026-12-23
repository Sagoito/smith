# Display trial results

Target `a66a38d`, fresh macOS arm64 clones with the 006 feature pointer,
matching tools, no remote, Go 1.27.5, Codex CLI 0.180.0-alpha.5. Luna assessed
and Sol implemented and reviewed. The [story](story.md) was external to the
clones. No implementation assistance or delivery. Test the inspected binary
with `python3 docs/evaluations/007/check_show.py /absolute/path/to/smith`.
The base and a disposable control changing only the stored duration to
milliseconds both failed the three cases with known durations.

## Initial pair

| Runner | Active ms | Input | Uncached input | Output | Saved-report cases | Other command |
| --- | ---: | ---: | ---: | ---: | --- | --- |
| Baseline 57d1142 | 159673 | 782196 | 100806 | 3281 | 4/4 | Preserved |
| Handoff f97149f | 167207 | 806307 | 95152 | 4031 | 4/4 | Scope drift |

Each used one call per role, passed the full gate and received reviewer
approval. Both ended in needs_review because AC1 lacked a trusted assertion.
The baseline changed the show branch. The handoff candidate changed the
shared printer, which also serves run and resume. With Git unavailable, run
now printed an extra duration. The story named show only. This is a scope
finding, not a failure of the four explicit display criteria.

The initial handoff run began during the tail of baseline review. Do not
attribute timing differences to the new prompt. Repeated reads and whether
a live summary was omitted are unobserved. One pair cannot establish savings.

Following the planned scope stop, end this series here. The extra command
check was added after inspecting the diff and applied to both binaries.
The next series tests the revised workflow including shared-caller guidance,
so it cannot isolate the effect of the note alone.
