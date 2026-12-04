# V4-009 — Process runner

Status: Proposed

## Objective

Implement a bounded subprocess runner with explicit argument vectors, cancellation, and a controlled environment.

## Scope and dependencies

Depends on V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Use controlled child processes to check literal argument passing (spaces, Unicode, shell metacharacters), working-directory and environment policy, missing executables, nonzero exits, bounded stdout/stderr, and timeouts.
- Verify cancellation and child cleanup on native supported OS families, including Windows; never interpolate shell commands or log secrets. Follow [the security model](../migration/security-model.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
