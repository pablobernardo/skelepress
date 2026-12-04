# V4-014 — Resource management

Status: Proposed

## Objective

Resolve images, emojis, chapter links, and temporary resources for planned render jobs separately from execution and final output publication.

## Scope and dependencies

Depends on V4-010, V4-012. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare resource search precedence from `project.base_dir`, relative covers, Unicode names, missing chapter fragments, and conditional conversions that must not mutate source assets.
- Test isolated temporary resources, cleanup on failure, and path/symlink containment where policy requires it. Record custom filters and trusted inputs rather than assuming a sandbox.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
