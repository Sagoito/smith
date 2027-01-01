# M4.1 interfaces

## CLI and archives

| Input | Expected result |
| --- | --- |
| `smith version` from a local build | Exit 0, stdout `smith dev (unknown)` and a newline |
| `smith version` from a stable archive | Exit 0, stdout `smith vX.Y.Z (FULL_SHA)` and a newline |
| `smith version --short` | Exit 0, stdout `dev` for a local build or the injected version for a release build, followed by a newline |
| `smith version extra` | Usage and exit 2 |
| `smith -h` and `smith --help` | Exit 0, include `smith version` |

Use `main.version` and `main.commit`. The public command is `version`.
Use `smith_vX.Y.Z_OS_ARCH.tar.gz` for linux and darwin, each amd64 and arm64.
Each archive contains the executable `smith`. The manifest contains exactly
four SHA-256 entries. Snapshot names carry a distinct development suffix.
A snapshot cannot be published as stable.

## Verify

Keep `.github/workflows/verify.yml`, workflow `Verify`, final job `verify`,
the `pull_request` event including drafts and `push` on main.

| Required job | Reproduction after make tools |
| --- | --- |
| quality | `make quality` runs format, native build, vet, lint and aggregate controls |
| tests | `make tests` runs offline tests excluding the acceptance group, with race detection |
| security | `make security` runs vulnerability and secret checks |
| build-linux | `make build-linux` builds both Linux targets |
| build-macos | `make build-macos` builds both Darwin targets |
| acceptance | `make acceptance` runs the scripted run, resume and delivery cases with race detection |

`make verify` composes all six. `verify` must explicitly depend on all six,
run even after upstream failures when the run permits it, and accept only six
successes. Cancellation of the workflow never authorizes readiness. Test the
workflow wiring as well as result aggregation. No PR needs a live model or
write token. Main-only release jobs never contribute to the PR aggregate.

## Release authority

Use a disabled-by-default repository switch. A verified main push may run the
proposal job with only necessary contents, PR and labeling access. A release
merge permits the separate publisher to write contents. Use reviewed action
SHAs and a pinned GoReleaser build. Keep credentials out of archive builds,
Smith agents and PR jobs. Never trust a workflow or artifact from a PR to
supply executable code for a privileged release step. See [state rules](../data-model.md).
