As a maintainer I want a local release rehearsal that produces the same files a private release will ship. Prepare a GoReleaser v2 configuration and a short operator guide. This is a local candidate only. Do not publish, push, create a tag, install tools or change workflows. Use the planned version contract even if it is absent from the current baseline.

## Acceptance criteria
- Build the root CLI as smith for Linux and macOS, each on amd64 and arm64 with CGO disabled. Inject main.version with the v-prefixed tag and main.commit with the full Git SHA.
- Produce four tar.gz archives named smith_VERSION_OS_ARCH.tar.gz using linux or darwin, a v-prefixed version and the architecture. Produce one SHA256SUMS file with one entry per archive.
- Document a no-publish snapshot rehearsal, checksum validation and native version smoke test. Clearly identify any checks that cannot run. Keep artifacts out of Git.
