# Delivery state

A run may own one delivery with a unique branch, pull number and ordered
cycles. Each cycle records a commit, workflow run, attempt and result.
Its position charges the budget even when the external write is uncertain.

Local approval → reserve cycle → push → create or validate draft → observe CI.
Success → attach evidence → revalidate → request review. Transient failure →
reserve rerun. Attributable failure → reuse remaining corrections and gates →
reserve update. Other failures stop. Only clarification can resume.
