# V4-008 — Native i18n

Status: Proposed

## Objective

Port localized catalog loading, precedence and interpolation without embedding user-facing prose in Go.

## Scope and dependencies

Depends on V4-002, V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare every shipped catalog's key and placeholder sets; exercise locale precedence, fallback, malformed/unknown locales, and exact diagnostics. Machine keys and plan fields must not change with locale.
- Check invalid locale or placeholder input does not read outside the catalog boundary or disclose unintended environment or file contents.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
