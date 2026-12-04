# Skelepress

![Skelepress](docs/brand/logo/skelepress-logo-readme.svg)

[![Legacy CI](https://github.com/pablobernardo/skelepress/actions/workflows/ci.yml/badge.svg)](https://github.com/pablobernardo/skelepress/actions/workflows/ci.yml)

## 4.x development branch — experimental

Skelepress is a standalone, local-first publishing CLI for PDF, EPUB and HTML with declarative configuration. `4.x-dev` integrates the migration to a complete Go runtime with validated interchangeable adapters at 4.0.0. Native engine replacements follow progressively during 4.x. The prototype is not a release; [release-channel isolation](odd/tasks/v4-036-release-channel-isolation.md) blocks all experimental tags and publication.

The Go foundation currently exposes only machine-readable prototype identity. It does not render publications, install or update anything. The existing Bash/Python implementation remains the compatibility reference.

```sh
go test ./...
go run ./cmd/skelepress version
go run ./cmd/skelepress info --json
```

See the [internal migration plan](odd/migration/README.md), [contributor guidance](CONTRIBUTING.md) and [ODD index](odd/v4-index.md). The module and foundation CI pin Go 1.27.4. The [foundation evidence](odd/tasks/v4-005-go-foundation.md) separates verified local macOS ARM64 execution from builds for all six targets and pending hosted checks. No platform has earned 4.x publishing acceptance from these checks.

## Stable toolkit

For production use, follow the [stable documentation](https://press.skele.foo/). [`main`](https://github.com/pablobernardo/skelepress/tree/main) stays the stable release line until approved 4.0.0 cutover. The existing [`3.x`](https://github.com/pablobernardo/skelepress/tree/3.x) branch is the long-term maintenance line; 3.x is frozen except for critical security, data integrity and blocking compatibility patches. The [installation](docs/user/install.md), [usage](docs/user/usage.md), [books](docs/user/books.md) and [agent skill](skills/skelepress-documentation/SKILL.md) describe the legacy runtime, not the Go prototype.

## Built with Gentle AI

The 2.0.0 refactor was built with [Gentle AI](https://github.com/Gentleman-Programming/gentle-ai#built-with-gentle-ai). This acknowledgement does not imply official affiliation or endorsement by Gentle AI, Gentle Shell or Pi.

## License

MIT.

## Author

Pablo Bernardo — https://github.com/pablobernardo
