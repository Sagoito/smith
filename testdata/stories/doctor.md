Make doctor more useful when a tool is absent. Include the missing command's name and a suggestion to check PATH. Keep the existing output for installed tools and add a focused regression test.

## Acceptance criteria
- Each missing tool is named and its output explains how to check PATH.
- Doctor still checks the remaining tools and exits 1 if any are absent.
- Installed tools still show their resolved paths.
