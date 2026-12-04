# V4-031 — Native LaTeX spike

Status: Proposed

## Objective

After stable cutover, evaluate native LaTeX generation and direct TeX compilation without depending on an HTML or EPUB writer.

## Scope and dependencies

Depends on V4-022. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare escaping, templates, complex constructs and supported TeX engine behavior using the reference corpus. Check shell escape defaults and privileged raw TeX handling; do not claim a sandbox.
- Record license, dependency and platform impact, and migration gaps under the deferred [ADR 006](../migration/adr/006.md); no writer or PDF toolchain optimization is approved here.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
