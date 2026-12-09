# V4-011 — Doctor and preflight

Status: Proposed

## Objective

Port `doctor` and mandatory preflight using validated configuration, localized diagnostics, and capability discovery.

## Scope and dependencies

Depends on V4-006, V4-007, V4-008, V4-010. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare human and machine diagnostics, exit codes, and checks for each selected format/filter with the reference. A missing required tool must be reported; a disabled capability must not be required.
- Check rejected configuration stops at the preflight boundary; `doctor` and failed preflight create no output and perform no automatic downloads. Preserve the existing trusted-configuration boundary. V4-013 separately proves public render NEG-01; CFG-01 conformance belongs to V4-007.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
