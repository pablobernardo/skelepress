# V4-016 — Updater

Status: Proposed

## Objective

Port update selection, verification, and rollback using controlled release-source fixtures. Evaluate Windows update and executable-lock handling here with V4-017; V4-036 owns the operational channel barrier.

## Scope and dependencies

Depends on V4-006, V4-008. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Check defaults stay on stable, explicit supported tags match exactly, and missing, mismatched, cross-channel, or downgrade responses are handled according to the approved policy with no fallback. Compare CLI messages/exit behavior and document explicit network operations.
- Reject checksum/identity mismatches and unsafe archive paths, links, or sizes before replacing an installation. Exercise interrupted replacement, locked executables on native Windows, and post-install version failure; prove rollback leaves the prior version runnable.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
