# E3.2 — One-sided editorial margins
Base 0b769090e739006ea6a7a83f032bd22ccc912ccf. Staged only, no commits, push, PR, workflows or delivery. Target 300–380, stop before forecast exceeds 520 changed lines including tests, documentation, catalogs and notes.
Risk: items 2 and 3 — numeric validation, shared schema, template and admission.
## Specs
S1. Optional complete page.margins: {top: 18, bottom: 22, inner: 20, outer: 16} with page.size: a5 or any admitted sheet including default A4. Numeric mm, whole or exact tenths; reuse integer tenths. Omitted margins and explicit 20 mm preserve prior composition. One-sided LTR inner left, outer right.
S2. Strict localized offline validation before execution: reject negative, wrong types, excessive precision, missing/unknown keys, expressions, incompatible or insufficient area. Initial bounds top/bottom >=16 mm, sides >=10 mm, text width >=106 mm and height >=140 mm; qualify against real composition. Body box excludes running heads/feet; reserve once, no font or class change.
S3. Use integrated geometry and pinned resources. Preserve E1/E1.1 navigation, E2.1/2.1.1 independent full-sheet covers and E3.1 sizes, legacy default, M4 safety, original integrity, exclusive publication. Permanent RED/GREEN including both distinct covers with page-specific placement/coverage and measurable body position/width where proportionate. No arbitrary TeX, dependencies, new flags, governance changes or other increments.
S4. Same public binary on private isolated real M2/M4 copies in A4/A5/6x9. Check defaults vs baseline, symmetric, asymmetric, decimals, boundaries and failures; boxes, reserves, tables/figures, code/lists, TOC, numbering, links, text integrity, unchanged inputs and covers. Preserve review PDFs and YAML, especially A5 and 6x9.
S5. Focused, vet, Go tests, isolated race, embedded integrity, catalogs/docs, isolated Git make test. No local make gate. Private persistent evidence, independent export before exit, SHA-256 verified at destination. RDD on, acknowledge approval; stop before mandatory correction plan.
## Tasks
T1 S1–S3 — worker: implemented, focused RED/GREEN and docs; staged only.
T2 S4–S5 — parent: qualify and verify suites; no commit.
T3 S5 — independent verification and RDD; no commit.
## Log
L1. E3.2 only. Prior M4 header/footer insets 7.55/8.37 mm at 20 mm margins. Defer E3.3, E3.4, E2.2, regeneration and all protected work.
L2. Initial 450-line ceiling exceeded at 494 before stop. Revised ceiling 520. Focused native suite passed; full qualification pending.
L3. M4 A5 at 140 mm body height exceeded 90 mm width by 15.30 mm and 105 mm by 0.30 mm; 106 and 108 mm fit to typesetting precision. Reopen T1 for 106 mm minimum.
