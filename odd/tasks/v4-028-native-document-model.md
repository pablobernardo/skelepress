# V4-028 — Native document model

Status: Proposed

## Objective

Implement approved normalization and shared transforms independently of any one format writer.

## Scope and dependencies

Depends on V4-027. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Use documented fixtures to preserve document order, metadata, identifiers, links and supported extensions with deterministic transformations. Differentially check the normalized model against reference cases without claiming writer parity.
- Check malformed or oversized structures and unsafe raw content at the agreed trust boundary; do not silently drop unsupported constructs or silently change adapters.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
