# V4-018 — Differential tests

Status: Proposed

## Objective

Aggregate cross-format differential evidence from the runtime slices against V4-002's pinned source and fixtures; add only integration coverage not already owned by a slice.

## Scope and dependencies

Depends on V4-015. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Assemble CLI, diagnostics, configuration, plans, book and real PDF/EPUB/HTML observations for two distinct consumer layouts. Include omissions, negative cases and rejected-input no-side-effect results; update the [breaking-change register](../migration/breaking-change-register.md) for any intentional difference.
- Compare PDF text, pagination, links, fonts and raster evidence; EPUB package, navigation, EPUBCheck and reader behavior; HTML DOM, embedded resources and browser behavior. Normalize only known volatile fields and record independent editorial/visual findings; see the [testing strategy](../migration/testing-strategy.md).
- Aggregate V4-007 public CFG-01 and V4-013 mandatory public render NEG-01 separately. Legacy render rejections and unavailable Go dispatch do not substitute for native integration evidence.
- Distinguish slice tests and cross-format observations from distribution/update acceptance in V4-020/V4-021. Do not defer slice fixture design or checks to this task.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
