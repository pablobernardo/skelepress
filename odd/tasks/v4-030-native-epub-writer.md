# V4-030 — Native EPUB writer

Status: Proposed

## Objective

Implement the approved native EPUB writer and establish EPUB3 package, navigation and real reader parity independently of the HTML writer.

## Scope and dependencies

Depends on V4-028. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Check EPUBCheck, package metadata, reading order, TOC/fragments, embedded resources and real reader behavior, including dark-mode diagrams. Generated archives alone do not prove reader parity.
- Check archive containment, internal paths, unsafe links and no unexpected remote fetches. Keep Pandoc available until a separately approved cutover.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
