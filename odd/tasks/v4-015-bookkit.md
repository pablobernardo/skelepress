# V4-015 — Bookkit

Status: Proposed

## Objective

Port book manifests, volumes, style selection, and CLI reentry semantics against the complete Go render path.

## Scope and dependencies

Depends on V4-013. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare schema validation, chapter and volume order, output names, default and explicit styles (all eight reference book styles), and diagnostic/exit behavior. Exercise actual rendering for representative volumes.
- Check rejected manifests, invalid paths and missing chapters cannot write partial outputs or execute render tools. Validate both supported consumer layouts without assuming a fixed repository structure.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
