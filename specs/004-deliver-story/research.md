# Delivery decisions

- Use an isolated Git index rooted at the original commit. Hash file bytes during
  fingerprinting to avoid publishing unrelated staged blobs or applying clean
  filters. A checked parent and explicit remote lease protect competing updates.
- Use GitHub CLI with a fixed repository and host. This reuses operator login
  and avoids embedding tokens or introducing an SDK. Match the repository's
  single Verify workflow by event, branch, revision and attempt. Require a
  successful verify job. The Actions run covers the whole cycle.
- Limit repair input to a diagnostic tied to a changed file. A recognized
  network failure permits one rerun. Generic failures need inspection.
  Poll under the original context and bound discovery of missing draft checks.
- Restrict publication to new opt-in runs so the original trusted baseline
  remains available through repair. A standalone publish command would need
  to reconstruct that baseline and validate old reports.
