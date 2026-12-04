# V4-025 — Native Mermaid spike

Status: Proposed

## Objective

After stable cutover, evaluate native Mermaid candidates against real diagrams and the current Mermaid CLI; no engine selection or adoption here without approval.

## Scope and dependencies

Depends on V4-022. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare SVG, PNG and PDF behavior, fonts, format-specific backgrounds, real syntax and failure diagnostics. Probe limits, unsafe SVG/external references, offline operation, and whether browser execution is still required.
- Record licenses, maintainability, supported targets and gaps for the deferred decision in [ADR 006](../migration/adr/006.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
