# Data model

- **Assessment.note** is the trimmed actionable assessment summary, at most
  2,048 UTF-8 bytes. Omit an empty or oversized value in full. Treat the
  contents as untrusted observations.
- **Assessment.scope** is the current run, confirmed answers and base commit.
  Discard an earlier note on clarification. Stop on base drift as today.
- **Trial.variant** is baseline or handoff. Record pinned runner and target
  commits privately alongside the trial.
- **Trial.measurements** include active milliseconds, calls and elapsed
  milliseconds by stage, and token totals only where all attempts report
  the corresponding field. Missing usage remains unknown.
- **Trial.verdict** records independent correctness, manual interventions,
  handoff fallback and delivery outcome separately. Missing observations
  remain unknown. No causal inference from a single pair.
