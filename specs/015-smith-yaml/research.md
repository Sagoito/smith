# Decisions

- Use an argument list per command. The host can preserve argument boundaries
  without parsing shell text. Existing project scripts remain responsible for
  multi-step operations.
- Keep baseline and candidate checks explicit. An empty list or implicit
  fallback could create a false success. The Smith example uses the same
  gate for both stages.
- Separate a ready runner's preflight from cold setup and the full baseline.
  Cached dependencies save time. They provide no evidence for a revision.
- Name skills and tools by approved identifiers. Only the operator can
  supply a server connection or scoped identity. The repository can request
  a subset of that grant.
