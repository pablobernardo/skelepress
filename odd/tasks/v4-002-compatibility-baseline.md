# V4-002 — Compatibility baseline

Status: Proposed

## Objective

Pin the legacy source and published-release references separately. Capture the CLI, configuration, install/update, and format behavior that the migration must preserve.

## Scope and dependencies

Depends on V4-001. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Use the [fixed source baseline](../migration/baseline.md) in an isolated checkout. Record the source commit, release tag and peeled commit, exact commands, tool versions, platform, and observed legacy gate results. Do not equate the source commit with the tag or assume either passed.
- Seed public fixture inputs and expected observations early: two distinct consumer layouts, CLI output and exit cases, valid and rejected schema/path cases, locale and plan examples, actual PDF/EPUB/HTML, and local install/update response fixtures. Identify which slice owns and extends each fixture. Keep consumer data private.
- Document gaps and known volatile fields rather than normalizing away differences. Consult the [compatibility contract](../migration/compatibility-contract.md) and [testing strategy](../migration/testing-strategy.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
