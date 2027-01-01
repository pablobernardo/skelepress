# 4.x ODD index

This is the canonical task status register for `4.x-dev`. Use the [roadmap](migration/roadmap.md)
to choose the next functional outcome. IDs are local, not issue numbers or a
delivery sequence. Dependencies are direct prerequisites for acceptance.
Task notes record evidence at the time of each slice, not necessarily its final integration status.

**Public** means callable through the development Go CLI, not released.
**Internal** means integrated for a bounded use such as qualification.
**Partial** leaves acceptance criteria open. **Complete** requires evidence for
the whole task. Pending work remains in scope; blocked work needs a prerequisite
resolved. Deferred work is outside the active 4.0.0 plan.

## Development transition

T1 native PDF acceptance (#349) and T2 [independent Go tests](tasks/native-test-independence.md)
(#351) are integrated. [T3](tasks/generational-cutover.md) records
[ADR 009](migration/adr/009.md). T4 retirement awaits separate authorization;
T5 consolidation does not replace V4-019 or release acceptance.

## PDF milestones on macOS ARM64

- **M1:** [Fixture](tasks/v4-013-render-executor.md#m11--minimal-pdf-fixture-contract),
  [assembly](tasks/v4-013-render-executor.md#m12--deterministic-markdown-assembly) and
  [qualified chapter reads](tasks/v4-013-render-executor.md#m13--qualified-local-chapter-reading)
  (#315–317) led to the [first real PDF](tasks/v4-013-first-native-pdf.md) (#321)
  and [standalone execution](tasks/v4-013-standalone-native-pdf.md) (#322).
- **[M2](tasks/m2-local-pdf.md) (#323):** integrated controlled local PDF projects in `pdfqual`.
- **M3:** historical public render and regeneration candidate, not integrated.
  It remains administratively frozen. Its review obligations are unchanged.
- **[M4](tasks/m4-illustrated-pdf.md) (#328):** extended M2 with bounded local
  illustrations in `pdfqual`, not the public render command.

## Task register

Keep [baseline fixtures](tasks/v4-002-compatibility-baseline.md) and compatibility
and security checks with each slice. Follow the [testing strategy](migration/testing-strategy.md)
and record approved exceptions in the [breaking-change register](migration/breaking-change-register.md).

| ID | Task | Depends on | Status |
| --- | --- | --- | --- |
| V4-001 | [Migration governance correction](tasks/v4-001-migration-governance.md) | None | Complete |
| V4-002 | [Compatibility baseline](tasks/v4-002-compatibility-baseline.md) | V4-001 | Baseline integrated (#287); local evidence accepted, not full parity |
| V4-003 | [Dependency and security audit](tasks/v4-003-dependency-audit.md) | V4-001 | Initial audit integrated (#287); local verification, not platform certification |
| V4-004 | [Go spike](tasks/v4-004-go-spike.md) | V4-001 | Complete |
| V4-005 | [Go foundation](tasks/v4-005-go-foundation.md) | V4-004 | Foundation integrated; scoped hosted acceptance in [#286](https://github.com/pablobernardo/skelepress/pull/286) |
| V4-006 | [Native CLI](tasks/v4-006-native-cli.md) | V4-002, V4-005 | Partial · Public CLI subset (#288); full command parity pending |
| V4-007 | [Native configuration](tasks/v4-007-native-configuration.md) | V4-002, V4-003, V4-005 | Partial · Public configuration validation and early render rejection (#302, #306); platform coverage open |
| V4-008 | [Native i18n](tasks/v4-008-native-i18n.md) | V4-002, V4-005 | Partial · Public localized diagnostics and environment-only `locale show`; persistence pending |
| V4-009 | [Process runner](tasks/v4-009-process-runner.md) | V4-005 | Partial · Internal bounded runner (#319); native AMD64 and full acceptance pending |
| V4-010 | [Capability adapters](tasks/v4-010-capability-adapters.md) | V4-003, V4-009 | Partial · Internal Pandoc and XeLaTeX execution; adapter coverage across formats pending |
| V4-011 | [Doctor and preflight](tasks/v4-011-doctor-and-preflight.md) | V4-006, V4-007, V4-008, V4-010 | Partial · [Explicit-config doctor](migration/compatibility-contract.md#native-doctor--pdf-availability) checks declared commands and PDF tools, not render readiness |
| V4-012 | [Render planner](tasks/v4-012-render-planner.md) | V4-007 | Partial · Internal PDF inputs, discovery and chapter selection (#307–311); full plan contract open |
| V4-013 | [Render executor](tasks/v4-013-render-executor.md) | V4-011, V4-014 | Partial · [First public PDF publication](tasks/native-first-publication.md) on macOS ARM64; no regeneration |
| V4-014 | [Resource management](tasks/v4-014-resource-management.md) | V4-010, V4-012 | Partial · Controlled local PNG/JPEG handling (#328); broader resource parity pending |
| V4-015 | [Bookkit](tasks/v4-015-bookkit.md) | V4-013 | Pending · No Go Bookkit command |
| V4-016 | [Updater](tasks/v4-016-updater.md) | V4-006, V4-008 | Pending · No Go updater |
| V4-017 | [Distribution](tasks/v4-017-distribution.md) | V4-005 | Partial · Internal package inspection and toolkit verification (#312, #320); not an installer |
| V4-018 | [Differential tests](tasks/v4-018-differential-tests.md) | V4-015 | Partial · Slice evidence including configuration (#302); cross-format aggregation pending |
| V4-019 | [Runtime interpreter independence](tasks/v4-019-runtime-interpreter-independence.md) | V4-015, V4-016, V4-017 | Pending · Internal standalone PDF evidence is not installed runtime independence |
| V4-020 | [Beta.1 gate](tasks/v4-020-beta1-gate.md) | V4-018, V4-019, V4-036 | Blocked · Runtime, differential, platform and isolation evidence required |
| V4-021 | [Stable hardening](tasks/v4-021-stable-hardening.md) | V4-018, V4-019 | Pending · Stable hardening and real platform acceptance |
| V4-022 | [Stable release readiness](tasks/v4-022-stable-release-readiness.md) | V4-020, V4-021 | Blocked · Beta, hardening and verified channel isolation required |
| V4-023 | [Native WebP spike](tasks/v4-023-native-webp-spike.md) | V4-022 | Deferred |
| V4-024 | [Native WebP adapter](tasks/v4-024-native-webp-adapter.md) | V4-023 | Deferred |
| V4-025 | [Native Mermaid spike](tasks/v4-025-native-mermaid-spike.md) | V4-022 | Deferred |
| V4-026 | [Native Mermaid adapter](tasks/v4-026-native-mermaid-adapter.md) | V4-025 | Deferred |
| V4-027 | [Document model spike](tasks/v4-027-document-model-spike.md) | V4-022 | Deferred |
| V4-028 | [Native document model](tasks/v4-028-native-document-model.md) | V4-027 | Deferred |
| V4-029 | [Native HTML writer](tasks/v4-029-native-html-writer.md) | V4-028 | Deferred |
| V4-030 | [Native EPUB writer](tasks/v4-030-native-epub-writer.md) | V4-028 | Deferred |
| V4-031 | [Native LaTeX spike](tasks/v4-031-native-latex-spike.md) | V4-022 | Deferred |
| V4-032 | [Native LaTeX writer](tasks/v4-032-native-latex-writer.md) | V4-028, V4-031 | Deferred |
| V4-033 | [Pandoc removal gate](tasks/v4-033-pandoc-removal-gate.md) | V4-029, V4-030, V4-032 | Deferred |
| V4-034 | [Performance benchmarks](tasks/v4-034-performance-benchmarks.md) | V4-018 | Cross-cutting · Measure only for a demonstrated need |
| V4-035 | [Native release gate](tasks/v4-035-native-release-gate.md) | V4-024, V4-026, V4-033, V4-034 | Deferred · Conditional on native replacements |
| V4-036 | [Release channel isolation](tasks/v4-036-release-channel-isolation.md) | V4-001 | Partial · [Local compatibility evidence, phases 1–2.1](tasks/v4-036-compatibility.md) (#327); experimental tags and publication blocked |
