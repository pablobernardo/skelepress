# V4-012 — Read-only inputs for the manual PDF

Workspace slice on `199e1726639b4bf7b2c3e7a4369cc62b0d38704f`. The oracle is the public Skelepress 3.12.0 PDF dry-run for `examples/manual`. No public plan JSON, execution, publication or change to the configuration contract.

## Specs

1. S1 — Consume the already-admitted configuration from the public V4-007 validation path in one read. Preserve public validation diagnostics, strict stylesheet admission, internal validation semantics and declaration order of `document.metadata`. Do not expose unchecked or partial values after a failure.
2. S2 — In Go, derive the explicit PDF chapter sequence and complete ordered Pandoc argument vector from that validated input. Compare the seven chapters and every argument of the real manual against the pinned 3.x public plan. Use caller-supplied toolkit root and local planning date; never embed sample chapter names, metadata, directories or dates in production. This slice is not the full PLAN-01 JSON contract. Reject unsupported input rather than silently planning a different job.
3. S3 — Planning is read-only: no file creation, tool execution, or network access. Preserve source/argument order, path and working-directory semantics within the supported subset. Do not enable public `render` or change the prior NEG-01 candidate, Linux worktrees, `main`, or published refs.

## Tasks

- T1 — S1: Retain the validated value and ordered metadata from the same YAML tree, with regression tests. No delivery.
- T2 — S2: Implement the internal PDF projection and focused tests with validated data; no shell or process runner. No delivery.
- T3 — S1–S3: Connect the projection to the validated input, compare native output with the real 3.x oracle, enforce read-only effects and verify the exact workspace. No delivery.

## Log

- L1 — The existing executor generated a visually matching 15-page PDF from legacy-prepared inputs. This slice replaces only the chapter and Pandoc argument planning for the manual; no full native render or performance claim.
- L2 — T1/T2 focused RED/GREEN and parent readback passed. The internal `renderplan.LoadPDF` entry combines the public single-read configuration admission and the PDF projection; it never invokes Pandoc. The supported subset uses explicit regular chapter files listed as strings, the default template, an ASCII slug seed and inline metadata. Unsupported configurations return no projection. Public CLI and schema unchanged.
- L3 — On macOS ARM64/local APFS, the pinned 3.12.0 public PDF plan and Go projection matched exactly: seven chapter paths and all 37 argv elements, with relative and absolute config selection from different working directories. Initial integration checks guessed 35 elements; the measured oracle contains 37 including the executable. Creation, fork and external-exec controls were killed by the macOS guard; the planner ran with those operations and network access denied. Full Go unit/race/vet and documentation checks passed. No Linux, full public plan, full render or performance claim.
- L4 — Independent probes found that plain `yes`, `on` and `off` metadata keys can be coerced or collapsed by the legacy reader. Preserve key style from the already-admitted syntax; the bounded projection accepts quoted keys and simple unambiguous plain identifiers only. Ambiguous forms return no inputs. Public `validate-config` still admits both original spellings. Pin the observed difference and its quoted control in the integration test.
