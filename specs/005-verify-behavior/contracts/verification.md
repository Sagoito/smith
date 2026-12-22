# Proposed verification contract

Keep `smith run [--deliver] story.md`, existing clarification commands, report
location and exit codes. A user gives an outcome in ordinary language. The
assessor chooses checks by capability. The operator never writes a command plan.

## Responsibility split

- The runner numbers criteria and supplies known observation IDs, parameters,
  effects and limitations. The assessor returns one entry per criterion with
  references to approved observations and any unsupported clause.
- Validate the proposal against the registry. Reject duplicates, unknown IDs,
  absent mappings, arbitrary executable input and invalid parameter combinations.
  A partial mapping stays incomplete. Only the runner defines expected outcomes,
  commands, fixture bounds, sandbox policy and comparison rules.
- The reviewer gets the original request, decisions, proposed mapping, observations,
  diff and test delta. Require an explicit coverage decision per criterion.
  A syntactically valid mapping can still test the wrong behavior. Missing or
  contradictory coverage blocks readiness even if every chosen check passed.
- A failure report identifies the specific observation, revision and remediation.
  A PR comment contains the expected property, observed delta, preserved behavior
  and evidence reference without raw logs, private story text or host paths.

## Initial capabilities

| Interface | Controlled inputs | Expected observations |
| --- | --- | --- |
| Tool diagnostics | Subsets of available tools with known resolved paths | Each missing tool identified with actionable PATH guidance, all tools checked, exact installed paths preserved, correct exit |
| Story parser | Allowed marker sets, order permutations, malformed and empty items | Exact sequence or explicit rejection, no assessment or model call |
| File and help | Existing safe file and usage checks | Preserve M4 tree checks and public summaries |

For example, the Doctor continuation criterion needs both exit and per-tool
coverage. Checking only exit leaves a gap. For Markdown, exercise mixed order
and invalid input separately. A same-wording README edit alone cannot satisfy
either behavioral requirement. Never interpret a model-proposed command or
a string in a diagnostic as an instruction.
