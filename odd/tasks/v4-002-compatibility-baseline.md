# V4-002 — Compatibility baseline

Status: Baseline defined and locally verified; maintainer review and delivery pending.

## Objective and limits

Pin the legacy source and published release separately so migration slices can compare the same public behavior. Depends on V4-001. This is documentation, fixture definitions, and bounded evidence only; it changes neither runtime, the schema, any release workflow, nor the isolation hold.

## Acceptance

- **S1 — Reference provenance.** Capture the fixed source, remote integration commit, hosted release/tag/asset IDs and digests, and source-to-tag compatibility-relevant differences without conflating them.
- **S2 — Contract and fixtures.** Inventory the CLI, configuration, streams/status, JSON, locales, doctor/preflight, planning/rendering, all formats, Bookkit, delivery, rejection and external extension behavior. Reuse public fixtures and define representative expected observations across two layouts; assign slice ownership.
- **S3 — Comparison.** Document a focused public-interface differential loop and exact, semantic, visual, and approved-breaking-change rules. Identify missing platform, consumer and release evidence.
- **S4 — Evidence.** Record actual checks separately from the planned matrix, preserve prior evidence and local worktrees, validate the documentation and changed scope, and leave the branch uncommitted.

## Tasks

- T1 — S1 — Verify remote integration, source/tag and published artifacts — inline — complete, no commit.
- T2 — S1/S4 — Create isolated V4-002 sibling and run bounded CLI probes — inline — complete, no commit.
- T3 — S2/S3 — Document contract inventory, fixture definitions and comparison rules — inline — complete, no commit.
- T4 — S4 — Validate docs and exact scope — inline — complete, no commit.

## Evidence and remaining work

- [Pinned identities, artifact downloads, source differences and observed CLI probes](../migration/baseline.md). All five assets verified and seven public commands compared on each exact Git reference; all status/stdout/stderr tuples matched with only scratch roots normalized.
- [Public contract and fixture matrix](../migration/compatibility-contract.md) and [comparison rules and gaps](../migration/testing-strategy.md). Both public-layout seeds exist; actual two-consumer, cross-format and native release acceptance are not established.
- The previous 1,199/0 legacy gate was on the migration overlay over the fixed source. It was reused as related evidence, not as a pure source/tag or shipped-archive test. No expensive suite was repeated. Published bytes were verified, not installed or executed. Ruby stdlib YAML was observed; PyYAML equivalence, platform matrix, complete visual criteria and rollback remain with their owners.
- The fixed references and scopes are recorded; no break is approved, and [V4-036](v4-036-release-channel-isolation.md) still blocks experimental tags and publication.

## Log

- L1 — Created a clean V4-002 sibling at verified integration. Preserved the two prior 4.x worktrees and existing evidence. The remote refresh did not move local branches or tags.
- L2 — Recorded release integrity, the five source/tag path changes, and isolated macOS ARM64 probe output. Reused the existing public fixtures; did not run an installer, renderer, or the full legacy gate.
- L3 — `python3 -B scripts/dev/check-docs.py` passed (155 Markdown files). The targeted check verified 95 internal links/anchors, 11 unique fixture definitions, the unchanged 36-task graph, five documented paths only, and the retained release and CLI evidence. `git diff --check` passed. No files staged; local review only.
