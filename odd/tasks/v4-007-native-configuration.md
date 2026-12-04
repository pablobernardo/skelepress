# V4-007 — Native configuration

Status: Proposed

## Objective

Port safe YAML decoding and validation against the existing authoritative JSON Schema. Evaluate YAML/parser and schema-validator library choices, compatibility, license and failure behavior before adoption.

## Scope and dependencies

Depends on V4-002, V4-003, V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare valid and invalid configurations through the slice: required version, unknown properties, scalar types, `anyOf`, and the other currently supported keywords. Preserve independent schema versioning and Python/Ruby parity where the reference supports both; add no defaults layer.
- Exercise unsafe tags, aliases and expansion limits, duplicate-key behavior, malformed YAML, and path diagnostics. Verify rejected configurations cannot proceed to execution or create outputs. Route any intentional incompatibility through [the register](../migration/breaking-change-register.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
