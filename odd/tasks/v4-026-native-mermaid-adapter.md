# V4-026 — Native Mermaid adapter

Status: Proposed

## Objective

Implement an approved native Mermaid adapter without removing the current browser-stack adapter.

## Scope and dependencies

Depends on V4-025. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare real diagram assets across PDF/EPUB/HTML, including dark-reader backgrounds, invalid syntax, cache separation, and output integrity. Verify bounded execution, unsafe content handling, and no network or silent fallback.
- Require parity evidence and explicit cutover approval to remove the external Mermaid adapter.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
