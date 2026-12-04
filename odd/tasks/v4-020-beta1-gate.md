# V4-020 — Beta.1 gate

Status: Proposed

## Objective

Assess the experimental Go runtime and packaging for beta.1 readiness without creating a tag or publishing.

## Scope and dependencies

Depends on V4-018, V4-019, V4-036. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Review the complete runtime contract and interpreter independence, differential evidence, real artifacts and platform results, and reproducible package and install/update rollback evidence. A smoke run or compile does not substitute for any of these.
- Require the V4-036 barrier to be verified, including stable-client and Pages protection, before considering any experimental tag or delivery. Record missing gates; readiness is not publication authorization.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
