# V4-033 — Pandoc removal gate

Status: Proposed

## Objective

Determine whether the external Pandoc adapter is eligible for removal across all formats. Keep it until separately authorized cutover.

## Scope and dependencies

Depends on V4-029, V4-030, V4-032. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Review independent PDF, EPUB and HTML parity, support for legacy extensions, custom templates and filters, and migration/rollback plans. Record approved exceptions centrally; inability to port a capability is not removal approval.
- Confirm no implicit fallback hides a failing native path and that approved migration preserves supported contracts across platforms and both consumer layouts.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
