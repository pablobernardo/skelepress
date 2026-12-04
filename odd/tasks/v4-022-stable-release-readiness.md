# V4-022 — Stable release readiness

Status: Proposed

## Objective

Decide whether the candidate meets the 4.0.0 stable readiness criteria and record remaining gaps. Readiness is evidence for a separate cutover/publication decision, not approval to release.

## Scope and dependencies

Depends on V4-020, V4-021. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Review complete Go runtime and interchangeable validated adapters, real format and platform results, reproducible packaging, approved compatibility exceptions, migration guide/examples/changelog, rollback, and verified release-channel/Pages isolation. Native engine replacement is not a 4.0.0 prerequisite.
- Record the exact candidate and evidence against the [release gates](../migration/release-strategy.md). Track open criteria explicitly; do not merge, tag, dispatch, publish, or modify settings through this task.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
