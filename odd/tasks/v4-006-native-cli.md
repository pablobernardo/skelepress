# V4-006 — Native CLI

Status: Proposed

## Objective

Port command parsing, flags, exit codes, and machine-readable contracts. Evaluate the CLI parsing strategy here; do not adopt a framework or change public syntax without an approved decision.

## Scope and dependencies

Depends on V4-002, V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Differentially check help, version, info, and command/option dispatch against [the CLI contract](../migration/compatibility-contract.md), including exact stdout, stderr and exit status; for JSON, preserve keys and types.
- Check unknown or missing arguments and options, `--`, and paths with spaces. Rejected parsing must not reach network, subprocess, or write operations. Update help/docs only for approved public changes.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
