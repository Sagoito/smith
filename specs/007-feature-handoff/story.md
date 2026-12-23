Show the active execution time of a saved run to an engineer using smith show.
Preserve existing report compatibility and add focused regression tests.

## Acceptance criteria
- smith show <id> prints active elapsed time in whole milliseconds with an ms unit for completed and paused runs.
- Use the saved active duration, excluding human waits. Truncate fractional milliseconds.
- Preserve existing output fields, exit behavior and stored report bytes. Reports without a duration remain readable.
- Showing a saved report does not invoke a model.
