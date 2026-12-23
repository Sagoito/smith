# Probe success format

An exit-zero probe can print a single JSON array beginning with "smith_v1"
followed by pairs of criterion and observed strings. For example,
`["smith_v1", ["Exact requirement.", "Observed result."]]`. Only publish records
after all checks pass. Use fixed strings from the reviewed script. Never
echo child output into a record. Output must fit the 2,048-byte diagnostic.
Malformed, incomplete, duplicate, truncated or legacy output grants no
coverage. Unmatched story criteria stay open. Only generic check references
are safe in a PR. Exit 10 and other failures retain the 008 meaning.
