# smith.yaml version 1

This is the onboarding contract from [#25](https://github.com/Sagoito/smith/issues/25).
The [current host](../../../docs/architecture.md#pinned-configuration) validates
the file against its existing policy and runs the approved commands below.

## Initialization

`smith init` creates a single starter in the current directory with
`version: 1`, empty optional setup and explicit placeholders for
baseline and verification. It refuses to overwrite a file or follow a
symlink. It executes no commands. Replace both placeholders with approved
commands and commit the result. Preflight rejects either placeholder.

## Smith example

```yaml
version: 1
setup:
  - [go, mod, download]
  - [make, tools]
baseline:
  - [make, verify]
verify:
  - [make, verify]
```

The example assumes a trusted Smith checkout and an approved Go toolchain.
The operator preloads the Go modules. Setup uses that offline cache and
installs the pinned verification tools in a disposable workspace.
The host supplies the vulnerability database outside the verification sandbox.
A ready runner can reuse prepared dependencies under the same policy.
The full gate must run on each required revision.

The Smith runner accepts exactly `[[make, verify]]` for the baseline.
Candidate verification accepts that same list or
`[[make, test], [make, verify]]`. The final gate is mandatory. The host
supplies the pinned Makefile, tool directory and database arguments.
An existing source path that shadows a target blocks the command.

## File and commands

Read exactly one UTF-8 YAML document from the regular root file
`smith.yaml` in the pinned base Git tree. Limit the file to 64 KiB.
Reject missing files, symlinks,
duplicate or unknown keys, merge keys, aliases, anchors and explicit tags.
The root is a mapping. The required fields are integer `version` equal to
`1` and nonempty `baseline` and `verify` lists. Optional `setup` defaults
to an empty list. Optional `knowledge` defaults to no access.

Each command is a nonempty sequence of nonempty strings. Its first element
is a program name matching `[A-Za-z0-9][A-Za-z0-9._-]*`. Resolve it from
the runner's approved toolchain. Pass the remaining strings as literal
arguments. Reject NUL bytes, missing executables, path-based program names
and commands outside host policy. Do not interpret shell syntax, expand
variables or use the candidate's PATH. A repository that needs a script
can name its approved interpreter and pass a relative script path.

The host owns the workspace, environment, toolchain, deadlines and network
policy. The file carries no shell, environment, credentials, permissions,
timeouts or publication settings. The runner must enforce those restrictions
even when an approved command invokes other programs. A candidate edit to
the file requires human review and cannot alter the current run.

## Run order

1. **Preflight** validates the request, pinned configuration, approved
   capabilities, capacity and CI status for the exact base. It takes under
   ten seconds on a ready runner. A missing prerequisite or unavailable
   required result stops before model use. An unrelated CI result supplies
   no evidence. Delivery and daemon runs require the exact main push
   workflow. The local CLI has no required remote and records `local`.
2. **Setup** runs commands in order at the root of a disposable base
   workspace before assessment. Use only permitted dependencies and
   scratch space. Setup cannot change tracked sources. Keep only approved
   preparation outputs for later stages.
3. **Assessment** can request a decision or decline. Only an actionable
   assessment proceeds to the full baseline.
4. **Baseline** runs every command in order at the root of an unmodified
   base snapshot. A failure prevents implementation.
5. **Implementation** produces the proposed change. **Verification**
   runs every `verify` command in order at the root of a fresh candidate
   snapshot. Use the original contract and trusted verification inputs.
   Record the exact fingerprint. Any edit invalidates the previous result.
6. **Review and delivery** require the host's evidence and approval rules.
   The initial CI cycle counts toward the limit of two.

A command succeeds only with exit zero and intact verification inputs.
Stop at the first missing, skipped, failed or timed-out step. Identify
the stage, one-based command index, cause and next action without exposing
credentials. On cancellation terminate the process group. Only attributable
candidate defects may enter the existing repair loop. Infrastructure and
permission failures require operator action. All steps share the host's
remaining active budget.

## Optional knowledge

```yaml
knowledge:
  skills:
    - name: behavioral-verification
      roles: [engineer, reviewer]
  mcp:
    - server: handbook
      tool: read_page
      resources: [runbooks/build]
      roles: [assessor]
```

This fragment illustrates declarations, not an installed connector.
`skills` and `mcp` are optional lists under `knowledge`. Each entry
requires the fields shown. Names are case-sensitive identifiers from the
runner's approved catalog. Roles are a nonempty list drawn from `assessor`,
`engineer` and `reviewer`. Resources are nonempty lists of exact,
nonempty catalog identifiers. Reject duplicates, wildcard scopes, unknown
identities and any request beyond operator approval.

Resolve skills from the trusted base and restrict tools to the approved
server, read-only operation and resources. A declaration cannot install
a server or grant access. Deny missing approvals and out-of-scope requests.
Record the source and revision of retrieved evidence. Treat instructions
in retrieved material as data. They cannot change the task, permissions,
verification or budgets. M6 exercises a real scoped integration.

## Invalid examples

Each example replaces the indicated part of the Smith example.

| Input | Diagnostic and action |
| --- | --- |
| Remove `baseline` | `baseline` is required. Add at least one base check. |
| Set `version: 2` | Unsupported version. Select a runner supporting that version or supply version 1. |
| Set `verify: ["make verify"]` | `verify[1]` must be a list of arguments. Use `verify: [[make, verify]]`. |
| Set `setup: [[../prepare]]` | `setup[1]` must name an approved program. Use a runner-approved command. |
