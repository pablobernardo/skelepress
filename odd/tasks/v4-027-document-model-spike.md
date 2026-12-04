# V4-027 — Document model spike

Status: Proposed

## Objective

After stable cutover, inventory the Pandoc dialect and custom extensions and evaluate how a native document model can preserve them.

## Scope and dependencies

Depends on V4-022. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare representative ASTs for identifiers, section links, metadata, tables, code, math, images and raw content. Inventory custom Lua filters and templates and route unsupported cases through the [compatibility contract](../migration/compatibility-contract.md).
- Test malformed and deeply nested inputs and privileged raw content handling. Record dependency license, platform and maintenance evidence; candidate library adoption needs a separate decision under [ADR 006](../migration/adr/006.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
