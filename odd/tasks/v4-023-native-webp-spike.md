# V4-023 — Native WebP spike

Status: Proposed

## Objective

After stable cutover, evaluate lossless and lossy native WebP candidates against `cwebp` without selecting or adopting a codec unless separately approved.

## Scope and dependencies

Depends on V4-022. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare screenshot sharpness, photo quality and size, transparency, and fallback-to-original when not smaller (not fallback to another adapter). Test bounded decode of oversized or malformed files.
- Record license, maintainability, CGO/platform impact, and measured parity for the deferred choice in [ADR 006](../migration/adr/006.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
