# V4-015 — Bookkit

Status: Proposed

## Objective

Port book manifests, volumes, style selection, and CLI reentry semantics against the complete Go render path.

## Scope and dependencies

Depends on V4-013. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Reference independent of the builder

At commit `73ddea117592d05b65dcb305930b96e72cc3c91f`, recover
`scripts/tools/bookkit/build.py` (blob `322dd2938828efae4d510a0faf4c13d400bad543`)
and `tests/l1/bookkit.sh` (blob `14a78fa194489f7afd25cc5c56f684410e866278`)
with `git show <commit>:<path>`. These are behavior references, not dependencies.
Use the [field reference](../../scripts/tools/bookkit/README.md) and its versioned
schemas for standalone `manifest.yaml` and collection `series.yaml`. Treat
`book.yaml` as a future naming question, not an accepted alias. Preserve natural
chapter ordering and per-volume inheritance and overrides in generic layouts.

## Acceptance and evidence

- Compare schema validation, chapter and volume order, output names, default and explicit styles (all eight reference book styles), and diagnostic/exit behavior. Exercise actual rendering for representative volumes.
- Check both consumer layouts and single-volume selection within a series.
  Match series/volume order and defaults, explicit false header overrides,
  metadata, numbering, contents separation, optional warnings and silent exclusions,
  and volume-local covers/resources. Cover default, inherited, volume-local and
  CLI templates, including declaration-relative paths and override precedence.
- Pin default and explicit roots relative to the invocation cwd, emitted config
  paths and render reentry, accented and series slugs, portable date suffixes,
  and shared collision allocation across volumes and formats without overwrites.
  Compare PDF-only, mixed, EPUB-only and HTML-only config and plan semantics:
  format-gated mode files and TeX requirements only for PDF.
- Recover stable help, check-only and build behavior with exact diagnostics and
  exit statuses. Rejected manifests, invalid types, formats, template paths,
  missing chapters and invalid volumes must not invoke engines or leave partial
  outputs; verify prior output and counters stay intact and compare publication
  outcomes. Use the reference schemas and fixtures, including real representative
  volumes, before declaring parity.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
