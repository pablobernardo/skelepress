# E3.1 — Predefined physical PDF page sizes
Base d3d5db604b451ef0f91358899113d14a41317613. One staged candidate only, target 400, hard ceiling 550 additions plus deletions including notes. No commits or delivery.
Risk: items 2 and 3 — resource admission, shared template and configuration.
## Specs
S1. Optional closed v1 page.size: a4 (default 210 × 297 mm), a5 (148 × 210 mm), 6x9 (152.4 × 228.6 mm). Stop before version change. One canonical dimensional definition, exact measures, no new flags, dependencies, free TeX, class/font changes or configuration systems. Retain one-sided 20 mm geometry and unchanged absent/A4 behavior.
S2. Apply selected size through validated native rendering and pinned shared template; adapt independent front/back strict pixel rounding and physical residual checks and actionable localized realizable recommendations. Keep E2.1.1 proportional centered pdf:image and 0.008 bp allowance, legacy cover-image, both metadata collision defenses, M4 safety and budgets, isolation, supervision, offline cancellation and exclusive publication identity unchanged.
S3. Permanent RED/GREEN regression tests for sizes, omissions, invalid values, compatible and incompatible art, native isolation and real physical geometry. Update docs, catalogs and embedded identity. No unrelated fixes.
S4. Single public candidate binary on private copies outside checkout. M2/M4 each all three sizes, M4 A5 front only, 6x9 back only, A5 both with title, 6x9 both without title, incompatible A5 and 6x9. Preserve six clear review PDFs with covers, TOC, numbering, illustrations where applicable, YAML and A4 baseline comparisons.
S5. Check every effective MediaBox/CropBox, composition coordinates, CTMs, edges/corners, actual physical and source pixel crop bounds for both new sizes, exact and both rounding directions and boundaries, PNG alpha, JPEG and DPI variants, Poppler/GS/Core Graphics including 600 dpi. Verify tables including wide and multipage, figures/captions, percentages, code, inline tokens, nested lists, headers/footers, title, links, same-page destinations, Doc-Start, text, merged Markdown, originals, existing destinations and no partial outputs. Classify real overflow; stop before substantial editorial expansion.
S6. Focused checks, go vet ./..., go test ./..., isolated go test -race ./..., modules/resources, i18n/docs, legacy, isolated Git make test. Serialize load-sensitive and graphical checks. No make gate, timeout changes, weakened checks, hosted workflows or historical changes.
S7. Private persistent evidence per run under skelepress-evidence/e3-1, 0700/0600, export independent proof before verifier exit and verify SHA-256 manifests at destination. Preserve candidate tree/diff. Independent verification and active RDD with acknowledgement; stop before any mandatory correction plan. No regeneration, frozen work, installations or other increments.
## Tasks
T1 S1–S3 — worker: implemented, focused RED 27 failures then GREEN 7 tests; staged only.
T2 S4–S6 — parent: public qualification and isolated suites; no commit.
T3 S7 — independent verifier and parent: evidence, review and acknowledgement; no commit.
## Log
L1. E3.1 only authorized. E3.2 margins, E3.3 binding/facing pages, E3.4 custom sizes deferred. E2.2 reserved for automatic illustrated covers.

L2. Reopened T1: A5 back 1829 × 2594 top 595.27998 bp vs raw 595.28 bp. Correct the live origin without increasing the allowance.
L3. Focused A5 origin regression RED then GREEN; preserve the A4 branch.
