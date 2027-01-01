# Skelepress

![Skelepress](docs/brand/logo/skelepress-logo-readme.svg)

[![Legacy CI](https://github.com/pablobernardo/skelepress/actions/workflows/ci.yml/badge.svg)](https://github.com/pablobernardo/skelepress/actions/workflows/ci.yml)

## 4.x development branch — experimental

Skelepress is a standalone, local-first publishing CLI for PDF, EPUB and HTML with declarative configuration. `4.x-dev` integrates the migration to a complete Go runtime with validated interchangeable adapters at 4.0.0. Replacing external engines is not required for 4.0.0. The prototype is not a release; [release-channel isolation](odd/tasks/v4-036-release-channel-isolation.md) blocks all experimental tags and publication.

The Go CLI exposes help, version, `info --json`, environment-based `locale show`,
configuration validation, and an explicit command-availability check. On macOS
ARM64 it can publish a controlled local PDF project once, including supported
PNG and JPEG illustrations. The Go CLI does not install or update the toolkit.
Bash/Python remains the compatibility reference. Manifest-driven `skelepress book`
and the Python Bookkit builder are temporarily absent from this branch; use the
[stable 3.x workflow](docs/user/migration.md#bookkit-on-the-development-branch) for manifests.

```sh
go test ./...
go run ./cmd/skelepress version
go run ./cmd/skelepress info --json
go run ./cmd/skelepress doctor -c skelepress.config.yaml # a validated project config
```

For a first publication, run **one** of these with the development binary:

```sh
cd mi-libro
skelepress render                         # ./skelepress.config.yaml only
skelepress render -c mi-libro.yaml         # explicit file instead
skelepress render --config mi-libro.yaml   # same selection
```

Use a private, quiescent local APFS project with Pandoc and XeLaTeX on PATH.
The default template and filters are embedded. The bounded M2/M4 profile
requires PDF with consolidated Markdown, not custom templates or other formats.
The configured output directory must **not exist**, even empty. Its physical
parent must already be private (0700), owned by you and pass security checks.
To publish again, select a new `output.dir`; never delete an existing result
to retry. See the [native contract](odd/migration/compatibility-contract.md#first-pdf-publication).

`doctor -c` (also `--config`) checks `runtime.required_commands` on PATH
without running tools. For PDF (including omitted formats and mixed selections),
it also checks `pandoc` and the configured `pandoc.pdf_engine` even with
`required_commands: []`. Omitting the list is invalid. With `runtime.strict: false`,
other missing tools warn, but either missing PDF tool still fails the check.
Availability does not establish engine support or render readiness: no version,
package or smoke tests run. It uses the prototype's existing config-file
admission rules; the tests exercise local APFS on macOS ARM64.

See the [internal migration plan](odd/migration/README.md), [contributor guidance](CONTRIBUTING.md)
and [V4 status index](odd/v4-index.md). The module and foundation CI pin Go 1.27.4.
[Foundation checks](odd/tasks/v4-005-go-foundation.md) do not establish publishing
acceptance on any platform.

## Stable toolkit

For production use, follow the [stable documentation](https://press.skele.foo/). [`main`](https://github.com/pablobernardo/skelepress/tree/main) stays the stable release line until approved 4.0.0 cutover. The existing [`3.x`](https://github.com/pablobernardo/skelepress/tree/3.x) branch is the long-term maintenance line; 3.x is frozen except for critical security, data integrity and blocking compatibility patches. The [installation](docs/user/install.md), [usage](docs/user/usage.md), [books](docs/user/books.md) and [agent skill](skills/skelepress-documentation/SKILL.md) describe the legacy runtime, not the Go prototype.

## Built with Gentle AI

The 2.0.0 refactor was built with [Gentle AI](https://github.com/Gentleman-Programming/gentle-ai#built-with-gentle-ai). This acknowledgement does not imply official affiliation or endorsement by Gentle AI, Gentle Shell or Pi.

## License

MIT.

## Author

Pablo Bernardo — https://github.com/pablobernardo
