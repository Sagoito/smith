# Intake decisions

The [daemon reader](../../internal/orchestrator/intake.go) already
validates URLs, paginates comments and pins file requests. Call it from
shared preflight. Routing the CLI through the daemon would remove terminal
clarification and change delivery behavior.

The reader normalizes checklists and whitespace. Keep the original text
alongside the normalized story so the operator can audit that conversion.
Keep the brief outside the criteria parser. The existing resume path loads
the private journal under lock, so it can reuse the captured assignment
without requesting a fresh issue.
