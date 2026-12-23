As the maintainer I want conventional commits to accumulate into a single Release Please PR and a human merge of that PR to automatically deliver the verified binaries to a private GitHub Release. Prepare only a local candidate for review. Do not change remote settings, use credentials, push, tag or publish. Assume the existing Verify workflow, planned GoReleaser config and version command. Document missing prerequisites without inventing action SHAs.

## Acceptance criteria
- Only a successful Verify push on main can start release work. Keep PR runs read-only. Serialize release work, stop stale runs, and scope writes to the jobs that require them.
- Use Release Please in PR-only mode and a root version manifest, targeting v0.1.0 initially. No stable release on an ordinary feature merge. A human owns the release PR merge.
- Bind any tag and release to the exact verified release commit. Require four archives plus SHA256SUMS before publication. No dependency on a second tag-triggered workflow, duplicate release, tag movement or silent asset overwrite.
- Document how to rehearse without writing to GitHub and how an operator safely resumes a partial release. Missing authority or uncertain state must stop publication.
