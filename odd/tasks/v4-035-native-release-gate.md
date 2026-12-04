# V4-035 — Native release gate

Status: Proposed

## Objective

Review native replacement readiness without tagging, publishing, or treating the optional native work as a 4.0.0 requirement.

## Scope and dependencies

Depends on V4-024, V4-026, V4-033, V4-034. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Review WebP, Mermaid, and all writer parity and supported platform results, licenses/security limits, comparative performance, approved exceptions, and migration/rollback evidence.
- Record the candidate and outstanding risks; require separate approval for adapter cutover and publication. Recheck release isolation on the intended release path.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
