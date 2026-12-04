# V4-003 — Dependency and security audit

Status: Audit locally verified; maintainer review and combined delivery pending.

## Scope and acceptance

Depends on V4-001. Reuse the separately accepted [V4-002 baseline](v4-002-compatibility-baseline.md) in the same sibling worktree. Audit and documentation only: no runtime, schemas, workflows, new dependency selections, or release work.

- **S1 — Inventory.** Record direct and known transitive roles, calls, conditional gates, platform/failure behavior and trust; distinguish application from engines.
- **S2 — Security and licensing.** Separate observed controls from required hardening, and upstream notices from artifact-level clearance. No exploit, scanner execution, or unverified license verdict.
- **S3 — Migration ownership.** Record beta.1 removal, stable adapters, later candidates, and development-only tooling. Tie requirements to owning slices without defining Go interfaces.
- **S4 — Evidence and delivery.** Confirm relevant legacy behavior on bounded existing cases, preserve the V4-002 evidence, and assess one combined documentation PR without staging or delivery.

## Removal and verification map

| Requirement | Owner and evidence to obtain |
| --- | --- |
| Eliminate shipped application reliance on Bash, Python, Ruby and CLI calls to POSIX helper tools | V4-006–008 and V4-011–015 replace dispatch, YAML/validation/localization, planning, rendering and Bookkit. V4-019 checks all public paths with legacy interpreters and helper scripts absent; V4-020 gates beta.1. Preserve existing behavior with V4-002 fixture comparisons. |
| Bound processes and actual capability access | V4-009 owns explicit executable, argv, working directory, environment, timeout, cancellation, child-process cleanup and output limits; V4-010/011 own discovery and preflight. Validate renderer/engine permissions separately from argv safety. V4-012–014 own read-only planning, files, temporary outputs and explicit offline asset policy. |
| Retain external engines for 4.0.0 | V4-010, V4-013/014 and V4-018 verify Pandoc with Lua/templates for PDF/EPUB/HTML, TeX for PDF, Mermaid tooling where enabled, and opt-in WebP. Preserve strict/warning and error/fallback distinctions; don't make optional tools universal. |
| Replace shell-based installer/update and test native platform behavior | V4-016/017 own HTTP, checksums, safe extraction, identity, replace/rollback, exact packaged notice/manifest and platform packaging. V4-009/014/016/017 and V4-021 verify Windows executable resolution, drive/UNC/Unicode and long paths, temp permissions, cancellation and locked executable replacement. Cross-build or Foundation smoke is not that evidence. |
| Keep non-product tooling out of the shipped runtime | Bash/Python/Ruby compatibility probes, Make, Git, Go build SDK, docs Node, readers, EPUBCheck/Java and scanners can remain in their test/build/docs lanes. V4-019/020 verify package surface; V4-021 reviews resolved dependencies, assets, license notices and supply-chain evidence. Optional Mermaid Node/browser are publishing dependencies, not application interpreters. |
| Evaluate later replacements without selecting them here | V4-023/024 WebP; V4-025/026 Mermaid; V4-027–032 document model/writers/direct TeX. V4-033 requires demonstrated parity and separate Pandoc cutover approval. Asset origin and font embedding remain review items even when using a native engine. |
| Protect stable release discovery and Pages | [V4-036](v4-036-release-channel-isolation.md) remains mandatory before experimental tagging or publication. This audit authorizes no release, dispatch, or changes to stable channels. |

## Evidence

- [Inventory](../migration/dependency-inventory.md), [capabilities](../migration/adapter-contracts.md) and [security model](../migration/security-model.md) record source observations, known transitive edges and pending license/platform proof. The upstream terms and lock metadata are not a resolved per-platform SBOM.
- Focused assertions: source `tests/lib.sh`, `tests/l1/doctor.sh`, `tests/l1/render/formats-override.sh` and `tests/l1/render/plan.sh` under `bash -euo pipefail` with isolated HOME, XDG and TMPDIR; run `run_doctor_failure_missing_cmd`, `run_doctor_strict_semantics_test`, `run_doctor_python_minimum_test`, `run_doctor_mermaid_smoke_test` and `run_render_formats_override_test`. **25 passed, 0 failed**: mocked dependency/strict/browser checks, format planning and one real local HTML fixture; no real browser/TeX/Windows validation. The version-1 JSON shape captured in V4-002 is the single-job plan; the multi-format assertion verifies version 2 and ordered jobs. No configuration or plan contract changed.
- Current CLI render validates configuration but does not call full doctor; the mandatory preflight requirement is not evidence that the full check is already invoked. Legacy cache-miss emoji downloads are likewise not evidence of offline operation. Both are tracked at their owning boundaries.
- No dependencies installed, full integration suite rerun, hosted run dispatched, or live vulnerability exploitation performed. Unresolved package manifests, asset notices, platform evidence and release isolation are explicit future checks.

## Tasks

- T1 — S1/S2 — Preserve V4-002, map source/metadata and run bounded checks — complete.
- T2 — S1/S2 — Document graph, licenses and trust boundaries — complete.
- T3 — S3 — Refine evidenced adapter boundaries and update task/index — complete.
- T4 — S4 — Validate the combined candidate and review scope — complete.

## Log

- L1 — Reused the existing V4-002 worktree; stored the five accepted document versions and checksums locally before editing. The shared index records acceptance without rewriting the V4-002 task record.
- L2 — Observed 25 passing focused assertions and recorded local evidence. No new worktree or branch, commit or delivery.
- L3 — `python3 -B scripts/dev/check-docs.py` passed (155 Markdown files); `git diff --check` and the focused scope/link check passed (145 internal links and anchors, unchanged ODD dependencies, exact nine-file documentation scope). Four V4-002 documents matched the saved bytes; only the V4-002/V4-003 status and audit title changed in the shared index. Recommend one technical-preparation PR, keeping the task records separate.
