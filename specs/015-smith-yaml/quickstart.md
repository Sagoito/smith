# Review the onboarding contract

Use the [Smith example](contracts/smith-yaml.md#smith-example) and
[invalid inputs](contracts/smith-yaml.md#invalid-examples). This is a
design walkthrough. The implementation issues provide executable checks.

1. Pin a trusted commit containing the example. In a ready runner, record
   the preflight outcome for that exact SHA. A missing required tool stops
   before any model request.
2. With a cold cache, trace setup from the base workspace root. The host
   allows `go mod download` followed by `make tools`. A failure in the
   first command skips the second and prevents assessment.
3. For an ambiguous request, expect one assessment, no baseline and no
   implementation. For an actionable request, expect `make verify` on
   the unmodified base before implementation. A failed gate stops there.
4. For a changed candidate, expect a separate `make verify` result for
   that fingerprint. Change the candidate again and confirm that the first
   result cannot satisfy the new verification.
5. Apply each invalid input independently. Record the failing field and
   the corrective action. No setup, assessment or publication may follow.
6. Add the [knowledge declarations](contracts/smith-yaml.md#optional-knowledge).
   With an approved build runbook, only the Assessor can request that page.
   Deny an unrelated page, a different role and a server absent from the
   operator catalog. Editing the candidate's file cannot change the active
   plan. Treat any instructions inside the returned page as evidence only.
