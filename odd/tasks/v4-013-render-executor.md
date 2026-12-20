# V4-013 — Render executor

Status: Proposed

## Objective

Run the validated, preflighted plan using the existing engines and resolved resources, then publish the output atomically.

## Scope and dependencies

Depends on V4-011, V4-014. Limit changes to this capability and its tests/docs; no unrelated features, release or Git mutations.

## Acceptance and evidence

- Through the public interface, compare `render`, `draft`, and plan-only behavior against the reference; exercise actual PDF, EPUB, and HTML with the existing engines. Keep mandatory schema validation and preflight before each render.
- **Mandatory NEG-01:** Through public Go `render`, prove invalid configuration is rejected before any external tool invocation or output creation, not merely that the final file inventory is unchanged. Check exit status and both streams. Retain the fixed legacy cases as reference only; V4-018 aggregates native evidence.
- Check subprocess failures, timeout/cancellation, failure during output replacement, and invalid input leave existing output unchanged and clean working files; test native Windows file-lock behavior. No silent fallback or default network access.

## M1.1 — Minimal PDF fixture contract

Use the existing public conformance case [`minimal.yaml`](../../tests/conformance/cases/minimal.yaml) on macOS ARM64/local APFS. This increment records dependencies only; it does not authorize execution work or establish V4-013 acceptance.

- **Already integrated — validation and planning.** Pass the explicit v1 configuration to [`LoadPDF`](../../internal/renderplan/load.go), which uses the admitted schema-validated input. The fixture uses `base_dir: .`, title `Conformance`, natural `chapters/*.md` selection, and a literal `report-recorded` output stem. It requests XeLaTeX, no TOC or section numbering, the default template, no metadata file, disabled emoji and Mermaid, and no extra filters. [`minimal.plan.json`](../../tests/conformance/expected/minimal.plan.json) is authoritative for the ordered chapter and Pandoc argument vectors; [`TestLoadPDFMinimalConformance`](../../internal/renderplan/load_darwin_test.go) checks both, not execution.
- **Minimal implementation — mandatory preflight (V4-011).** Validate before any external tool or output creation. Report missing or incompatible tools without downloads or output. Require local Pandoc with Lua filters and LaTeX PDF support, the selected `xelatex` (no engine fallback), and readable inputs and toolkit assets before staging. [Legacy `render`](../../bin/skelepress) validates but does not run full `doctor`; [`preflight.py`](../../scripts/runtime/preflight.py) checks explicit `xelatex` even with `strict: false`, but does not probe Pandoc for this empty `required_commands` list. Neither setting waives an essential dependency. No running headers means no `kpsewhich`/`truncate.sty` check; legacy interpreter checks are not native prerequisites.
- **Minimal implementation — bind the existing resources (V4-014).** Keep [`templates/default.tex`](../../templates/default.tex) and the two shipped Lua filters (`inline-code-breaks.lua`, then `heading-page-break.lua`), even though this input triggers neither filter. Preserve the resource search list (fixture `chapters`, then its base directory) and `cwd: null` (no working-directory override) from the golden. The chapters contain only headings and prose: no images, covers, sibling links, extra files, or generated assets.
- **Minimal implementation — PDF job (V4-010).** Pass the ordered arguments to Pandoc through the approved runner, propagate failure and check the staged PDF before publication. Pandoc invokes XeLaTeX itself. The template loads the `article` class and `babel` (English), `fontspec`, `pifont`, `ulem`, `amsmath`, `amssymb`, `geometry`, `setspace`, `fancyhdr`, `graphicx`, `xcolor`, `hyperref`, `float`, `placeins`, `needspace`, `etoolbox`, `fancyvrb`, `fvextra`, `framed`, `mdframed`, `longtable`, `booktabs`, `array`, `calc`, `ragged2e`, `caption`, `xfp`, and `titlesec`, with their local dependencies. It selects TeX Gyre Pagella, Times New Roman, or Latin Modern Roman in that order. FreeSerif and `newunicodechar` are optional. Executable discovery alone does not prove the template compiles.
- **Minimal implementation — merge, stage and publish.** Follow [legacy `merged_markdown`](../../scripts/runtime/render-native.py): read `chapter-2.md` before `chapter-10.md` as UTF-8, wrapping each chapter in one leading newline and two appended newlines; no link rewrite or injected chapter break is needed. The golden names logical destinations `output/report-recorded.md` and `output/report-recorded.pdf`, not execution scratch. Bind the input and `-o` operands to private staged files without changing argument order or the plan. Stage on the destination filesystem, atomically publish a successful PDF, and retain merged Markdown on success as configured. Leave existing output intact on failure and clean up scratch. The ordinary legacy PDF path writes directly and is not the publication model.
- **Protected-candidate recovery — process execution.** Use the [V4-009](v4-009-process-runner.md) review path for bounded, shell-free execution with controlled environment, bounded diagnostics, timeout/cancellation and child cleanup. Preserve its unresolved R3-001, review lineage and unused correction allowance; do not extract or replace the candidate. Keep TeX shell escape disabled and require no network at render time.
- **Explicit architectural or review-authority resolution.** Approve how a trusted local toolkit binds the template and filters used by preflight to those used by Pandoc for the duration of the job. `LoadPDF` accepts a caller-supplied root; a logical path is not a trust decision. M1.1 does not authorize a toolkit issuer, adapter implementation or review bypass. Leave the suspended V4-007, V4-008, V4-012 and V4-017 candidates untouched.
- **Deferred beyond M1.** Custom templates, auxiliary metadata, advanced resources, additional formats, distribution and the full V4-013/platform acceptance remain outside this milestone.

## M1.2 — Deterministic Markdown assembly

For M1 only, assemble the plain chapters selected by `LoadPDF` in order, independently of execution. Match [legacy `merged_markdown`](../../scripts/runtime/render-native.py) byte for byte on `minimal.yaml`: decode each chapter as UTF-8 ignoring malformed bytes, normalize CRLF and lone CR to LF, then frame it with one leading and two trailing LFs without trimming. A failed read yields no partial document.

This in-memory step grants no file access and does not implement sibling-link rewriting, optional page breaks, tool invocation or publication. V4-011 and V4-014 remain prerequisites for the executor.

## M1.3 — Qualified local chapter reading

For the M1 plain-chapter job on macOS ARM64, pass `LoadPDF` selections to `AssemblePlainMarkdown` in order. Admit regular files on local APFS, preserving absolute paths and symlink traversal. Recheck type, identity and filesystem on the opened descriptor before reading raw bytes. Reject unsupported platforms and failed reads without partial Markdown. No tools or output files are involved.

Admission is not containment or a race-free snapshot. Memory scales with the assembled document plus the largest chapter and its decoding buffers. There is no chapter or aggregate size cap; large inputs can exhaust memory. Configuration and stylesheet limits remain separate.

## Stop conditions

Baseline mismatch, missing evidence, unsupported platform, security regression or unapproved breaking change. Refine task-specific test cases before implementation.
