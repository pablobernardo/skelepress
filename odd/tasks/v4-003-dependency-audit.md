# V4-003 — Dependency audit

Status: Proposed

## Objective

Inventory delivery, documentation, build, and runtime dependencies and their trust boundaries, without selecting deferred libraries or engines.

## Scope and dependencies

Depends on V4-001. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Record direct and transitive dependencies by role, pinned versions where available, licenses compatible with MIT, update owners, and where network access or privileged code execution is expected. Treat local rendering and networked setup/update as distinct.
- Compare the inventory against representative supported workflows, including filter-conditional tools and development-only tooling. Check that missing optional tools do not turn into unconditional requirements. Flag unverified licenses, unpinned sources, and network operations in [the inventory](../migration/dependency-inventory.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
