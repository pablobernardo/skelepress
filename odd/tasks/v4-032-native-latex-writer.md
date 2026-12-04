# V4-032 — Native LaTeX writer

Status: Proposed

## Objective

Implement an approved native LaTeX writer with direct TeX compilation and demonstrate real PDF parity.

## Scope and dependencies

Depends on V4-028, V4-031. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare pagination and page roles, fonts, links, extracted text and raster evidence across supported templates/engines. Cover complex tables, symbols and markup; inspect actual pages rather than equating generation with parity.
- Check cancellation, failure cleanup, trusted-template boundaries and disabled shell escape by default. Keep the external Pandoc path until independently approved cutover.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
