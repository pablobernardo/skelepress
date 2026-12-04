# V4-024 — Native WebP adapter

Status: Proposed

## Objective

Implement an approved native WebP adapter without making removal of `cwebp` part of this implementation.

## Scope and dependencies

Depends on V4-023. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Run the WebP spike corpus through the actual render integration; preserve format defaults, opt-in conversion, unsupported input handling and source immutability. Check bounded memory and cleanup after malformed input.
- Keep adapter selection internal without silent fallback. Remove `cwebp` only in an explicitly approved cutover after parity and migration evidence.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
