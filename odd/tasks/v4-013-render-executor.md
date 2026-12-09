# V4-013 — Render executor

Status: Proposed

## Objective

Run the validated, preflighted plan using the existing engines and resolved resources, then publish the output atomically.

## Scope and dependencies

Depends on V4-011, V4-014. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Through the public interface, compare `render`, `draft`, and plan-only behavior against the reference; exercise actual PDF, EPUB, and HTML with the existing engines. Keep mandatory schema validation and preflight before each render.
- **Mandatory NEG-01:** Through public Go `render`, prove invalid configuration is rejected before any external tool invocation or output creation, not merely that the final file inventory is unchanged. Check exit status and both streams. Retain the fixed legacy cases as reference only; V4-018 aggregates native evidence.
- Check subprocess failures, timeout/cancellation, failure during output replacement, and invalid input leave existing output unchanged and clean working files; test native Windows file-lock behavior. No silent fallback or default network access.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
