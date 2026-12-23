---
name: behavioral-verification
description: Trace a requested behavior to the interface where the user experiences it. Use during implementation and review of observable changes.
---

Identify the user, requested outcome and delivery interface from the story
and confirmed decisions before interpreting individual acceptance criteria.
The criteria do not replace the description.

Trace the behavior through the actual delivery point, including unchanged
code. For a CLI display, check what reaches stdout or stderr. A value saved
to a report alone cannot establish that the user sees it in the terminal.

When implementing, exercise the requested interface where possible. When
reviewing, inspect the code and supplied evidence within the review permissions.
Cite where the user encounters the result and distinguish observed behavior
from assumptions.

When changing a shared function, trace its other callers. Identify one
neighboring operation that should stay unchanged. Prefer an edit at the
requested interface when the shared change would affect that operation.
Check the neighboring behavior during implementation and flag unintended
changes during review, even when the requested example passes.
