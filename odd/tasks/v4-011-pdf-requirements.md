# V4-011 — PDF availability requirements
Base 1357ca6f7e310c2bb67f8fe1ec78448970c398c0. Staging only; no commits or delivery.
## Specs
S1. Derive Pandoc and the configured PDF engine for validated PDF selections (including default and combinations). Both fatal even in lax mode. No fallback or support claims beyond the qualified profile. No implicit TeX without PDF.
S2. Preserve explicit requirements including empty lists, merge overlaps once at maximum severity. Separate reusable determination from diagnostic lookup. No execution, new dependencies, flags, environment overrides, render or execution policy changes.
S3. Exercise real CLI availability combinations, strict/lax, additional and overlapping declarations, invalid config, order, localization, streams, status, sentinels and project integrity. Preserve #330 regressions and isolate GODEBUG. Windows qualification deferred.
S4. Document deviations from 3.x and #330; verify independently and assess staged candidate under RDD. No hosted workflows or non-isolated gate. Stop on blockers, escalation or mandatory native correction.
S5. Consult the engine only for PDF. Reject missing or mistyped PDF engine inputs locally without panic. Preserve explicit multiplicity, derived overlaps and public schema validation.
## Tasks
T1 S1–S3 — worker: RED/GREEN implementation and tests; no commit
T2 S4 — parent: compatibility and usage notes; no commit
T3 S3–S4 — parent: local checks, staging and independent verification; no commit
T4 S4 — parent: RDD assessment and applicable native review; no commit
T5 S5 — parent: internal regressions, independent evidence and fresh ordinary review; no commit
## Log
L1. Approved PDF availability scope; preserve M3 freeze, prior worktrees and evidence. Live origin matches base.
L2. T2 documented DOC-01 migration, prototype usage and version impact. Docs check: 173 files; plan: 5 cases.
L3. T1 RED: missing PDF requirements and duplicate overlap. GREEN: 33 doctor subtests, 14 catalogs. Invalid engine names rejected before lookup.
L4. REG-001: evolve the staged PDF requirements after terminal disposition. Keep the public CLI and execution policy unchanged.
