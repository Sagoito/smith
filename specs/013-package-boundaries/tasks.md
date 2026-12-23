# Tasks

- [X] T01 Test production imports and remediation in architecture_test.go.
- [X] T02 Extract session, runtime and host operations under internal/.
- [X] T03 Implement sandbox/worktree and inject drivers in cli.go.
- [X] T04 Verify offline behavior with make test and make verify and update docs.

## Verification

- AC1 and AC2 passed with go test ./... and make verify. A temporary copy
  rejected os/exec and sandbox/worktree in orchestration and host in sandbox.
- AC3 passed with the offline fixtures, including race-enabled acceptance.
  The first make test exposed a missing os entry in the candidate test import
  list. Restoring it and adding a file observation regression fixed all three
  replay failures. The subsequent make test passed.
