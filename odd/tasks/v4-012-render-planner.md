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

## Discovery review follow-ups

These informational warnings belong to V4-012 follow-up work, not to the
approved workspace review `review-3b021baabc5a70f7`. Neither is a delivery
blocker or part of the compatibility exception.

- **R3-001 — Owner: V4-012 filesystem enumeration.** Open; review name-only
  enumeration on filesystems without entry types (`internal/renderplan/pdf_chapters.go:20-22`).
  > Discovery reads directory entries before filtering by suffix. On filesystems that do not supply entry types, Go's File.ReadDir can attempt a metadata lookup even for an unrelated non-Markdown entry. If that lookup fails, the planner rejects the entire directory instead of returning the matching chapters. File.Readdirnames preserves enumeration order without making name-only discovery depend on entry metadata.

- **R3-002 — Owner: V4-012 ordering tests.** Open; cover equal natural keys
  in non-lexical enumeration order (`internal/renderplan/discovery_test.go:24`).
  > The natural-order fixtures exercise case folding but never give two distinct names the same folded key. A change to lexically pre-sort the directory entries could therefore pass both the unit and legacy comparisons while reordering tied chapters in the Pandoc argv on a case-sensitive volume. Add a focused test that feeds equal-key names in known non-lexical order and asserts that discovery preserves their relative order.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
