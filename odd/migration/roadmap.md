# Roadmap

Follow the [ODD task index](../v4-index.md). Dependencies reflect required capabilities or evidence, not the order tasks were listed. Own fixtures and differential tests beside the slices they verify; aggregate cross-format evidence in the [differential tests task](../tasks/v4-018-differential-tests.md) rather than waiting until the end to define it.

- **4.0.0-beta.1:** complete Go runtime using existing engines, with compatibility and platform evidence. The prior 56–97 effective-hour estimate includes preparation and is provisional.
- **4.0.0 stable:** hardening, real platform and format acceptance, packaging, and compatibility. Re-estimate after baseline evidence. [V4-022](../tasks/v4-022-stable-release-readiness.md) records readiness only. [Release channel and Pages isolation](../tasks/v4-036-release-channel-isolation.md) blocks experimental tags or publication.
- **Later 4.x:** evaluate native WebP, Mermaid, a document model, and native HTML, EPUB, and LaTeX writers as deferred capability work. After stable, independent spikes need not wait for unrelated native engines. Converge only where capabilities actually share a prerequisite. The prior full native estimate (148–293 hours) is provisional and excludes unknown Windows regressions. No release dates are promised.

## Pending decisions

| Decision | Responsible work |
| --- | --- |
| CLI parsing strategy | [Native CLI](../tasks/v4-006-native-cli.md) |
| YAML parser and schema validation libraries | [Native configuration](../tasks/v4-007-native-configuration.md) |
| Minimum supported OS versions | [Go foundation](../tasks/v4-005-go-foundation.md) and [stable platform hardening](../tasks/v4-021-stable-hardening.md) |
| Windows installation and update mechanics | [Updater](../tasks/v4-016-updater.md) and [distribution](../tasks/v4-017-distribution.md) |
| Artifact signing and provenance mechanisms | [Distribution](../tasks/v4-017-distribution.md), subject to the [release isolation barrier](../tasks/v4-036-release-channel-isolation.md) |
| PDF toolchain optimization | [Performance benchmarks](../tasks/v4-034-performance-benchmarks.md) |
| Native engines and libraries | [Deferred ADR 006](adr/006.md); capability spikes in the [ODD task index](../v4-index.md) |

These decisions are deferred, not approved for implementation or adoption here.
