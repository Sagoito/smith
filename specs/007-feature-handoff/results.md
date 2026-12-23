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

## Shared-caller follow-up

Runner `518ca40` used the same target, story and assignments and added
shared-caller guidance for implementation and review. Active time was
147,578 ms, input 643,307 tokens (101,048 uncached), output 3,434 tokens.
One call per role, no manual edits. Verification passed, the reviewer
approved and the host stopped at the same unsupported AC1.

This candidate showed positive durations but omitted an explicitly saved
zero. A missing field and a recorded zero both decode to zero today.
The story requires displaying a saved duration and only requires legacy
reports to stay readable. The probe accepts a zero display for legacy data.
The candidate again changed the shared printer. It passed 3/4 saved cases
and failed the neighboring command check. Rebuilt and retested the final
patch after review. Stop the new series before another paid pair.

## Decision

Retain the existing runner. The experiments remain reproducible at the
commits above. Neither variant demonstrated an advantage sufficient for
adoption. This small, stopped experiment cannot show that passing a note
caused the scope drift or predict comparative cost. No three-pair estimate
is available. The host prevented false readiness in all three trials.

Prioritize independent executable observations of the requested behavior,
including a preservation case. A passing model verdict missed the extra
output twice. Before trusting a general solution, validate it on a second
story with different fixtures. Do not waive the existing test-change rule.

## Checks

The handoff regression failed before implementation on the missing note.
After implementation, make test and make verify passed for both variants.
The offline tests checked forwarding after clarification and repair,
omission of oversized notes and isolation of review inputs. They do not
establish live model compliance. No report was sent to Grafana.
