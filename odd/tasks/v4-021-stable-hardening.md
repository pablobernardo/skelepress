# V4-021 — Stable hardening

Status: Proposed

## Objective

Harden the complete runtime and candidate packages and establish stable platform/format acceptance; this evidence can be gathered independently of beta publication.

## Scope and dependencies

Depends on V4-018, V4-019. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Resolve minimum supported OS versions with V4-005 and verify on real supported macOS, Linux and Windows targets. Capture PDF/EPUB/HTML editorial and visual acceptance for two distinct consumer layouts plus native install/update and rollback evidence.
- Exercise Windows drives/UNC policy, Unicode paths, cancellation and locks, offline renders, untrusted archives, and rejected input without side effects. Keep the existing trusted-configuration boundary unless separately approved. Track regressions and approved exceptions in the [breaking-change register](../migration/breaking-change-register.md).

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
