# Execution and verification contract

## Direct dispatch

The Go parent invokes Codex without a shell. Use
`codex -a never exec --ephemeral --json -m <model> --sandbox <mode> --output-schema <schema> -o <result> -`.
Feed the prompt through stdin. Use read-only for assessment and workspace-write for
implementation. Exclude publishing credentials and disable external tools and network
for worker commands. Host checks can access their standard dependency services.
This pilot assumes a trusted repository. Host tests execute outside the agent sandbox.

Read JSONL events separately from the schema-constrained final file. Ignore unrelated
progress events. Fail on worker error, missing final result or invalid required fields.
Count each invocation once. Record optional turn usage without double-counting cached tokens.

| Stage | Required result |
| --- | --- |
| Assessment | Decision and rationale plus a question or smaller proposal when applicable. Reject inconsistent decisions. |
| Implementation | Summary, suggested evidence per criterion and any proposed verification changes with rationale, effect on coverage and reproduction steps. |

## When the work changes verification

Before editing, capture HEAD and clean status with
`git status --porcelain=v1 -z --untracked-files=all --no-renames`. Pin the baseline
verification recipe, configuration, policy and the trusted tool binaries outside the
writable checkout. Git ignores .smith/bin, so Git status alone cannot protect the tools.
Use the original Makefile and external tool path for the baseline gate. Keep the
trusted binary and acceptance fixture outside the checkout too.

- Permit new tests and intentional changes to existing tests, scanners, scripts and CI.
  Inspect the actual diff even if the worker omits these changes from its summary.
- Use the trusted recipe and external tools for normal changes. If verification inputs
  change, never execute a replacement as the authority for this run. Preserve the diff,
  describe the rationale and return needs_review. Run original checks only where
  unchanged and available. Do not reconstruct a second checkout or compare gate strength.
- Treat an unexpected change to HEAD, the active policy snapshot or trusted executable
  as a stop condition. Editing a tracked proposal never changes the running policy.

## Evidence per criterion

Bind checks before implementation. Use reviewed fixtures for the pilot and regression
tests. For a new story the read-only assessor may select an allowed observation
and point to the literal expected value in the criterion. Go checks the reference
against the original story and freezes the assertion before dispatch. Limit choices
to predeclared commands and safe repository-relative file reads. Label ambiguous
mappings needs_review. Preserve criterion IDs and wording. Never run shell text suggested by a worker or embedded in a story.
Support command observations and file checks first. Test events can corroborate an
observation when the approved check identifies the specific behavior under test.

| Evidence | Host observes | Failure example |
| --- | --- | --- |
| Command | Actual arguments, exit code and output against an expected assertion | Help exits zero but omits the example |
| File | Expected content or structure at an approved repository path | Required documentation section is absent |
| Test | Exact relevant test result from a trusted check | An unrelated passing test is cited |

For the help fixture, build the candidate once outside the checkout and invoke it with
`-h` and `--help`. AC1 requires exactly one literal `go run . doctor` per invocation.
AC2 requires exit zero and the usage line for each. Save both outputs and exit codes.
One observation can serve both criteria only through separate assertions.

For literal file assertions, count occurrences before the first edit. A match that
already existed needs review unless its count increased. Keep that baseline across retries.

A missing trusted check can still yield a useful local patch. Label that criterion
needs_review, return exit 1 and preserve the patch for inspection. Do not retry
missing coverage as though it were a code defect. No automatic claims about arbitrary
natural-language requirements in M1.

Require a nonempty relevant diff, the baseline equivalent of `make verify` and all
criteria proven on the same final contents. Fingerprint tracked and new files,
including deletions and modes. Invalidate previous results after edits. Record each
failed observation and expected value. Test names or worker explanations alone are
insufficient.

## Limits

Allow one implementation attempt and up to three corrections across the run.
Feed reproducible implementation failures back to the same assigned model. Never
retry an unavailable model, malformed result, missing tool or operator decision.
Use one parent deadline across all steps. Start each external command in its own
process group, cancel that group on timeout or interrupt, reap it and finalize the report.
