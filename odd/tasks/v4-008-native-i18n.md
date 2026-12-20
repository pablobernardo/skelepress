# V4-008 — Native i18n

Status: Initial localization is integrated. The environment-only locale reporting slice is a local candidate. Full V4-008 remains open; no delivery authorized.

## Objective

Port localized catalog loading, precedence and interpolation without embedding user-facing prose in Go.

## Scope and dependencies

Depends on V4-002, V4-005. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

Future global preference persistence follows [ADR 007](../migration/adr/007.md). Qualify the selected preference path, XDG override, and locale origin before and after opt-in and rollback. This does not extend the environment-only slice or change project locale handling.

## Acceptance and evidence

- Compare every shipped catalog's key and placeholder sets; exercise locale precedence, fallback, malformed/unknown locales, and exact diagnostics. Machine keys and plan fields must not change with locale.
- Check invalid locale or placeholder input does not read outside the catalog boundary or disclose unintended environment or file contents.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.

## Specs — initial slice

1. **S1 — Pinned contract:** Measure configuration-free legacy precedence, normalization, exact/base identifiers, fallback and malformed input. Distinguish project/global persistence, reader language and configuration-backed preferences from this slice.
2. **S2 — Native catalogs:** Reuse all 14 shipped JSON catalogs and validate keys/placeholders. Resolve against embedded names only; keep resolution separate from rendering. No duplicate data, new dependencies or legacy fallback.
3. **S3 — Native CLI:** Localize compact help and top-level/`info` rejection only. Keep command syntax, statuses, streams, version/JSON identity, and unavailable commands unchanged. Interpolate only escaped literal argv values; do not broaden approved diagnostic deltas.
4. **S4 — Evidence:** Focused RED/GREEN, exact-stream local differential against pinned source, original CLI-01 regression, formatting, vet, unit/race, native smoke and six CGO-off build targets. Verify catalog/docs, worktree scope, and no staging or delivery. Full V4-008 is not implied by this slice.

## Specs — environment-only locale reporting

- **S5 — Native `locale show`:** Report the effective catalog and winning source (`SKELEPRESS_LANG` → `LC_ALL` → `LANG` → `default`) with existing translated labels. Keep the winning source on fallback. Support `locale` and `locale ''`; ignore trailing arguments once `show` is selected. Advertise the command only in explicit help. `locale set` and unknown locale actions remain unavailable. No preference access, persistence, or legacy preference parity.

## Tasks

- T1 — S1 — Pin legacy selection and confirm compact help is representable — inline probe + read-only explorer — complete, no commit.
- T2 — S2–S3 — Implement embedded catalog resolution, rendering, and bounded CLI wiring with focused regressions — inline — complete, no commit.
- T3 — S1–S4 — Verify differential, build matrix, and independent checks; record remaining parity gaps — inline + independent verifier — local checks complete, no commit.

- T4 — S5 — Implement environment-only locale reporting from integrated catalogs; verify native streams and unchanged diagnostics — inline + independent verifier — local candidate, no commit.

## Log

- L1 — Baseline `7ad372278b908f75f0a9a11b86cbb7c4a53f3470`, tree `ecf9a230e51a5ec7c825028613c74491682b981b`; legacy source `8e391a106e10cc1d1bb5c94b27fef57f7f960129`; published legacy `v3.12.0` is separate evidence. Prior worktrees preserved. No staging, commit, or delivery authorized.
- L2 — Pinned Bash evidence: 34 cases cover all 14 identifiers, environment precedence with and without disposable preference fixtures, regional and malformed values, missing/empty message defaults, and exact exit/stream routing. The first nonempty environment source wins even if unsupported; exact then base lookup occurs before English. `LC_MESSAGES` and surrounding spaces are not interpreted. Existing catalogs already supply all three compact CLI strings; no catalog data changes required.
- L3 — Public CLI RED reproduced four English-only output cases; focused Go catalog and CLI checks were GREEN after wiring. Independent verification found Bash's trailing-LF behavior in locale normalization. Two additional focused RED cases reproduced it and a CR/LF control confirmed the fix must not trim other whitespace. A runtime-catalog isolation case was added to the differential.
- L4 — After correction all three LF/CR controls passed. Independent recheck: 87 isolated invocations and eight targeted comparisons, zero mismatches; no external catalog or preference disclosure and fixture snapshots unchanged. Final LANG-01 subset and unchanged CLI-01 passed 124 and 74 invocations respectively on each of Bash 3.2 and 5.3. Eight checker tests passed. Go 1.27.4 formatting, vet, unit/race, and native `darwin/arm64` smoke passed; all six CGO-off targets built without other native executions. Catalogs (14/230), docs (155), whitespace, and empty index passed.
- L5 — No catalog data, legacy code, or policy exceptions added. Locale persistence/origin reporting, full help, other command localization, and reader-language verification remain open; configuration-backed preferences and data are outside this slice and depend on V4-007 where applicable. No staging, commit, push or publication.
- L6 — Environment-only slice based on `3d2157e68daefdc2722c6f71fd20903380417b08`. Go 1.27.4 RED reproduced status 2 and empty output for `show` and its aliases, and the missing explicit-help line. Focused and full Go tests passed after implementation. Native-only probes verified 12 exact locale status/stream triples; 80 unrelated triples matched the Go baseline and 20 explicit-help triples differed only by the approved line. No legacy baseline probes or publishing suites were run.
