# V4-012 — Native PDF chapter discovery

Base: `9a6928f8ad388b68c0a7450389a2fb53b0848dc5`. Local macOS workspace only; not a public render or complete plan.

## Specs

- S1 — When the explicit list is empty, support `*.md` in `chapters_dir`, legacy natural and alphabetical order, and legacy no-match rejection. Reject other discovery patterns. Preserve existing validated input, path semantics, explicit selection and Pandoc arguments. No generic glob engine, dependencies, schema, CLI or subprocess changes.
  Natural discovery is bounded to ASCII filenames, whose ASCII case and digit categories do not vary with the legacy Unicode database. Reject other matched filenames without partial inputs. Alphabetical discovery and explicit selection retain their existing filename scope.
- S2 — Compare paths and complete argv against the public legacy dry-run from two working directories for both orderings. Check `chapter-2.md` vs `chapter-10.md`, filename/path edges, no matches and manual explicit parity (7 chapters, 37 argv elements). Prove the planner does not create files or start subprocesses.
- S3 — Local focused differential, Go suite, vet, applicable race tests, repository gate and documentation checks before freeze. Independent verification and exact workspace review. No staging, commit, push, hosted CI, merge or publication. Preserve other worktrees. Infrastructure diagnosis limited to one bounded five-minute attempt.

## Tasks

- T1 — S1–S2 — Bounded discovery and differential regressions verified; dedicated worktree, unstaged.
- T2 — S3 — Verify repository checks, independent verification and exact workspace review; no commit.

## Log

- L1 — Baseline and clean sibling worktree verified. The manual-only implementation rejects all empty explicit lists before discovery. Legacy source uses Path.glob and stable filename keys; its natural digit-run key compares length followed by spelling, not integer value. No configuration contract changes are needed.
- L2 — Initial focused RED/GREEN passed on the default Python 3.15 oracle. Independent verification found opposite natural ordering of digit-11.md and digit-𐵂.md on Python 3.12 and 3.15. The compatibility decision is fail-closed outside a version-stable natural-order subset, not a new preferred legacy version. The original workspace gate passed (1200 assertions).
- L3 — Corrected natural discovery rejects a matched non-ASCII filename without a partial projection. Alphabetical discovery supports valid UTF-8. Both working directories matched the public oracle for 13 ASCII natural paths / 17 argv, 15 mixed alphabetical paths / 17 argv and the explicit manual's 7 paths / 37 argv. The no-match case rejected without a plan. The file-creation, fork and external-exec controls were denied while planning succeeded. Focused tests, full Go suite and vet passed on macOS ARM64. The independent recheck against Python 3.12.16 and 3.15.3 passed the Garay rejection, ASCII natural, UTF-8 alphabetical and explicit controls. This does not establish full plan JSON, cross-platform or render acceptance.
