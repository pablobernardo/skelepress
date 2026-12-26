# 4.x ODD index

IDs are local planning identifiers, not GitHub issue numbers. Dependencies list only direct prerequisites; unrelated slices can proceed independently. V4-001 and V4-004 are complete. V4-005 scoped hosted evidence was accepted in [PR #286](https://github.com/pablobernardo/skelepress/pull/286). V4-002 local evidence is accepted. V4-003 is locally verified and awaits maintainer review; other tasks are proposed. Existing ODD history and tasks are preserved.

Track public fixtures from [V4-002](tasks/v4-002-compatibility-baseline.md) and compatibility/security checks in the owning slices; [V4-018](tasks/v4-018-differential-tests.md) aggregates cross-format evidence. Follow the [testing strategy](migration/testing-strategy.md) and record approved exceptions in the [breaking-change register](migration/breaking-change-register.md).

**M1 (approved, internal):** Generate one real PDF with the native Go runtime and existing Pandoc/XeLaTeX integration on macOS ARM64. [M1.3 — qualified local chapter reading](tasks/v4-013-render-executor.md#m13--qualified-local-chapter-reading) connects the [M1.1 fixture](tasks/v4-013-render-executor.md#m11--minimal-pdf-fixture-contract) to [M1.2 assembly](tasks/v4-013-render-executor.md#m12--deterministic-markdown-assembly). This milestone does not change final task dependencies, platform and compatibility commitments, or release authority.

**Hold:** [V4-036](tasks/v4-036-release-channel-isolation.md) blocks all experimental tags and publication; neither beta nor stable readiness authorizes a release. Deferred native work starts only after separately approved stable cutover, then proceeds by capability.

| ID | Task | Depends on | Status |
| --- | --- | --- | --- |
| V4-001 | [Migration governance correction](tasks/v4-001-migration-governance.md) | None | Complete |
| V4-002 | [Compatibility baseline](tasks/v4-002-compatibility-baseline.md) | V4-001 | Local evidence accepted; delivery pending |
| V4-003 | [Dependency and security audit](tasks/v4-003-dependency-audit.md) | V4-001 | Audit locally verified; review pending |
| V4-004 | [Go spike](tasks/v4-004-go-spike.md) | V4-001 | Complete |
| V4-005 | [Go foundation](tasks/v4-005-go-foundation.md) | V4-004 | Scoped hosted acceptance recorded in PR #286 |
| V4-006 | [Native CLI](tasks/v4-006-native-cli.md) | V4-002, V4-005 | Proposed |
| V4-007 | [Native configuration](tasks/v4-007-native-configuration.md) | V4-002, V4-003, V4-005 | Proposed |
| V4-008 | [Native i18n](tasks/v4-008-native-i18n.md) | V4-002, V4-005 | Proposed |
| V4-009 | [Process runner](tasks/v4-009-process-runner.md) | V4-005 | Proposed |
| V4-010 | [Capability adapters](tasks/v4-010-capability-adapters.md) | V4-003, V4-009 | Proposed |
| V4-011 | [Doctor and preflight](tasks/v4-011-doctor-and-preflight.md) | V4-006, V4-007, V4-008, V4-010 | Proposed |
| V4-012 | [Render planner](tasks/v4-012-render-planner.md) | V4-007 | Proposed |
| V4-013 | [Render executor](tasks/v4-013-render-executor.md) | V4-011, V4-014 | Proposed |
| V4-014 | [Resource management](tasks/v4-014-resource-management.md) | V4-010, V4-012 | Proposed |
| V4-015 | [Bookkit](tasks/v4-015-bookkit.md) | V4-013 | Proposed |
| V4-016 | [Updater](tasks/v4-016-updater.md) | V4-006, V4-008 | Proposed |
| V4-017 | [Distribution](tasks/v4-017-distribution.md) | V4-005 | Proposed |
| V4-018 | [Differential tests](tasks/v4-018-differential-tests.md) | V4-015 | Proposed |
| V4-019 | [Runtime interpreter independence](tasks/v4-019-runtime-interpreter-independence.md) | V4-015, V4-016, V4-017 | Proposed |
| V4-020 | [Beta.1 gate](tasks/v4-020-beta1-gate.md) | V4-018, V4-019, V4-036 | Proposed |
| V4-021 | [Stable hardening](tasks/v4-021-stable-hardening.md) | V4-018, V4-019 | Proposed |
| V4-022 | [Stable release readiness](tasks/v4-022-stable-release-readiness.md) | V4-020, V4-021 | Proposed |
| V4-023 | [Native WebP spike](tasks/v4-023-native-webp-spike.md) | V4-022 | Proposed |
| V4-024 | [Native WebP adapter](tasks/v4-024-native-webp-adapter.md) | V4-023 | Proposed |
| V4-025 | [Native Mermaid spike](tasks/v4-025-native-mermaid-spike.md) | V4-022 | Proposed |
| V4-026 | [Native Mermaid adapter](tasks/v4-026-native-mermaid-adapter.md) | V4-025 | Proposed |
| V4-027 | [Document model spike](tasks/v4-027-document-model-spike.md) | V4-022 | Proposed |
| V4-028 | [Native document model](tasks/v4-028-native-document-model.md) | V4-027 | Proposed |
| V4-029 | [Native HTML writer](tasks/v4-029-native-html-writer.md) | V4-028 | Proposed |
| V4-030 | [Native EPUB writer](tasks/v4-030-native-epub-writer.md) | V4-028 | Proposed |
| V4-031 | [Native LaTeX spike](tasks/v4-031-native-latex-spike.md) | V4-022 | Proposed |
| V4-032 | [Native LaTeX writer](tasks/v4-032-native-latex-writer.md) | V4-028, V4-031 | Proposed |
| V4-033 | [Pandoc removal gate](tasks/v4-033-pandoc-removal-gate.md) | V4-029, V4-030, V4-032 | Proposed |
| V4-034 | [Performance benchmarks](tasks/v4-034-performance-benchmarks.md) | V4-018 | Proposed |
| V4-035 | [Native release gate](tasks/v4-035-native-release-gate.md) | V4-024, V4-026, V4-033, V4-034 | Proposed |
| V4-036 | [Release channel isolation](tasks/v4-036-release-channel-isolation.md) | V4-001 | In progress |
