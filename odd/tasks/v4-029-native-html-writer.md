# V4-029 — Native HTML writer

Status: Proposed

## Objective

Implement the approved native HTML writer and demonstrate self-contained reader parity without changing other formats.

## Scope and dependencies

Depends on V4-028. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Compare DOM, embedded resources, links, presets, print and no-JS behavior. Observe desktop/mobile browser use and visual/accessibility evidence, not just generated HTML.
- Check escaping, unsafe URL/data handling and external fetches under the existing trust policy. Keep Pandoc available until a separately approved cutover.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
