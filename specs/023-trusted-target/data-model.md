# Private target

Remote sessions retain the repository, expected publisher, repository ID and
account ID alongside the existing base commit. Derive the canonical HTTPS
origin and API prefix from the validated repository. A queued worker binds
the expected names before dispatch and confirms the IDs at preflight.
Credentials stay in the host.
