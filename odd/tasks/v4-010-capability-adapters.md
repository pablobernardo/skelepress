# V4-010 — Capability adapters

Status: Proposed

## Objective

Wrap the existing render tools where they are actually called; keep application/domain code engine-independent using [consumer-owned ports](../migration/adapter-contracts.md).

## Scope and dependencies

Depends on V4-003, V4-009. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Exercise real Pandoc render jobs and the conditional TeX/Mermaid/cwebp paths they need. Check explicit argv, discovery, failure propagation, cancellation, and no duplicate processing across Go and legacy filters.
- Select adapters internally pending contract approval, with no silent fallback. Check missing or incompatible tools are reported and that local rendering with installed requirements needs neither tracking nor network access.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
