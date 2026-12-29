# CLI inputs

`smith run [--deliver] [--headless|--interactive] <story.md|issue-url>`

Use an exact HTTPS Smith issue URL with a positive decimal issue number.
A file retains the existing story syntax. Issue input requires a host
GitHub login and uses the same criteria format as daemon intake. A plain
request becomes one criterion. Comments and referenced files are context.

An invalid URL exits 2. A failed issue read or invalid story from GitHub
fails the run before assessment. A paused run exits 3 and uses the usual
`smith resume` command. The original delivery flag remains in force.
