# Trusted delivery target

[Issue #63](https://github.com/Sagoito/smith/issues/63)

## US1 · Authorize a repository

Use operator settings for one public GitHub repository and publishing login.
Default to Smith. Require explicit authorization for a different repository.
Only accept matching issue URLs and daemon requests. Preserve local file runs.

## US2 · Keep authority through delivery

Bind the repository, account and base at intake. Check the original settings
and authenticated identity on resume and before each write. Require matching
fetch and push origins, public non-fork metadata, the pinned main revision
and passing Verify. Use the same host login for Git and GitHub operations.

## Success criteria

Exercise the default and another authorized repository with fake hosts.
Reject mismatches, redirections and missing credentials without unauthorized
writes. Keep credentials private. Document the settings and refusal behavior.
