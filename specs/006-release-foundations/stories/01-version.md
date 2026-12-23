As a Smith operator I want to identify the running binary when reporting a problem. Add a version command, update help and README, and add focused tests. Keep the existing commands compatible.

## Acceptance criteria
- smith version exits 0 and prints exactly one line in the form smith VERSION (COMMIT) without starting an agent or contacting a service.
- A plain local build prints smith dev (unknown). A build with Go linker values main.version=v0.1.0 and main.commit=abc1234 prints smith v0.1.0 (abc1234).
- Both help flags list the version command. Extra arguments to version are rejected with exit 2.
