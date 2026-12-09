# V4-012 — Render planner

Status: Proposed

## Objective

Port deterministic, read-only planning: chapter selection/order, format overrides, output naming, and normalized job descriptions.

## Scope and dependencies

Depends on V4-007. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Consume the validated configuration boundary from V4-007. This read-only planner does not own public render NEG-01; see V4-013.

- Compare plan fixtures for both consumer layouts, include/exclude and explicit selection, output format overrides, path roots, and repeated execution from different working directories. Preserve plan JSON keys and field types.
- Check invalid choices and relevant path-escape/containment cases without changing approved legacy path semantics. Planning must not create output or temp files, spawn tools, or use the network.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
