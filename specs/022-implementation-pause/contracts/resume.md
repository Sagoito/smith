# Local clarification

A material question returns exit 3 with the run ID and next question number
in headless mode or at EOF. Use the same checkout and original binary.

```sh
smith show "$id"
smith resume "$id" --question 2 --answer milliseconds
```

Stale answers, invalid checkpoints and drift stop before dispatch. A
matching answer continues the retained edits with the original models.
Waiting costs no active time. The shared three-question limit and four
implementation calls still apply. The last call cannot request another
attempt. A daemon question requires human review. Only final verification
and fresh independent review can authorize publication.
