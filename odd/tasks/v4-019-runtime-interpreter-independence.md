# V4-019 — Runtime interpreter independence

Status: Proposed

## Objective

Prove the installed Go CLI runs without Bash, Python, or Ruby as toolkit runtime requirements. Retain the legacy source, entrypoint, and tests as the reference; deleting them requires a separate approved cutover.

## Scope and dependencies

Depends on V4-015, V4-016, V4-017. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Use installed packages on native macOS, Linux and Windows with the toolkit interpreters unavailable to the CLI. Cover all runtime commands, including failure paths, real renders with declared external engines, and explicit update/rollback using controlled release fixtures.
- Check launchers and subprocess traces for indirect interpreter calls or fallback to the legacy runtime. Document scoped external engine requirements separately from toolkit runtime requirements. Do not delete, move or make the legacy reference untestable.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
