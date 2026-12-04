# V4-017 — Distribution

Status: Proposed

## Objective

Assemble unpublished platform packages. Evaluate Windows installation mechanics with V4-016 and signing/provenance options subject to V4-036; do not treat checksums as signatures or authorize publishing.

## Scope and dependencies

Depends on V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Record repeat-build evidence, intended asset layout, package identity by channel/version/OS/architecture, archive safety and checksums for six target combinations. Check that build output is from the declared ref, independent of local untracked files.
- Exercise local installation, clean paths and permissions, Unicode paths, and incorrect platform/version or tampered archives. Capture native Windows installation and hand artifacts to acceptance rather than claiming release readiness from packaging alone.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
