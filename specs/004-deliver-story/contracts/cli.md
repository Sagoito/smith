# CLI contract

`smith run --deliver story.md` authorizes delivery to the private Smith
origin on GitHub from current main. Consent survives clarification. The
default remains local. Resume and show cannot add delivery authority.
Show prints branch, known PR link and consumed cycles. Delivery returns
zero only after readiness, one on failure, 124 on timeout and 130 on interrupt.
Existing input, pause and decline codes apply.
